// Package pages contains individual page models for the SSH portfolio application.
// Each page implements the Bubble Tea Model interface for handling user interactions.
package pages

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/ui/styles"
)

// AboutModel represents the about/resume page model
type AboutModel struct {
	width     int
	height    int
	content   string
	loading   bool
	error     string
}

// NewAboutModel creates a new about model
func NewAboutModel() AboutModel {
	return AboutModel{
		loading: true,
	}
}

// Init initializes the about model
func (m AboutModel) Init() tea.Cmd {
	return func() tea.Msg {
		content, err := data.LoadAbout()
		if err != nil {
			return errorMsg(err.Error())
		}
		return contentLoadedMsg{content}
	}
}

// Update handles messages for the about model
func (m AboutModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
	case contentLoadedMsg:
		m.content = msg.content
		m.loading = false
		
	case errorMsg:
		m.error = string(msg)
		m.loading = false
	}
	
	return m, nil
}

// View renders the about page
func (m AboutModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}
	
	if m.loading {
		return styles.PageContainer.
			Width(m.width).
			Height(m.height).
			Render("Loading resume...")
	}
	
	if m.error != "" {
		return styles.PageContainer.
			Width(m.width).
			Height(m.height).
			Render(fmt.Sprintf("Error loading resume: %s", m.error))
	}
	
	// Header
	header := styles.Header.Render("About Me")
	
	// Content with proper formatting
	lines := strings.Split(m.content, "\n")
	var formattedLines []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			formattedLines = append(formattedLines, "")
			continue
		}
		
		// Format headers
		if strings.HasPrefix(line, "#") {
			level := strings.Count(line, "#")
			text := strings.TrimSpace(strings.TrimPrefix(line, strings.Repeat("#", level)))
			switch level {
			case 1:
				formattedLines = append(formattedLines, styles.Title.Render(text))
			case 2:
				formattedLines = append(formattedLines, styles.Subtitle.Render(text))
			default:
				formattedLines = append(formattedLines, styles.Body.Render(text))
			}
		} else if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
			// Format list items
			text := strings.TrimSpace(strings.TrimPrefix(line, "-*"))
			formattedLines = append(formattedLines, "  • "+styles.Body.Render(text))
		} else {
			// Regular text
			formattedLines = append(formattedLines, styles.Body.Render(line))
		}
	}
	
	content := strings.Join(formattedLines, "\n")
	
	// Instructions
	instructions := styles.HelpText.Render("Esc to go back to home")
	
	// Combine sections
	fullContent := strings.Join([]string{header, content, instructions}, "\n\n")
	
	return styles.PageContainer.
		Width(m.width).
		Height(m.height).
		Render(fullContent)
}

// Messages
type contentLoadedMsg struct {
	content string
}

