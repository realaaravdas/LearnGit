package lessons

import "github.com/realaaravdas/LearnGit/internal/git"

// Chapter groups related lessons in the sidebar.
type Chapter struct {
	ID    string
	Title string
	Order int
}

// Objective represents one verifiable goal in a lesson.
type Objective struct {
	ID          string
	Description string
	Check       func(*git.Repo) bool
}

// Lesson defines an interactive Git lesson with setup, concept guide, objectives, hints, and solution.
type Lesson struct {
	ID                 string
	Number             int
	ChapterID          string
	Title              string
	Subtitle           string
	ConceptHTML        string
	QuickCommands      []string
	AllowRemoteActions bool
	InitialSetup       func(*git.Repo)
	Objectives         []Objective
	Hints              []string
	Solution           []string
}

// SandboxPreset configures a pre-populated simulated repository for open practice.
type SandboxPreset struct {
	ID          string
	Name        string
	Category    string
	RemoteURL   string
	Description string
	Challenges  []string
	Setup       func(*git.Repo)
}
