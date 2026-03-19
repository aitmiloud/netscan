// ARP table helpers. Resolves IP addresses to MAC addresses by shelling
// out to the system arp command (works on macOS and Linux).
package scanner

import (
	"os/exec"
	"regexp"
	"strings"
)

var macRe = regexp.MustCompile(`([0-9a-fA-F]{1,2}[:\-]){5}[0-9a-fA-F]{1,2}`)

func LookupMAC(ip string) string {
	out, err := exec.Command("arp", "-n", ip).CombinedOutput()
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, ip) {
			if mac := macRe.FindString(line); mac != "" {
				return normaliseMac(mac)
			}
		}
	}
	return ""
}

func normaliseMac(mac string) string {
	mac = strings.ReplaceAll(mac, "-", ":")
	parts := strings.Split(mac, ":")
	for i, p := range parts {
		if len(p) == 1 {
			parts[i] = "0" + p
		}
		parts[i] = strings.ToUpper(parts[i])
	}
	return strings.Join(parts, ":")
}
