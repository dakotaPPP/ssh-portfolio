package pages

import (
	"fmt"
	"strings"

	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/ui/styles"

	tea "github.com/charmbracelet/bubbletea"
)

// ProjectDetailModel represents the project detail page model
type ProjectDetailModel struct {
	width        int
	height       int
	project      *data.Project
	shouldGoBack bool
}

// NewProjectDetailModel creates a new project detail model
func NewProjectDetailModel() ProjectDetailModel {
	return ProjectDetailModel{}
}

// SetProject sets the project to display
func (m *ProjectDetailModel) SetProject(project data.Project) {
	m.project = &project
	m.shouldGoBack = false
}

// Reset resets the model state
func (m *ProjectDetailModel) Reset() {
	m.project = nil
	m.shouldGoBack = false
}

// ShouldGoBack returns whether the model should go back to projects list
func (m ProjectDetailModel) ShouldGoBack() bool {
	return m.shouldGoBack
}

// Init initializes the project detail model
func (m ProjectDetailModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the project detail model
func (m ProjectDetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "backspace":
			m.shouldGoBack = true
		}
	}

	return m, nil
}

// View renders the project detail page
func (m ProjectDetailModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	if m.project == nil {
		return styles.PageContainer.Render("No project selected")
	}

	// Header
	header := styles.Header.Render(m.project.Title)

	// Project details
	var sections []string

	// Short description
	sections = append(sections, styles.Subtitle.Render("Description:"))
	wrappedShortDesc := styles.WrapText(m.project.ShortDesc, m.width)
	sections = append(sections, styles.Body.Render(wrappedShortDesc))

	// Full details
	sections = append(sections, styles.Subtitle.Render("Details:"))
	wrappedDetails := styles.WrapText(m.project.Details, m.width)
	sections = append(sections, styles.Body.Render(wrappedDetails))

	// Technology stack
	if len(m.project.Tech) > 0 {
		sections = append(sections, styles.Subtitle.Render("Technology Stack:"))
		techList := strings.Join(m.project.Tech, ", ")
		wrappedTechList := styles.WrapText(techList, m.width)
		sections = append(sections, styles.Body.Render(wrappedTechList))
	}

	// Links
	if len(m.project.Links) > 0 {
		sections = append(sections, styles.Subtitle.Render("Links:"))
		var linkItems []string
		for label, url := range m.project.Links {
			linkText := fmt.Sprintf("%s: %s", label, url)
			linkItems = append(linkItems, styles.Link.Render(linkText))
		}
		sections = append(sections, strings.Join(linkItems, "\n"))
	}

	// Instructions
	instructions := styles.HelpText.Render("Esc to go back to projects")

	// Combine all sections
	content := strings.Join(sections, "\n\n")
	fullContent := strings.Join([]string{header, content, instructions}, "\n\n")

	// Center the content vertically and horizontally
	contentHeight := m.height - 3 // Reserve space for footer
	if contentHeight < 1 {
		contentHeight = 1
	}
	return styles.CenterContent(styles.PageContainer.Render(fullContent), m.width, contentHeight)
}
