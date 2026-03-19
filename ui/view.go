// TUI view rendering. Builds the header, device table, footer, and
// detail overlay from the current model state using lipgloss.
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width == 0 {
		return "\n  Initialising…\n"
	}

	var sections []string
	sections = append(sections, m.viewHeader())
	sections = append(sections, m.viewTable())
	sections = append(sections, m.viewFooter())

	main := lipgloss.JoinVertical(lipgloss.Left, sections...)

	if m.showDetail && len(m.devices) > 0 && m.cursor < len(m.devices) {
		overlay := m.viewDetail()
		main = lipgloss.Place(
			m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			overlay,
			lipgloss.WithWhitespaceBackground(colorBase),
		)
	}

	return main
}

type colLayout struct {
	status    int
	ip        int
	hostname  int
	mac       int
	vendor    int
	bandwidth int
}

func (m Model) columns() colLayout {
	w := m.width
	if w < 40 {
		w = 40
	}

	c := colLayout{status: 3}
	c.ip = 16
	c.mac = 18
	c.bandwidth = 11

	remaining := w - c.status - c.ip - c.mac - c.bandwidth
	if remaining < 12 {
		remaining = 12
	}

	c.hostname = remaining * 45 / 100
	c.vendor = remaining - c.hostname

	if c.hostname < 8 {
		c.hostname = 8
	}
	if c.vendor < 6 {
		c.vendor = 6
	}

	return c
}

func (m Model) viewHeader() string {
	title := titleStyle.Render(" ⌘ NetScan ")

	if m.width < 70 {
		line1 := lipgloss.NewStyle().Width(m.width).Background(colorSurface0).Render(title)

		info := headerInfoStyle.Render(" Net:") +
			headerValueStyle.Render(m.networkCIDR) +
			headerInfoStyle.Render(" IP:") +
			headerValueStyle.Render(m.localIP) +
			headerInfoStyle.Render(" Dev:") +
			headerValueStyle.Render(fmt.Sprintf("%d", len(m.devices)))
		if m.errMsg != "" {
			info += " " + errorStyle.Render("⚠ "+m.errMsg)
		}
		line2 := lipgloss.NewStyle().Width(m.width).Background(colorSurface0).Render(info)
		return line1 + "\n" + line2 + "\n"
	}

	info := headerInfoStyle.Render("  Network: ") +
		headerValueStyle.Render(m.networkCIDR) +
		headerInfoStyle.Render("  ·  Local IP: ") +
		headerValueStyle.Render(m.localIP) +
		headerInfoStyle.Render("  ·  Devices: ") +
		headerValueStyle.Render(fmt.Sprintf("%d", len(m.devices)))

	headerLine := lipgloss.JoinHorizontal(lipgloss.Center, title, info)

	if m.errMsg != "" {
		headerLine += "  " + errorStyle.Render("⚠ "+m.errMsg)
	}

	headerLine = lipgloss.NewStyle().
		Width(m.width).
		Background(colorSurface0).
		Render(headerLine)

	return headerLine + "\n"
}

func (m Model) viewTable() string {
	c := m.columns()
	var b strings.Builder

	hdr := tableHeaderStyle.Render(pad("", c.status)) +
		tableHeaderStyle.Render(pad("IP Address", c.ip)) +
		tableHeaderStyle.Render(pad("Bandwidth", c.bandwidth)) +
		tableHeaderStyle.Render(pad("Hostname", c.hostname)) +
		tableHeaderStyle.Render(pad("MAC Address", c.mac)) +
		tableHeaderStyle.Render(pad("Vendor", c.vendor))
	hdrWidth := lipgloss.Width(hdr)
	if hdrWidth < m.width {
		hdr += tableHeaderStyle.Render(strings.Repeat(" ", m.width-hdrWidth))
	}
	b.WriteString(hdr + "\n")

	reserved := 8
	if m.width < 70 {
		reserved = 9
	}
	maxRows := m.height - reserved
	if maxRows < 3 {
		maxRows = 3
	}

	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := start + maxRows
	if end > len(m.devices) {
		end = len(m.devices)
	}

	for i := start; i < end; i++ {
		d := m.devices[i]

		dot := offlineDot
		if d.Online {
			dot = onlineDot
		}

		hostname := orDash(d.Hostname)
		mac := orDash(d.MAC)
		vendor := orDash(d.Vendor)
		bw := formatBandwidth(d.BytesPerSec)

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
			style.Render(pad(bw, c.bandwidth)) +
			style.Render(pad(truncate(hostname, c.hostname-2), c.hostname)) +
			style.Render(pad(mac, c.mac)) +
			style.Render(pad(truncate(vendor, c.vendor-2), c.vendor))

		rowWidth := lipgloss.Width(row)
		if rowWidth < m.width {
			row += style.Render(strings.Repeat(" ", m.width-rowWidth))
		}

		b.WriteString(row + "\n")
	}

	if len(m.devices) > maxRows {
		indicator := headerInfoStyle.Render(
			fmt.Sprintf(" Showing %d–%d of %d", start+1, end, len(m.devices)),
		)
		b.WriteString(indicator + "\n")
	}

	if len(m.devices) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(colorOverlay).
			Italic(true).
			Padding(1, 2).
			Render("No devices discovered yet…")
		b.WriteString(placeholder + "\n")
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
	statusText := "Offline"
	if d.Online {
		statusText = "Online"
	}

	maxW := m.width * 80 / 100
	if maxW > 60 {
		maxW = 60
	}
	if maxW < 30 {
		maxW = 30
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render(" Device Details "),
		"",
		detailRow("IP", d.IP),
		detailRow("Hostname", hostname),
		detailRow("MAC", mac),
		detailRow("Vendor", vendor),
		detailRow("Status", statusText),
		detailRow("Bandwidth", formatBandwidth(d.BytesPerSec)),
		detailRow("Total", formatTotalBytes(d.TotalBytes)),
		detailRow("Last Seen", d.LastSeen.Format("2006-01-02 15:04:05")),
		"",
		helpStyle.Render("Press Enter or Esc to close"),
	)

	return detailBorderStyle.Width(maxW).Render(content)
}

func formatBandwidth(bytesPerSec float64) string {
	switch {
	case bytesPerSec >= 1_000_000:
		return fmt.Sprintf("%.1f MB/s", bytesPerSec/1_000_000)
	case bytesPerSec >= 1_000:
		return fmt.Sprintf("%.0f KB/s", bytesPerSec/1_000)
	case bytesPerSec > 0:
		return fmt.Sprintf("%.0f B/s", bytesPerSec)
	default:
		return "0 B/s"
	}
}

func formatTotalBytes(total uint64) string {
	switch {
	case total >= 1_000_000_000:
		return fmt.Sprintf("%.1f GB", float64(total)/1_000_000_000)
	case total >= 1_000_000:
		return fmt.Sprintf("%.1f MB", float64(total)/1_000_000)
	case total >= 1_000:
		return fmt.Sprintf("%.0f KB", float64(total)/1_000)
	default:
		return fmt.Sprintf("%d B", total)
	}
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
