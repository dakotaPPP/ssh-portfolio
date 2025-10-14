package data

import (
	"encoding/json"
	"io/ioutil"
)

// Project represents a project in the portfolio
type Project struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	ShortDesc string           `json:"shortDesc"`
	Tech     []string          `json:"tech"`
	Links    map[string]string `json:"links"`
	Details  string            `json:"details"`
}

// LoadProjects loads projects from the JSON file
func LoadProjects() ([]Project, error) {
	data, err := ioutil.ReadFile("data/projects.json")
	if err != nil {
		return nil, err
	}

	var projects []Project
	err = json.Unmarshal(data, &projects)
	if err != nil {
		return nil, err
	}

	return projects, nil
}

// LoadAbout loads the about/resume content
func LoadAbout() (string, error) {
	data, err := ioutil.ReadFile("data/about.txt")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// GetContactInfo returns contact information
func GetContactInfo() map[string]string {
	return map[string]string{
		"name":    "Dakota Pound",
		"phone":   "+1 (432) 530-4754",
		"email":   "dakota.pound04@gmail.com",
		"location": "Austin, TX, USA",
		"linkedin": "linkedin.com/in/dakota-pound",
		"github":   "github.com/dakotaPPP",
	}
}
