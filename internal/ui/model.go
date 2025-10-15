// Package ui provides the user interface layer for the SSH portfolio application.
// It implements Bubble Tea models for different pages and handles navigation between them.
package ui

import (
	"strings"

	"ssh-portfolio/internal/ui/pages"
	"ssh-portfolio/internal/ui/styles"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// PageType represents different pages in the application
type PageType int

const (
	HomePage PageType = iota
	ProjectsPage
	ProjectDetailPage
	AboutPage
	ContactPage
)

// Model represents the root application model
type Model struct {
	currentPage PageType
	width       int
	height      int

	// Page models
	homeModel          pages.HomeModel
	projectsModel      pages.ProjectsModel
	projectDetailModel pages.ProjectDetailModel
	aboutModel         pages.AboutModel
	contactModel       pages.ContactModel
}

// NewModel creates a new root model
func NewModel() Model {
	return Model{
		currentPage:        HomePage,
		homeModel:          pages.NewHomeModel(),
		projectsModel:      pages.NewProjectsModel(),
		projectDetailModel: pages.NewProjectDetailModel(),
		aboutModel:         pages.NewAboutModel(),
		contactModel:       pages.NewContactModel(),
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return m.homeModel.Init()
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update all page models with new dimensions
		homeModel, cmd := m.homeModel.Update(msg)
		m.homeModel = homeModel.(pages.HomeModel)
		if cmd != nil {
			// Handle any commands from home model
		}

		projectsModel, cmd := m.projectsModel.Update(msg)
		m.projectsModel = projectsModel.(pages.ProjectsModel)
		if cmd != nil {
			// Handle any commands from projects model
		}

		projectDetailModel, cmd := m.projectDetailModel.Update(msg)
		m.projectDetailModel = projectDetailModel.(pages.ProjectDetailModel)
		if cmd != nil {
			// Handle any commands from project detail model
		}

		aboutModel, cmd := m.aboutModel.Update(msg)
		m.aboutModel = aboutModel.(pages.AboutModel)
		if cmd != nil {
			// Handle any commands from about model
		}

		contactModel, cmd := m.contactModel.Update(msg)
		m.contactModel = contactModel.(pages.ContactModel)
		if cmd != nil {
			// Handle any commands from contact model
		}

	case pages.ProjectsLoadedMsg:
		// Forward the message to the projects model
		projectsModel, cmd := m.projectsModel.Update(msg)
		m.projectsModel = projectsModel.(pages.ProjectsModel)
		return m, cmd

	case pages.ContentLoadedMsg:
		// Forward the message to the about model
		aboutModel, cmd := m.aboutModel.Update(msg)
		m.aboutModel = aboutModel.(pages.AboutModel)
		return m, cmd

	case pages.ErrorMsg:
		// Forward error messages to the appropriate model based on current page
		switch m.currentPage {
		case ProjectsPage:
			projectsModel, cmd := m.projectsModel.Update(msg)
			m.projectsModel = projectsModel.(pages.ProjectsModel)
			return m, cmd
		case AboutPage:
			aboutModel, cmd := m.aboutModel.Update(msg)
			m.aboutModel = aboutModel.(pages.AboutModel)
			return m, cmd
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "h":
			m.currentPage = HomePage
			homeModel, cmd := m.homeModel.Update(msg)
			m.homeModel = homeModel.(pages.HomeModel)
			return m, cmd
		case "p":
			m.currentPage = ProjectsPage
			// Call Init to trigger data loading
			return m, m.projectsModel.Init()
		case "a":
			m.currentPage = AboutPage
			// Call Init to trigger data loading
			return m, m.aboutModel.Init()
		case "c":
			m.currentPage = ContactPage
			contactModel, cmd := m.contactModel.Update(msg)
			m.contactModel = contactModel.(pages.ContactModel)
			return m, cmd
		case "tab":
			// Cycle through main pages (Home, Projects, About, Contact)
			switch m.currentPage {
			case HomePage:
				m.currentPage = ProjectsPage
				return m, m.projectsModel.Init() // Trigger data loading
			case ProjectsPage:
				m.currentPage = AboutPage
				return m, m.aboutModel.Init() // Trigger data loading
			case AboutPage:
				m.currentPage = ContactPage
			case ContactPage:
				m.currentPage = HomePage
			}
			return m, nil
		case "shift+tab":
			// Cycle backwards through main pages
			switch m.currentPage {
			case HomePage:
				m.currentPage = ContactPage
			case ProjectsPage:
				m.currentPage = HomePage
			case AboutPage:
				m.currentPage = ProjectsPage
				return m, m.projectsModel.Init() // Trigger data loading
			case ContactPage:
				m.currentPage = AboutPage
				return m, m.aboutModel.Init() // Trigger data loading
			}
			return m, nil
		case "esc":
			// Go back to home from any page, except project detail goes back to projects
			if m.currentPage == ProjectDetailPage {
				m.currentPage = ProjectsPage
				m.projectDetailModel.Reset()
				return m, nil
			} else if m.currentPage != HomePage {
				m.currentPage = HomePage
				homeModel, cmd := m.homeModel.Update(msg)
				m.homeModel = homeModel.(pages.HomeModel)
				return m, cmd
			}
		}

		// Handle page-specific navigation
		switch m.currentPage {
		case ProjectsPage:
			projectsModel, cmd := m.projectsModel.Update(msg)
			m.projectsModel = projectsModel.(pages.ProjectsModel)
			// Check if we need to navigate to project detail (only on Enter key)
			if msg.String() == "enter" && m.projectsModel.SelectedProject() != nil {
				m.currentPage = ProjectDetailPage
				m.projectDetailModel.SetProject(*m.projectsModel.SelectedProject())
			}
			if cmd != nil {
				// Handle any commands from projects model
			}
		case ProjectDetailPage:
			projectDetailModel, cmd := m.projectDetailModel.Update(msg)
			m.projectDetailModel = projectDetailModel.(pages.ProjectDetailModel)
			// Check if we need to go back to projects
			if m.projectDetailModel.ShouldGoBack() {
				m.currentPage = ProjectsPage
				m.projectDetailModel.Reset()
			}
			if cmd != nil {
				// Handle any commands from project detail model
			}
		case HomePage:
			homeModel, cmd := m.homeModel.Update(msg)
			m.homeModel = homeModel.(pages.HomeModel)
			if cmd != nil {
				// Handle any commands from home model
			}
		case AboutPage:
			aboutModel, cmd := m.aboutModel.Update(msg)
			m.aboutModel = aboutModel.(pages.AboutModel)
			if cmd != nil {
				// Handle any commands from about model
			}
		case ContactPage:
			contactModel, cmd := m.contactModel.Update(msg)
			m.contactModel = contactModel.(pages.ContactModel)
			if cmd != nil {
				// Handle any commands from contact model
			}
		}
	}

	return m, cmd
}

// View renders the current page
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	var content string

	switch m.currentPage {
	case HomePage:
		content = m.homeModel.View()
	case ProjectsPage:
		content = m.projectsModel.View()
	case ProjectDetailPage:
		content = m.projectDetailModel.View()
	case AboutPage:
		content = m.aboutModel.View()
	case ContactPage:
		content = m.contactModel.View()
	}

	// Add navigation footer
	footer := m.renderFooter()

	// Calculate available height for content (reserve space for footer)
	footerHeight := 3 // Approximate footer height including margins
	contentHeight := m.height - footerHeight

	// Ensure content height is at least 1
	if contentHeight < 1 {
		contentHeight = 1
	}

	// Combine content and footer with proper height management
	return lipgloss.JoinVertical(lipgloss.Left, content, footer)
}

// renderFooter renders the navigation footer
func (m Model) renderFooter() string {
	var navItems []string

	// Create navigation items with conditional highlighting
	navItems = append(navItems, m.createNavItem("h home", HomePage))
	navItems = append(navItems, m.createNavItem("p projects", ProjectsPage))
	navItems = append(navItems, m.createNavItem("a about", AboutPage))
	navItems = append(navItems, m.createNavItem("c contact", ContactPage))
	navItems = append(navItems, m.createNavItem("q quit", -1)) // Quit is never highlighted

	nav := strings.Join(navItems, " | ")

	return styles.Footer.
		Width(m.width).
		Render(nav)
}

// createNavItem creates a navigation item with appropriate styling
func (m Model) createNavItem(text string, pageType PageType) string {
	if m.currentPage == pageType {
		return styles.NavItemActive.Render(text)
	}
	return styles.NavItem.Render(text)
}
