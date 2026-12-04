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
	sidebarStyle := ""
	sidebarResizerClass := "col-resizer"
	if !a.SidebarOpen {
		sidebarClass += " collapsed"
		sidebarResizerClass += " hidden"
	} else {
		sidebarStyle = fmt.Sprintf("width:%dpx;", a.ClampSidebarWidth(a.SidebarWidth))
	}
	lessonStyle := fmt.Sprintf("width:%dpx;", a.ClampLessonWidth(a.LessonWidth))
	shellClass := "macos-shell"
	if a.TerminalMode == "full" {
		shellClass += " terminal-fullscreen"
	}

	return fmt.Sprintf(`<div id="macos-shell" class="%s" data-theme="%s">
	<header id="topbar" class="topbar">%s</header>
	<div class="main-layout">
		<aside id="sidebar" class="%s" style="%s">%s</aside>
		<div id="sidebar-resizer" class="%s" title="Drag to resize sidebar"></div>
		<section id="lesson-pane" class="lesson-pane" style="%s">%s</section>
		<div id="lesson-resizer" class="col-resizer" title="Drag to resize article pane"></div>
		<main id="workspace-column" class="workspace-column">
			<section id="workspace-canvas" class="workspace-canvas">%s</section>
			<div id="terminal-resizer" class="terminal-resizer %s" title="Drag to resize terminal">
				<span class="resizer-grip"></span>
			</div>
			<section id="terminal-pane" class="%s" style="%s">
				<div class="terminal-chrome">
					<div class="traffic-lights">
						<button class="tl tl-red" data-action="term-close" title="Close Terminal"></button>
						<button class="tl tl-yellow" data-action="term-half" title="Half-Screen Terminal"></button>
						<button class="tl tl-green" data-action="term-full" title="Full-Screen Terminal"></button>
					</div>
					<span class="terminal-title">zsh — ~/repo</span>
					<div id="terminal-quick-chips" class="quick-chips">%s</div>
					<div id="terminal-win-controls" class="term-win-controls">%s</div>
				</div>
				<div id="terminal-scrollback" class="terminal-scrollback">%s</div>
				<div id="terminal-autocomplete" class="terminal-autocomplete">%s</div>
				<div class="terminal-input-row">
					<span id="terminal-prompt" class="term-prompt">%s</span>
					<input id="terminal-input" class="term-input" type="text" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false" placeholder="Type a git command (Tab to complete, ↑↓ history)..." />
					<button class="btn-run" data-action="run-terminal" title="Run command (Enter)">Run</button>
				</div>
			</section>
			<div id="terminal-reopen-wrap" class="terminal-reopen-wrap %s">
				<button class="reopen-terminal-pill" data-action="term-toggle" title="Open Terminal (Ctrl+&#96;)">
					%s<span>Open Terminal</span>
				</button>
			</div>
		</main>
	</div>
	<div id="modals-root">%s</div>
</div>`,
		shellClass,
		html.EscapeString(a.Theme),
		RenderTopbar(a),
		sidebarClass,
		sidebarStyle,
		RenderSidebar(a),
		sidebarResizerClass,
		lessonStyle,
		RenderLessonAndStatusPane(a),
		RenderWorkspaceCanvas(a),
		resizerVisibilityClass(a),
		terminalPaneClass(a),
		terminalInlineStyle(a),
		RenderQuickChips(a),
		RenderTerminalControls(a),
		RenderTerminalScrollback(a),
		html.EscapeString(a.AutocompleteHint),
		html.EscapeString(a.PromptPrefix()+" $"),
		reopenVisibilityClass(a),
		iconTerminal,
		RenderModals(a),
	)
}

func resizerVisibilityClass(a *App) string {
	if a.TerminalMode == "split" {
		return ""
	}
	return "hidden"
}

func reopenVisibilityClass(a *App) string {
	if a.TerminalMode == "closed" {
		return ""
	}
	return "hidden"
}

func terminalPaneClass(a *App) string {
	switch a.TerminalMode {
	case "half":
		return "terminal-pane term-half"
	case "full":
		return "terminal-pane term-full"
	case "closed":
		return "terminal-pane term-closed"
	default:
		return "terminal-pane term-split"
	}
}

func terminalInlineStyle(a *App) string {
	if a.TerminalMode == "split" {
		return fmt.Sprintf("height:%dpx;", a.ClampTerminalHeight(a.TerminalHeight))
	}
	return ""
}

// RenderTerminalControls renders the Apple-style window controls on the right side of the terminal title bar.
func RenderTerminalControls(a *App) string {
	halfAct := ""
	if a.TerminalMode == "half" {
		halfAct = " active"
	}
	fullAct := ""
	fullIcon := iconFull
	fullTitle := "Full Screen"
	if a.TerminalMode == "full" {
		fullAct = " active"
		fullIcon = iconRestore
		fullTitle = "Exit Full Screen"
	}
	return fmt.Sprintf(`<button class="term-ctrl-btn" data-action="term-clear" title="Clear Terminal">%s</button>
		<button class="term-ctrl-btn%s" data-action="term-half" title="Half Screen">%s<span>Half</span></button>
		<button class="term-ctrl-btn%s" data-action="term-full" title="%s">%s<span>%s</span></button>
		<button class="term-ctrl-btn" data-action="term-close" title="Close Terminal">%s</button>`,
		iconTrash,
		halfAct, iconHalf,
		fullAct, fullTitle, fullIcon, ternary(a.TerminalMode == "full", "Restore", "Full"),
		iconClose,
	)
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// RenderTopbarLeft renders the left section of the toolbar.
func RenderTopbarLeft(a *App) string {
	return fmt.Sprintf(`<button class="tb-icon-btn" data-action="toggle-sidebar" title="Toggle Sidebar">%s</button>
		<div class="brand">
			<span class="brand-mark">%s</span>
			<span class="brand-name">LearnGit</span>
		</div>
		<span class="progress-pill" title="Completed curriculum lessons">%d / %d</span>`,
		iconSidebar,
		iconBranch,
		a.CompletedCount(), len(a.Lessons),
	)
}

// RenderTopbarRight renders the right section of the toolbar.
func RenderTopbarRight(a *App) string {
	themeIcon := iconMoon
	themeLabel := "Dark"
	if a.Theme == "dark" {
		themeIcon = iconSun
		themeLabel = "Light"
	}
	termActive := ""
	if a.TerminalMode != "closed" {
		termActive = " active"
	}
	branchLabel := a.Repo.HeadLabel()
	teammateBtn := ""
	if a.Mode == "sandbox" || a.CurrentLesson().AllowRemoteActions || len(a.Repo.Remotes) > 0 {
		teammateBtn = fmt.Sprintf(`<button class="tb-btn" data-action="simulate-push" title="Simulate a teammate pushing a commit to origin">%s<span>Simulate Push</span></button>`, iconCloud)
	}
	return fmt.Sprintf(`<span class="branch-pill" title="Current HEAD">%s<span>%s</span></span>
		%s
		<button class="tb-btn%s" data-action="term-toggle" title="Toggle Terminal (Ctrl+&#96;)">%s<span>Terminal</span></button>
		<button class="tb-icon-btn" data-action="reset-lesson" title="Reset Repository">%s</button>
		<button class="tb-btn" data-action="open-palette" title="Command Reference (⌘K)">%s<span>⌘K</span></button>
		<button class="tb-icon-btn" data-action="toggle-theme" title="Switch to %s Appearance">%s</button>`,
		iconBranch, html.EscapeString(branchLabel),
		teammateBtn,
		termActive, iconTerminal,
		iconReset,
		iconSearch,
		themeLabel, themeIcon,
	)
}

// RenderTopbar renders the frosted macOS Sequoia unified toolbar.
func RenderTopbar(a *App) string {
	currActive := ""
	repoActive := ""
	if a.Mode == "curriculum" {
		currActive = " active"
	} else {
		repoActive = " active"
	}
	return fmt.Sprintf(`<div id="tb-left" class="tb-left">%s</div>
	<div id="tb-center" class="tb-center">
		<div id="mode-segmented" class="segmented-control" role="tablist">
			<span class="seg-thumb" aria-hidden="true"></span>
			<button class="seg-btn%s" data-action="mode-curriculum">Curriculum</button>
			<button class="seg-btn%s" data-action="mode-sandbox">Repositories</button>
		</div>
	</div>
	<div id="tb-right" class="tb-right">%s</div>`,
		RenderTopbarLeft(a),
		currActive, repoActive,
		RenderTopbarRight(a),
	)
}

// RenderSidebar renders chapters/lessons in curriculum mode or fake practice repositories in Repositories mode.
func RenderSidebar(a *App) string {
	var sb strings.Builder
	if a.Mode == "sandbox" {
		sb.WriteString(`<div class="sidebar-header"><span class="sidebar-title">Practice Repositories</span></div>`)
		sb.WriteString(`<div class="sidebar-list">`)
		for _, p := range a.Presets {
			active := ""
			if a.CurrentPresetID == p.ID {
				active = " active"
			}
			fmt.Fprintf(&sb, `<button class="preset-item%s" data-action="load-preset" data-preset="%s">
				<div class="preset-top-row">
					<span class="preset-icon">%s</span>
					<span class="preset-name">%s</span>
				</div>
				<div class="preset-cat">%s</div>
			</button>`, active, html.EscapeString(p.ID), iconFolder, html.EscapeString(p.Name), html.EscapeString(p.Category))
		}
		sb.WriteString(`</div>`)
		return sb.String()
	}

	fmt.Fprintf(&sb, `<div class="sidebar-header">
		<span class="sidebar-title">Curriculum</span>
		<div class="search-field-wrap">
			<span class="search-field-icon">%s</span>
			<input id="sidebar-search" class="sidebar-search" type="search" value="%s" placeholder="Filter lessons..." data-action="sidebar-search" />
		</div>
	</div>`, iconSearch, html.EscapeString(a.SidebarQuery))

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
				check = `<span class="lesson-check">` + iconCheckCircle + `</span>`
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

// RenderLessonAndStatusPane renders the lesson/repository card and live Working Tree & Staging Inspector.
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
			icon := iconCircle
			if passed {
				cls += " done"
				icon = iconCheckCircle
			}
			fmt.Fprintf(&sb, `<div class="%s"><span class="obj-icon">%s</span><span>%s</span></div>`,
				cls, icon, html.EscapeString(obj.Description))
		}
		sb.WriteString(`</div>`)

		if allPassed {
			nextBtn := ""
			if a.CurrentLessonIdx+1 < len(a.Lessons) {
				nextBtn = `<button class="btn-primary" data-action="next-lesson">Next Lesson</button>`
			} else {
				nextBtn = `<span class="badge-gold">All 20 Mastered</span>`
			}
			fmt.Fprintf(&sb, `<div class="congrats-banner">
				<div><strong>Completed.</strong> All objectives verified.</div>
				%s
			</div>`, nextBtn)
		}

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
		p := a.CurrentPreset()
		var challengesHTML strings.Builder
		for _, ch := range p.Challenges {
			fmt.Fprintf(&challengesHTML, `<li class="challenge-item">%s</li>`, html.EscapeString(ch))
		}
		fmt.Fprintf(&sb, `<div class="card lesson-card">
			<div class="lesson-eyebrow">%s</div>
			<h1 class="lesson-title">%s</h1>
			<p class="lesson-subtitle">%s</p>
			<div class="repo-meta-grid">
				<div class="repo-meta-item"><span class="meta-k">Commits</span><span class="meta-v">%d</span></div>
				<div class="repo-meta-item"><span class="meta-k">Branches</span><span class="meta-v">%d</span></div>
				<div class="repo-meta-item"><span class="meta-k">Files</span><span class="meta-v">%d</span></div>
			</div>
			<div class="repo-remote-line"><code>%s</code></div>
			<div class="objectives-section">
				<div class="section-label">Practice Scenarios</div>
				<ul class="challenge-list">%s</ul>
			</div>
			<div class="lesson-actions">
				<button class="btn-ghost" data-action="simulate-push">%s<span>Simulate Push</span></button>
				<button class="btn-ghost" data-action="reset-lesson">%s<span>Reset Repo</span></button>
			</div>
		</div>`,
			html.EscapeString(p.Category),
			html.EscapeString(p.Name),
			html.EscapeString(p.Description),
			len(a.Repo.Commits),
			len(a.Repo.Branches),
			len(a.Repo.WorkingTree),
			html.EscapeString(p.RemoteURL),
			challengesHTML.String(),
			iconCloud,
			iconReset,
		)
	}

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
		sb.WriteString(`<div class="status-clean">Working tree clean</div>`)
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

// RenderCanvasStatus renders the right-side conflict/bisect pills in the workspace canvas header.
func RenderCanvasStatus(a *App) string {
	if a.Repo.Bisect != nil && a.Repo.Bisect.Active {
		return fmt.Sprintf(`<span class="bisect-pill">Bisect Active (%s)</span>`, html.EscapeString(a.Repo.Bisect.Current))
	} else if a.Repo.MergeHead != "" {
		return `<span class="conflict-pill">Merge in Progress</span>`
	}
	return ""
}

// RenderFilesConflictBadge returns the conflict counter badge for the Files tab.
func RenderFilesConflictBadge(a *App) string {
	if len(a.Repo.Conflicts) > 0 {
		return fmt.Sprintf(` <span class="tab-alert">%d</span>`, len(a.Repo.Conflicts))
	}
	return ""
}

// RenderWorkspaceBody renders the active tab body inside #canvas-body.
func RenderWorkspaceBody(a *App) string {
	switch a.ActiveTab {
	case "graph":
		return renderGraphTab(a)
	case "files":
		return renderFileEditorTab(a)
	case "diff":
		return renderDiffTab(a)
	case "remote":
		return renderRemoteTab(a)
	case "reflog":
		return renderReflogTab(a)
	default:
		return renderGraphTab(a)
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
	tabHTML.WriteString(`<div class="canvas-header"><div id="canvas-segmented" class="segmented-control"><span class="seg-thumb" aria-hidden="true"></span>`)
	for _, t := range tabs {
		act := ""
		if a.ActiveTab == t.id {
			act = " active"
		}
		badge := ""
		if t.id == "files" {
			badge = `<span id="files-conflict-badge">` + RenderFilesConflictBadge(a) + `</span>`
		}
		fmt.Fprintf(&tabHTML, `<button class="seg-btn%s" data-action="switch-tab" data-tab="%s">%s%s</button>`,
			act, t.id, html.EscapeString(t.label), badge)
	}
	tabHTML.WriteString(`</div><div id="canvas-status-pills">`)
	tabHTML.WriteString(RenderCanvasStatus(a))
	tabHTML.WriteString(`</div></div>`)

	return tabHTML.String() + `<div id="canvas-body" class="canvas-body">` + RenderWorkspaceBody(a) + `</div>`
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
			<div class="inspector-meta">Snapshot (%d files):</div>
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
		fmt.Fprintf(&listHTML, `<button class="editor-file-btn%s" data-action="open-file" data-file="%s"><span class="editor-file-name">%s%s</span>%s</button>`,
			act, html.EscapeString(f), iconFile, html.EscapeString(f), conf)
	}

	content := ""
	if a.SelectedFile != "" {
		content = a.Repo.WorkingTree[a.SelectedFile]
	}

	conflictBar := ""
	if a.SelectedFile != "" && (a.Repo.Conflicts[a.SelectedFile] || strings.Contains(content, "<<<<<<< ")) {
		conflictBar = fmt.Sprintf(`<div class="conflict-toolbar">
			<span class="conflict-label">%s<span>Conflict markers in <strong>%s</strong></span></span>
			<div class="conflict-btns">
				<button class="btn-mini" data-action="resolve-conflict" data-choice="ours">Accept Ours</button>
				<button class="btn-mini" data-action="resolve-conflict" data-choice="theirs">Accept Theirs</button>
				<button class="btn-mini" data-action="resolve-conflict" data-choice="both">Accept Both</button>
			</div>
		</div>`, iconAlert, html.EscapeString(a.SelectedFile))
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
					<button class="btn-mini" data-action="save-file">Save</button>
					<button class="btn-mini" data-action="save-and-stage">Save &amp; Stage</button>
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
	if a.DiffMode == "staged" {
		stageAct = " active"
	} else {
		workAct = " active"
	}
	return fmt.Sprintf(`<div class="diff-toolbar">
		<div id="diff-segmented" class="segmented-control">
			<span class="seg-thumb" aria-hidden="true"></span>
			<button class="seg-btn%s" data-action="diff-mode" data-mode="working">Unstaged (Working vs Index)</button>
			<button class="seg-btn%s" data-action="diff-mode" data-mode="staged">Staged (Index vs HEAD)</button>
		</div>
	</div><div id="diff-content-body" class="diff-content-body">%s</div>`, workAct, stageAct, RenderDiffBody(a))
}

// RenderDiffBody renders the diff cards or empty state for the active DiffMode.
func RenderDiffBody(a *App) string {
	var oldTree, newTree map[string]string
	if a.DiffMode == "staged" {
		oldTree = a.Repo.HeadTree()
		newTree = a.Repo.Index
	} else {
		oldTree = a.Repo.Index
		newTree = a.Repo.WorkingTree
	}

	diffs := git.ComputeTreeDiff(oldTree, newTree)
	var sb strings.Builder
	if len(diffs) == 0 {
		fmt.Fprintf(&sb, `<div class="empty-state"><div class="empty-icon">%s</div><div class="empty-title">No Differences</div><div class="empty-subtitle">Edit a file in Files or stage changes to inspect line-by-line diffs.</div></div>`, iconDiff)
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
			<button class="btn-mini" data-action="simulate-push">Simulate Push</button>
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

	sb.WriteString(`<div class="subcard"><div class="section-label">HEAD Reflog</div>`)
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
		cmds = []string{"git status", "git log --oneline --all", "git branch", "git reflog"}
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
					<span class="modal-title">Command Reference</span>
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
		fmt.Fprintf(&sb, `<div class="toast-pill" role="status" aria-live="polite"><span>%s</span><button class="toast-close" data-action="dismiss-toast" title="Dismiss">%s</button></div>`,
			html.EscapeString(a.Toast), iconClose)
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
