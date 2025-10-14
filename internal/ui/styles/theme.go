package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/reflow/wordwrap"
)

// Color palette following terminal.shop aesthetic
var (
	// Background colors
	Background = lipgloss.Color("#171717") // Near-black base
	Border     = lipgloss.Color("#333333") // Dark gray borders

	// Text colors
	TextPrimary = lipgloss.Color("#D0D0D0") // Soft white text
	TextMuted   = lipgloss.Color("#888888") // Muted text

	// Accent colors
	Accent  = lipgloss.Color("#568259") // Teal for highlights
	Success = lipgloss.Color("#2ECC71") // Green for links/success
	Warning = lipgloss.Color("#F39C12") // Orange for warnings
	Error   = lipgloss.Color("#E74C3C") // Red for errors
)

// Base styles
var (
	// Container styles
	Container = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Border).
			Background(Background).
			Foreground(TextPrimary)

	// Text styles
	Title = lipgloss.NewStyle().
		Foreground(Accent).
		Bold(true).
		MarginBottom(1)

	Subtitle = lipgloss.NewStyle().
			Foreground(TextMuted).
			MarginBottom(1)

	Body = lipgloss.NewStyle().
		Foreground(TextPrimary)

	// Navigation styles
	NavItem = lipgloss.NewStyle().
		Foreground(TextPrimary).
		Padding(0, 1)

	NavItemActive = lipgloss.NewStyle().
			Foreground(Background).
			Background(Accent).
			Padding(0, 1)

	// List styles
	ListItem = lipgloss.NewStyle().
			Foreground(TextPrimary).
			Padding(0, 1)

	ListItemActive = lipgloss.NewStyle().
			Foreground(Background).
			Background(Accent).
			Padding(0, 1)

	// Link styles
	Link = lipgloss.NewStyle().
		Foreground(Success).
		Underline(true)

	// Status styles
	SuccessText = lipgloss.NewStyle().
			Foreground(Success)

	WarningText = lipgloss.NewStyle().
			Foreground(Warning)

	ErrorText = lipgloss.NewStyle().
			Foreground(Error)

	// ASCII art style
	ASCIIArt = lipgloss.NewStyle().
			Foreground(Accent).
			Align(lipgloss.Center).
			MarginBottom(2)
)

// Layout helpers
var (
	// Page layout
	PageContainer = lipgloss.NewStyle().
			Padding(1, 2).
			MaxWidth(120).
			Align(lipgloss.Left)

	// Header styles
	Header = lipgloss.NewStyle().
		Foreground(Accent).
		Bold(true).
		Align(lipgloss.Center).
		MarginBottom(2)

	// Footer styles
	Footer = lipgloss.NewStyle().
		Foreground(TextMuted).
		Align(lipgloss.Center).
		MarginTop(2)

	// Help text
	HelpText = lipgloss.NewStyle().
			Foreground(TextMuted).
			Italic(true)
)

// Utility functions
func CenterText(text string, width int) string {
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		Render(text)
}

func CreateBorder(title string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Border).
		Padding(1, 2).
		Render(title)
}

func CreateBox(content string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Border).
		Padding(1, 2).
		Background(Background).
		Foreground(TextPrimary).
		Render(content)
}

// CenterContent centers content both horizontally and vertically
func CenterContent(content string, width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
}

// WrapText wraps text to fit within the specified width, accounting for container padding
// It calculates the effective width by subtracting PageContainer padding (4 chars total)
// and respecting the MaxWidth limit of 120 characters
func WrapText(text string, terminalWidth int) string {
	// Calculate effective width: min(terminalWidth - padding, MaxWidth - padding)
	// PageContainer has 2 padding on each side = 4 total
	// MaxWidth is 120, so effective max is 116
	effectiveWidth := terminalWidth - 4
	if effectiveWidth > 116 {
		effectiveWidth = 116
	}
	
	// Ensure minimum width for readability
	if effectiveWidth < 20 {
		effectiveWidth = 20
	}
	
	return wordwrap.String(text, effectiveWidth)
}
