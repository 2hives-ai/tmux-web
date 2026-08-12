# tmux-web

A web-based tmux client with a clickable session sidebar and full terminal emulation.

## Features

- Persistent sidebar showing all tmux sessions and windows
- Click to switch sessions/windows
- Create, kill, rename sessions from the browser
- Full terminal emulation (xterm.js)
- Catppuccin Mocha theme
- Single binary, no dependencies

## Installation

### TPM (Recommended)

Add to your `~/.tmux.conf`:

```bash
set -g @plugin 'yourusername/tmux-web'
```

Then press `prefix + I` to install.

### Manual

```bash
go build -o tmux-web .
./tmux-web
```

Open http://localhost:7890 in your browser.

## Configuration

| Option | Default | Description |
|--------|---------|-------------|
| `@tmux-web-port` | `7890` | Port to listen on |

## Development

```bash
go build -o tmux-web .
./tmux-web
```

## License

MIT
