// Package savedlogin remembers the Linux password of a network board in the
// operating system's credential store (Windows Credential Manager, macOS
// Keychain, Secret Service), one entry per board serial number.
//
// The board's SSH host key is stored with the password and checked during the
// key exchange, so a password is never sent to a machine presenting another key.
//
// No error or log line of this package carries a password.
package savedlogin

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"

	"github.com/arduino/arduino-app-cli/pkg/board/remote"
	sshremote "github.com/arduino/arduino-app-cli/pkg/board/remote/ssh"
	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"
)

const keyringService = "Arduino App Lab board password"

var (
	// ErrNotFound is what a Keyring returns for a serial with no entry.
	ErrNotFound = errors.New("no saved password for this board")
	// ErrPasswordRequired means there is nothing saved to connect with.
	ErrPasswordRequired = errors.New("password is required to connect to network protocol board")
)

// Keyring stores one secret per board serial.
type Keyring interface {
	Get(serial string) (string, error)
	Set(serial, secret string) error
	Delete(serial string) error
}

// SystemKeyring is the credential store of the operating system.
type SystemKeyring struct{}

func (SystemKeyring) Get(serial string) (string, error) {
	secret, err := keyring.Get(keyringService, serial)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return secret, err
}

func (SystemKeyring) Set(serial, secret string) error {
	return keyring.Set(keyringService, serial, secret)
}

func (SystemKeyring) Delete(serial string) error {
	err := keyring.Delete(keyringService, serial)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// Options are the user's choices for one connection.
type Options struct {
	// Remember saves the typed password once the connection has succeeded, or
	// keeps the saved one. When false, a successful connection erases it.
	Remember bool `json:"remember"`
	// TrustedHostKey is the fingerprint of a changed host key that the user
	// accepted. It only counts together with a typed password.
	TrustedHostKey string `json:"trustedHostKey"`
}

// HostKeyChangedError reports a board presenting another host key than the saved
// one. Nothing was sent to it.
type HostKeyChangedError struct {
	SavedFingerprint string
	Fingerprint      string
}

func (e *HostKeyChangedError) Error() string {
	return fmt.Sprintf("the host key of the board has changed (saved %s, received %s)", e.SavedFingerprint, e.Fingerprint)
}

// ErrorCode and MarshalJSON make this a coded error for the frontend.
func (e *HostKeyChangedError) ErrorCode() string { return "HOST_KEY_CHANGED" }

func (e *HostKeyChangedError) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{
		"code":             e.ErrorCode(),
		"savedFingerprint": e.SavedFingerprint,
		"fingerprint":      e.Fingerprint,
	})
}

// SavedPasswordRefusedError reports that the board refused the saved password,
// which has been erased.
type SavedPasswordRefusedError struct{}

func (e *SavedPasswordRefusedError) Error() string {
	return "the board refused the saved password"
}

func (e *SavedPasswordRefusedError) ErrorCode() string { return "SAVED_PASSWORD_REFUSED" }

func (e *SavedPasswordRefusedError) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"code": e.ErrorCode()})
}

type entry struct {
	Password string `json:"password"`
	HostKey  string `json:"hostKey"`
}

// Dialer opens the SSH connection with a password and a host key check.
type Dialer func(password string, hostKey ssh.HostKeyCallback) (remote.RemoteConn, error)

type Manager struct {
	Keyring Keyring
}

// New returns a Manager on the operating system's credential store.
func New() *Manager { return &Manager{Keyring: SystemKeyring{}} }

// load returns the saved entry. An empty serial, a missing entry and an
// unreadable one all count as nothing saved.
func (m *Manager) load(serial string) (entry, bool) {
	var e entry
	if serial == "" {
		return e, false
	}
	secret, err := m.Keyring.Get(serial)
	if err != nil {
		return e, false
	}
	if json.Unmarshal([]byte(secret), &e) != nil || e.Password == "" || e.HostKey == "" {
		return entry{}, false
	}
	return e, true
}

// HasSaved reports whether a password is saved for the board.
func (m *Manager) HasSaved(serial string) bool {
	_, ok := m.load(serial)
	return ok
}

// Forget erases the saved password of the board.
func (m *Manager) Forget(serial string) error {
	if serial == "" {
		return nil
	}
	return m.Keyring.Delete(serial)
}

// Connect dials the board with the typed password, or with the saved one when
// password is empty. The returned commit saves what has to be saved: the caller
// runs it once the whole connection has succeeded.
//
// A board with no serial number gets nothing saved and nothing read.
func (m *Manager) Connect(serial, password string, opts Options, dial Dialer) (remote.RemoteConn, func() error, error) {
	saved, hasSaved := m.load(serial)

	useSaved := password == ""
	trusted := opts.TrustedHostKey
	if useSaved {
		if !hasSaved {
			return nil, nil, ErrPasswordRequired
		}
		password = saved.Password
		trusted = ""
	}

	var presented string
	conn, err := dial(password, func(_ string, _ net.Addr, key ssh.PublicKey) error {
		encoded := base64.StdEncoding.EncodeToString(key.Marshal())
		if hasSaved && encoded != saved.HostKey {
			if fingerprint := ssh.FingerprintSHA256(key); fingerprint != trusted {
				return &HostKeyChangedError{
					SavedFingerprint: fingerprintOf(saved.HostKey),
					Fingerprint:      fingerprint,
				}
			}
		}
		presented = encoded
		return nil
	})
	if err != nil {
		// Only a refusal by the board erases: a cut or a timeout keeps the entry.
		if errors.Is(err, sshremote.ErrAuthFailed) && hasSaved && password == saved.Password {
			if delErr := m.Forget(serial); delErr != nil {
				return nil, nil, fmt.Errorf("failed to erase the refused password: %w", delErr)
			}
			if useSaved {
				return nil, nil, &SavedPasswordRefusedError{}
			}
		}
		return nil, nil, err
	}

	commit := func() error {
		if serial == "" || presented == "" {
			return nil
		}
		if opts.Remember {
			if useSaved {
				return nil
			}
			secret, err := json.Marshal(entry{Password: password, HostKey: presented})
			if err != nil {
				return errors.New("failed to encode the board login")
			}
			return m.Keyring.Set(serial, string(secret))
		}
		// The user unticked the box.
		if hasSaved {
			return m.Forget(serial)
		}
		return nil
	}
	return conn, commit, nil
}

func fingerprintOf(encoded string) string {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return ""
	}
	key, err := ssh.ParsePublicKey(raw)
	if err != nil {
		return ""
	}
	return ssh.FingerprintSHA256(key)
}
