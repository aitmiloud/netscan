// Network scanner. Probes every host in a CIDR range concurrently using
// TCP connect and ICMP ping, then resolves hostname, MAC, and vendor for
// each live device. Results are sent back to the Bubble Tea program as
// messages so the UI can update in real time.
package scanner

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/bubbletea-app-template/monitor"
)

type Device struct {
	IP          string
	Hostname    string
	MAC         string
	Vendor      string
	Online      bool
	LastSeen    time.Time
	BytesPerSec float64
	TotalBytes  uint64
}

type ScanStartMsg struct{}
type DeviceFoundMsg struct{ Device Device }
type ScanCompleteMsg struct{}
type ErrMsg struct{ Err error }
type TickMsg time.Time

type BandwidthUpdateMsg struct {
	Rates map[string]monitor.BandwidthInfo
}

type Scanner struct {
	Timeout      time.Duration
	Concurrency  int
	VendorLookup *VendorLookup
}

func New() *Scanner {
	return &Scanner{
		Timeout:      800 * time.Millisecond,
		Concurrency:  150,
		VendorLookup: NewVendorLookup(),
	}
}

func DetectNetwork() (localIP string, cidr string, ifaceName string, err error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", "", fmt.Errorf("listing interfaces: %w", err)
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 ||
			iface.Flags&net.FlagUp == 0 ||
			iface.Flags&net.FlagPointToPoint != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil {
				continue
			}
			network := ip4.Mask(ipNet.Mask)
			ones, _ := ipNet.Mask.Size()
			return ip4.String(), fmt.Sprintf("%s/%d", network, ones), iface.Name, nil
		}
	}
	return "", "", "", fmt.Errorf("no suitable network interface found")
}

func (s *Scanner) Scan(ctx context.Context, cidr string, p *tea.Program) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		p.Send(ErrMsg{Err: fmt.Errorf("invalid CIDR %q: %w", cidr, err)})
		p.Send(ScanCompleteMsg{})
		return
	}

	var ips []string
	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); incrementIP(ip) {
		ips = append(ips, ip.String())
	}
	if len(ips) > 2 {
		ips = ips[1 : len(ips)-1]
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, s.Concurrency)

	for _, target := range ips {
		select {
		case <-ctx.Done():
			break
		default:
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()

			if !s.isAlive(ctx, ip) {
				return
			}

			dev := Device{
				IP:       ip,
				Online:   true,
				LastSeen: time.Now(),
			}

			names, err := net.LookupAddr(ip)
			if err == nil && len(names) > 0 {
				dev.Hostname = strings.TrimRight(names[0], ".")
			}

			dev.MAC = LookupMAC(ip)

			if dev.MAC != "" {
				dev.Vendor = s.VendorLookup.Lookup(dev.MAC)
			}

			p.Send(DeviceFoundMsg{Device: dev})
		}(target)
	}

	wg.Wait()
	p.Send(ScanCompleteMsg{})
}

func (s *Scanner) isAlive(ctx context.Context, ip string) bool {
	ports := []string{"80", "443", "22", "445", "139", "8080"}
	for _, port := range ports {
		addr := net.JoinHostPort(ip, port)
		conn, err := net.DialTimeout("tcp", addr, s.Timeout)
		if err == nil {
			conn.Close()
			return true
		}
	}
	return pingHost(ctx, ip)
}

func pingHost(ctx context.Context, ip string) bool {
	ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
	return cmd.Run() == nil
}

func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
