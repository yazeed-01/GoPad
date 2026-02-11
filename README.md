# GoPad

Cross-platform (Windows & Linux) application that turns an external USB Numpad into a customizable macro pad. Built with [Wails v2](https://wails.io/), Go, and React.

## Features

- **Device-specific input**: On Windows uses Raw Input (WM_INPUT) to identify the Numpad by device; on Linux uses evdev and lets you select the `/dev/input/eventX` device.
- **Input blocking**: On Linux the selected device is grabbed (EVIOCGRAB) so keypresses don’t reach other apps; on Windows a low-level hook plus Raw Input is used to consume only the Numpad’s keys and re-inject others.
- **Mappings**: Map each Numpad key to a command or script (e.g. `.exe` / shell scripts). Stored in a single `config.json` under your user config directory.
- **System tray**: Minimize to tray on Windows; on Linux the tray is optional (see below).

## Build

### Prerequisites

- Go 1.21+
- Node.js and npm (for the frontend)
- **Wails CLI** (for `wails build` / `wails dev`): `go install github.com/wailsapp/wails/v2/cmd/wails@latest` then ensure `$(go env GOPATH)/bin` is in your `PATH` (e.g. `export PATH=$PATH:$(go env GOPATH)/bin` in `~/.bashrc` or `~/.profile`).
- **Linux**: For evdev access, your user must be able to read `/dev/input/event*` (see [Linux permissions](#linux-permissions)).

### Steps

1. Clone and enter the project:
   ```bash
   cd GoPad
   ```

2. **Recommended – build with app icon** (so the app shows your icon in the taskbar and .desktop):
   ```bash
   ./scripts/build-with-icon.sh
   ```
   This copies `appicon.png` into `build/`, runs `wails build`, then on Linux adds `build/bin/GoPad.png` and `build/bin/GoPad.desktop`. Then run **`./scripts/install-desktop.sh`** to install the app and icon into your menu so **GoPad appears with the correct logo** (log out/in if the icon doesn’t update).

   Or build without the script: run `wails build`, then ensure `build/appicon.png` exists (copy from `appicon.png`), and on Linux run `sh scripts/post-build-linux.sh $(pwd)/build/bin/GoPad`.

3. **Alternative – manual build** (icon may be generic in file manager):
   - Build the frontend:
     ```bash
     cd frontend && npm install && npm run build && cd ..
     ```
   - Build the app:
     - **Linux**: `go build -tags "desktop,production" -o GoPad .`
     - **Windows** (cross-compile from Linux): `GOOS=windows GOARCH=amd64 go build -tags "desktop,production" -o GoPad.exe .`
   On Linux the window/taskbar still use the custom icon (embedded in the app). On Windows the `.exe` icon in Explorer is only set when using `wails build`.

See [Wails installation](https://wails.io/docs/gettingstarted/installation) if the `wails` command is not found.

### Run

- **Linux**: `./build/bin/GoPad` (or run `build/bin/GoPad.desktop` so the app shows with your icon in the launcher).
- **Windows**: run `GoPad.exe` from `build/bin/`.

## Linux permissions

The app needs to open the Numpad’s input device (e.g. `/dev/input/event3`). By default these files are often root-readable only.

**Option 1: Add your user to the `input` group**

```bash
sudo usermod -aG input $USER
```

Log out and back in (or reboot), then run GoPad again.

**Option 2: udev rule for a stable device path**

To get a stable path (e.g. `/dev/gopad-numpad`) that doesn’t change with reboots:

1. Find the Numpad’s vendor and product IDs and path:
   ```bash
   udevadm info -a /dev/input/eventX
   ```
   (Replace `eventX` with the device you use.) Note `ATTRS{idVendor}`, `ATTRS{idProduct}`, and that it’s under `SUBSYSTEM=="input"`.

2. Create a udev rule (e.g. `/etc/udev/rules.d/99-gopad-numpad.rules`):
   ```text
   SUBSYSTEM=="input", ATTRS{idVendor}=="xxxx", ATTRS{idProduct}=="yyyy", SYMLINK+="gopad-numpad", MODE="0660", GROUP="input"
   ```
   Replace `xxxx` and `yyyy` with your device’s idVendor and idProduct (hex, lowercase).

3. Reload udev and re-plug the device:
   ```bash
   sudo udevadm control --reload-rules
   sudo udevadm trigger
   ```
   Then use `/dev/gopad-numpad` (or the name you chose) in GoPad.

**Note**: `/dev/input/eventX` numbers can change between reboots; the udev symlink gives a stable name.

## Config

Config is stored in a platform-agnostic way under your user config directory:

- **Linux**: `~/.config/GoPad/config.json`
- **Windows**: `%AppData%\GoPad\config.json`

It contains:

- `selectedDeviceId`: The chosen device (Windows: device path; Linux: e.g. `/dev/input/eventX` or `/dev/gopad-numpad`).
- `mappings`: Array of `{ "physicalKey": "Numpad7", "action": "run", "command": "/path/to/script.sh" }`.

## Usage

1. Run the app and pick your Numpad in the **Device** dropdown.
2. Set **Key mappings** (command or script for each key).
3. Click **Start listening**. Numpad keypresses will trigger the mapped commands; on Linux the device is grabbed so keys won’t go to other apps; on Windows only the Numpad’s keys are consumed and the main keyboard is re-injected.
4. Use **Minimize to tray** to keep the app running in the background (tray is supported on Windows; on Linux the tray is currently a no-op to avoid extra build dependencies).

## Examples for developers and software engineers

Use the Numpad as a macro pad for daily dev workflows. Map keys to commands, scripts, or apps and trigger them with one press.

### Linux

| Key | Command | Use case |
|-----|---------|----------|
| **Numpad7** | `gnome-terminal` or `kitty` | New terminal |
| **Numpad8** | `code` or `cursor` | Open VS Code / Cursor |
| **Numpad9** | `xdg-open https://docs.python.org/3/` | Quick docs |
| **Numpad4** | `nautilus ~/projects` | Open projects folder |
| **Numpad5** | `cd ~/projects/myapp && go test ./...` (in a script) | Run tests |
| **Numpad6** | `cd ~/projects/myapp && git status` (in a script) | Git status |
| **Numpad1** | `notify-send "Break" "Time for a 5 min break"` | Break reminder |
| **Numpad2** | `pactl set-sink-mute @DEFAULT_SINK@ toggle` | Toggle mute |
| **Numpad3** | `xdg-open "https://github.com"` | Open GitHub |
| **Numpad0** | `~/.local/bin/my-deploy.sh` | Run deploy script |
| **NumpadDecimal** | `gnome-calculator` or `kcalc` | Calculator |
| **NumpadEnter** | `tmux new-window` (if in tmux) or new terminal | New shell/tab |

### Windows

| Key | Command | Use case |
|-----|---------|----------|
| **Numpad7** | `wt` or `cmd /c start wt` | Windows Terminal |
| **Numpad8** | `"C:\Users\You\AppData\Local\Programs\cursor\Cursor.exe"` | Open Cursor |
| **Numpad9** | `start https://docs.microsoft.com` | Quick docs |
| **Numpad4** | `explorer C:\Users\You\projects` | Open projects folder |
| **Numpad5** | `cmd /c "cd /d C:\projects\myapp && go test ./..."` | Run tests |
| **Numpad2** | `nircmd mutesysvolume 2` (or PowerShell mute script) | Toggle mute |
| **NumpadEnter** | `powershell -NoExit` | New PowerShell window |

**Numpad detection on Windows**: Detection uses Raw Input only (no low-level hook), so it should not crash. If detection still fails or the app closes, try running GoPad as administrator (right‑click the executable → **Run as administrator**).

### Using scripts (cross-platform)

Create a script per key and point GoPad at it.

**Linux** (`~/scripts/gopad-numpad7.sh`):

```bash
#!/bin/bash
# Numpad7: open project in Cursor and focus terminal
cursor ~/projects/current-app
gnome-terminal --working-directory=~/projects/current-app
```

**Windows** (`C:\scripts\gopad-numpad7.bat`):

```batch
@echo off
cd /d C:\projects\current-app
start cursor .
start wt -d C:\projects\current-app
```

Then in GoPad set **Numpad7** to the script path (e.g. `~/scripts/gopad-numpad7.sh` or `C:\scripts\gopad-numpad7.bat`). Make scripts executable on Linux: `chmod +x ~/scripts/gopad-numpad7.sh`.

### Quick test

- **Linux**: Set **Numpad7** to `notify-send "GoPad" "Numpad 7 works!"`, click **Start listening**, then press Numpad 7.
- **Windows**: Set **Numpad7** to `msg %username% GoPad works!`, start listening, then press Numpad 7.

## Architecture

- **Frontend**: React (TypeScript) in `frontend/`, talks to Go via Wails bindings (`window.go.app.App`).
- **Backend**: `internal/app` (config, start/stop, mappings), `internal/config` (load/save JSON), `internal/exec` (run commands with `os/exec`), `internal/input` (device list and key handling).
- **OS-specific input**: `internal/input/input_windows.go` (Raw Input + low-level hook + re-inject) and `internal/input/input_linux.go` (evdev + EVIOCGRAB), selected by build tags.

## Security

GoPad runs only on your machine and does not use the network. Mapped commands are executed as your user; config is stored in your user config directory. See [SECURITY.md](SECURITY.md) for details and best practices.

## Docker (build only)

GoPad is a **desktop app** and is meant to run natively (it needs a display and input devices). Docker is **not** for running the app in production.

You can use Docker to get a **reproducible Linux build** from any host (e.g. from macOS or Windows):

```bash
docker build -t gopad-build .
docker run --rm -v "$(pwd)/out:/out" gopad-build
# Binary is in ./out/GoPad
```

The image installs Node, Go, and Wails build dependencies, builds the frontend and the Go binary with the correct tags, and copies `GoPad` into `/out`.

## Before publishing

- **Version**: Bump or tag a version (e.g. `v1.0.0`) in your repo.
- **Build**: Use the [build steps](#build) above; for Windows from Linux use the `GOOS=windows` cross-build.
- **Security**: Config and command execution are documented in [SECURITY.md](SECURITY.md).
- **Binaries**: Do not commit `GoPad` / `GoPad.exe`; use [.gitignore](.gitignore). Attach built binaries to GitHub Releases (or your distribution channel) for users who don’t build from source.

## License

MIT.
