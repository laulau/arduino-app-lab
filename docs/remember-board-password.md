# Remember the board's Linux password

Unofficial modification of Arduino App Lab 0.13.0, related to arduino/arduino-app-lab#69.
Not affiliated with or endorsed by Arduino.

![Login window with the "Remember password" box](images/remember-board-password.png)

## What it does

- Adds an option to remember the Linux password of a board connected over the network.
- Stores it in Windows Credential Manager, with one entry per board (by serial number).
- Always shows the login window: nothing is sent until you click Confirm.
- Checks the board's SSH host key before sending the password. If the key has changed,
  nothing is sent and you choose whether to trust the board again.
- Erases a saved password when the board refuses it, or when you connect with the option
  unticked. A network failure or a timeout never erases it.
- Saves nothing if the board does not announce a serial number.

## Limitations

- Tried only on Windows 11, with an Arduino VENTUNO Q over Wi-Fi.
- The username is always `arduino`, as in the original app.
- Arduino's build settings (`VITE_*`, read from `app/common/app-lab-config/.env`) are not in
  the public repository. Without them, the app builds, but Arduino Cloud sign-in opens
  `https://undefined/`.
- `standalone-apps/app-lab-desktop/third_party/arduino-app-cli` is a copy of the version named
  in `go.mod`, with one modified file (`pkg/board/remote/ssh/ssh.go`) for the host key check.
