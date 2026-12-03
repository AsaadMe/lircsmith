# lircsmith

A lightweight desktop GUI in Go ([Fyne v2](https://fyne.io/)) for managing **LIRC** IR remotes, monitoring live IR signals, and configuring `~/.lircrc` (`irexec`) action bindings on Linux.

`lircsmith` provides a graphical interface for recording remotes, inspecting incoming IR signals, and mapping buttons to system or application actions. Once your configuration is saved, `lircd` and `irexec` handle IR decoding and command execution independently in the background.

| Monitor | Remotes & Bindings |
| :---: | :---: |
| ![Live IR Monitor](docs/lircsmith-monitor.webp)<br><sub>Live decoded (`irw`) and raw (`mode2`) IR signal monitor with quick button binding</sub> | ![Remotes & Bindings](docs/lircsmith-binding.webp)<br><sub>Manage LIRC remotes, record buttons with `irrecord`, and bind `~/.lircrc` actions</sub> |

## Features

- **Live IR Monitor (Auto-Listening)**
  - Starts listening automatically on launch.
  - Reads both **decoded** (`irw`) and **raw** (`mode2`) streams simultaneously—showing remote name, button name, hex code, bound action, or raw pulse bursts in a unified event list.
  - Select any row and click **Add / Bind Selected** to assign a button or action.
- **Remotes & Buttons (`/etc/lirc/lircd.conf.d/*.lircd.conf`)**
  - View, add, edit, and delete remote buttons while preserving protocol headers.
  - Built-in interactive `irrecord` terminal for recording new remotes with live output.
- **Action Bindings (`~/.lircrc` for `irexec`)**
  - Bind any button to:
    - **MPV Control** presets (Seek ±10s/±60s, Play/Pause, Stop, Quit/Exit, Fullscreen, Volume ±5, Mute, Next/Prev, Subtitles, Audio Track, Playback Speed) or any **Custom MPV IPC JSON** command via `/tmp/mpvsocket`
    - **Keyboard Key** (`xdotool` / `ydotool`)
    - **Open Program**
    - **Bash Command** or **Bash Script**
  - Test any binding directly from the UI and restart `lircd` / `irexec` from the top bar.

## Prerequisites

### Runtime Dependencies (for Pre-built Release Binaries)
If you download a pre-built binary from the **Releases** page, you do **not** need Go or `-dev` packages, but you need:

1. **LIRC & Action Helpers**:
   ```bash
   sudo apt-get update
   sudo apt-get install -y lirc socat xdotool
   ```
   - `lirc`: provides `lircd`, `irw`, `mode2`, `irrecord`, and `irexec`
   - `socat`: required for **MPV Control** IPC socket bindings (`/tmp/mpvsocket`)
   - `xdotool`: required for **Keyboard Key** bindings on X11 (use `ydotool` on Wayland)

2. **GUI Runtime Libraries** (already present on most desktop distributions; required on minimal installations):
   ```bash
   sudo apt-get install -y libgl1 libx11-6 libxrandr2 libxinerama1 libxcursor1 libxi6 libxxf86vm1
   ```

### Build Dependencies (if compiling from source)
```bash
sudo apt-get update && sudo apt-get install -y golang libgl1-mesa-dev xorg-dev
```

### LIRC & MPV Configuration
1. Configure `/etc/lirc/lirc_options.conf` for your IR receiver:
   ```ini
   nodaemon        = False
   driver          = default
   device          = /dev/lirc0
   ```
2. For MPV control, add `input-ipc-server=/tmp/mpvsocket` to `~/.config/mpv/mpv.conf`.

## Download or Build

### Option 1: Download Pre-built Binary (GitHub Releases)
Download `lircsmith-linux-amd64` or `lircsmith-linux-arm64` from the **Releases** page, then make it executable:
```bash
chmod +x lircsmith-linux-amd64
sudo mv lircsmith-linux-amd64 /usr/local/bin/lircsmith
```

### Option 2: Build from Source
```bash
cd lircsmith
make build-amd64        # Build for linux/amd64
make build-arm64        # Cross-compile for linux/arm64 (requires aarch64-linux-gnu-gcc + arm64 libs)
make build-arm64-docker # Build for linux/arm64 inside Docker
```

## Run

Run with `sudo -E` so `lircsmith` can write `/etc/lirc/lircd.conf.d/*.lircd.conf` and restart `lircd` / `irexec` without repeated authentication prompts. It automatically resolves `$SUDO_USER` so `~/.lircrc` still points to your user's home directory:
```bash
sudo -E lircsmith
```

## CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-lircd-dir` | `/etc/lirc/lircd.conf.d` | Directory containing `*.lircd.conf` files |
| `-lircrc` | `$HOME/.lircrc` (or `$SUDO_USER`'s home) | Path to `.lircrc` file |
| `-device` | `/dev/lirc0` | LIRC kernel device |
| `-mpv-socket` | `/tmp/mpvsocket` | MPV IPC socket path for MPV presets |

## Testing

```bash
make test
```

## How Raw vs. Decoded Signals Work

- **Raw (`mode2`)** signals are low-level infrared pulse/space timings from `/dev/lirc0`.
- **Decoded (`irw`)** events are button names + hex codes matched by `lircd` against `/etc/lirc/lircd.conf.d/*.lircd.conf`.
- `irexec` (`~/.lircrc`) can only bind actions to **decoded** buttons recognized by `lircd`, not directly to raw `mode2` pulses.
- If a remote shows up as **RAW** in Monitor, click **Add / Bind Selected** (or **Add Remote** in the Remotes tab) to record it with `irrecord` first, then bind actions to its decoded buttons.
- To add missed buttons to an already-recorded remote without starting over, you can use LIRC's update flag (`sudo irrecord -u -d /dev/lirc0 /etc/lirc/lircd.conf.d/<name>.lircd.conf`) and restart `lircd`.

## License

MIT License — see [LICENSE](LICENSE).
