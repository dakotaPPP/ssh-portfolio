// Package pages contains individual page models for the SSH portfolio application.
// Each page implements the Bubble Tea Model interface for handling user interactions.
package pages

import (
	"fmt"
	"strings"

	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/ui/styles"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ProjectsModel represents the projects list page model
type ProjectsModel struct {
	width    int
	height   int
	projects []data.Project
	selected int
	loading  bool
	error    string
}

// NewProjectsModel creates a new projects model
func NewProjectsModel() ProjectsModel {
	return ProjectsModel{
		loading: true,
	}
}

// Init initializes the projects model
func (m ProjectsModel) Init() tea.Cmd {
	return func() tea.Msg {
		projects, err := data.LoadProjects()
		if err != nil {
			return ErrorMsg(err.Error())
		}
		return ProjectsLoadedMsg{projects}
	}
}

// Update handles messages for the projects model
func (m ProjectsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case ProjectsLoadedMsg:
		m.projects = msg.projects
		m.loading = false

	case ErrorMsg:
		m.error = string(msg)
		m.loading = false

	case tea.KeyMsg:
		if m.loading || m.error != "" {
			return m, nil
		}

		switch msg.String() {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.projects)-1 {
				m.selected++
			}
		case "enter":
			// Selection will be handled by parent model
		}
	}

	return m, nil
}

// View renders the projects list page
func (m ProjectsModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	if m.loading {
		return styles.PageContainer.Render("Loading projects...")
	}

	if m.error != "" {
		return styles.PageContainer.Render(fmt.Sprintf("Error loading projects: %s", m.error))
	}

	// Header
	header := styles.Header.Render("My Projects")

	// Project list
	var projectItems []string
	for i, project := range m.projects {
		var itemStyle lipgloss.Style
		if i == m.selected {
			itemStyle = styles.ListItemActive
		} else {
			itemStyle = styles.ListItem
		}

		// Wrap the short description and tech stack
		wrappedDesc := styles.WrapText(project.ShortDesc, m.width)
		wrappedTech := styles.WrapText(strings.Join(project.Tech, ", "), m.width)
		
		projectText := fmt.Sprintf("%s\n  %s\n  Tech: %s",
			project.Title,
			wrappedDesc,
			wrappedTech)

		projectItems = append(projectItems, itemStyle.Render(projectText))
	}

	projectList := strings.Join(projectItems, "\n\n")

	// Instructions
	instructions := styles.HelpText.Render("↑/↓ to navigate • Enter to view details • Esc to go back")

	// Combine sections
	content := strings.Join([]string{
		header,
		projectList,
		instructions,
	}, "\n\n")

	// Center the content vertically and horizontally
	contentHeight := m.height - 3 // Reserve space for footer
	if contentHeight < 1 {
		contentHeight = 1
	}
	return styles.CenterContent(styles.PageContainer.Render(content), m.width, contentHeight)
}

// SelectedProject returns the currently selected project
func (m ProjectsModel) SelectedProject() *data.Project {
	if m.selected >= 0 && m.selected < len(m.projects) {
		return &m.projects[m.selected]
	}
	return nil
}

// Messages
type ProjectsLoadedMsg struct {
	projects []data.Project
}
