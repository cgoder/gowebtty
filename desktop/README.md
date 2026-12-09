# gotty-desktop

A native macOS window for a background GoTTY terminal.

Double-click an app, get a terminal. Close the window, the terminal keeps
running and stays reachable from a browser or phone.

```
gotty-desktop (native window)
      │  http://127.0.0.1:<port>/<random-path>/
      ▼
gotty (detached process, survives window close)
      │  PTY
      ▼
your command (pi, bash, htop, ...)
```

## Why not a single process

The obvious design — one process that owns both the window and the PTY — breaks
in two places on macOS:

- `webview_go` cannot hide or re-show a window, and destroying then recreating
  one crashes the process.
- A window that dies takes the terminal with it, which is the opposite of
  "background".

So the shell and the server are separate. The shell spawns gotty with
`Setsid`, which detaches it into its own session. The window can close, crash,
or be killed; the terminal keeps running.

## Build

Requires macOS, Xcode command line tools, and Go.

```sh
make desktop-bundle
open "builds/GoTTY Desktop.app"
```

`make desktop-bundle` builds both binaries and assembles the `.app` with an
icon and an ad-hoc signature. For development:

```sh
make desktop          # builds/gotty-desktop only
./builds/gotty-desktop --list
```

## Usage

```sh
gotty-desktop                            # launch the default profile
gotty-desktop --profile shell            # launch a named profile
gotty-desktop --profile shell -- htop    # override the profile's command
gotty-desktop --profile shell --stop     # stop that profile's server
gotty-desktop --stop-all                 # stop every server
gotty-desktop --no-window                # start the server without a window
gotty-desktop --list                     # show profiles
gotty-desktop --config                   # print the config path
```

The same flags work through the app bundle:

```sh
open "builds/GoTTY Desktop.app" --args --profile shell
```

## Profiles

Config lives at `~/Library/Application Support/gotty-desktop/config.json` and is
created with two profiles on first run.

```json
{
  "default": "pi",
  "profiles": {
    "pi": {
      "command": "pi",
      "dir": "~",
      "permit_write": true,
      "reconnect": true,
      "port": 18080,
      "title": "PI",
      "width": 1280,
      "height": 820
    },
    "shell": {
      "command": "bash",
      "args": ["-l"],
      "port": 18081,
      "lan": true
    }
  }
}
```

| Field | Meaning |
| --- | --- |
| `command` / `args` | What to run in the PTY |
| `dir` | Working directory, `~` is expanded |
| `permit_write` | Let clients type (default `true`; gotty's own default is `false`) |
| `reconnect` | Allow WebSocket reconnects (default `true`) |
| `lan` | Bind `0.0.0.0` instead of `127.0.0.1` so phones can connect |
| `port` | Preferred port; the next free one is used if taken |
| `title` / `width` / `height` | Window |

Each profile gets its own server, port, and state file, so `pi` and `shell` can
run side by side.

### Pre-made shortcuts

Every profile is addressable from the command line, which is all a shortcut
needs:

- **Raycast / Alfred / Shortcuts**: run
  `open -a "GoTTY Desktop" --args --profile pi`
- **`.command` file**: a two-line shell script with the same command
- **Duplicate `.app`**: copy the bundle, give it its own `CFBundleIdentifier`,
  and change `CFBundleExecutable` to a wrapper script

## State and logs

| Path | Contents |
| --- | --- |
| `~/Library/Application Support/gotty-desktop/config.json` | Profiles |
| `~/Library/Application Support/gotty-desktop/state-<profile>.json` | PID, port, path, URL |
| `~/Library/Logs/gotty-desktop/<profile>.log` | gotty output |

Deleting a state file while the server is running orphans the process. Use
`--stop` or `--stop-all`.

## Security

The URL path is a 128-bit random string and acts as the only credential: root
paths return 404. That is the whole authentication model.

- Keep `lan` off unless you actually need phone access. It binds `0.0.0.0`,
  which exposes the terminal to every interface, including untrusted Wi-Fi.
- Traffic is plain HTTP. Anyone who can see the network can see the session.
  For untrusted networks, front it with `--tls` (gotty supports it) or a VPN.
- `permit_write` defaults to on here, unlike gotty. A profile without it is
  read-only.

## Known limitations

**Sessions do not survive disconnects.** gotty closes the PTY when the last
client goes away, which kills the command. `reconnect` only lets a client
reconnect; it does not keep the process alive.

For phone use this matters: locking the screen drops the WebSocket and ends the
session. Wrap the command in tmux:

```json
{ "command": "tmux", "args": ["new", "-A", "-s", "pi", "pi"] }
```

`tmux new -A` attaches to an existing session or creates one, so reconnecting
picks up where you left off.

**The window cannot be hidden or reopened in-process.** Closing it quits the
shell; the server stays. Reopening the app reconnects to the same server via
the state file.
