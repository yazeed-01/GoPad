# Security

## Overview

GoPad is a **local-only** desktop app. It does not open network ports or send data off the machine. Security considerations are mainly about how it runs commands and where it stores config.

## Command execution

- **Mapped commands** are run with `os/exec` (via `cmd /c` on Windows, `/bin/sh -c` on Linux). They execute with the **same user and permissions** as the GoPad process.
- Commands come from **config** (`config.json` in the user config directory). Anyone who can write to that file can make GoPad run arbitrary commands when keys are pressed.
- **Recommendation**: Keep your account secure. Do not give other users write access to your config directory. If the machine is shared, consider file permissions on `~/.config/GoPad/` (Linux) or `%AppData%\GoPad\` (Windows).
- Commands are limited to 8192 characters to avoid abuse from extremely long strings.

## Config and data

- Config is stored under the platform user config directory (e.g. `~/.config/GoPad/config.json`). No secrets are stored by the app; only device IDs and command strings.
- Do not put passwords or API keys in mapped commands if the config directory is not private.

## Input device access

- On Linux, GoPad needs read (and optionally exclusive grab) access to `/dev/input/event*` for the selected device. This is why adding your user to the `input` group is required. Only add trusted users to that group.
- On Windows, the app uses Raw Input and a low-level hook; it runs with the current user.

## Reporting issues

If you find a security issue, please report it responsibly (e.g. open a private issue or contact the maintainer).
