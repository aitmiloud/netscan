// TUI view rendering. Builds the header, device table, footer, and
// detail overlay from the current model state using lipgloss.
package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width == 0 {
		return "\n  Initialising…\n"
	}

	header := m.viewHeader()
	footer := m.viewFooter()

	headerH := lipgloss.Height(header)
	footerH := lipgloss.Height(footer)
	tableH := m.height - headerH - footerH
	if tableH < 4 {
		tableH = 4
	}

	table := m.viewTable(tableH)

	frame := header + table + footer

	if m.showDetail && len(m.devices) > 0 && m.cursor < len(m.devices) {
		overlay := m.viewDetail()
		frame = lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			overlay,
			lipgloss.WithWhitespaceBackground(colorBase),
		)
	}

	return frame
}

type colLayout struct {
	status   int
	ip       int
	latency  int
	hostname int
	mac      int
	vendor   int
	os       int
}

func (m Model) columns() colLayout {
	w := m.width
	if w < 40 {
		w = 40
	}

	c := colLayout{status: 3}
	c.ip = 14
	c.latency = 8
	c.mac = 18
	c.os = 14

	remaining := w - c.status - c.ip - c.latency - c.mac - c.os
	if remaining < 16 {
		remaining = 16
	}

	c.hostname = remaining * 50 / 100
	c.vendor = remaining - c.hostname

	if c.hostname < 6 {
		c.hostname = 6
	}
	if c.vendor < 6 {
		c.vendor = 6
	}

	return c
}

func (m Model) viewHeader() string {
	w := m.width

	logo := logoStyle.Render("  ⌘ NetScan  ")

	var scanStatus string
	if m.scanning {
		scanStatus = scanningStyle.Render(" " + m.spinner.View() + " SCANNING ")
	} else if !m.lastScanTime.IsZero() {
		scanStatus = idleStyle.Render(" ✓ IDLE ")
	} else {
		scanStatus = headerInfoStyle.Render(" WAITING ")
	}

	netInfo := headerInfoStyle.Render(" Network ") +
		headerValueStyle.Render(m.networkCIDR) +
		headerInfoStyle.Render("  Local IP ") +
		headerValueStyle.Render(m.localIP)

	topLine := logo + " " + scanStatus + "  " + netInfo
	if m.errMsg != "" {
		topLine += "  " + errorStyle.Render("⚠ "+m.errMsg)
	}

	online, offline, avgLatency, totalPorts := m.headerStats()

	statsLine := statCard(colorGreen, "▲", fmt.Sprintf("%d", online), "online") +
		"  " + statCard(colorOverlay, "▼", fmt.Sprintf("%d", offline), "offline") +
		"  " + statCard(colorBlue, "◆", fmt.Sprintf("%d", len(m.devices)), "total") +
		"  " + statCard(colorPeach, "⏱", avgLatency, "avg latency") +
		"  " + statCard(colorMauve, "⊙", fmt.Sprintf("%d", totalPorts), "open ports")

	if !m.lastScanTime.IsZero() {
		statsLine += "  " + statCard(colorYellow, "↻", m.lastScanTime.Format("15:04:05"), "last scan")
	}

	statsLine = " " + statsLine

	sep := lipgloss.NewStyle().
		Width(w).
		Foreground(colorSurface1).
		Render(strings.Repeat("─", w))

	return topLine + "\n" + statsLine + "\n" + sep + "\n"
}

func (m Model) headerStats() (online, offline int, avgLatency string, totalPorts int) {
	var latencySum float64
	var latencyCount int

	for _, d := range m.devices {
		if d.Online {
			online++
		} else {
			offline++
		}
		if d.Latency > 0 {
			latencySum += float64(d.Latency.Microseconds()) / 1000.0
			latencyCount++
		}
		totalPorts += len(d.OpenPorts)
	}

	if latencyCount > 0 {
		avg := latencySum / float64(latencyCount)
		if avg < 1 {
			avgLatency = "<1ms"
		} else if avg < 100 {
			avgLatency = fmt.Sprintf("%.1fms", avg)
		} else {
			avgLatency = fmt.Sprintf("%.0fms", avg)
		}
	} else {
		avgLatency = "—"
	}
	return
}

func statCard(color lipgloss.Color, icon, value, label string) string {
	return lipgloss.NewStyle().Foreground(color).Bold(true).Render(icon+" "+value) +
		lipgloss.NewStyle().Foreground(colorSubtext).Render(" "+label)
}

func (m Model) viewTable(availHeight int) string {
	c := m.columns()
	var b strings.Builder

	hdr := tableHeaderStyle.Render(pad("", c.status)) +
		tableHeaderStyle.Render(pad("IP", c.ip)) +
		tableHeaderStyle.Render(pad("OS", c.os)) +
		tableHeaderStyle.Render(pad("Ping", c.latency)) +
		tableHeaderStyle.Render(pad("Hostname", c.hostname)) +
		tableHeaderStyle.Render(pad("MAC", c.mac)) +
		tableHeaderStyle.Render(pad("Vendor", c.vendor))
	hdrWidth := lipgloss.Width(hdr)
	if hdrWidth < m.width {
		hdr += tableHeaderStyle.Render(strings.Repeat(" ", m.width-hdrWidth))
	}
	b.WriteString(hdr + "\n")

	maxRows := availHeight - 1
	if maxRows < 3 {
		maxRows = 3
	}

	showIndicator := len(m.devices) > maxRows
	if showIndicator {
		maxRows--
	}

	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := start + maxRows
	if end > len(m.devices) {
		end = len(m.devices)
	}

	rendered := 0
	for i := start; i < end; i++ {
		d := m.devices[i]

		dot := offlineDot
		if d.Online {
			dot = onlineDot
		}

		hostname := orDash(d.Hostname)
		mac := orDash(d.MAC)
		vendor := orDash(d.Vendor)
		osName := orDash(d.OS)
		lat := formatLatency(d.Latency)

		var style lipgloss.Style
		if i == m.cursor {
			style = selectedRowStyle
		} else if i%2 == 0 {
			style = rowStyle
		} else {
			style = rowAltStyle
		}

		row := style.Render(pad(dot, c.status)) +
			style.Render(pad(d.IP, c.ip)) +
			style.Render(pad(truncate(osName, c.os-1), c.os)) +
			style.Render(pad(lat, c.latency)) +
			style.Render(pad(truncate(hostname, c.hostname-1), c.hostname)) +
			style.Render(pad(mac, c.mac)) +
			style.Render(pad(truncate(vendor, c.vendor-1), c.vendor))

		rowWidth := lipgloss.Width(row)
		if rowWidth < m.width {
			row += style.Render(strings.Repeat(" ", m.width-rowWidth))
		}

		b.WriteString(row + "\n")
		rendered++
	}

	if len(m.devices) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(colorOverlay).
			Italic(true).
			Padding(0, 2).
			Render("No devices discovered yet…")
		b.WriteString(placeholder + "\n")
		rendered++
	}

	for rendered < maxRows {
		emptyStyle := rowStyle
		if rendered%2 != 0 {
			emptyStyle = rowAltStyle
		}
		emptyRow := emptyStyle.Render(strings.Repeat(" ", m.width))
		b.WriteString(emptyRow + "\n")
		rendered++
	}

	if showIndicator {
		indicator := headerInfoStyle.Render(
			fmt.Sprintf(" Showing %d–%d of %d", start+1, end, len(m.devices)),
		)
		padded := indicator + strings.Repeat(" ", max(0, m.width-lipgloss.Width(indicator)))
		b.WriteString(padded + "\n")
	}

	return b.String()
}

func (m Model) viewFooter() string {
	var status string
	if m.scanning {
		status = statusStyle.Render(m.spinner.View() + " Scanning network…")
	} else if !m.lastScanTime.IsZero() {
		status = statusStyle.Render(
			fmt.Sprintf("✓ Idle — last scan %s", m.lastScanTime.Format("15:04:05")),
		)
	} else {
		status = statusStyle.Render("Waiting…")
	}

	sortInfo := headerInfoStyle.Render("  Sort: ") + headerValueStyle.Render(m.sortMode)
	statusLine := status + sortInfo

	if m.filterActive {
		filterLine := filterPromptStyle.Render(" / ") + filterInputStyle.Render(m.filterText+"█")
		statusLine += "  " + filterLine
	} else if m.filterText != "" {
		statusLine += headerInfoStyle.Render("  Filter: ") + headerValueStyle.Render(m.filterText)
	}

	statusLine = lipgloss.NewStyle().Width(m.width).Render(statusLine)

	var help string
	if m.width >= 80 {
		help = helpKey("q", "quit") + "  " +
			helpKey("r", "rescan") + "  " +
			helpKey("s", "sort") + "  " +
			helpKey("/", "filter") + "  " +
			helpKey("↑↓", "navigate") + "  " +
			helpKey("⏎", "detail")
	} else if m.width >= 55 {
		help = helpKey("q", "quit") + " " +
			helpKey("r", "rescan") + " " +
			helpKey("s", "sort") + " " +
			helpKey("/", "filter") + " " +
			helpKey("↑↓", "nav") + " " +
			helpKey("⏎", "det")
	} else {
		help = helpKey("q", "quit") + " " +
			helpKey("r", "scan") + " " +
			helpKey("s", "sort") + " " +
			helpKey("/", "filt")
	}

	helpLine := lipgloss.NewStyle().Width(m.width).Render(help)

	return "\n" + statusLine + "\n" + helpLine
}

func (m Model) viewDetail() string {
	d := m.devices[m.cursor]

	hostname := orDash(d.Hostname)
	mac := orDash(d.MAC)
	vendor := orDash(d.Vendor)
	osName := orDash(d.OS)

	statusDot := lipgloss.NewStyle().Foreground(colorGreen).Bold(true).Render("● Online")
	if !d.Online {
		statusDot = lipgloss.NewStyle().Foreground(colorRed).Bold(true).Render("○ Offline")
	}

	maxW := m.width * 85 / 100
	if maxW > 52 {
		maxW = 52
	}
	if maxW < 34 {
		maxW = 34
	}

	innerW := maxW - 8
	sep := lipgloss.NewStyle().Foreground(colorSurface1).Render(strings.Repeat("─", innerW))

	header := lipgloss.JoinHorizontal(lipgloss.Center,
		titleStyle.Render(" "+d.IP+" "),
		"  ",
		statusDot,
	)

	var portLines string
	if len(d.OpenPorts) == 0 {
		portLines = lipgloss.NewStyle().Foreground(colorOverlay).Italic(true).Render("  No open ports detected")
	} else {
		var chips []string
		for _, p := range d.OpenPorts {
			chip := lipgloss.NewStyle().
				Foreground(colorBase).
				Background(colorBlue).
				Padding(0, 1).
				Render(p)
			chips = append(chips, chip)
		}
		portLines = "  " + strings.Join(chips, " ")
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		sectionTitle("IDENTITY"),
		detailRow("Hostname", hostname),
		detailRow("OS", osName),
		detailRow("Vendor", vendor),
		sep,
		sectionTitle("NETWORK"),
		detailRow("MAC", mac),
		detailRow("Latency", formatLatency(d.Latency)),
		detailRow("Last Seen", d.LastSeen.Format("15:04:05")),
		sep,
		sectionTitle("SERVICES"),
		portLines,
		"",
		helpStyle.Render("  Press Enter or Esc to close"),
	)

	return detailBorderStyle.Width(maxW).Render(content)
}

func sectionTitle(title string) string {
	return lipgloss.NewStyle().
		Foreground(colorOverlay).
		Bold(true).
		MarginBottom(0).
		Render("  " + title)
}

func formatLatency(d time.Duration) string {
	if d == 0 {
		return "—"
	}
	ms := float64(d.Microseconds()) / 1000.0
	if ms < 1 {
		return "<1ms"
	}
	if ms < 100 {
		return fmt.Sprintf("%.1fms", ms)
	}
	return fmt.Sprintf("%.0fms", ms)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func detailRow(label, value string) string {
	return detailLabelStyle.Render(label+":") + " " + detailValueStyle.Render(value)
}

func helpKey(k, desc string) string {
	return helpKeyStyle.Render(k) + helpStyle.Render("="+desc)
}

func pad(s string, width int) string {
	visible := lipgloss.Width(s)
	if visible >= width {
		return s
	}
	return s + strings.Repeat(" ", width-visible)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return s[:maxLen-1] + "…"
}
