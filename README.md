# NetScan

A terminal-based network scanner built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea). It discovers devices on your local network and displays them in a clean, interactive TUI.

## Features

- Scans all hosts in the local subnet using TCP probes and ICMP ping
- Resolves hostnames via reverse DNS and MAC addresses via the ARP table
- Looks up device vendors through the [macvendors.com](https://macvendors.com) API
- Keyboard driven navigation with sorting, filtering, and device detail view
- Auto-refreshes every 30 seconds

## Requirements

- Go 1.24+
- macOS or Linux
- Root/sudo privileges (needed for ARP lookups and ICMP ping)

## Install & Run

```sh
git clone https://github.com/aitmiloud/netScan.git
cd netScan
go build -o netscan .
sudo ./netscan
```

## Keybindings

| Key | Action |
|-----|--------|
| `q` | Quit |
| `r` | Rescan |
| `s` | Cycle sort mode (IP / Hostname / MAC) |
| `/` | Filter devices |
| `↑` `↓` / `k` `j` | Navigate |
| `Enter` | Toggle device detail |
| `Esc` | Close detail / clear filter |

## License

MIT — see [LICENSE](LICENSE).
