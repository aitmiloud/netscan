// Bubble Tea model, update loop, and state management for the NetScan
// TUI. Handles keyboard input, scan lifecycle, bandwidth monitoring,
// sorting, filtering, and auto-refresh on a 30-second interval.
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

	"github.com/charmbracelet/bubbletea-app-template/monitor"
	"github.com/charmbracelet/bubbletea-app-template/scanner"
)

const (
	SortByIP        = "IP"
	SortByHostname  = "Hostname"
	SortByMAC       = "MAC"
	SortByBandwidth = "Bandwidth"
)

const refreshInterval = 30 * time.Second
const bandwidthTickInterval = 2 * time.Second

type bandwidthTickMsg time.Time

type Model struct {
	devices      []scanner.Device
	deviceMap    map[string]scanner.Device
	seenThisScan map[string]bool
	missedScans  map[string]int

	scanning     bool
	lastScanTime time.Time
	networkCIDR  string
	localIP      string
	ifaceName    string
	scanCancel   context.CancelFunc
	scannerInst  *scanner.Scanner

	bwMonitor    *monitor.BandwidthMonitor
	bwCtxCancel  context.CancelFunc

	cursor       int
	sortMode     string
	filterText   string
	filterActive bool
	showDetail   bool
	errMsg       string

	spinner spinner.Model

	width  int
	height int

	progRef *programRef
}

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

	localIP, cidr, ifaceName, err := scanner.DetectNetwork()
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
		networkCIDR:  cidr,
		localIP:      localIP,
		ifaceName:    ifaceName,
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

func bandwidthTickCmd() tea.Cmd {
	return tea.Tick(bandwidthTickInterval, func(t time.Time) tea.Msg {
		return bandwidthTickMsg(t)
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

	case scanner.ErrMsg:
		m.errMsg = msg.Err.Error()
		return m, nil

	case scanner.TickMsg:
		if !m.scanning {
			return m, func() tea.Msg { return scanner.ScanStartMsg{} }
		}
		return m, tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
			return scanner.TickMsg(t)
		})

	case bandwidthTickMsg:
		if m.bwMonitor != nil {
			rates := m.bwMonitor.Snapshot()
			for ip, info := range rates {
				if d, ok := m.deviceMap[ip]; ok {
					d.BytesPerSec = info.BytesPerSec
					d.TotalBytes = info.TotalBytes
					m.deviceMap[ip] = d
				}
			}
			m.rebuildList()
		}
		return m, bandwidthTickCmd()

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
		if m.bwCtxCancel != nil {
			m.bwCtxCancel()
		}
		if m.bwMonitor != nil {
			m.bwMonitor.Stop()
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
			m.sortMode = SortByBandwidth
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
		m.showDetail = !m.showDetail
		return m, nil

	case "esc":
		if m.showDetail {
			m.showDetail = false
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

	var cmds []tea.Cmd

	if m.bwMonitor == nil && m.ifaceName != "" {
		bm, err := monitor.New(m.ifaceName)
		if err == nil {
			m.bwMonitor = bm
			bwCtx, bwCancel := context.WithCancel(context.Background())
			m.bwCtxCancel = bwCancel
			m.bwMonitor.Start(bwCtx)
			cmds = append(cmds, bandwidthTickCmd())
		}
	}

	return m, tea.Batch(cmds...)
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
	case SortByBandwidth:
		sort.Slice(list, func(i, j int) bool {
			return list[i].BytesPerSec > list[j].BytesPerSec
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
