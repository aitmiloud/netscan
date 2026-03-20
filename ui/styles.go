// Catppuccin Mocha-inspired colour palette and lipgloss styles shared
// across all TUI components.
package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorBase     = lipgloss.Color("#1E1E2E")
	colorSurface0 = lipgloss.Color("#313244")
	colorSurface1 = lipgloss.Color("#45475A")
	colorText     = lipgloss.Color("#CDD6F4")
	colorSubtext  = lipgloss.Color("#A6ADC8")
	colorGreen    = lipgloss.Color("#A6E3A1")
	colorRed      = lipgloss.Color("#F38BA8")
	colorYellow   = lipgloss.Color("#F9E2AF")
	colorBlue     = lipgloss.Color("#89B4FA")
	colorLavender = lipgloss.Color("#B4BEFE")
	colorMauve    = lipgloss.Color("#CBA6F7")
	colorPeach    = lipgloss.Color("#FAB387")
	colorOverlay  = lipgloss.Color("#6C7086")
)

var (
	logoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBase).
			Background(colorMauve).
			Padding(0, 1)

	scanningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBase).
			Background(colorYellow)

	idleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBase).
			Background(colorGreen)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBase).
			Background(colorMauve).
			Padding(0, 2)

	headerInfoStyle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	headerValueStyle = lipgloss.NewStyle().
				Foreground(colorLavender).
				Bold(true)

	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorBase).
				Background(colorBlue).
				Padding(0, 1)

	rowStyle = lipgloss.NewStyle().
			Foreground(colorText).
			Padding(0, 1)

	rowAltStyle = lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorSurface0).
			Padding(0, 1)

	selectedRowStyle = lipgloss.NewStyle().
				Foreground(colorBase).
				Background(colorLavender).
				Bold(true).
				Padding(0, 1)

	onlineDot  = lipgloss.NewStyle().Foreground(colorGreen).Render("● ")
	offlineDot = lipgloss.NewStyle().Foreground(colorOverlay).Render("○ ")

	statusStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorOverlay)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(colorMauve).
			Bold(true)

	detailBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorMauve).
				Padding(1, 3).
				Foreground(colorText).
				Background(colorSurface0)

	detailLabelStyle = lipgloss.NewStyle().
				Foreground(colorBlue).
				Bold(true).
				Background(colorSurface0).
				Width(12)

	detailValueStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Background(colorSurface0)

	filterPromptStyle = lipgloss.NewStyle().
				Foreground(colorPeach).
				Bold(true)

	filterInputStyle = lipgloss.NewStyle().
				Foreground(colorText)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)
)
