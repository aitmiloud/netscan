// OS fingerprinting based on ICMP TTL values and open port patterns.
// Accepts a pre-captured TTL so the device only gets pinged once.
package scanner

func FingerprintOS(openPorts []string, ttl int) string {
	portSet := make(map[string]bool, len(openPorts))
	for _, p := range openPorts {
		portSet[p] = true
	}

	if portSet["iPhone"] {
		return "iOS"
	}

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
	if ports["RDP"] || (ports["SMB"] && !ports["SSH"]) {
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
