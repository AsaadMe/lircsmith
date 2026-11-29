# lircsmith

A lightweight desktop GUI in Go ([Fyne v2](https://fyne.io/)) for managing Raspberry Pi **LIRC** IR remotes, live signal monitoring, and `~/.lircrc` (`irexec`) action bindings.

`lircsmith` is a configuration and debugging utility—not a background service. You open it when you want to record remotes, inspect IR signals, or bind buttons to actions, then close it and let Linux (`lircd` + `irexec`) handle everything in the background.

## Features

- **Live IR Monitor (Auto-Listening)**
  - Starts listening automatically on launch.
  - Reads both **decoded** (`irw`) and **raw** (`mode2`) streams simultaneously—showing remote name, button name, hex code, bound action, or raw pulse bursts.
  - One-click **Bind Action...** shortcut for unbound buttons.
- **Remotes & Buttons (`/etc/lirc/lircd.conf.d/*.lircd.conf`)**
  - View, add, edit, and delete remote buttons while preserving protocol headers.
  - Guided `irrecord` dialog for recording new remotes.
- **Action Bindings (`~/.lircrc` for `irexec`)**
  - Bind any button to:
    - **MPV Control** presets (Seek ±10s, Play/Pause, Volume ±5, Mute, Next/Prev via `/tmp/mpvsocket`)
    - **Keyboard Key** (`xdotool` / `ydotool`)
    - **Open Program**
    - **Bash Command** or **Bash Script**
  - Test any binding directly from the UI and restart `lircd` / `irexec` from the top bar.
- **Mock Mode (`--mock`)**
  - Develop and test the full workflow on any Linux VM without IR hardware.

## Prerequisites

### Runtime Dependencies (for Pre-built Release Binaries)
If you download a pre-built binary from the **Releases** page, you do **not** need Go or `-dev` packages, but you need:

1. **LIRC & Action Helpers** (on the Raspberry Pi):
   ```bash
   sudo apt-get update
   sudo apt-get install -y lirc socat xdotool
   ```
   - `lirc`: provides `lircd`, `irw`, `mode2`, `irrecord`, and `irexec`
   - `socat`: required for **MPV Control** IPC socket bindings (`/tmp/mpvsocket`)
   - `xdotool`: required for **Keyboard Key** bindings on X11 (use `ydotool` on Wayland)

2. **GUI Runtime Libraries** (already present on most desktop images, required on minimal/Lite OS):
   ```bash
   sudo apt-get install -y libgl1 libx11-6 libxrandr2 libxinerama1 libxcursor1 libxi6 libxxf86vm1
   ```

### Build Dependencies (only if compiling from source)
```bash
sudo apt-get update && sudo apt-get install -y golang libgl1-mesa-dev xorg-dev
```

### Raspberry Pi LIRC Setup
1. Enable the GPIO IR overlay in `/boot/firmware/config.txt`:
   ```ini
   dtoverlay=gpio-ir,gpio_pin=26
   ```
2. Configure `/etc/lirc/lirc_options.conf`:
   ```ini
   nodaemon        = False
   driver          = default
   device          = /dev/lirc0
   ```
3. For MPV control, add `input-ipc-server=/tmp/mpvsocket` to `~/.config/mpv/mpv.conf`.

## Download or Build

### Option 1: Download Pre-built Binary (GitHub Releases)
Download `lircsmith-linux-arm64` (for 64-bit Raspberry Pi OS) or `lircsmith-linux-amd64` (for x64 Linux) from the **Releases** page, then make it executable:
```bash
chmod +x lircsmith-linux-arm64
sudo mv lircsmith-linux-arm64 /usr/local/bin/lircsmith
```

### Option 2: Build from Source
```bash
cd lircsmith
go build -o lircsmith ./cmd/lircsmith
```

## Run

### Mock Mode (VM / No IR Hardware)
If `/dev/lirc0` is not present, `lircsmith` automatically falls back to mock mode, or you can pass `--mock` explicitly with the included sample configs:
```bash
./lircsmith --mock --lircd-dir ./testdata/lircd.conf.d --lircrc ./testdata/.lircrc
```

### Live Mode (Raspberry Pi)
Run with `sudo` so `lircsmith` can write `/etc/lirc/lircd.conf.d/*.lircd.conf` and restart `lircd` / `irexec`. It automatically resolves `$SUDO_USER` so `~/.lircrc` still points to your user's home directory:
```bash
sudo ./lircsmith
```

## CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-mock` | `false` | Run in mock mode without IR hardware |
| `-lircd-dir` | `/etc/lirc/lircd.conf.d` | Directory containing `*.lircd.conf` files |
| `-lircrc` | `$HOME/.lircrc` (or `$SUDO_USER`'s home) | Path to `.lircrc` file |
| `-device` | `/dev/lirc0` | LIRC kernel device |
| `-mpv-socket` | `/tmp/mpvsocket` | MPV IPC socket path for MPV presets |

## Testing

```bash
go test -count=1 ./...
```

## How Raw vs. Decoded Signals Work

- **Raw (`mode2`)** signals are low-level infrared pulse/space timings from `/dev/lirc0`.
- **Decoded (`irw`)** events are button names + hex codes matched by `lircd` against `/etc/lirc/lircd.conf.d/*.lircd.conf`.
- `irexec` (`~/.lircrc`) can only bind actions to **decoded** buttons recognized by `lircd`, not directly to raw `mode2` pulses.
- If a remote shows up as **RAW** in Monitor, click **Add Remote** to record it with `irrecord` first, then restart `lircd` and bind actions to its decoded buttons.
- To add missed buttons to an already-recorded remote without starting over, you can use LIRC's update flag (`sudo irrecord -u -d /dev/lirc0 /etc/lirc/lircd.conf.d/<name>.lircd.conf`) and restart `lircd`.

## License

MIT License — see [LICENSE](LICENSE).
