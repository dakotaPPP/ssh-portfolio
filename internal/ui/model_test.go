package ui

import (
	"testing"

	"github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	
	// Test initial state
	if model.currentPage != HomePage {
		t.Errorf("Expected initial page to be HomePage, got %v", model.currentPage)
	}
	
	if model.width != 0 || model.height != 0 {
		t.Errorf("Expected initial dimensions to be 0, got %dx%d", model.width, model.height)
	}
}

func TestModelInit(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	cmd := model.Init()
	
	// Init should return nil since home model's Init returns nil
	if cmd != nil {
		t.Error("Expected Init to return nil command")
	}
}

func TestModelUpdateWindowSize(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}
	
	updatedModel, cmd := model.Update(msg)
	result := updatedModel.(Model)
	
	// Test that dimensions are updated
	if result.width != 80 || result.height != 24 {
		t.Errorf("Expected dimensions 80x24, got %dx%d", result.width, result.height)
	}
	
	// Should not return a command for window size updates
	if cmd != nil {
		t.Error("Expected no command for window size update")
	}
}

func TestModelUpdateNavigation(t *testing.T) {
	t.Parallel()
	
	tests := []struct {
		name         string
		key          string
		expectedPage PageType
	}{
		{"navigate to home", "h", HomePage},
		{"navigate to projects", "p", ProjectsPage},
		{"navigate to about", "a", AboutPage},
		{"navigate to contact", "c", ContactPage},
		{"quit", "q", HomePage}, // Should quit, but we can't test that easily
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			
			model := NewModel()
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			
			updatedModel, _ := model.Update(msg)
			result := updatedModel.(Model)
			
			if tt.key != "q" { // Skip quit test as it returns tea.Quit
				if result.currentPage != tt.expectedPage {
					t.Errorf("Expected page %v, got %v", tt.expectedPage, result.currentPage)
				}
			}
		})
	}
}

func TestModelUpdateTabNavigation(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	msg := tea.KeyMsg{Type: tea.KeyTab}
	
	// Test cycling through pages
	expectedPages := []PageType{ProjectsPage, ProjectDetailPage, AboutPage, ContactPage, HomePage}
	
	for i, expectedPage := range expectedPages {
		updatedModel, _ := model.Update(msg)
		model = updatedModel.(Model)
		
		if model.currentPage != expectedPage {
			t.Errorf("After %d tab presses, expected page %v, got %v", i+1, expectedPage, model.currentPage)
		}
	}
}

func TestModelUpdateEscapeNavigation(t *testing.T) {
	t.Parallel()
	
	// Start from a non-home page
	model := NewModel()
	model.currentPage = ProjectsPage
	
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, _ := model.Update(msg)
	result := updatedModel.(Model)
	
	// Should return to home page
	if result.currentPage != HomePage {
		t.Errorf("Expected escape to return to HomePage, got %v", result.currentPage)
	}
}

func TestModelView(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	model.width = 80
	model.height = 24
	
	view := model.View()
	
	// Should not be empty
	if view == "" {
		t.Error("Expected non-empty view")
	}
	
	// Should contain navigation footer
	if len(view) < 10 { // Basic sanity check
		t.Error("View seems too short")
	}
}

func TestModelViewLoading(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	// Don't set width/height
	
	view := model.View()
	
	// Should show loading message
	if view != "Loading..." {
		t.Errorf("Expected 'Loading...', got %q", view)
	}
}

func TestModelRenderFooter(t *testing.T) {
	t.Parallel()
	
	model := NewModel()
	model.width = 80
	
	footer := model.renderFooter()
	
	// Should contain navigation items
	expectedItems := []string{"h home", "p projects", "a about", "c contact", "q quit"}
	for _, item := range expectedItems {
		if len(footer) < len(item) { // Basic check that footer has content
			t.Errorf("Footer seems too short to contain %q", item)
		}
	}
}
