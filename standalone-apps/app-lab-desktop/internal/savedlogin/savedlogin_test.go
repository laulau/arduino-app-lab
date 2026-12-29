package savedlogin

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/arduino/arduino-app-cli/pkg/board/remote"
	sshremote "github.com/arduino/arduino-app-cli/pkg/board/remote/ssh"
	"golang.org/x/crypto/ssh"
)

const (
	serial = "1234ABCD"
	good   = "correct-horse-battery"
)

type fakeKeyring map[string]string

func (f fakeKeyring) Get(s string) (string, error) {
	v, ok := f[s]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}
func (f fakeKeyring) Set(s, v string) error { f[s] = v; return nil }
func (f fakeKeyring) Delete(s string) error { delete(f, s); return nil }

// fakeBoard is a real SSH server which records every password it receives.
type fakeBoard struct {
	listener net.Listener
	mu       sync.Mutex
	password string
	received []string
	cut      bool // drop the connection while authenticating
}

func newBoard(t *testing.T) *fakeBoard {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	b := &fakeBoard{listener: l, password: good}
	go func() {
		for {
			tcp, err := l.Accept()
			if err != nil {
				return
			}
			go b.serve(tcp, signer)
		}
	}()
	return b
}

func (b *fakeBoard) serve(tcp net.Conn, signer ssh.Signer) {
	defer tcp.Close()
	config := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.received = append(b.received, string(p))
		if b.cut {
			_ = tcp.Close()
		}
		if string(p) != b.password {
			return nil, errors.New("wrong password")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	conn, channels, requests, err := ssh.NewServerConn(tcp, config)
	if err != nil {
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(requests)
	for c := range channels {
		_ = c.Reject(ssh.Prohibited, "test")
	}
}

func (b *fakeBoard) dial(password string, hostKey ssh.HostKeyCallback) (remote.RemoteConn, error) {
	conn, err := sshremote.FromHostWithHostKey("arduino", password, b.listener.Addr().String(), hostKey)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (b *fakeBoard) passwords() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.received...)
}

func connect(t *testing.T, m *Manager, b *fakeBoard, serial, password string, opts Options) error {
	t.Helper()
	conn, commit, err := m.Connect(serial, password, opts, b.dial)
	if err != nil {
		if strings.Contains(err.Error(), good) {
			t.Fatalf("the error carries the password: %v", err)
		}
		return err
	}
	defer conn.Close()
	if err := commit(); err != nil {
		t.Fatal(err)
	}
	return nil
}

// remembered returns a manager which has saved the password of the board.
func remembered(t *testing.T, b *fakeBoard) (*Manager, fakeKeyring) {
	t.Helper()
	ring := fakeKeyring{}
	m := &Manager{Keyring: ring}
	if err := connect(t, m, b, serial, good, Options{Remember: true}); err != nil {
		t.Fatal(err)
	}
	if !m.HasSaved(serial) {
		t.Fatal("nothing was saved")
	}
	return m, ring
}

func TestSaveOnlyWhenAsked(t *testing.T) {
	b := newBoard(t)
	ring := fakeKeyring{}
	m := &Manager{Keyring: ring}
	if err := connect(t, m, b, serial, good, Options{}); err != nil {
		t.Fatal(err)
	}
	if len(ring) != 0 {
		t.Fatal("saved without being asked")
	}
	remembered(t, b)
}

func TestNotSavedUntilCommit(t *testing.T) {
	b := newBoard(t)
	ring := fakeKeyring{}
	m := &Manager{Keyring: ring}
	conn, _, err := m.Connect(serial, good, Options{Remember: true}, b.dial)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if len(ring) != 0 {
		t.Fatal("saved before the connection was complete")
	}
}

func TestReconnect(t *testing.T) {
	b := newBoard(t)
	m, _ := remembered(t, b)
	if err := connect(t, m, b, serial, "", Options{Remember: true}); err != nil {
		t.Fatal(err)
	}
	if got := b.passwords(); len(got) != 2 || got[1] != good {
		t.Fatalf("unexpected attempts: %d", len(got))
	}
	if !m.HasSaved(serial) {
		t.Fatal("reconnecting erased the password")
	}
}

func TestUntickedErasesOnlyAfterSuccess(t *testing.T) {
	b := newBoard(t)
	for _, password := range []string{"", good} {
		m, ring := remembered(t, b)
		if err := connect(t, m, b, serial, "a-typing-mistake", Options{}); err == nil || len(ring) != 1 {
			t.Fatalf("a failed connection changed the entry: %v", err)
		}
		if err := connect(t, m, b, serial, password, Options{}); err != nil {
			t.Fatal(err)
		}
		if len(ring) != 0 {
			t.Fatal("the password was kept although the user unticked the box")
		}
	}
}

func TestEachBoardHasItsOwnPassword(t *testing.T) {
	a, b := newBoard(t), newBoard(t)
	b.password = "another-password"
	m, _ := remembered(t, a)
	if err := connect(t, m, b, "SECOND", b.password, Options{Remember: true}); err != nil {
		t.Fatal(err)
	}
	if err := connect(t, m, a, serial, "", Options{Remember: true}); err != nil {
		t.Fatal(err)
	}
	if err := connect(t, m, b, "SECOND", "", Options{}); err != nil {
		t.Fatal(err)
	}
	if !m.HasSaved(serial) || m.HasSaved("SECOND") {
		t.Fatal("forgetting one board touched the other")
	}
}

func TestSavedPasswordRefusedIsErased(t *testing.T) {
	b := newBoard(t)
	m, ring := remembered(t, b)
	b.password = "changed-on-the-board"
	err := connect(t, m, b, serial, "", Options{})
	var refused *SavedPasswordRefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("want SavedPasswordRefusedError, got %v", err)
	}
	if len(ring) != 0 {
		t.Fatal("the refused password was kept")
	}
}

func TestMistypedPasswordKeepsSavedOne(t *testing.T) {
	b := newBoard(t)
	m, ring := remembered(t, b)
	err := connect(t, m, b, serial, "a-typing-mistake", Options{})
	if !errors.Is(err, sshremote.ErrAuthFailed) {
		t.Fatalf("want ErrAuthFailed, got %v", err)
	}
	if len(ring) != 1 {
		t.Fatal("the saved password was erased")
	}
}

func TestNetworkFailureKeepsPassword(t *testing.T) {
	b := newBoard(t)
	m, ring := remembered(t, b)

	b.mu.Lock()
	b.cut = true
	b.mu.Unlock()
	if err := connect(t, m, b, serial, "", Options{}); err == nil || errors.Is(err, sshremote.ErrAuthFailed) {
		t.Fatalf("want a network error, got %v", err)
	}

	_ = b.listener.Close()
	if err := connect(t, m, b, serial, "", Options{}); err == nil || errors.Is(err, sshremote.ErrAuthFailed) {
		t.Fatalf("want a network error, got %v", err)
	}
	if len(ring) != 1 {
		t.Fatal("a network failure erased the password")
	}
}

func TestChangedHostKeySendsNothing(t *testing.T) {
	original := newBoard(t)
	m, ring := remembered(t, original)
	before := ring[serial]
	other := newBoard(t)

	for name, password := range map[string]string{"saved": "", "typed": good} {
		err := connect(t, m, other, serial, password, Options{Remember: true})
		var changed *HostKeyChangedError
		if !errors.As(err, &changed) {
			t.Fatalf("%s: want HostKeyChangedError, got %v", name, err)
		}
		if changed.Fingerprint == "" || changed.SavedFingerprint == "" || changed.Fingerprint == changed.SavedFingerprint {
			t.Fatalf("%s: bad fingerprints: %+v", name, changed)
		}
		// Trusting cannot make the saved password leave on its own, and a
		// fingerprint other than the presented one is not accepted.
		if err := connect(t, m, other, serial, "", Options{TrustedHostKey: changed.Fingerprint}); !errors.As(err, &changed) {
			t.Fatalf("%s: saved password was used with a new key: %v", name, err)
		}
		if err := connect(t, m, other, serial, good, Options{TrustedHostKey: changed.SavedFingerprint}); !errors.As(err, &changed) {
			t.Fatalf("%s: wrong fingerprint accepted: %v", name, err)
		}
	}
	if got := other.passwords(); len(got) != 0 {
		t.Fatalf("%d password(s) sent to a board with another key", len(got))
	}
	if ring[serial] != before {
		t.Fatal("the entry changed")
	}
}

func TestTrustNewHostKey(t *testing.T) {
	original := newBoard(t)
	other := newBoard(t)
	for _, remember := range []bool{true, false} {
		m, ring := remembered(t, original)
		var changed *HostKeyChangedError
		if err := connect(t, m, other, serial, good, Options{}); !errors.As(err, &changed) {
			t.Fatalf("want HostKeyChangedError, got %v", err)
		}
		if err := connect(t, m, other, serial, good, Options{Remember: remember, TrustedHostKey: changed.Fingerprint}); err != nil {
			t.Fatal(err)
		}
		if remember {
			if err := connect(t, m, other, serial, "", Options{}); err != nil {
				t.Fatalf("the new key was not saved: %v", err)
			}
		} else if len(ring) != 0 {
			t.Fatal("the stale entry was kept")
		}
	}
}

func TestNoSerialNumber(t *testing.T) {
	b := newBoard(t)
	ring := fakeKeyring{"": `{"password":"x","hostKey":"y"}`}
	m := &Manager{Keyring: ring}
	if m.HasSaved("") {
		t.Fatal("an entry was read without a serial number")
	}
	delete(ring, "")
	if err := connect(t, m, b, "", good, Options{Remember: true}); err != nil {
		t.Fatal(err)
	}
	if len(ring) != 0 {
		t.Fatal("saved without a serial number")
	}
	if err := connect(t, m, b, "", "", Options{}); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("want ErrPasswordRequired, got %v", err)
	}
}
