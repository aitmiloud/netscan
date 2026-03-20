// Network scanner. Probes every host in a CIDR range concurrently using
// TCP connect and ICMP ping, then resolves hostname, MAC, vendor,
// latency, open ports, and OS for each live device.
package scanner

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type Device struct {
	IP        string
	Hostname  string
	MAC       string
	Vendor    string
	OS        string
	Online    bool
	LastSeen  time.Time
	Latency   time.Duration
	OpenPorts []string
}

type ScanStartMsg struct{}
type DeviceFoundMsg struct{ Device Device }
type ScanCompleteMsg struct{}
type ScanProgressMsg struct {
	Current int
	Total   int
}
type ErrMsg struct{ Err error }
type TickMsg time.Time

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

var commonPorts = map[string]string{
	"22": "SSH", "53": "DNS", "80": "HTTP", "443": "HTTPS",
	"445": "SMB", "139": "NetBIOS", "8080": "HTTP-Alt",
	"3389": "RDP", "5353": "mDNS", "62078": "iPhone",
}

var ttlRegex = regexp.MustCompile(`ttl=(\d+)`)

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
	total := len(ips)
	var completed int64

	p.Send(ScanProgressMsg{Current: 0, Total: total})

outer:
	for _, target := range ips {
		select {
		case <-ctx.Done():
			break outer
		default:
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()

			result := s.probeHost(ctx, ip)

			c := int(atomic.AddInt64(&completed, 1))
			if c%5 == 0 || c == total {
				p.Send(ScanProgressMsg{Current: c, Total: total})
			}

			if result == nil {
				return
			}

			p.Send(DeviceFoundMsg{Device: *result})
		}(target)
	}

	wg.Wait()
	p.Send(ScanCompleteMsg{})
}

type probeResult struct {
	latency   time.Duration
	openPorts []string
	ttl       int
}

func (s *Scanner) probeHost(ctx context.Context, ip string) *Device {
	pr := s.probe(ip)
	if pr == nil {
		return nil
	}

	dev := Device{
		IP:        ip,
		Online:    true,
		LastSeen:  time.Now(),
		Latency:   pr.latency,
		OpenPorts: pr.openPorts,
		OS:        FingerprintOS(pr.openPorts, pr.ttl),
	}

	names, _ := net.LookupAddr(ip)
	if len(names) > 0 {
		dev.Hostname = strings.TrimRight(names[0], ".")
	}

	dev.MAC = LookupMAC(ip)

	if dev.MAC != "" {
		dev.Vendor = s.VendorLookup.Lookup(dev.MAC)
	}

	return &dev
}

func (s *Scanner) probe(ip string) *probeResult {
	var bestLatency time.Duration
	var openPorts []string

	for port, name := range commonPorts {
		addr := net.JoinHostPort(ip, port)
		start := time.Now()
		conn, err := net.DialTimeout("tcp", addr, s.Timeout)
		elapsed := time.Since(start)

		if err == nil {
			conn.Close()
			openPorts = append(openPorts, name)
			if bestLatency == 0 || elapsed < bestLatency {
				bestLatency = elapsed
			}
		}
	}

	if len(openPorts) > 0 {
		ttl := pingForTTL(ip)
		return &probeResult{latency: bestLatency, openPorts: openPorts, ttl: ttl}
	}

	latency, ttl := pingWithTTL(ip)
	if latency > 0 {
		return &probeResult{latency: latency, ttl: ttl}
	}

	return nil
}

func pingForTTL(ip string) int {
	out, err := exec.Command("ping", "-c", "1", "-W", "1", ip).CombinedOutput()
	if err != nil {
		return 0
	}
	return parseTTL(string(out))
}

func pingWithTTL(ip string) (time.Duration, int) {
	start := time.Now()
	out, err := exec.Command("ping", "-c", "1", "-W", "1", ip).CombinedOutput()
	if err != nil {
		return 0, 0
	}
	return time.Since(start), parseTTL(string(out))
}

func parseTTL(output string) int {
	match := ttlRegex.FindStringSubmatch(strings.ToLower(output))
	if len(match) < 2 {
		return 0
	}
	ttl, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return ttl
}

func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
