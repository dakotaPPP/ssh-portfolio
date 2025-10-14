package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelNavigationTriggersDataLoading(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		key            string
		expectedPage   PageType
		setupDataFiles func() error
	}{
		{
			name:         "navigate to projects triggers data loading",
			key:          "p",
			expectedPage: ProjectsPage,
			setupDataFiles: func() error {
				// Create temporary data directory
				dir := t.TempDir()
				dataDir := filepath.Join(dir, "data")
				if err := os.MkdirAll(dataDir, 0755); err != nil {
					return err
				}

				// Create projects.json
				projectsJSON := `[
					{
						"id": "test-project",
						"title": "Test Project",
						"shortDesc": "A test project",
						"tech": ["Go", "Test"],
						"links": {"github": "https://github.com/test"},
						"details": "Test project details"
					}
				]`
				projectsPath := filepath.Join(dataDir, "projects.json")
				if err := os.WriteFile(projectsPath, []byte(projectsJSON), 0644); err != nil {
					return err
				}

				// Change to temp directory
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})

				return nil
			},
		},
		{
			name:         "navigate to about triggers data loading",
			key:          "a",
			expectedPage: AboutPage,
			setupDataFiles: func() error {
				// Create temporary data directory
				dir := t.TempDir()
				dataDir := filepath.Join(dir, "data")
				if err := os.MkdirAll(dataDir, 0755); err != nil {
					return err
				}

				// Create about.txt
				aboutContent := "# About Me\nThis is a test about content."
				aboutPath := filepath.Join(dataDir, "about.txt")
				if err := os.WriteFile(aboutPath, []byte(aboutContent), 0644); err != nil {
					return err
				}

				// Change to temp directory
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})

				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Setup test data files
			if err := tt.setupDataFiles(); err != nil {
				t.Fatalf("Failed to setup test data: %v", err)
			}

			// Create model and navigate to the page
			model := NewModel()
			model.width = 80
			model.height = 24

			// Navigate to the page
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			updatedModel, cmd := model.Update(msg)
			result := updatedModel.(Model)

			// Verify navigation occurred
			if result.currentPage != tt.expectedPage {
				t.Errorf("Expected page %v, got %v", tt.expectedPage, result.currentPage)
			}

			// Verify that a command was returned (indicating data loading was triggered)
			if cmd == nil {
				t.Error("Expected a command to be returned for data loading")
			}

			// Execute the command to simulate data loading
			if cmd != nil {
				// The command should return a message indicating data was loaded
				loadedMsg := cmd()
				if loadedMsg == nil {
					t.Error("Expected command to return a message")
				}

				// Process the loaded message
				finalModel, _ := result.Update(loadedMsg)
				finalResult := finalModel.(Model)

				// Verify the page is no longer in loading state
				switch tt.expectedPage {
				case ProjectsPage:
					view := finalResult.projectsModel.View()
					if len(view) < 10 { // Basic check that we have content
						t.Error("Projects page should have loaded content")
					}
					// Should not contain "Loading projects..." anymore
					if len(view) > 20 && view[:20] == "Loading projects..." {
						t.Error("Projects page should not be in loading state after data loads")
					}
				case AboutPage:
					view := finalResult.aboutModel.View()
					if len(view) < 10 { // Basic check that we have content
						t.Error("About page should have loaded content")
					}
					// Should not contain "Loading resume..." anymore
					if len(view) > 20 && view[:20] == "Loading resume..." {
						t.Error("About page should not be in loading state after data loads")
					}
				}
			}
		})
	}
}

func TestModelDataLoadingErrorHandling(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		key            string
		expectedPage   PageType
		setupDataFiles func() error
	}{
		{
			name:         "projects page handles missing data file",
			key:          "p",
			expectedPage: ProjectsPage,
			setupDataFiles: func() error {
				// Create temp directory without projects.json
				dir := t.TempDir()
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				return nil
			},
		},
		{
			name:         "about page handles missing data file",
			key:          "a",
			expectedPage: AboutPage,
			setupDataFiles: func() error {
				// Create temp directory without about.txt
				dir := t.TempDir()
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Setup test environment without data files
			if err := tt.setupDataFiles(); err != nil {
				t.Fatalf("Failed to setup test environment: %v", err)
			}

			// Create model and navigate to the page
			model := NewModel()
			model.width = 80
			model.height = 24

			// Navigate to the page
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			updatedModel, cmd := model.Update(msg)
			result := updatedModel.(Model)

			// Verify navigation occurred
			if result.currentPage != tt.expectedPage {
				t.Errorf("Expected page %v, got %v", tt.expectedPage, result.currentPage)
			}

			// Execute the command to simulate data loading attempt
			if cmd != nil {
				// The command should return an error message
				errorMsg := cmd()
				if errorMsg == nil {
					t.Error("Expected command to return an error message")
				}

				// Process the error message
				finalModel, _ := result.Update(errorMsg)
				finalResult := finalModel.(Model)

				// Verify the page shows error state
				switch tt.expectedPage {
				case ProjectsPage:
					view := finalResult.projectsModel.View()
					if len(view) < 10 {
						t.Error("Projects page should show error message")
					}
					// Should contain error text
					if len(view) > 20 && view[:20] != "Error loading proj" {
						t.Error("Projects page should show error message when data loading fails")
					}
				case AboutPage:
					view := finalResult.aboutModel.View()
					if len(view) < 10 {
						t.Error("About page should show error message")
					}
					// Should contain error text
					if len(view) > 20 && view[:20] != "Error loading resu" {
						t.Error("About page should show error message when data loading fails")
					}
				}
			}
		})
	}
}
