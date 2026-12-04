package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/realaaravdas/LearnGit/internal/git"
	"github.com/realaaravdas/LearnGit/internal/lessons"
)

// TerminalLine represents one entry in the simulated terminal scrollback.
type TerminalLine struct {
	Prompt  string
	Command string
	Output  string
	IsError bool
	IsNote  bool
}

// RebaseModalStep holds one row in the interactive rebase editor sheet.
type RebaseModalStep struct {
	CommitID string
	Action   string // "pick", "reword", "squash", "drop"
	Message  string
}

// RebaseModalState stores the state of an active interactive rebase modal.
type RebaseModalState struct {
	BaseRef string
	Steps   []RebaseModalStep
}

// CommandDoc describes an entry in the Cmd+K Command Reference palette.
type CommandDoc struct {
	Category string
	Command  string
	Summary  string
	Example  string
}

// App holds the complete pure-Go state for LearnGit.
type App struct {
	Repo             *git.Repo
	Chapters         []lessons.Chapter
	Lessons          []lessons.Lesson
	Presets          []lessons.SandboxPreset
	Mode             string // "curriculum" | "sandbox"
	Theme            string // "light" | "dark"
	SidebarOpen      bool
	SidebarWidth     int // px width when open (170..380)
	SidebarQuery     string
	LessonWidth      int // px width of article/lesson pane (240..640)
	CurrentLessonIdx int
	CurrentPresetID  string
	Completed        map[string]bool

	ActiveTab        string // "graph" | "files" | "diff" | "remote" | "reflog"
	SelectedCommitID string
	SelectedFile     string
	DiffMode         string // "working" | "staged"

	TerminalMode     string // "split" | "half" | "full" | "closed"
	TerminalHeight   int    // px height in "split" mode (140..680)
	TerminalPrevMode string // mode before closing so reopen restores it
	TerminalLines    []TerminalLine
	CmdHistory       []string
	HistoryIdx       int
	AutocompleteHint string

	HintsRevealed int
	ShowSolution  bool
	PaletteOpen   bool
	PaletteQuery  string
	RebaseModal   *RebaseModalState
	Toast         string
	ToastSeq      int
	ShowCongrats  bool
}

// NewApp initializes LearnGit on Lesson 1 with default light Apple appearance.
func NewApp() *App {
	app := &App{
		Chapters:         lessons.Chapters(),
		Lessons:          lessons.AllLessons(),
		Presets:          lessons.SandboxPresets(),
		Mode:             "curriculum",
		Theme:            "light",
		SidebarOpen:      true,
		SidebarWidth:     244,
		LessonWidth:      336,
		Completed:        make(map[string]bool),
		ActiveTab:        "graph",
		DiffMode:         "working",
		TerminalMode:     "split",
		TerminalHeight:   250,
		TerminalPrevMode: "split",
		HistoryIdx:       -1,
	}
	app.LoadLesson(0)
	return app
}

// CurrentPreset returns the active SandboxPreset in Repositories mode.
func (a *App) CurrentPreset() lessons.SandboxPreset {
	for _, p := range a.Presets {
		if p.ID == a.CurrentPresetID {
			return p
		}
	}
	return a.Presets[0]
}

// SetTerminalMode transitions the terminal between split, half, full, and closed states.
func (a *App) SetTerminalMode(mode string) {
	switch mode {
	case "closed":
		if a.TerminalMode != "closed" {
			a.TerminalPrevMode = a.TerminalMode
		}
		a.TerminalMode = "closed"
	case "half":
		if a.TerminalMode == "half" {
			a.TerminalMode = "split"
		} else {
			a.TerminalMode = "half"
		}
	case "full":
		if a.TerminalMode == "full" {
			a.TerminalMode = "split"
		} else {
			a.TerminalMode = "full"
		}
	case "toggle":
		if a.TerminalMode == "closed" {
			prev := a.TerminalPrevMode
			if prev == "" || prev == "closed" {
				prev = "split"
			}
			a.TerminalMode = prev
		} else {
			a.TerminalPrevMode = a.TerminalMode
			a.TerminalMode = "closed"
		}
	default:
		a.TerminalMode = "split"
	}
}

// ClampTerminalHeight constrains the split terminal height to usable bounds.
func (a *App) ClampTerminalHeight(h int) int {
	if h < 140 {
		return 140
	}
	if h > 680 {
		return 680
	}
	return h
}

// ClampSidebarWidth constrains the sidebar width to usable bounds.
func (a *App) ClampSidebarWidth(w int) int {
	if w < 170 {
		return 170
	}
	if w > 380 {
		return 380
	}
	return w
}

// ClampLessonWidth constrains the article/lesson pane width to usable bounds.
func (a *App) ClampLessonWidth(w int) int {
	if w < 240 {
		return 240
	}
	if w > 640 {
		return 640
	}
	return w
}

// CurrentLesson returns the active lesson (in curriculum mode).
func (a *App) CurrentLesson() lessons.Lesson {
	if a.CurrentLessonIdx < 0 || a.CurrentLessonIdx >= len(a.Lessons) {
		return a.Lessons[0]
	}
	return a.Lessons[a.CurrentLessonIdx]
}

// LoadLesson resets the repo and UI state to the specified lesson index.
func (a *App) LoadLesson(idx int) {
	if idx < 0 || idx >= len(a.Lessons) {
		idx = 0
	}
	a.Mode = "curriculum"
	a.CurrentLessonIdx = idx
	l := a.Lessons[idx]
	a.Repo = git.NewRepo()
	if l.InitialSetup != nil {
		l.InitialSetup(a.Repo)
	}
	a.SelectedCommitID = a.Repo.HeadCommitID()
	a.SelectedFile = a.firstFile()
	a.HintsRevealed = 0
	a.ShowSolution = false
	a.ShowCongrats = false
	a.RebaseModal = nil
	a.AutocompleteHint = ""
	a.TerminalLines = []TerminalLine{
		{
			IsNote: true,
			Output: fmt.Sprintf("Lesson %d: %s — %s", l.Number, l.Title, l.Subtitle),
		},
	}
	a.checkLessonCompletion()
}

// LoadSandboxPreset switches into Sandbox mode and loads the chosen preset.
func (a *App) LoadSandboxPreset(presetID string) {
	a.Mode = "sandbox"
	if presetID == "" {
		presetID = a.Presets[0].ID
	}
	a.CurrentPresetID = presetID
	a.Repo = git.NewRepo()
	var name string
	for _, p := range a.Presets {
		if p.ID == presetID {
			p.Setup(a.Repo)
			name = p.Name
			break
		}
	}
	a.SelectedCommitID = a.Repo.HeadCommitID()
	a.SelectedFile = a.firstFile()
	a.RebaseModal = nil
	a.ShowCongrats = false
	a.AutocompleteHint = ""
	a.TerminalLines = []TerminalLine{
		{
			IsNote: true,
			Output: fmt.Sprintf("Sandbox Mode (%s) — Experiment freely with any Git command!", name),
		},
	}
}

func (a *App) firstFile() string {
	if len(a.Repo.WorkingTree) == 0 {
		return ""
	}
	files := make([]string, 0, len(a.Repo.WorkingTree))
	for f := range a.Repo.WorkingTree {
		files = append(files, f)
	}
	sort.Strings(files)
	return files[0]
}

// PromptPrefix returns the macOS-style prompt `~/repo (branch)`.
func (a *App) PromptPrefix() string {
	return fmt.Sprintf("~/repo (%s)", a.Repo.HeadLabel())
}

// RunCommand executes a command in the simulated repo and records terminal history.
func (a *App) RunCommand(raw string) {
	cmd := strings.TrimSpace(raw)
	if cmd == "" {
		return
	}
	prompt := a.PromptPrefix() + " $"
	a.CmdHistory = append(a.CmdHistory, cmd)
	a.HistoryIdx = len(a.CmdHistory)
	a.AutocompleteHint = ""

	res := a.Repo.Execute(cmd)
	if res.ClearScreen {
		a.TerminalLines = nil
		return
	}

	a.TerminalLines = append(a.TerminalLines, TerminalLine{
		Prompt:  prompt,
		Command: cmd,
		Output:  res.Output,
		IsError: res.IsError,
	})
	if len(a.TerminalLines) > 120 {
		a.TerminalLines = a.TerminalLines[len(a.TerminalLines)-120:]
	}

	if res.OpenRebase != nil {
		steps := make([]RebaseModalStep, 0, len(res.OpenRebase.Commits))
		for _, c := range res.OpenRebase.Commits {
			steps = append(steps, RebaseModalStep{
				CommitID: c.ID,
				Action:   "pick",
				Message:  c.Message,
			})
		}
		a.RebaseModal = &RebaseModalState{
			BaseRef: res.OpenRebase.BaseRef,
			Steps:   steps,
		}
	}

	// Keep selected file valid
	if a.SelectedFile == "" {
		a.SelectedFile = a.firstFile()
	} else if _, ok := a.Repo.WorkingTree[a.SelectedFile]; !ok {
		a.SelectedFile = a.firstFile()
	}
	if h := a.Repo.HeadCommitID(); h != "" {
		a.SelectedCommitID = h
	}

	// Auto-switch to Files tab if a merge conflict just occurred so user sees the 1-click resolver
	if len(a.Repo.Conflicts) > 0 && strings.Contains(res.Output, "CONFLICT") {
		for p := range a.Repo.Conflicts {
			a.SelectedFile = p
			break
		}
	}

	a.checkLessonCompletion()
}

func (a *App) checkLessonCompletion() {
	if a.Mode != "curriculum" {
		return
	}
	l := a.CurrentLesson()
	if len(l.Objectives) == 0 {
		return
	}
	allDone := true
	for _, obj := range l.Objectives {
		if !obj.Check(a.Repo) {
			allDone = false
			break
		}
	}
	if allDone {
		if !a.Completed[l.ID] {
			a.Completed[l.ID] = true
			a.ShowCongrats = true
		}
	}
}

// CompletedCount returns how many lessons have been completed.
func (a *App) CompletedCount() int {
	cnt := 0
	for _, l := range a.Lessons {
		if a.Completed[l.ID] {
			cnt++
		}
	}
	return cnt
}

// SimulateTeammatePush pushes a simulated teammate commit to origin/main (or current branch).
func (a *App) SimulateTeammatePush() {
	branch := a.Repo.CurrentBranch
	if branch == "" {
		branch = "main"
	}
	n := len(a.Repo.Commits) + 1
	file := fmt.Sprintf("team_update_%d.md", n)
	content := fmt.Sprintf("# Team Update #%d\n\nPushed by teammate Maya Lin.\n", n)
	msg := fmt.Sprintf("Maya: add team_update_%d.md", n)
	out, err := a.Repo.SimulateTeammatePush(branch, file, content, msg)
	if err != nil {
		a.TerminalLines = append(a.TerminalLines, TerminalLine{IsError: true, Output: err.Error()})
		return
	}
	a.TerminalLines = append(a.TerminalLines, TerminalLine{IsNote: true, Output: out + " (run `git fetch` or `git pull`)"})
	a.Toast = out
}

// SaveFileContent writes edited text into WorkingTree.
func (a *App) SaveFileContent(path, content string) {
	if path == "" {
		return
	}
	a.Repo.WorkingTree[path] = content
	a.SelectedFile = path
	a.Toast = fmt.Sprintf("Saved %s", path)
}

// ResolveConflictInFile applies "ours", "theirs", or "both" to conflict markers in WorkingTree[path].
func (a *App) ResolveConflictInFile(path, choice string) {
	raw, ok := a.Repo.WorkingTree[path]
	if !ok {
		return
	}
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var out []string
	state := 0 // 0=normal, 1=ours, 2=theirs
	var oursBuf, theirsBuf []string
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "<<<<<<< "):
			state = 1
			oursBuf = nil
			theirsBuf = nil
		case state == 1 && line == "=======":
			state = 2
		case state == 2 && strings.HasPrefix(line, ">>>>>>> "):
			switch choice {
			case "ours":
				out = append(out, oursBuf...)
			case "theirs":
				out = append(out, theirsBuf...)
			case "both":
				out = append(out, oursBuf...)
				out = append(out, theirsBuf...)
			}
			state = 0
		case state == 1:
			oursBuf = append(oursBuf, line)
		case state == 2:
			theirsBuf = append(theirsBuf, line)
		default:
			out = append(out, line)
		}
	}
	a.Repo.WorkingTree[path] = strings.Join(out, "\n")
	a.Toast = fmt.Sprintf("Applied %s resolution to %s — stage with git add %s", choice, path, path)
}

// ApplyRebaseModal executes the interactive rebase plan from the modal.
func (a *App) ApplyRebaseModal() {
	if a.RebaseModal == nil {
		return
	}
	steps := make([]git.RebaseStep, 0, len(a.RebaseModal.Steps))
	for _, s := range a.RebaseModal.Steps {
		steps = append(steps, git.RebaseStep{
			CommitID: s.CommitID,
			Action:   s.Action,
			Message:  s.Message,
		})
	}
	baseRef := a.RebaseModal.BaseRef
	a.RebaseModal = nil
	out, err := a.Repo.ApplyInteractiveRebase(baseRef, steps)
	if err != nil {
		a.TerminalLines = append(a.TerminalLines, TerminalLine{IsError: true, Output: err.Error()})
	} else {
		a.TerminalLines = append(a.TerminalLines, TerminalLine{IsNote: true, Output: out})
	}
	a.checkLessonCompletion()
}

// CommandDocs returns searchable Git command documentation for the Cmd+K palette.
func CommandDocs() []CommandDoc {
	return []CommandDoc{
		{Category: "Foundations", Command: "git init", Summary: "Initialize a new local Git repository (.git)", Example: "git init"},
		{Category: "Foundations", Command: "git status", Summary: "Show working tree, staging area, and conflict status", Example: "git status"},
		{Category: "Foundations", Command: "git add <path|.>", Summary: "Stage file changes for the next commit", Example: "git add ."},
		{Category: "Foundations", Command: "git commit -m \"msg\"", Summary: "Record staged snapshot as a new commit", Example: `git commit -m "Initial commit"`},
		{Category: "Foundations", Command: "git commit --amend", Summary: "Replace the most recent commit message or snapshot", Example: `git commit --amend -m "Updated message"`},
		{Category: "Inspection", Command: "git log --oneline --all", Summary: "Compact commit history across all branches", Example: "git log --oneline --all"},
		{Category: "Inspection", Command: "git diff [--staged]", Summary: "Inspect line-by-line changes (unstaged or staged)", Example: "git diff --staged"},
		{Category: "Inspection", Command: "git show <ref>", Summary: "Display metadata and diff for a commit or tag", Example: "git show HEAD"},
		{Category: "Inspection", Command: "git blame <file>", Summary: "Show which commit introduced each line of a file", Example: "git blame main.go"},
		{Category: "Branching", Command: "git switch -c <branch>", Summary: "Create and switch to a new branch", Example: "git switch -c feature/ui"},
		{Category: "Branching", Command: "git branch -d <branch>", Summary: "Delete a merged branch safely (-D to force)", Example: "git branch -d feature/ui"},
		{Category: "Branching", Command: "git merge <branch>", Summary: "Join another branch into the current branch", Example: "git merge feature/ui"},
		{Category: "Time Travel", Command: "git restore [--staged] <file>", Summary: "Discard working changes or unstage a file", Example: "git restore --staged README.md"},
		{Category: "Time Travel", Command: "git reset [--soft|--mixed|--hard] <ref>", Summary: "Move current branch pointer back to an earlier commit", Example: "git reset --soft HEAD~1"},
		{Category: "Time Travel", Command: "git revert <commit>", Summary: "Create a new commit that safely inverts an earlier commit", Example: "git revert HEAD"},
		{Category: "Time Travel", Command: "git stash [push|pop|list]", Summary: "Temporarily shelve dirty edits and reapply later", Example: "git stash pop"},
		{Category: "Rewriting", Command: "git rebase [-i] <branch>", Summary: "Replay branch commits linearly onto another base", Example: "git rebase main"},
		{Category: "Rewriting", Command: "git cherry-pick <sha>", Summary: "Copy a single commit onto the current branch", Example: "git cherry-pick HEAD~1"},
		{Category: "Rewriting", Command: "git tag -a <name> -m \"msg\"", Summary: "Create an annotated release tag on a commit", Example: `git tag -a v1.0.0 -m "Release"`},
		{Category: "Rewriting", Command: "git reflog", Summary: "View local HEAD history to rescue lost commits", Example: "git reflog"},
		{Category: "Remotes", Command: "git fetch [remote]", Summary: "Download remote objects and update origin/* refs", Example: "git fetch origin"},
		{Category: "Remotes", Command: "git pull [--rebase]", Summary: "Fetch and merge (or rebase) remote branch changes", Example: "git pull --rebase"},
		{Category: "Remotes", Command: "git push [-u] origin <branch>", Summary: "Publish local branch commits to remote", Example: "git push -u origin main"},
		{Category: "Power User", Command: "git bisect start / bad / good", Summary: "Binary search commit history to locate a bug", Example: "git bisect start"},
	}
}
