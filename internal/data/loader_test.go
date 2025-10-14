package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProjects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setupFile func() (string, error)
		wantErr   bool
		wantCount int
	}{
		{
			name: "valid projects file",
			setupFile: func() (string, error) {
				// Create a temporary directory and file
				dir := t.TempDir()
				dataDir := filepath.Join(dir, "data")
				if err := os.MkdirAll(dataDir, 0755); err != nil {
					return "", err
				}
				
				filePath := filepath.Join(dataDir, "projects.json")
				
				validJSON := `[
					{
						"id": "test-project",
						"title": "Test Project",
						"shortDesc": "A test project",
						"tech": ["Go", "Test"],
						"links": {"github": "https://github.com/test"},
						"details": "Test project details"
					}
				]`
				
				if err := os.WriteFile(filePath, []byte(validJSON), 0644); err != nil {
					return "", err
				}
				
				// Change to the temp directory so LoadProjects can find the file
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				
				return filePath, nil
			},
			wantErr:   false,
			wantCount: 1,
		},
		{
			name: "missing file",
			setupFile: func() (string, error) {
				// Change to a directory without projects.json
				dir := t.TempDir()
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				return "", nil
			},
			wantErr:   true,
			wantCount: 0,
		},
		{
			name: "invalid JSON",
			setupFile: func() (string, error) {
				dir := t.TempDir()
				dataDir := filepath.Join(dir, "data")
				if err := os.MkdirAll(dataDir, 0755); err != nil {
					return "", err
				}
				
				filePath := filepath.Join(dataDir, "projects.json")
				
				invalidJSON := `{"invalid": json}`
				
				if err := os.WriteFile(filePath, []byte(invalidJSON), 0644); err != nil {
					return "", err
				}
				
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				
				return filePath, nil
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			
			_, err := tt.setupFile()
			if err != nil {
				t.Fatalf("Setup failed: %v", err)
			}
			
			projects, err := LoadProjects()
			
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if len(projects) != tt.wantCount {
				t.Errorf("Expected %d projects, got %d", tt.wantCount, len(projects))
			}
		})
	}
}

func TestLoadAbout(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setupFile func() (string, error)
		wantErr   bool
		wantContent string
	}{
		{
			name: "valid about file",
			setupFile: func() (string, error) {
				dir := t.TempDir()
				dataDir := filepath.Join(dir, "data")
				if err := os.MkdirAll(dataDir, 0755); err != nil {
					return "", err
				}
				
				filePath := filepath.Join(dataDir, "about.txt")
				
				content := "# About Me\nThis is a test about content."
				
				if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
					return "", err
				}
				
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				
				return filePath, nil
			},
			wantErr:   false,
			wantContent: "# About Me\nThis is a test about content.",
		},
		{
			name: "missing file",
			setupFile: func() (string, error) {
				dir := t.TempDir()
				originalDir, _ := os.Getwd()
				os.Chdir(dir)
				t.Cleanup(func() {
					os.Chdir(originalDir)
				})
				return "", nil
			},
			wantErr:   true,
			wantContent: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			
			_, err := tt.setupFile()
			if err != nil {
				t.Fatalf("Setup failed: %v", err)
			}
			
			content, err := LoadAbout()
			
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if content != tt.wantContent {
				t.Errorf("Expected content %q, got %q", tt.wantContent, content)
			}
		})
	}
}

func TestGetContactInfo(t *testing.T) {
	t.Parallel()
	
	contact := GetContactInfo()
	
	// Test that all expected fields are present
	expectedFields := []string{"name", "phone", "email", "location", "linkedin", "github"}
	for _, field := range expectedFields {
		if _, exists := contact[field]; !exists {
			t.Errorf("Expected field %s not found in contact info", field)
		}
	}
	
	// Test that values are not empty
	for field, value := range contact {
		if value == "" {
			t.Errorf("Field %s has empty value", field)
		}
	}
	
	// Test specific expected values
	if contact["name"] != "Dakota Pound" {
		t.Errorf("Expected name 'Dakota Pound', got %s", contact["name"])
	}
}
