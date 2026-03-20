// Bubble Tea model, update loop, and state management for the NetScan
// TUI. Handles keyboard input, scan lifecycle, sorting, filtering, and
// auto-refresh on a 30-second interval.
package ui

import (
	"context"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/aitmiloud/netscan/scanner"
)

const (
	SortByIP        = "IP"
	SortByHostname  = "Hostname"
	SortByMAC       = "MAC"
	SortByLatency   = "Latency"
)

const (
	ViewTable = "table"
	ViewGraph = "graph"
)

const refreshInterval = 30 * time.Second

type Model struct {
	devices      []scanner.Device
	deviceMap    map[string]scanner.Device
	seenThisScan map[string]bool
	missedScans  map[string]int

	scanning     bool
	lastScanTime time.Time
	networkCIDR  string
	localIP      string
	scanCancel   context.CancelFunc
	scannerInst  *scanner.Scanner
	scanProgress int
	scanTotal    int

	cursor       int
	sortMode     string
	viewMode     string
	filterText   string
	filterActive bool
	showDetail   bool
	errMsg       string
	statusMsg    string

	spinner spinner.Model

	width  int
	height int

	progRef *programRef
}

type clearStatusMsg struct{}

type programRef struct {
	mu sync.Mutex
	p  *tea.Program
}

func (r *programRef) set(p *tea.Program) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.p = p
}

func (r *programRef) get() *tea.Program {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.p
}

func New() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(colorMauve)

	localIP, cidr, _, err := scanner.DetectNetwork()
	errStr := ""
	if err != nil {
		errStr = err.Error()
		cidr = "unknown"
		localIP = "unknown"
	}

	return Model{
		deviceMap:    make(map[string]scanner.Device),
		seenThisScan: make(map[string]bool),
		missedScans:  make(map[string]int),
		scannerInst:  scanner.New(),
		sortMode:     SortByIP,
		viewMode:     ViewTable,
		networkCIDR:  cidr,
		localIP:      localIP,
		spinner:      s,
		errMsg:       errStr,
		progRef:      &programRef{},
	}
}

func (m *Model) SetProgram(p *tea.Program) {
	m.progRef.set(p)
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg { return scanner.ScanStartMsg{} },
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return scanner.TickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case scanner.ScanStartMsg:
		return m.startScan()

	case scanner.DeviceFoundMsg:
		m.deviceMap[msg.Device.IP] = msg.Device
		m.seenThisScan[msg.Device.IP] = true
		m.missedScans[msg.Device.IP] = 0
		m.rebuildList()
		return m, nil

	case scanner.ScanCompleteMsg:
		m.scanning = false
		m.lastScanTime = time.Now()

		for ip, d := range m.deviceMap {
			if !m.seenThisScan[ip] {
				m.missedScans[ip]++
				if m.missedScans[ip] >= 2 {
					delete(m.deviceMap, ip)
					delete(m.missedScans, ip)
				} else {
					d.Online = false
					m.deviceMap[ip] = d
				}
			}
		}
		m.rebuildList()
		return m, tickCmd()

	case scanner.ScanProgressMsg:
		m.scanProgress = msg.Current
		m.scanTotal = msg.Total
		return m, nil

	case scanner.ErrMsg:
		m.errMsg = msg.Err.Error()
		return m, nil

	case clearStatusMsg:
		m.statusMsg = ""
		return m, nil

	case scanner.TickMsg:
		if !m.scanning {
			return m, func() tea.Msg { return scanner.ScanStartMsg{} }
		}
		return m, tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
			return scanner.TickMsg(t)
		})

	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.filterActive {
		switch key {
		case "esc":
			m.filterActive = false
			m.filterText = ""
			m.rebuildList()
			return m, nil
		case "enter":
			m.filterActive = false
			return m, nil
		case "backspace":
			if len(m.filterText) > 0 {
				m.filterText = m.filterText[:len(m.filterText)-1]
				m.rebuildList()
			}
			return m, nil
		default:
			if len(key) == 1 {
				m.filterText += key
				m.rebuildList()
				m.cursor = 0
			}
			return m, nil
		}
	}

	switch key {
	case "q", "ctrl+c":
		if m.scanCancel != nil {
			m.scanCancel()
		}
		return m, tea.Quit

	case "r":
		if !m.scanning {
			return m, func() tea.Msg { return scanner.ScanStartMsg{} }
		}
		return m, nil

	case "s":
		switch m.sortMode {
		case SortByIP:
			m.sortMode = SortByHostname
		case SortByHostname:
			m.sortMode = SortByMAC
		case SortByMAC:
			m.sortMode = SortByLatency
		default:
			m.sortMode = SortByIP
		}
		m.rebuildList()
		return m, nil

	case "/":
		m.filterActive = true
		m.filterText = ""
		return m, nil

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "down", "j":
		if m.cursor < len(m.devices)-1 {
			m.cursor++
		}
		return m, nil

	case "enter":
		if m.viewMode == ViewTable {
			m.showDetail = !m.showDetail
		}
		return m, nil

	case "w":
		if len(m.devices) > 0 && m.cursor < len(m.devices) {
			d := m.devices[m.cursor]
			if d.MAC == "" {
				m.statusMsg = "⚠ No MAC address — cannot send WOL"
			} else {
				err := scanner.SendWOL(d.MAC)
				if err != nil {
					m.statusMsg = "⚠ WOL failed: " + err.Error()
				} else {
					m.statusMsg = "✓ Wake-on-LAN sent to " + d.IP + " (" + d.MAC + ")"
				}
			}
			return m, tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
				return clearStatusMsg{}
			})
		}
		return m, nil

	case "g":
		if m.viewMode == ViewTable {
			m.viewMode = ViewGraph
		} else {
			m.viewMode = ViewTable
		}
		return m, nil

	case "esc":
		if m.showDetail {
			m.showDetail = false
			return m, nil
		}
		if m.viewMode == ViewGraph {
			m.viewMode = ViewTable
			return m, nil
		}
	}

	return m, nil
}

func (m Model) startScan() (tea.Model, tea.Cmd) {
	prog := m.progRef.get()
	if m.scanning || prog == nil {
		return m, nil
	}
	m.scanning = true
	m.errMsg = ""
	m.seenThisScan = make(map[string]bool)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	m.scanCancel = cancel
	sc := m.scannerInst
	cidr := m.networkCIDR

	go sc.Scan(ctx, cidr, prog)

	return m, nil
}

func (m *Model) rebuildList() {
	list := make([]scanner.Device, 0, len(m.deviceMap))
	filter := strings.ToLower(m.filterText)

	for _, d := range m.deviceMap {
		if filter != "" {
			hay := strings.ToLower(d.IP + d.Hostname + d.MAC + d.Vendor)
			if !strings.Contains(hay, filter) {
				continue
			}
		}
		list = append(list, d)
	}

	switch m.sortMode {
	case SortByIP:
		sort.Slice(list, func(i, j int) bool {
			return ipToInt(list[i].IP) < ipToInt(list[j].IP)
		})
	case SortByHostname:
		sort.Slice(list, func(i, j int) bool {
			return strings.ToLower(list[i].Hostname) < strings.ToLower(list[j].Hostname)
		})
	case SortByMAC:
		sort.Slice(list, func(i, j int) bool {
			return list[i].MAC < list[j].MAC
		})
	case SortByLatency:
		sort.Slice(list, func(i, j int) bool {
			return list[i].Latency < list[j].Latency
		})
	}

	m.devices = list
	if m.cursor >= len(m.devices) {
		m.cursor = max(0, len(m.devices)-1)
	}
}

func ipToInt(s string) uint32 {
	ip := net.ParseIP(s)
	if ip == nil {
		return 0
	}
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}
