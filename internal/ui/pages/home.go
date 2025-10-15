package pages

import (
	"strings"

	"ssh-portfolio/internal/ui/styles"

	tea "github.com/charmbracelet/bubbletea"
)

// HomeModel represents the home page model
type HomeModel struct {
	width  int
	height int
}

// NewHomeModel creates a new home model
func NewHomeModel() HomeModel {
	return HomeModel{}
}

// Init initializes the home model
func (m HomeModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the home model
func (m HomeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

// View renders the home page
func (m HomeModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	// ASCII Art Banner
	asciiArt := `


	██████████             █████                █████             
	░░███░░░░███           ░░███                ░░███              
	 ░███   ░░███  ██████   ░███ █████  ██████  ███████    ██████  
	 ░███    ░███ ░░░░░███  ░███░░███  ███░░███░░░███░    ░░░░░███ 
	 ░███    ░███  ███████  ░██████░  ░███ ░███  ░███      ███████ 
	 ░███    ███  ███░░███  ░███░░███ ░███ ░███  ░███ ███ ███░░███ 
	 ██████████  ░░████████ ████ █████░░██████   ░░█████ ░░████████
	░░░░░░░░░░    ░░░░░░░░ ░░░░ ░░░░░  ░░░░░░     ░░░░░   ░░░░░░░░ 
	       ███████████                                     █████         
	      ░░███░░░░░███                                   ░░███          
	       ░███    ░███  ██████  █████ ████ ████████    ███████          
	       ░██████████  ███░░███░░███ ░███ ░░███░░███  ███░░███          
	       ░███░░░░░░  ░███ ░███ ░███ ░███  ░███ ░███ ░███ ░███          
	       ░███        ░███ ░███ ░███ ░███  ░███ ░███ ░███ ░███          
	       █████       ░░██████  ░░████████ ████ █████░░████████         
	      ░░░░░         ░░░░░░    ░░░░░░░░ ░░░░ ░░░░░  ░░░░░░░░          
`

	// Welcome message
	welcome := `
Welcome to my SSH portfolio!

I'm Dakota Pound, a Computer Science student at Texas A&M University 
with a passion for cybersecurity, cloud computing, and full-stack development.

This terminal-based portfolio showcases my projects, experience, and skills.
Navigate using the commands below or press Tab to cycle through pages.
`

	// Wrap the welcome message
	wrappedWelcome := styles.WrapText(welcome, m.width)

	// Navigation instructions
	navigation := `
Navigation Commands:
  h  - Home (this page)
  p  - Projects
  a  - About (resume)
  c  - Contact
  q  - Quit
  Tab - Cycle forward through main sections
  Shift+Tab - Cycle backward through main sections
  Esc - Return to previous page (or home)
`

	// Combine all sections
	sections := []string{
		styles.ASCIIArt.Render(asciiArt),
		styles.Title.Render("Welcome!"),
		styles.Body.Render(wrappedWelcome),
		styles.Subtitle.Render("Quick Navigation:"),
		styles.Body.Render(navigation),
	}

	content := strings.Join(sections, "\n")

	// Center the content vertically and horizontally
	contentHeight := m.height - 3 // Reserve space for footer
	if contentHeight < 1 {
		contentHeight = 1
	}
	return styles.CenterContent(styles.PageContainer.Render(content), m.width, contentHeight)
}
