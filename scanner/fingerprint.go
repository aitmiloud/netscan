// OS fingerprinting based on ICMP TTL values and open port patterns.
// Uses ping TTL to determine the OS family, then refines the guess
// with known port signatures (e.g. port 62078 = iOS, port 3389 = Windows).
package scanner

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var ttlRe = regexp.MustCompile(`ttl=(\d+)`)

func FingerprintOS(ip string, openPorts []string) string {
	portSet := make(map[string]bool)
	for _, p := range openPorts {
		portSet[p] = true
	}

	if portSet["iPhone"] {
		return "iOS"
	}

	ttl := getTTL(ip)
	osFamily := guessFromTTL(ttl)

	refined := refineWithPorts(osFamily, portSet)
	if refined != "" {
		return refined
	}

	if osFamily != "" {
		return osFamily
	}

	return guessFromPortsOnly(portSet)
}

func getTTL(ip string) int {
	out, err := exec.Command("ping", "-c", "1", "-W", "1", ip).CombinedOutput()
	if err != nil {
		return 0
	}

	match := ttlRe.FindStringSubmatch(strings.ToLower(string(out)))
	if len(match) < 2 {
		return 0
	}

	ttl, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return ttl
}

func guessFromTTL(ttl int) string {
	switch {
	case ttl == 0:
		return ""
	case ttl <= 64:
		return "Linux/macOS"
	case ttl <= 128:
		return "Windows"
	default:
		return "Network Device"
	}
}

func refineWithPorts(osFamily string, ports map[string]bool) string {
	switch osFamily {
	case "Linux/macOS":
		if ports["mDNS"] {
			return "macOS"
		}
		if ports["SSH"] && !ports["HTTP"] && !ports["HTTPS"] {
			return "Linux"
		}
		if ports["SMB"] {
			return "Linux (Samba)"
		}
		return osFamily

	case "Windows":
		if ports["RDP"] {
			return "Windows"
		}
		if ports["SMB"] {
			return "Windows"
		}
		return "Windows"

	case "Network Device":
		if ports["HTTP"] || ports["HTTPS"] {
			return "Router/AP"
		}
		if ports["DNS"] {
			return "DNS Server"
		}
		return osFamily
	}

	return ""
}

func guessFromPortsOnly(ports map[string]bool) string {
	if ports["RDP"] || ports["SMB"] && !ports["SSH"] {
		return "Windows"
	}
	if ports["SSH"] && ports["mDNS"] {
		return "macOS"
	}
	if ports["SSH"] {
		return "Linux"
	}
	if ports["HTTP"] || ports["HTTPS"] {
		return "Network Device"
	}
	return ""
}
