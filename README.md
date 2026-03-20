# 🔍 NetScan

A fast, beautiful terminal network scanner built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Discover every device on your local network with OS fingerprinting, vendor detection, Wake-on-LAN, and a real-time topology graph — all from your terminal.

## ✨ Features

- **Live device discovery** — TCP + ICMP probing with real-time progress bar
- **OS fingerprinting** — detects Windows, macOS, Linux, iOS, routers via TTL + port patterns
- **Vendor lookup** — resolves MAC addresses to manufacturer names (Apple, Samsung, etc.)
- **Network topology graph** — ASCII tree view showing your router and all connected devices
- **Wake-on-LAN** — send magic packets to wake sleeping devices
- **Device detail overlay** — grouped view of identity, network info, and open services
- **Sort & filter** — sort by IP, hostname, MAC, latency; live text filter
- **Catppuccin Mocha theme** — beautiful dark terminal UI

## 📦 Install

### With Go (recommended)

```bash
go install github.com/aitmiloud/netscan@latest
```

Then run:

```bash
sudo netscan
```

> `sudo` is required for ARP table access and ICMP ping.

### From source

```bash
git clone https://github.com/aitmiloud/netscan.git
cd netscan
go build -o netscan .
sudo ./netscan
```

### Pre-built binaries

Download from [Releases](https://github.com/aitmiloud/netscan/releases) — no Go needed.

## ⌨️ Keybindings

| Key | Action |
|-----|--------|
| `q` | Quit |
| `r` | Rescan network |
| `s` | Cycle sort mode (IP → Hostname → MAC → Latency) |
| `/` | Filter devices |
| `g` | Toggle table / graph view |
| `w` | Send Wake-on-LAN to selected device |
| `↑↓` | Navigate devices |
| `⏎` | Show device details |
| `Esc` | Close detail / return to table |

## 🛠 Requirements

- **macOS** or **Linux** (uses `ping`, `arp` commands)
- **Go 1.21+** (for `go install`)
- **sudo** (for network access)

## 📄 License

MIT
