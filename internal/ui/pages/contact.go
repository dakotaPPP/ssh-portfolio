package pages

import (
	"fmt"
	"strings"

	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/ui/styles"

	tea "github.com/charmbracelet/bubbletea"
)

// ContactModel represents the contact page model
type ContactModel struct {
	width       int
	height      int
	contactInfo map[string]string
}

// NewContactModel creates a new contact model
func NewContactModel() ContactModel {
	return ContactModel{
		contactInfo: data.GetContactInfo(),
	}
}

// Init initializes the contact model
func (m ContactModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the contact model
func (m ContactModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

// View renders the contact page
func (m ContactModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	// Header
	header := styles.Header.Render("Contact Information")

	// Contact details
	var sections []string

	// Name
	sections = append(sections, styles.Title.Render(m.contactInfo["name"]))

	// Contact information
	contactItems := []string{
		fmt.Sprintf("📧 Email: %s", m.contactInfo["email"]),
		fmt.Sprintf("📱 Phone: %s", m.contactInfo["phone"]),
		fmt.Sprintf("📍 Location: %s", m.contactInfo["location"]),
	}

	sections = append(sections, styles.Subtitle.Render("Contact Details:"))
	sections = append(sections, strings.Join(contactItems, "\n"))

	// Social links
	socialItems := []string{
		fmt.Sprintf("💼 LinkedIn: %s", styles.Link.Render(m.contactInfo["linkedin"])),
		fmt.Sprintf("🐙 GitHub: %s", styles.Link.Render(m.contactInfo["github"])),
	}

	sections = append(sections, styles.Subtitle.Render("Social Links:"))
	sections = append(sections, strings.Join(socialItems, "\n"))

	// Additional info
	additionalInfo := `
I'm always interested in discussing new opportunities, 
collaborations, or just having a chat about technology!

Feel free to reach out via email or LinkedIn.
`

	// Wrap the additional info
	wrappedAdditionalInfo := styles.WrapText(additionalInfo, m.width)
	sections = append(sections, styles.Body.Render(wrappedAdditionalInfo))

	// Instructions
	instructions := styles.HelpText.Render("Esc to go back to home")

	// Combine sections
	content := strings.Join(sections, "\n\n")
	fullContent := strings.Join([]string{header, content, instructions}, "\n\n")

	// Center the content vertically and horizontally
	contentHeight := m.height - 3 // Reserve space for footer
	if contentHeight < 1 {
		contentHeight = 1
	}
	return styles.CenterContent(styles.PageContainer.Render(fullContent), m.width, contentHeight)
}
