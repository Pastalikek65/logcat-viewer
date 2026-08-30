# logcat-viewer

[![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Termux](https://img.shields.io/badge/Termux-friendly-brightgreen?logo=android)](https://termux.dev)

TUI viewer for Android `logcat` — Termux, 4.9M, no CGO.

I built it because `logcat | grep` scrolls away on my phone. This keeps 200 lines, lets you `j/k` and filter.

```bash
go install github.com/Pastalikek65/logcat-viewer@latest
logcat-viewer   # needs READ_LOGS permission or root, falls back to dmesg/ps
```

Works offline, single binary, `bubbletea` `j/k` `q`.

![demo](https://raw.githubusercontent.com/Pastalikek65/logcat-viewer/main/demo.gif)

## Install (Termux)

```bash
git clone https://github.com/Pastalikek65/logcat-viewer.git
cd logcat-viewer
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o logcat-viewer .
./logcat-viewer
```

## How it works

Tries `logcat -d -t 100` → `dmesg` → `ps aux` fallback, 200 lines max, `bubbletea` TUI.

## License

MIT
