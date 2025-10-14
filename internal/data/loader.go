// Package data provides data access layer functionality for loading
// portfolio data from static files.
package data

import (
	"encoding/json"
	"fmt"
	"os"
)

// Project represents a project in the portfolio.
type Project struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	ShortDesc string            `json:"shortDesc"`
	Tech      []string          `json:"tech"`
	Links     map[string]string `json:"links"`
	Details   string            `json:"details"`
}

// LoadProjects loads projects from the JSON file and returns them as a slice.
// It returns an error if the file cannot be read or parsed.
func LoadProjects() ([]Project, error) {
	data, err := os.ReadFile("data/projects.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read projects file: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, fmt.Errorf("failed to parse projects JSON: %w", err)
	}

	return projects, nil
}

// LoadAbout loads the about/resume content from the text file.
// It returns an error if the file cannot be read.
func LoadAbout() (string, error) {
	data, err := os.ReadFile("data/about.txt")
	if err != nil {
		return "", fmt.Errorf("failed to read about file: %w", err)
	}
	return string(data), nil
}

// GetContactInfo returns contact information as a map.
// This is static data that doesn't require file I/O.
func GetContactInfo() map[string]string {
	return map[string]string{
		"name":     "Dakota Pound",
		"phone":    "+1 (432) 530-4754",
		"email":    "dakota.pound04@gmail.com",
		"location": "Austin, TX, USA",
		"linkedin": "linkedin.com/in/dakota-pound",
		"github":   "github.com/dakotaPPP",
	}
}
