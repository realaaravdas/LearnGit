package ui

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"github.com/realaaravdas/LearnGit/internal/git"
)

// RenderShell returns the entire application markup inside #app.
func RenderShell(a *App) string {
	sidebarClass := "sidebar"
	if !a.SidebarOpen {
		sidebarClass += " collapsed"
	}
	return fmt.Sprintf(`<div class="macos-shell" data-theme="%s">
	<header id="topbar" class="topbar">%s</header>
	<div class="main-layout">
		<aside id="sidebar" class="%s">%s</aside>
		<section id="lesson-pane" class="lesson-pane">%s</section>
		<main class="workspace-column">
			<section id="workspace-canvas" class="workspace-canvas">%s</section>
			<section id="terminal-pane" class="terminal-pane">
				<div class="terminal-chrome">
					<div class="traffic-lights" aria-hidden="true">
						<span class="tl tl-red"></span>
						<span class="tl tl-yellow"></span>
						<span class="tl tl-green"></span>
					</div>
					<span class="terminal-title">Terminal — zsh (simulated)</span>
					<div id="terminal-quick-chips" class="quick-chips">%s</div>
				</div>
				<div id="terminal-scrollback" class="terminal-scrollback">%s</div>
				<div id="terminal-autocomplete" class="terminal-autocomplete">%s</div>
				<div class="terminal-input-row">
					<span id="terminal-prompt" class="term-prompt">%s</span>
					<input id="terminal-input" class="term-input" type="text" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false" placeholder="Type a git command (Tab to complete, ↑↓ history)..." />
					<button class="btn-run" data-action="run-terminal" title="Run command (Enter)">Run ↵</button>
				</div>
			</section>
		</main>
	</div>
	<div id="modals-root">%s</div>
</div>`,
		html.EscapeString(a.Theme),
		RenderTopbar(a),
		sidebarClass,
		RenderSidebar(a),
		RenderLessonAndStatusPane(a),
		RenderWorkspaceCanvas(a),
		RenderQuickChips(a),
		RenderTerminalScrollback(a),
		html.EscapeString(a.AutocompleteHint),
		html.EscapeString(a.PromptPrefix()+" $"),
		RenderModals(a),
	)
}

// RenderTopbar renders the frosted macOS window toolbar.
func RenderTopbar(a *App) string {
	currActive := ""
	sandActive := ""
	if a.Mode == "curriculum" {
		currActive = " active"
	} else {
		sandActive = " active"
	}
	themeIcon := "☾"
	themeLabel := "Dark"
	if a.Theme == "dark" {
		themeIcon = "☀"
		themeLabel = "Light"
	}
	branchLabel := a.Repo.HeadLabel()
	teammateBtn := ""
	if a.Mode == "sandbox" || a.CurrentLesson().AllowRemoteActions || len(a.Repo.Remotes) > 0 {
		teammateBtn = `<button class="tb-btn" data-action="simulate-push" title="Simulate a teammate pushing a commit to origin">☁ Simulate Push</button>`
	}

	return fmt.Sprintf(`<div class="tb-left">
		<button class="tb-icon-btn" data-action="toggle-sidebar" title="Toggle Curriculum Sidebar">☰</button>
		<div class="brand">
			<span class="brand-mark">⎇</span>
			<span class="brand-name">LearnGit</span>
		</div>
		<div class="progress-pill" title="Completed curriculum lessons">%d / %d Mastered</div>
	</div>
	<div class="tb-center">
		<div class="segmented-control" role="tablist">
			<button class="seg-btn%s" data-action="mode-curriculum">Curriculum</button>
			<button class="seg-btn%s" data-action="mode-sandbox">Sandbox</button>
		</div>
	</div>
	<div class="tb-right">
		<span class="branch-pill" title="Current HEAD"><span class="branch-dot"></span>%s</span>
		%s
		<button class="tb-btn" data-action="reset-lesson" title="Reset current repository state">↺ Reset</button>
		<button class="tb-btn" data-action="open-palette" title="Command Reference (⌘K)">⌘K Reference</button>
		<button class="tb-icon-btn" data-action="toggle-theme" title="Switch to %s Mode">%s</button>
	</div>`,
		a.CompletedCount(), len(a.Lessons),
		currActive, sandActive,
		html.EscapeString(branchLabel),
		teammateBtn,
		themeLabel, themeIcon,
	)
}

// RenderSidebar renders chapters/lessons in curriculum mode or presets in sandbox mode.
func RenderSidebar(a *App) string {
	var sb strings.Builder
	if a.Mode == "sandbox" {
		sb.WriteString(`<div class="sidebar-header"><span class="sidebar-title">Sandbox Presets</span></div>`)
		sb.WriteString(`<div class="sidebar-list">`)
		for _, p := range a.Presets {
			active := ""
			if a.CurrentPresetID == p.ID {
				active = " active"
			}
			fmt.Fprintf(&sb, `<button class="preset-item%s" data-action="load-preset" data-preset="%s">
				<div class="preset-name">%s</div>
				<div class="preset-desc">%s</div>
			</button>`, active, html.EscapeString(p.ID), html.EscapeString(p.Name), html.EscapeString(p.Description))
		}
		sb.WriteString(`</div>`)
		return sb.String()
	}

	fmt.Fprintf(&sb, `<div class="sidebar-header">
		<span class="sidebar-title">Curriculum</span>
		<input id="sidebar-search" class="sidebar-search" type="search" value="%s" placeholder="Filter lessons..." data-action="sidebar-search" />
	</div>`, html.EscapeString(a.SidebarQuery))

	query := strings.ToLower(strings.TrimSpace(a.SidebarQuery))
	sb.WriteString(`<div class="sidebar-list">`)
	for _, ch := range a.Chapters {
		var items []string
		for idx, l := range a.Lessons {
			if l.ChapterID != ch.ID {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(l.Title), query) && !strings.Contains(strings.ToLower(l.Subtitle), query) {
				continue
			}
			active := ""
			if idx == a.CurrentLessonIdx {
				active = " active"
			}
			check := `<span class="lesson-num">` + fmt.Sprintf("%d", l.Number) + `</span>`
			if a.Completed[l.ID] {
				check = `<span class="lesson-check">✓</span>`
			}
			items = append(items, fmt.Sprintf(`<button class="lesson-item%s" data-action="select-lesson" data-idx="%d">
				%s
				<span class="lesson-item-title">%s</span>
			</button>`, active, idx, check, html.EscapeString(l.Title)))
		}
		if len(items) > 0 {
			fmt.Fprintf(&sb, `<div class="chapter-group"><div class="chapter-title">%s</div>%s</div>`,
				html.EscapeString(ch.Title), strings.Join(items, ""))
		}
	}
	sb.WriteString(`</div>`)
	return sb.String()
}

// RenderLessonAndStatusPane renders the lesson concept/objectives card and live Working Tree / Staging Inspector.
func RenderLessonAndStatusPane(a *App) string {
	var sb strings.Builder

	if a.Mode == "curriculum" {
		l := a.CurrentLesson()
		fmt.Fprintf(&sb, `<div class="card lesson-card">
			<div class="lesson-eyebrow">Lesson %d of %d</div>
			<h1 class="lesson-title">%s</h1>
			<p class="lesson-subtitle">%s</p>
			<div class="lesson-concept">%s</div>
			<div class="objectives-section">
				<div class="section-label">Objectives</div>`,
			l.Number, len(a.Lessons),
			html.EscapeString(l.Title),
			html.EscapeString(l.Subtitle),
			l.ConceptHTML,
		)

		allPassed := len(l.Objectives) > 0
		for _, obj := range l.Objectives {
			passed := obj.Check(a.Repo)
			if !passed {
				allPassed = false
			}
			cls := "objective-row"
			icon := "○"
			if passed {
				cls += " done"
				icon = "✓"
			}
			fmt.Fprintf(&sb, `<div class="%s"><span class="obj-icon">%s</span><span>%s</span></div>`,
				cls, icon, html.EscapeString(obj.Description))
		}
		sb.WriteString(`</div>`)

		if allPassed {
			nextBtn := ""
			if a.CurrentLessonIdx+1 < len(a.Lessons) {
				nextBtn = `<button class="btn-primary" data-action="next-lesson">Next Lesson →</button>`
			} else {
				nextBtn = `<span class="badge-gold">All 20 Lessons Mastered!</span>`
			}
			fmt.Fprintf(&sb, `<div class="congrats-banner">
				<div><strong>Well done!</strong> All objectives complete.</div>
				%s
			</div>`, nextBtn)
		}

		// Hints & Solution controls
		sb.WriteString(`<div class="lesson-actions">`)
		if a.HintsRevealed < len(l.Hints) {
			fmt.Fprintf(&sb, `<button class="btn-ghost" data-action="reveal-hint">Show Hint (%d/%d)</button>`, a.HintsRevealed+1, len(l.Hints))
		}
		solLabel := "Show Solution"
		if a.ShowSolution {
			solLabel = "Hide Solution"
		}
		fmt.Fprintf(&sb, `<button class="btn-ghost" data-action="toggle-solution">%s</button>`, solLabel)
		sb.WriteString(`</div>`)

		if a.HintsRevealed > 0 {
			sb.WriteString(`<div class="hints-box">`)
			for i := 0; i < a.HintsRevealed && i < len(l.Hints); i++ {
				fmt.Fprintf(&sb, `<div class="hint-item"><strong>Hint %d:</strong> %s</div>`, i+1, html.EscapeString(l.Hints[i]))
			}
			sb.WriteString(`</div>`)
		}
		if a.ShowSolution {
			sb.WriteString(`<div class="solution-box"><div class="section-label">Solution Commands</div>`)
			for _, cmd := range l.Solution {
				fmt.Fprintf(&sb, `<div class="solution-row"><code>%s</code><button class="btn-mini" data-action="run-cmd" data-cmd="%s">Run</button></div>`,
					html.EscapeString(cmd), html.EscapeString(cmd))
			}
			sb.WriteString(`</div>`)
		}
		sb.WriteString(`</div>`)
	} else {
		sb.WriteString(`<div class="card lesson-card">
			<div class="lesson-eyebrow">Sandbox Mode</div>
			<h1 class="lesson-title">Free Playground</h1>
			<p class="lesson-subtitle">Experiment with branches, rebasing, conflicts, reflog, bisect, and simulated teammate pushes without limits.</p>
			<div class="lesson-actions">
				<button class="btn-ghost" data-action="simulate-push">☁ Simulate Teammate Push</button>
				<button class="btn-ghost" data-action="open-palette">⌘K Commands</button>
			</div>
		</div>`)
	}

	// Working Tree & Staging Inspector
	sb.WriteString(renderStatusInspector(a))
	return sb.String()
}

func renderStatusInspector(a *App) string {
	var sb strings.Builder
	sb.WriteString(`<div class="card status-card">
		<div class="status-header">
			<span class="section-label">Working Tree &amp; Staging</span>
			<button class="btn-mini" data-action="run-cmd" data-cmd="git add ." title="Stage all changes">Stage All</button>
		</div>`)

	if !a.Repo.Initialized {
		sb.WriteString(`<div class="status-empty">Uninitialized folder — run <code>git init</code></div>`)
	}
	statuses := a.Repo.StatusList()
	var conflicts, staged, unstaged []git.FileStatus
	for _, s := range statuses {
		if s.Ignored {
			continue
		}
		if s.InConflict {
			conflicts = append(conflicts, s)
			continue
		}
		if s.Staged != git.ChangeUnmodified {
			staged = append(staged, s)
		}
		if s.Unstaged != git.ChangeUnmodified {
			unstaged = append(unstaged, s)
		}
	}

	if len(conflicts) > 0 {
		sb.WriteString(`<div class="status-group"><div class="status-group-title conflict">Merge Conflicts</div>`)
		for _, s := range conflicts {
			fmt.Fprintf(&sb, `<div class="status-row">
				<span class="status-badge conflict">!</span>
				<span class="status-path" data-action="open-file" data-file="%s">%s</span>
				<button class="btn-mini" data-action="open-file" data-file="%s">Resolve</button>
			</div>`, html.EscapeString(s.Path), html.EscapeString(s.Path), html.EscapeString(s.Path))
		}
		sb.WriteString(`</div>`)
	}

	if len(staged) > 0 {
		sb.WriteString(`<div class="status-group"><div class="status-group-title staged">Staged Changes</div>`)
		for _, s := range staged {
			fmt.Fprintf(&sb, `<div class="status-row">
				<span class="status-badge staged">%s</span>
				<span class="status-path" data-action="open-file" data-file="%s">%s</span>
				<button class="btn-mini" data-action="unstage-file" data-file="%s" title="Unstage file">−</button>
			</div>`, badgeChar(s.Staged), html.EscapeString(s.Path), html.EscapeString(s.Path), html.EscapeString(s.Path))
		}
		sb.WriteString(`</div>`)
	}

	if len(unstaged) > 0 {
		sb.WriteString(`<div class="status-group"><div class="status-group-title unstaged">Working Tree Changes</div>`)
		for _, s := range unstaged {
			fmt.Fprintf(&sb, `<div class="status-row">
				<span class="status-badge unstaged">%s</span>
				<span class="status-path" data-action="open-file" data-file="%s">%s</span>
				<button class="btn-mini" data-action="stage-file" data-file="%s" title="Stage file">+</button>
			</div>`, badgeChar(s.Unstaged), html.EscapeString(s.Path), html.EscapeString(s.Path), html.EscapeString(s.Path))
		}
		sb.WriteString(`</div>`)
	}

	if len(conflicts) == 0 && len(staged) == 0 && len(unstaged) == 0 {
		sb.WriteString(`<div class="status-clean">✓ Working tree clean</div>`)
	}
	sb.WriteString(`</div>`)
	return sb.String()
}

func badgeChar(k git.FileChangeKind) string {
	switch k {
	case git.ChangeAdded:
		return "A"
	case git.ChangeDeleted:
		return "D"
	case git.ChangeModified:
		return "M"
	case git.ChangeUntracked:
		return "U"
	default:
		return "•"
	}
}

// RenderWorkspaceCanvas renders the top tab bar and active visual canvas.
func RenderWorkspaceCanvas(a *App) string {
	tabs := []struct {
		id    string
		label string
	}{
		{"graph", "Commit Graph"},
		{"files", "Files"},
		{"diff", "Diff"},
		{"remote", "Remote"},
		{"reflog", "Stash & Reflog"},
	}

	var tabHTML strings.Builder
	tabHTML.WriteString(`<div class="canvas-header"><div class="segmented-control">`)
	for _, t := range tabs {
		act := ""
		if a.ActiveTab == t.id {
			act = " active"
		}
		badge := ""
		if t.id == "files" && len(a.Repo.Conflicts) > 0 {
			badge = fmt.Sprintf(` <span class="tab-alert">%d</span>`, len(a.Repo.Conflicts))
		}
		fmt.Fprintf(&tabHTML, `<button class="seg-btn%s" data-action="switch-tab" data-tab="%s">%s%s</button>`,
			act, t.id, html.EscapeString(t.label), badge)
	}
	tabHTML.WriteString(`</div>`)

	if a.Repo.Bisect != nil && a.Repo.Bisect.Active {
		fmt.Fprintf(&tabHTML, `<span class="bisect-pill">Bisect Active (%s)</span>`, html.EscapeString(a.Repo.Bisect.Current))
	} else if a.Repo.MergeHead != "" {
		tabHTML.WriteString(`<span class="conflict-pill">Merge in Progress</span>`)
	}
	tabHTML.WriteString(`</div>`)

	var body string
	switch a.ActiveTab {
	case "graph":
		body = renderGraphTab(a)
	case "files":
		body = renderFileEditorTab(a)
	case "diff":
		body = renderDiffTab(a)
	case "remote":
		body = renderRemoteTab(a)
	case "reflog":
		body = renderReflogTab(a)
	}
	return tabHTML.String() + `<div class="canvas-body">` + body + `</div>`
}

func renderGraphTab(a *App) string {
	svg := RenderCommitGraphSVG(a.Repo, a.SelectedCommitID)
	detail := ""
	if c := a.Repo.Commits[a.SelectedCommitID]; c != nil {
		files := make([]string, 0, len(c.Tree))
		for f := range c.Tree {
			files = append(files, f)
		}
		sort.Strings(files)
		parentsStr := "root commit"
		if len(c.Parents) > 0 {
			parentsStr = strings.Join(c.Parents, ", ")
		}
		detail = fmt.Sprintf(`<aside class="commit-inspector">
			<div class="inspector-header">
				<span class="sha-pill">%s</span>
				<span class="inspector-title">Commit Inspector</span>
			</div>
			<div class="inspector-msg">%s</div>
			<div class="inspector-meta">Author: <strong>%s</strong></div>
			<div class="inspector-meta">Parents: <code>%s</code></div>
			<div class="inspector-meta">Snapshot files (%d):</div>
			<div class="inspector-files">%s</div>
			<div class="inspector-actions">
				<button class="btn-mini" data-action="run-cmd" data-cmd="git show %s">git show</button>
				<button class="btn-mini" data-action="run-cmd" data-cmd="git checkout %s">checkout</button>
			</div>
		</aside>`,
			html.EscapeString(c.ID),
			html.EscapeString(c.Message),
			html.EscapeString(c.Author),
			html.EscapeString(parentsStr),
			len(files),
			renderFileChips(files),
			html.EscapeString(c.ID),
			html.EscapeString(c.ID),
		)
	}
	return fmt.Sprintf(`<div class="graph-split"><div class="graph-scroll">%s</div>%s</div>`, svg, detail)
}

func renderFileChips(files []string) string {
	var sb strings.Builder
	for _, f := range files {
		fmt.Fprintf(&sb, `<span class="file-chip">%s</span>`, html.EscapeString(f))
	}
	return sb.String()
}

func renderFileEditorTab(a *App) string {
	files := make([]string, 0, len(a.Repo.WorkingTree))
	for f := range a.Repo.WorkingTree {
		files = append(files, f)
	}
	sort.Strings(files)

	var listHTML strings.Builder
	for _, f := range files {
		act := ""
		if f == a.SelectedFile {
			act = " active"
		}
		conf := ""
		if a.Repo.Conflicts[f] {
			conf = `<span class="conflict-dot" title="Conflict">!</span>`
		}
		fmt.Fprintf(&listHTML, `<button class="editor-file-btn%s" data-action="open-file" data-file="%s">%s%s</button>`,
			act, html.EscapeString(f), html.EscapeString(f), conf)
	}

	content := ""
	if a.SelectedFile != "" {
		content = a.Repo.WorkingTree[a.SelectedFile]
	}

	conflictBar := ""
	if a.SelectedFile != "" && (a.Repo.Conflicts[a.SelectedFile] || strings.Contains(content, "<<<<<<< ")) {
		conflictBar = fmt.Sprintf(`<div class="conflict-toolbar">
			<span>⚡ Conflict markers detected in <strong>%s</strong></span>
			<div class="conflict-btns">
				<button class="btn-mini" data-action="resolve-conflict" data-choice="ours">Accept Ours</button>
				<button class="btn-mini" data-action="resolve-conflict" data-choice="theirs">Accept Theirs</button>
				<button class="btn-mini" data-action="resolve-conflict" data-choice="both">Accept Both</button>
			</div>
		</div>`, html.EscapeString(a.SelectedFile))
	}

	return fmt.Sprintf(`<div class="editor-layout">
		<div class="editor-sidebar">
			<div class="editor-new-row">
				<input id="new-file-input" class="mini-input" type="text" placeholder="new_file.go" />
				<button class="btn-mini" data-action="create-file">+ New</button>
			</div>
			<div class="editor-file-list">%s</div>
		</div>
		<div class="editor-main">
			<div class="editor-toolbar">
				<span class="editor-filename">%s</span>
				<div class="editor-actions">
					<button class="btn-mini" data-action="save-file">Save to Working Tree</button>
					<button class="btn-mini" data-action="save-and-stage">Save &amp; git add</button>
				</div>
			</div>
			%s
			<textarea id="file-editor-textarea" class="file-textarea" spellcheck="false">%s</textarea>
		</div>
	</div>`,
		listHTML.String(),
		html.EscapeString(a.SelectedFile),
		conflictBar,
		html.EscapeString(content),
	)
}

func renderDiffTab(a *App) string {
	workAct, stageAct := "", ""
	var oldTree, newTree map[string]string
	if a.DiffMode == "staged" {
		stageAct = " active"
		oldTree = a.Repo.HeadTree()
		newTree = a.Repo.Index
	} else {
		workAct = " active"
		oldTree = a.Repo.Index
		newTree = a.Repo.WorkingTree
	}

	diffs := git.ComputeTreeDiff(oldTree, newTree)
	var sb strings.Builder
	fmt.Fprintf(&sb, `<div class="diff-toolbar">
		<div class="segmented-control">
			<button class="seg-btn%s" data-action="diff-mode" data-mode="working">Unstaged (Working vs Index)</button>
			<button class="seg-btn%s" data-action="diff-mode" data-mode="staged">Staged (Index vs HEAD)</button>
		</div>
	</div>`, workAct, stageAct)

	if len(diffs) == 0 {
		sb.WriteString(`<div class="empty-state"><div class="empty-icon">≡</div><div class="empty-title">No Differences</div><div class="empty-subtitle">Edit a file in the File Editor or stage changes to inspect line-by-line diffs.</div></div>`)
		return sb.String()
	}

	for _, d := range diffs {
		fmt.Fprintf(&sb, `<div class="diff-file-card"><div class="diff-file-header"><span>%s</span><span class="diff-badge">%s</span></div><div class="diff-lines">`,
			html.EscapeString(d.Path), html.EscapeString(d.Status))
		for _, l := range d.Lines {
			cls := "diff-ctx"
			prefix := " "
			if l.Kind == git.LineAdd {
				cls = "diff-add"
				prefix = "+"
			} else if l.Kind == git.LineDelete {
				cls = "diff-del"
				prefix = "-"
			}
			fmt.Fprintf(&sb, `<div class="diff-line %s"><span class="diff-prefix">%s</span><span>%s</span></div>`,
				cls, prefix, html.EscapeString(l.Content))
		}
		sb.WriteString(`</div></div>`)
	}
	return sb.String()
}

func renderRemoteTab(a *App) string {
	rm := a.Repo.Remotes["origin"]
	url := "Not configured (run: git remote add origin <url>)"
	if rm != nil {
		url = rm.URL
	}
	return fmt.Sprintf(`<div class="remote-header">
		<div><strong>origin</strong> <span class="remote-url">%s</span></div>
		<div class="remote-actions">
			<button class="btn-mini" data-action="simulate-push">☁ Simulate Teammate Push</button>
			<button class="btn-mini" data-action="run-cmd" data-cmd="git fetch origin">git fetch</button>
			<button class="btn-mini" data-action="run-cmd" data-cmd="git pull --rebase">git pull --rebase</button>
			<button class="btn-mini" data-action="run-cmd" data-cmd="git push">git push</button>
		</div>
	</div>
	<div class="graph-scroll">%s</div>`,
		html.EscapeString(url),
		RenderRemoteGraphSVG(rm),
	)
}

func renderReflogTab(a *App) string {
	var sb strings.Builder
	sb.WriteString(`<div class="two-col-cards">`)

	// Stash column
	sb.WriteString(`<div class="subcard"><div class="section-label">Saved Stashes</div>`)
	if len(a.Repo.Stashes) == 0 {
		sb.WriteString(`<div class="muted-text">No stashes saved. Use <code>git stash</code> to shelve dirty changes.</div>`)
	} else {
		for i, st := range a.Repo.Stashes {
			fmt.Fprintf(&sb, `<div class="list-row">
				<div><code>stash@{%d}</code> %s</div>
				<div class="row-btns">
					<button class="btn-mini" data-action="run-cmd" data-cmd="git stash pop stash@{%d}">Pop</button>
					<button class="btn-mini" data-action="run-cmd" data-cmd="git stash drop stash@{%d}">Drop</button>
				</div>
			</div>`, i, html.EscapeString(st.Message), i, i)
		}
	}
	sb.WriteString(`</div>`)

	// Reflog column
	sb.WriteString(`<div class="subcard"><div class="section-label">HEAD Reflog (Time Machine)</div>`)
	if len(a.Repo.Reflog) == 0 {
		sb.WriteString(`<div class="muted-text">Reflog records every commit, checkout, rebase, and reset.</div>`)
	} else {
		for i, entry := range a.Repo.Reflog {
			if i >= 15 {
				break
			}
			fmt.Fprintf(&sb, `<div class="list-row">
				<div><code>%s</code> <span class="reflog-idx">HEAD@{%d}</span> <strong>%s</strong>: %s</div>
				<button class="btn-mini" data-action="run-cmd" data-cmd="git reset --hard HEAD@{%d}">Reset Here</button>
			</div>`, html.EscapeString(entry.Hash), i, html.EscapeString(entry.Action), html.EscapeString(entry.Message), i)
		}
	}
	sb.WriteString(`</div></div>`)
	return sb.String()
}

// RenderQuickChips renders clickable command suggestions in the terminal header.
func RenderQuickChips(a *App) string {
	var cmds []string
	if a.Mode == "curriculum" {
		cmds = a.CurrentLesson().QuickCommands
	} else {
		cmds = []string{"git status", "git log --oneline --all", "git branch", "git switch -c feat"}
	}
	var sb strings.Builder
	for _, c := range cmds {
		fmt.Fprintf(&sb, `<button class="quick-chip" data-action="fill-cmd" data-cmd="%s">%s</button>`,
			html.EscapeString(c), html.EscapeString(c))
	}
	return sb.String()
}

// RenderTerminalScrollback renders terminal command history and outputs.
func RenderTerminalScrollback(a *App) string {
	var sb strings.Builder
	for _, line := range a.TerminalLines {
		if line.IsNote {
			fmt.Fprintf(&sb, `<div class="term-note">%s</div>`, html.EscapeString(line.Output))
			continue
		}
		fmt.Fprintf(&sb, `<div class="term-entry"><div class="term-cmd-line"><span class="term-prompt">%s</span> <span class="term-cmd">%s</span></div>`,
			html.EscapeString(line.Prompt), html.EscapeString(line.Command))
		if line.Output != "" {
			outCls := "term-output"
			if line.IsError {
				outCls += " error"
			}
			fmt.Fprintf(&sb, `<pre class="%s">%s</pre>`, outCls, html.EscapeString(line.Output))
		}
		sb.WriteString(`</div>`)
	}
	return sb.String()
}

// RenderModals renders the Cmd+K Command Reference palette, Interactive Rebase sheet, and Toast.
func RenderModals(a *App) string {
	var sb strings.Builder

	if a.PaletteOpen {
		q := strings.ToLower(strings.TrimSpace(a.PaletteQuery))
		sb.WriteString(`<div class="modal-backdrop" data-action="close-palette">
			<div class="modal-sheet palette-sheet" data-stop="true">
				<div class="modal-header">
					<span class="modal-title">⌘K Git Command Reference</span>
					<button class="btn-mini" data-action="close-palette">Esc</button>
				</div>
				<input id="palette-search" class="palette-input" type="search" value="` + html.EscapeString(a.PaletteQuery) + `" placeholder="Search commands (e.g. rebase, stash, reset, bisect)..." />
				<div class="palette-list">`)
		for _, doc := range CommandDocs() {
			if q != "" && !strings.Contains(strings.ToLower(doc.Command+doc.Summary+doc.Category), q) {
				continue
			}
			fmt.Fprintf(&sb, `<div class="palette-row">
				<div>
					<span class="palette-cat">%s</span>
					<code class="palette-cmd">%s</code>
					<div class="palette-sum">%s</div>
				</div>
				<button class="btn-mini" data-action="try-palette-cmd" data-cmd="%s">Insert</button>
			</div>`, html.EscapeString(doc.Category), html.EscapeString(doc.Command), html.EscapeString(doc.Summary), html.EscapeString(doc.Example))
		}
		sb.WriteString(`</div></div></div>`)
	}

	if a.RebaseModal != nil {
		sb.WriteString(`<div class="modal-backdrop" data-action="cancel-rebase">
			<div class="modal-sheet rebase-sheet" data-stop="true">
				<div class="modal-header">
					<span class="modal-title">Interactive Rebase onto <code>` + html.EscapeString(a.RebaseModal.BaseRef) + `</code></span>
					<button class="btn-mini" data-action="cancel-rebase">Cancel</button>
				</div>
				<p class="muted-text">Choose how each commit should be replayed (oldest at top):</p>
				<div class="rebase-steps">`)
		for idx, st := range a.RebaseModal.Steps {
			fmt.Fprintf(&sb, `<div class="rebase-step-row">
				<select class="rebase-select" data-rebase-action="%d">
					%s
				</select>
				<code class="sha-pill">%s</code>
				<input class="rebase-msg-input" type="text" data-rebase-msg="%d" value="%s" />
			</div>`,
				idx,
				renderRebaseOptions(st.Action),
				html.EscapeString(st.CommitID),
				idx,
				html.EscapeString(st.Message),
			)
		}
		sb.WriteString(`</div>
				<div class="modal-footer">
					<button class="btn-ghost" data-action="cancel-rebase">Abort</button>
					<button class="btn-primary" data-action="apply-rebase">Execute Rebase</button>
				</div>
			</div></div>`)
	}

	if a.Toast != "" {
		fmt.Fprintf(&sb, `<div class="toast-pill">%s</div>`, html.EscapeString(a.Toast))
	}
	return sb.String()
}

func renderRebaseOptions(selected string) string {
	opts := []string{"pick", "reword", "squash", "drop"}
	var sb strings.Builder
	for _, o := range opts {
		sel := ""
		if o == selected {
			sel = " selected"
		}
		fmt.Fprintf(&sb, `<option value="%s"%s>%s</option>`, o, sel, o)
	}
	return sb.String()
}
