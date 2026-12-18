# nirimgr

A manager for niri, written in Go.

## Features

Nirimgr contains a set of features I have collected from various places, and implemented them as is, for my own workflows. If something doesn't work for you, PRs, and new ideas are always welcome.

### Scratchpad

A very simple scratchpad, mimicking i3wm scratchpad, where the windows are moved to a separate workspace, out of the way, and moving the window back to the current workspace as a floating window. If there are multiple windows in the scratchpad workspace, open a picker of your choosing to select the window to move. Defaults to fuzzel.

### Spawn-or-Focus

A simple spawn-or-focus command, where you bind a keyboard shortcut to `spawn-or-focus app`, and nirimgr will either focus the app if it's already open, or spawn the app if it's not.

### Window and Workspace Rules

Nirimgr listens on specific events, such as WindowsChanged, WindowOpenedOrChanged, WindowClosed and WorkspacesChanged. You can specify actions what happens when any of those events happen. You can also specify your own events you want to listen to, and apply actions based on some criteria using the `when` object.

### Move Floating Windows

You can bind a keyboard shortcut to move an active floating window to the monitor edges, top/left/bottom/right.

## Requirements

- [Niri WM](https://github.com/niri-wm/niri)
- Optional dmenu-style launcher (fuzzel is the default)

## Installation

### Using Go Install

Run `go install github.com/soderluk/nirimgr/cmd/nirimgr@latest` to install the latest version of nirimgr.

### From GitHub Releases

Get the latest release from the [Releases page](https://github.com/soderluk/nirimgr/releases/).

Choose your arch and download the tarball, and optionally the checksums-file if you want to verify the archive.

To verify the archive, run `sha256sum --ignore-missing -c nirimgr_x.x.x_checksums.txt` (replace x.x.x with the current version of the module)

```bash
$ sha256sum --ignore-missing -c nirimgr_x.x.x_checksums.txt

nirimgr_x.x.x_linux_amd64.tar.gz: OK
```

After verification succeeds, extract the tarball somewhere, e.g. `~/Downloads/nirimgr`.

```bash
mkdir -p ~/Downloads/nirimgr
tar xf nirimgr_x.x.x_linux_amd64.tar.gz --directory=~/Downloads/nirimgr/
```

The tarball includes the following files:

- CHANGELOG.md: The changelog for this version.
- LICENSE: The license file of the repository.
- nirimgr: The executable file.
- README.md: This readme.

Move the `nirimgr` executable somewhere in your `PATH`, e.g. `/usr/local/bin`, or `~/bin`.

```bash
sudo cp nirimgr /usr/local/bin
```

### Building from Source

Some prerequisites necessary: nirimgr uses a [justfile](https://github.com/casey/just) to make building and installing easier. Install `just` with `cargo install just`.

1. Clone the repository: `git clone https://github.com/soderluk/nirimgr.git && cd nirimgr`

2. Build the project with `just build`. This will compile the source code and create an executable `nirimgr`.

3. Install the executable

   - Copy the executable anywhere on your path: `sudo cp nirimgr /usr/local/bin`
   - If you have GOPATH set, you can run `just install` to install the executable in `$GOPATH/bin`.

### Post Install

Verify the version after installation:

```bash
$ nirimgr --version
nirimgr version vx.x.x (commit: aaaaaaa, built at: 2025-07-25T06:05:16Z)
```

## Quick Start

Install nirimgr, and update your configurations for both nirimgr and niri.

Nirimgr reads the configuration from `./config/config.json` or `~/.config/nirimgr/config.json`. The local configuration is preferred if it's set.

You can copy over the example [config.json](./examples/config.json) into `~/.config/nirimgr/config.json` to get started.

Example configurations for niri keybinds are found in [niri-config.kdl](./examples/niri-config.kdl).

Set up the scratchpad workspace:

```kdl
workspace scratchpad
spawn-at-startup-sh "niri msg action focus-workspace-down"
```

The above will create a new named workspace, `scratchpad`, and focus immediately on the next
workspace. If you want to call it something else, set the `scratchpadWorkspace` configuration option,
e.g. `"scratchpadWorkspace": "scratch"`, and use the same name in the niri configuration.

Set up keybinds for scratchpad:

```kdl
binds {
    Mod+S {
        spawn-sh "nirimgr scratch move"
    }
    Mod+Shift+S {
        spawn-sh "nirimgr scratch show"
    }
}
```

Press `Mod+S` to move the currently focused window to the scratchpad workspace, and `Mod+Shift+S` to
move it back.

If you want to use the events (i.e. listen to the niri event-stream and do actions based on the events)
you need to start the `nirimgr events` command on startup like so:

```kdl
spawn-at-startup-sh "nirimgr events"
```

## Commands

### scratch move / scratch show (since v0.9.0)

i3wm-style scratchpad behavior, with the last window shown, or a launcher picker when there are several windows on the scratchpad.

`scratch move` moves the focused window to the scratchpad workspace, and `scratch show` moves the window from the
scratchpad workspace to the currently active workspace. Without a launcher, the last window is moved to
the current workspace (this is pretty much how i3wm did the scratchpad functionality).
See [Launcher](#launcher-since-v090) for how to choose the window instead.

### scratch spawn-or-focus \<app-id\> (since v0.3.0)

Spawns or focuses the given app-id. The command takes as parameter the app-id of the window you want to open/focus.
See the configuration [spawnOrFocus](#spawnorfocus-since-v030) to see how you should configure the apps.

```kdl
binds {
    Mod+Shift+M {
        spawn-sh "nirimgr scratch spawn-or-focus deezer"
    }
    Mod+Shift+C {
        spawn-sh "nirimgr scratch spawn-or-focus Slack"
    }
}
```

Press `Mod+Shift+C` to spawn Slack, or focus it if it's already open and running.

### floating move \<direction\> \[border\] (since v0.7.0)

Command to move a floating window to the edges of the screen. If your border around the windows is larger than 1, add it to the command here.

```kdl
    Mod+Ctrl+H {
        spawn-sh "nirimgr floating move left || niri msg action move-column-left-or-to-monitor-left"
    }
    Mod+Ctrl+J {
        spawn-sh "nirimgr floating move down 4 || niri msg action move-window-down-or-to-workspace-down"
    }
    Mod+Ctrl+K {
        spawn-sh "nirimgr floating move up || niri msg action move-window-up-or-to-workspace-up"
    }
    Mod+Ctrl+L {
        spawn-sh "nirimgr floating move right 4 || niri msg action move-column-right-or-to-monitor-right"
    }
```

This will move an open active floating window to the top/bottom/left/right edges of the screen, adding
an X amount of pixels as an empty "border". The default border is 1 if none is given. NOTE: a border of
0 will not work, 1 is the minimum. Thanks to @arnaudmathias for sharing this piece of script
[here](https://github.com/YaLTeR/niri/discussions/1656#discussioncomment-14268880).

### events

A daemon that applies rules and event actions.

This will listen on the niri event stream, and react to the matching windows and workspaces accordingly. You need to
define the `rules` and/or `events` in `config.json` and add the actions you want to do when the event happens.

### list \[actions|events\]

Lists all available actions and events, so you don't need to remember them all.

## Configuration

The configuration file is named `config.json` and is located in `./config/` or `~/.config/nirimgr/`. The local `config.json` takes precedence.

The file must be plain JSON, so comments are not supported.

### Top-Level Keys

| Top-Level Keys | Description |
| ------------- | -------------- |
| `scratchpadWorkspace` | The scratchpad workspace name, defaults to `scratchpad` |
| `logLevel` | The log level of nirimgr, one of `DEBUG`, `INFO`, `WARN`, `ERROR`, defaults to `DEBUG` |
| `launcher` | The launcher binary path, defaults to `/usr/bin/fuzzel` |
| `launcherOptions` | The options for the launcher, defaults to `-d -w 50` |
| `rules` | The Window/Workspace rules and actions to do on the matched window/workspace |
| `spawnOrFocus` | The commands to start the specified application |
| `showScratchpadActions` | Configure actions to be run on the scratchpad window that was shown |
| `events` | Specifies which events to listen to, and their actions to perform |

### Example

Example configuration (see: [config.json](./examples/config.json)):

```json
{
  "scratchpadWorkspace": "scratchpad",
  "logLevel": "DEBUG",
  "launcher": "/usr/bin/fuzzel",
  "launcherOptions": "-d -w 50",
  "rules": [
    {
      "type": "workspace",
      "match": [
        {
          "name": "chat"
        }
      ],
      "exclude": [
        {
          "name": "discord"
        }
      ],
      "actions": {
        "FocusWorkspace": {
          "when": "model.Name == 'chat'"
        },
        "MoveWorkspaceToMonitor": {
          "output": "eDP-1"
        }
      }
    },
    {
      "type": "workspace",
      "match": [
        {
          "name": "work",
          "output": "eDP-1"
        }
      ],
      "actions": {
        "FocusWorkspace": {
          "when": "model.Name == 'work'"
        },
        "MoveWorkspaceToMonitorRight": {}
      }
    },
    {
      "type": "window",
      "match": [
        {
          "title": "Bitwarden",
          "appId": "zen"
        }
      ],
      "exclude": [
        {
          "title": "Firefox"
        }
      ],
      "actions": {
        "MoveWindowToFloating": {},
        "SetWindowWidth": {
          "change": {
            "SetFixed": 400
          }
        },
        "SetWindowHeight": {
          "change": {
            "SetFixed": 600
          }
        }
      }
    },
    {
      "type": "window",
      "match": [
        {
          "appId": "org.gnome.Calculator"
        }
      ],
      "actions": {
        "MoveWindowToFloating": {},
        "MoveFloatingWindow": {
          "x": {
            "SetFixed": 800
          },
          "y": {
            "SetFixed": 200
          }
        },
        "SetWindowWidth": {
          "change": {
            "SetFixed": 50
          }
        },
        "SetWindowHeight": {
          "change": {
            "SetFixed": 50
          }
        }
      }
    }
  ],
  "spawnOrFocus": {
    "commands": {
      "special-term": [
        "alacritty",
        "--class",
        "special-term",
        "-e",
        "zellij",
        "-l",
        "default"
      ],
      "special-btop": ["alacritty", "--class", "special-btop", "-e", "btop"],
      "Slack": ["/usr/bin/slack"],
      "deezer": ["flatpak", "run", "dev.aunetx.deezer"]
    },
    "rules": {
      "match": [
        {
          "appId": "special-term"
        },
        {
          "appId": "special-btop"
        },
        {
          "appId": "Slack"
        },
        {
          "appId": "deezer"
        }
      ]
    }
  },
  "showScratchpadActions": {
    "CenterWindow": {}
  },
  "events": {
    "WindowUrgencyChanged": {
      "FocusWindow": {
        "when": "model.Urgent == true"
      },
      "UnsetWindowUrgent": {
        "when": "model.Urgent == true"
      }
    }
  }
}
```

### Rules (since v0.2.0)

The rules are the same as the `window-rule` in Niri configuration. The `type` defines if the rule should apply to a
`window` or a `workspace`.

Windows are matched on a given `title` or `appId`, and workspaces on a given `name` or `output`. The `exclude` list takes
the same fields, and anything matching it is skipped, even if it matches the `match` list.

Then specify which action you want to do with the matched window/workspace. In the example above, the gnome calculator
is matched, then we move the calculator window to floating, move the floating window to a specified x and y coordinate,
set the window width and height to a fixed amount. The `chat` workspace is focused and moved to the monitor `eDP-1`,
i.e. we always want our chat workspace on a specific monitor.

Each action needs to be a separate action. The actions are applied sequentially on the window/workspace.

The actions you can use can be found in the [niri ipc documentation](https://yalter.github.io/niri/niri_ipc/enum.Action.html),
or by running `nirimgr list actions`.

_NOTE_: Currently only `WindowsChanged`, `WindowOpenedOrChanged` and `WindowClosed` window events are watched. For workspaces, the
`WorkspacesChanged` event is watched.

### Conditional actions with `when` (since v0.6.0)

You can add a condition to the actions, i.e. perform the action only when the `"when"`-condition evaluates to true.
This works both for the actions in the rules and for the [event actions](#event-actions-since-v050).

We use the [expr-lang](https://expr-lang.org/docs/getting-started) to evaluate the expression. You can see the supported conditions [here](https://expr-lang.org/docs/language-definition).

**NOTE**: The condition _must_ start with `model.`, i.e. `"when": "model.Name == 'work'"`, where the `model` refers to
the `Window` model when matching `"type": "window"`, the `Workspace` model when matching `"type": "workspace"`,
or the event model when listening on custom events.

### spawnOrFocus (since v0.3.0)

The `commands` lists the commands you want to run for a specified matching app-id. Note that the command key should be
the app-id, e.g. `Slack`, not `slack` (if Slack's app-id is `Slack`). The command key is then given to
`nirimgr scratch spawn-or-focus <app-id>`, e.g. `special-term` is a named alacritty window that we want to run.

The `rules` can either be added as separate matches, but this also works, since we just match the first
window that matches the specified app-id.

### showScratchpadActions (since v0.4.0)

Configure actions to be run on the scratchpad window that was shown. In the example above, we always center the shown
scratchpad window.

### Event actions (since v0.5.0)

You can listen to specified events, and perform actions on them. The key is the event name to listen to, and the value
is the actions you want to do when the event happens. Run `nirimgr list events` to see the available events.

As an example, you can listen to the `WindowUrgencyChanged` event, focus the urgent window, and unset the window urgency.
With the `"when": "model.Urgent == true"` condition, the window is only focused when the urgency is set. If the window
urgency is unset, we won't focus the window.

### Launcher (since v0.9.0)

You can configure a launcher in the `config.json`, which will be used when you show windows from the scratchpad workspace.
The launcher is used if there are multiple windows on the scratchpad, so the user can choose which window to bring to the
current workspace.

The `launcher` must be the full path to a dmenu-style launcher binary, and `launcherOptions` are passed to it. The
defaults are `/usr/bin/fuzzel` and `-d -w 50` (`--dmenu --width 50`).

For the full history of changes, see the [Releases page](https://github.com/soderluk/nirimgr/releases).

## Development

Nirimgr uses a [justfile](https://github.com/casey/just). The following actions can be performed with the `just` command:

- `build`: Builds the source into an executable
- `coverage`: Opens up the code coverage in the browser
- `fmt`: Runs `go fmt` on the project.
- `help`: Lists the available recipes. This is the default, if you run `just` without arguments.
- `install`: Installs the executable in your GOPATH/bin.
- `run RUNARGS`: Runs the module with RUNARGS. If the RUNARGS contains a space, you need to quote them, e.g. `just run "list actions"`
- `test`: Runs `go test` on the project.
- `update`: Updates the dependencies to the latest patch versions.
- `version`: Prints the version.
- `vet`: Runs `go vet` on the project.

Run the tests with `just test`, and check the coverage with `just coverage`.

## Contributing

If you have any suggestions on how to improve nirimgr, please don't hesitate to open an
[issue](https://github.com/soderluk/nirimgr/issues/new). Please feel free to open a PR if you have other thoughts
what we could do with nirimgr.

## Background

This is a small project mainly directed towards learning a bit more of Go.

I've been using [Niri WM](https://github.com/niri-wm/niri) for a while, and
saw a [helper script by YaLTeR](https://github.com/YaLTeR/niri/discussions/1599) in the discussions, and thought, why not try
and port the same in Go.

I've used i3wm before, and it had scratchpad functionality, which I used quite
a lot. I thought this would be a great learning experience for myself, and I try to
mimic the way i3wm handles the scratchpad.

The scratchpad is very simple, but works for me.

Q: Why not write this in Rust?

A: Because I need to improve my Golang knowledge (for work), and this was a great opportunity for me to dive a bit deeper into
the language, as well as learn a bit more on the Niri IPC and how it works.

## Acknowledgments

Of course the biggest one goes to [Niri WM](https://github.com/YaLTeR/niri) and YaLTeR for an awesome manager!

Since this is mostly a learning project for me, I had to look a bit more into a few of existing libraries,
the most notable being [niri-float-sticky](https://github.com/probeldev/niri-float-sticky)

The goroutine handling of the event stream felt like a better approach than I had before, so thanks to the author for a great library!

The `nirimgr scratch spawn-or-focus [app-id]` is heavily inspired by the discussion [here](https://github.com/YaLTeR/niri/discussions/329#discussioncomment-13378697)

The `floating move` command is from this discussion [here](https://github.com/YaLTeR/niri/discussions/1656#discussioncomment-14268880).

## License

nirimgr is licensed under the terms in [LICENSE](./LICENSE).
