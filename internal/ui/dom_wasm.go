//go:build js && wasm

package ui

import (
	"encoding/json"
	"fmt"
	"html"
	"strconv"
	"strings"
	"syscall/js"
)

const (
	storageCompletedKey    = "learngit_completed_v1"
	storageThemeKey        = "learngit_theme_v1"
	storageTermHeightKey   = "learngit_term_height_v1"
	storageSidebarWidthKey = "learngit_sidebar_width_v1"
	storageLessonWidthKey  = "learngit_lesson_width_v1"
)

// Mount binds the App to the browser DOM and registers event listeners.
func Mount(app *App) {
	doc := js.Global().Get("document")
	root := doc.Call("getElementById", "app")
	if root.IsNull() || root.IsUndefined() {
		return
	}

	app.loadPersistedState()
	root.Set("innerHTML", RenderShell(app))
	app.syncDocumentTheme()
	app.syncSegmentedThumbs()
	app.focusTerminal()

	// Re-align segmented control pills on window resize and sidebar width transition
	resizeFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		app.syncSegmentedThumbs()
		return nil
	})
	js.Global().Call("addEventListener", "resize", resizeFn)
	if sb := doc.Call("getElementById", "sidebar"); !sb.IsNull() {
		sb.Call("addEventListener", "transitionend", resizeFn)
	}

	// Delegated click handler
	clickFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		target := ev.Get("target")
		if target.IsNull() || target.IsUndefined() {
			return nil
		}
		stopEl := target.Call("closest", `[data-stop="true"]`)
		el := target.Call("closest", "[data-action]")
		if el.IsNull() || el.IsUndefined() {
			return nil
		}
		if !stopEl.IsNull() && !stopEl.Call("contains", el).Bool() {
			return nil
		}
		app.handleAction(el, ev)
		return nil
	})
	root.Call("addEventListener", "click", clickFn)

	// Delegated input handler
	inputFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		target := ev.Get("target")
		id := target.Get("id").String()
		val := target.Get("value").String()
		switch id {
		case "sidebar-search":
			app.SidebarQuery = val
			pos := target.Get("selectionStart").Int()
			app.refreshSidebar()
			if el := doc.Call("getElementById", "sidebar-search"); !el.IsNull() {
				el.Call("focus")
				el.Call("setSelectionRange", pos, pos)
			}
		case "palette-search":
			app.PaletteQuery = val
			pos := target.Get("selectionStart").Int()
			app.refreshModals()
			if el := doc.Call("getElementById", "palette-search"); !el.IsNull() {
				el.Call("focus")
				el.Call("setSelectionRange", pos, pos)
			}
		}
		// Interactive rebase inputs
		if !target.Call("hasAttribute", "data-rebase-msg").IsNull() && target.Call("hasAttribute", "data-rebase-msg").Bool() {
			idx, err := strconv.Atoi(target.Call("getAttribute", "data-rebase-msg").String())
			if err == nil && app.RebaseModal != nil && idx >= 0 && idx < len(app.RebaseModal.Steps) {
				app.RebaseModal.Steps[idx].Message = val
			}
		}
		return nil
	})
	root.Call("addEventListener", "input", inputFn)

	// Delegated change handler (select elements in rebase modal)
	changeFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		target := args[0].Get("target")
		if target.Call("hasAttribute", "data-rebase-action").Bool() {
			idx, err := strconv.Atoi(target.Call("getAttribute", "data-rebase-action").String())
			if err == nil && app.RebaseModal != nil && idx >= 0 && idx < len(app.RebaseModal.Steps) {
				app.RebaseModal.Steps[idx].Action = target.Get("value").String()
			}
		}
		return nil
	})
	root.Call("addEventListener", "change", changeFn)

	// Terminal keydown handler (Enter, Up/Down history, Tab autocomplete)
	keydownFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		target := ev.Get("target")
		key := ev.Get("key").String()
		if target.Get("id").String() != "terminal-input" {
			return nil
		}
		switch key {
		case "Enter":
			ev.Call("preventDefault")
			cmd := target.Get("value").String()
			target.Set("value", "")
			app.RunCommand(cmd)
			app.savePersistedState()
			app.refreshAllPanels()
			app.scrollTerminalBottom()
			app.focusTerminal()
		case "ArrowUp":
			ev.Call("preventDefault")
			if len(app.CmdHistory) == 0 {
				return nil
			}
			if app.HistoryIdx > 0 {
				app.HistoryIdx--
			}
			target.Set("value", app.CmdHistory[app.HistoryIdx])
		case "ArrowDown":
			ev.Call("preventDefault")
			if app.HistoryIdx < len(app.CmdHistory)-1 {
				app.HistoryIdx++
				target.Set("value", app.CmdHistory[app.HistoryIdx])
			} else {
				app.HistoryIdx = len(app.CmdHistory)
				target.Set("value", "")
			}
		case "Tab":
			ev.Call("preventDefault")
			cur := target.Get("value").String()
			cands := app.Repo.Autocomplete(cur)
			if len(cands) == 1 {
				fields := strings.Fields(cur)
				if strings.HasSuffix(cur, " ") || len(fields) == 0 {
					target.Set("value", cur+cands[0]+" ")
				} else {
					fields[len(fields)-1] = cands[0]
					target.Set("value", strings.Join(fields, " ")+" ")
				}
				app.AutocompleteHint = ""
			} else if len(cands) > 1 {
				limit := len(cands)
				if limit > 8 {
					limit = 8
				}
				app.AutocompleteHint = "Suggestions: " + strings.Join(cands[:limit], "  ")
			} else {
				app.AutocompleteHint = ""
			}
			app.refreshAutocomplete()
		}
		return nil
	})
	root.Call("addEventListener", "keydown", keydownFn)

	// Global keyboard shortcuts (Cmd/Ctrl+K, Ctrl+`, Escape)
	globalKeyFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		key := ev.Get("key").String()
		meta := ev.Get("metaKey").Bool() || ev.Get("ctrlKey").Bool()
		if meta && (key == "k" || key == "K") {
			ev.Call("preventDefault")
			app.PaletteOpen = !app.PaletteOpen
			app.PaletteQuery = ""
			app.refreshModals()
			if app.PaletteOpen {
				if el := doc.Call("getElementById", "palette-search"); !el.IsNull() {
					el.Call("focus")
				}
			} else {
				app.focusTerminal()
			}
		} else if ev.Get("ctrlKey").Bool() && key == "`" {
			ev.Call("preventDefault")
			app.SetTerminalMode("toggle")
			app.syncTerminalLayout()
			if app.TerminalMode != "closed" {
				app.focusTerminal()
			}
		} else if key == "Escape" {
			if app.PaletteOpen || app.RebaseModal != nil {
				app.PaletteOpen = false
				app.RebaseModal = nil
				app.refreshModals()
				app.focusTerminal()
			}
		}
		return nil
	})
	doc.Call("addEventListener", "keydown", globalKeyFn)

	// Multi-pane drag-to-resize (terminal height, sidebar width, article/lesson pane width)
	dragKind := "" // "terminal" | "sidebar" | "lesson"
	startX := 0.0
	startY := 0.0
	startSize := 0

	pointerDownFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		ev := args[0]
		target := ev.Get("target")
		if target.IsNull() || target.IsUndefined() {
			return nil
		}
		if resizer := target.Call("closest", "#terminal-resizer"); !resizer.IsNull() && !resizer.IsUndefined() && app.TerminalMode == "split" {
			termPane := doc.Call("getElementById", "terminal-pane")
			if termPane.IsNull() {
				return nil
			}
			ev.Call("preventDefault")
			dragKind = "terminal"
			startY = ev.Get("clientY").Float()
			startSize = termPane.Get("offsetHeight").Int()
			resizer.Get("classList").Call("add", "dragging")
			doc.Get("body").Get("classList").Call("add", "resizing-row")
			return nil
		}
		if resizer := target.Call("closest", "#sidebar-resizer"); !resizer.IsNull() && !resizer.IsUndefined() && app.SidebarOpen {
			sb := doc.Call("getElementById", "sidebar")
			if sb.IsNull() {
				return nil
			}
			ev.Call("preventDefault")
			dragKind = "sidebar"
			startX = ev.Get("clientX").Float()
			startSize = sb.Get("offsetWidth").Int()
			resizer.Get("classList").Call("add", "dragging")
			doc.Get("body").Get("classList").Call("add", "resizing-col")
			return nil
		}
		if resizer := target.Call("closest", "#lesson-resizer"); !resizer.IsNull() && !resizer.IsUndefined() {
			lp := doc.Call("getElementById", "lesson-pane")
			if lp.IsNull() {
				return nil
			}
			ev.Call("preventDefault")
			dragKind = "lesson"
			startX = ev.Get("clientX").Float()
			startSize = lp.Get("offsetWidth").Int()
			resizer.Get("classList").Call("add", "dragging")
			doc.Get("body").Get("classList").Call("add", "resizing-col")
			return nil
		}
		return nil
	})
	root.Call("addEventListener", "pointerdown", pointerDownFn)

	pointerMoveFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if dragKind == "" {
			return nil
		}
		ev := args[0]
		switch dragKind {
		case "terminal":
			dy := int(startY - ev.Get("clientY").Float())
			newH := app.ClampTerminalHeight(startSize + dy)
			col := doc.Call("getElementById", "workspace-column")
			if !col.IsNull() {
				maxAllowed := col.Get("clientHeight").Int() - 170
				if maxAllowed >= 160 && newH > maxAllowed {
					newH = maxAllowed
				}
			}
			app.TerminalHeight = newH
			if termPane := doc.Call("getElementById", "terminal-pane"); !termPane.IsNull() {
				termPane.Get("style").Set("height", fmt.Sprintf("%dpx", newH))
			}
		case "sidebar":
			dx := int(ev.Get("clientX").Float() - startX)
			newW := app.ClampSidebarWidth(startSize + dx)
			layout := doc.Call("querySelector", ".main-layout")
			if !layout.IsNull() {
				maxAllowed := layout.Get("clientWidth").Int() - app.LessonWidth - 320
				if maxAllowed >= 170 && newW > maxAllowed {
					newW = maxAllowed
				}
			}
			app.SidebarWidth = newW
			if sb := doc.Call("getElementById", "sidebar"); !sb.IsNull() {
				sb.Get("style").Set("width", fmt.Sprintf("%dpx", newW))
			}
			app.syncSegmentedThumbs()
		case "lesson":
			dx := int(ev.Get("clientX").Float() - startX)
			newW := app.ClampLessonWidth(startSize + dx)
			layout := doc.Call("querySelector", ".main-layout")
			if !layout.IsNull() {
				sbW := 0
				if app.SidebarOpen {
					sbW = app.SidebarWidth
				}
				maxAllowed := layout.Get("clientWidth").Int() - sbW - 320
				if maxAllowed >= 240 && newW > maxAllowed {
					newW = maxAllowed
				}
			}
			app.LessonWidth = newW
			if lp := doc.Call("getElementById", "lesson-pane"); !lp.IsNull() {
				lp.Get("style").Set("width", fmt.Sprintf("%dpx", newW))
			}
			app.syncSegmentedThumbs()
		}
		return nil
	})
	doc.Call("addEventListener", "pointermove", pointerMoveFn)

	pointerUpFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if dragKind == "" {
			return nil
		}
		dragKind = ""
		for _, id := range []string{"terminal-resizer", "sidebar-resizer", "lesson-resizer"} {
			if r := doc.Call("getElementById", id); !r.IsNull() {
				r.Get("classList").Call("remove", "dragging")
			}
		}
		doc.Get("body").Get("classList").Call("remove", "resizing-row", "resizing-col")
		app.savePersistedState()
		app.syncSegmentedThumbs()
		return nil
	})
	doc.Call("addEventListener", "pointerup", pointerUpFn)
}

func (a *App) handleAction(el js.Value, ev js.Value) {
	action := el.Call("getAttribute", "data-action").String()
	doc := js.Global().Get("document")
	a.Toast = ""

	switch action {
	case "toggle-sidebar":
		a.SidebarOpen = !a.SidebarOpen
		sb := doc.Call("getElementById", "sidebar")
		res := doc.Call("getElementById", "sidebar-resizer")
		if !sb.IsNull() {
			if a.SidebarOpen {
				sb.Get("classList").Call("remove", "collapsed")
				sb.Get("style").Set("width", fmt.Sprintf("%dpx", a.ClampSidebarWidth(a.SidebarWidth)))
				if !res.IsNull() {
					res.Get("classList").Call("remove", "hidden")
				}
			} else {
				sb.Get("classList").Call("add", "collapsed")
				sb.Get("style").Set("width", "0px")
				if !res.IsNull() {
					res.Get("classList").Call("add", "hidden")
				}
			}
		}
		a.syncSegmentedThumbs()
		return

	case "toggle-theme":
		if a.Theme == "light" {
			a.Theme = "dark"
		} else {
			a.Theme = "light"
		}
		a.savePersistedState()
		a.syncDocumentTheme()
		a.refreshTopbar()
		return

	case "mode-curriculum":
		a.LoadLesson(a.CurrentLessonIdx)
		a.refreshAllPanels()
		a.focusTerminal()
		return

	case "mode-sandbox":
		a.LoadSandboxPreset(a.CurrentPresetID)
		a.refreshAllPanels()
		a.focusTerminal()
		return

	case "select-lesson":
		idx, err := strconv.Atoi(el.Call("getAttribute", "data-idx").String())
		if err == nil {
			a.LoadLesson(idx)
			a.refreshAllPanels()
			a.focusTerminal()
		}
		return

	case "load-preset":
		preset := el.Call("getAttribute", "data-preset").String()
		a.LoadSandboxPreset(preset)
		a.refreshAllPanels()
		a.focusTerminal()
		return

	case "next-lesson":
		if a.CurrentLessonIdx+1 < len(a.Lessons) {
			a.LoadLesson(a.CurrentLessonIdx + 1)
			a.refreshAllPanels()
			a.focusTerminal()
		}
		return

	case "reset-lesson":
		if a.Mode == "curriculum" {
			a.LoadLesson(a.CurrentLessonIdx)
		} else {
			a.LoadSandboxPreset(a.CurrentPresetID)
		}
		a.refreshAllPanels()
		a.focusTerminal()
		return

	case "reveal-hint":
		l := a.CurrentLesson()
		if a.HintsRevealed < len(l.Hints) {
			a.HintsRevealed++
		}
		a.refreshLessonPane()
		return

	case "toggle-solution":
		a.ShowSolution = !a.ShowSolution
		a.refreshLessonPane()
		return

	case "switch-tab":
		a.ActiveTab = el.Call("getAttribute", "data-tab").String()
		a.refreshWorkspaceBody()
		return

	case "diff-mode":
		a.DiffMode = el.Call("getAttribute", "data-mode").String()
		a.refreshDiffBody()
		return

	case "select-commit":
		a.SelectedCommitID = el.Call("getAttribute", "data-commit").String()
		a.refreshWorkspace()
		return

	case "open-file":
		a.SelectedFile = el.Call("getAttribute", "data-file").String()
		a.ActiveTab = "files"
		a.refreshWorkspace()
		return

	case "stage-file":
		file := el.Call("getAttribute", "data-file").String()
		a.RunCommand("git add " + quoteIfNeeded(file))
		a.savePersistedState()
		a.refreshAllPanels()
		a.scrollTerminalBottom()
		return

	case "unstage-file":
		file := el.Call("getAttribute", "data-file").String()
		a.RunCommand("git restore --staged " + quoteIfNeeded(file))
		a.savePersistedState()
		a.refreshAllPanels()
		a.scrollTerminalBottom()
		return

	case "create-file":
		inp := doc.Call("getElementById", "new-file-input")
		if !inp.IsNull() {
			name := strings.TrimSpace(inp.Get("value").String())
			if name != "" {
				if _, exists := a.Repo.WorkingTree[name]; !exists {
					a.Repo.WorkingTree[name] = ""
				}
				a.SelectedFile = name
				a.ActiveTab = "files"
				a.refreshAllPanels()
			}
		}
		return

	case "save-file", "save-and-stage":
		ta := doc.Call("getElementById", "file-editor-textarea")
		if !ta.IsNull() && a.SelectedFile != "" {
			a.SaveFileContent(a.SelectedFile, ta.Get("value").String())
			if action == "save-and-stage" {
				a.RunCommand("git add " + quoteIfNeeded(a.SelectedFile))
			}
			a.savePersistedState()
			a.refreshAllPanels()
		}
		return

	case "resolve-conflict":
		choice := el.Call("getAttribute", "data-choice").String()
		if a.SelectedFile != "" {
			a.ResolveConflictInFile(a.SelectedFile, choice)
			a.refreshAllPanels()
		}
		return

	case "simulate-push":
		a.SimulateTeammatePush()
		a.refreshAllPanels()
		a.scrollTerminalBottom()
		return

	case "run-terminal":
		inp := doc.Call("getElementById", "terminal-input")
		if !inp.IsNull() {
			cmd := inp.Get("value").String()
			inp.Set("value", "")
			a.RunCommand(cmd)
			a.savePersistedState()
			a.refreshAllPanels()
			a.scrollTerminalBottom()
			a.focusTerminal()
		}
		return

	case "run-cmd":
		cmd := el.Call("getAttribute", "data-cmd").String()
		a.RunCommand(cmd)
		a.savePersistedState()
		a.refreshAllPanels()
		a.scrollTerminalBottom()
		a.focusTerminal()
		return

	case "fill-cmd":
		cmd := el.Call("getAttribute", "data-cmd").String()
		inp := doc.Call("getElementById", "terminal-input")
		if !inp.IsNull() {
			inp.Set("value", cmd)
			inp.Call("focus")
		}
		return

	case "open-palette":
		a.PaletteOpen = true
		a.PaletteQuery = ""
		a.refreshModals()
		if inp := doc.Call("getElementById", "palette-search"); !inp.IsNull() {
			inp.Call("focus")
		}
		return

	case "close-palette":
		a.PaletteOpen = false
		a.refreshModals()
		a.focusTerminal()
		return

	case "try-palette-cmd":
		cmd := el.Call("getAttribute", "data-cmd").String()
		a.PaletteOpen = false
		a.refreshModals()
		inp := doc.Call("getElementById", "terminal-input")
		if !inp.IsNull() {
			inp.Set("value", cmd)
			inp.Call("focus")
		}
		return

	case "cancel-rebase":
		a.RebaseModal = nil
		a.refreshModals()
		a.focusTerminal()
		return

	case "apply-rebase":
		a.ApplyRebaseModal()
		a.savePersistedState()
		a.refreshAllPanels()
		a.scrollTerminalBottom()
		a.focusTerminal()
		return

	case "term-close":
		a.SetTerminalMode("closed")
		a.syncTerminalLayout()
		return

	case "term-half":
		a.SetTerminalMode("half")
		a.syncTerminalLayout()
		a.focusTerminal()
		return

	case "term-full":
		a.SetTerminalMode("full")
		a.syncTerminalLayout()
		a.focusTerminal()
		return

	case "term-toggle":
		a.SetTerminalMode("toggle")
		a.syncTerminalLayout()
		if a.TerminalMode != "closed" {
			a.focusTerminal()
		}
		return

	case "term-clear":
		a.TerminalLines = nil
		a.refreshTerminal()
		a.focusTerminal()
		return

	case "dismiss-toast":
		a.Toast = ""
		a.ToastSeq++
		a.refreshModals()
		return
	}
}

func quoteIfNeeded(s string) string {
	if strings.ContainsAny(s, " \t") {
		return `"` + s + `"`
	}
	return s
}

func (a *App) syncDocumentTheme() {
	doc := js.Global().Get("document")
	shell := doc.Call("querySelector", ".macos-shell")
	if !shell.IsNull() {
		shell.Call("setAttribute", "data-theme", a.Theme)
	}
	doc.Get("documentElement").Call("setAttribute", "data-theme", a.Theme)
}

func (a *App) refreshAllPanels() {
	a.refreshTopbar()
	a.refreshSidebar()
	a.refreshLessonPane()
	a.refreshWorkspace()
	a.refreshTerminal()
	a.refreshModals()
}

func (a *App) refreshTopbar() {
	setHTML("tb-left", RenderTopbarLeft(a))
	setHTML("tb-right", RenderTopbarRight(a))
	doc := js.Global().Get("document")
	currBtn := doc.Call("querySelector", `#mode-segmented [data-action="mode-curriculum"]`)
	repoBtn := doc.Call("querySelector", `#mode-segmented [data-action="mode-sandbox"]`)
	if !currBtn.IsNull() && !repoBtn.IsNull() {
		if a.Mode == "curriculum" {
			currBtn.Get("classList").Call("add", "active")
			repoBtn.Get("classList").Call("remove", "active")
		} else {
			currBtn.Get("classList").Call("remove", "active")
			repoBtn.Get("classList").Call("add", "active")
		}
	}
	a.syncSegmentedThumbs()
}

func (a *App) refreshSidebar() {
	setHTML("sidebar", RenderSidebar(a))
}

func (a *App) refreshLessonPane() {
	setHTML("lesson-pane", RenderLessonAndStatusPane(a))
}

func (a *App) refreshWorkspace() {
	a.refreshWorkspaceBody()
}

func (a *App) refreshWorkspaceBody() {
	doc := js.Global().Get("document")
	btns := doc.Call("querySelectorAll", "#canvas-segmented .seg-btn")
	for i := 0; i < btns.Length(); i++ {
		btn := btns.Index(i)
		if btn.Call("getAttribute", "data-tab").String() == a.ActiveTab {
			btn.Get("classList").Call("add", "active")
		} else {
			btn.Get("classList").Call("remove", "active")
		}
	}
	setHTML("files-conflict-badge", RenderFilesConflictBadge(a))
	setHTML("canvas-status-pills", RenderCanvasStatus(a))
	setHTML("canvas-body", RenderWorkspaceBody(a))
	a.syncSegmentedThumbs()
}

func (a *App) refreshDiffBody() {
	doc := js.Global().Get("document")
	btns := doc.Call("querySelectorAll", "#diff-segmented .seg-btn")
	for i := 0; i < btns.Length(); i++ {
		btn := btns.Index(i)
		if btn.Call("getAttribute", "data-mode").String() == a.DiffMode {
			btn.Get("classList").Call("add", "active")
		} else {
			btn.Get("classList").Call("remove", "active")
		}
	}
	setHTML("diff-content-body", RenderDiffBody(a))
	a.syncSegmentedThumbs()
}

func (a *App) syncSegmentedThumbs() {
	doc := js.Global().Get("document")
	ctrls := doc.Call("querySelectorAll", ".segmented-control")
	for i := 0; i < ctrls.Length(); i++ {
		ctrl := ctrls.Index(i)
		thumb := ctrl.Call("querySelector", ".seg-thumb")
		active := ctrl.Call("querySelector", ".seg-btn.active")
		if thumb.IsNull() || active.IsNull() {
			continue
		}
		w := active.Get("offsetWidth").Int()
		x := active.Get("offsetLeft").Int()
		if w <= 0 {
			continue
		}
		st := thumb.Get("style")
		st.Set("transform", fmt.Sprintf("translateX(%dpx)", x))
		st.Set("width", fmt.Sprintf("%dpx", w))
		st.Set("opacity", "1")
	}
}

func (a *App) refreshTerminal() {
	setHTML("terminal-quick-chips", RenderQuickChips(a))
	setHTML("terminal-scrollback", RenderTerminalScrollback(a))
	setHTML("terminal-prompt", html.EscapeString(a.PromptPrefix()+" $"))
	a.refreshAutocomplete()
}

func (a *App) refreshAutocomplete() {
	setHTML("terminal-autocomplete", html.EscapeString(a.AutocompleteHint))
}

func (a *App) refreshModals() {
	setHTML("modals-root", RenderModals(a))
	if a.Toast != "" {
		a.ToastSeq++
		seq := a.ToastSeq
		var cb js.Func
		cb = js.FuncOf(func(this js.Value, args []js.Value) any {
			defer cb.Release()
			if a.ToastSeq == seq && a.Toast != "" {
				a.Toast = ""
				setHTML("modals-root", RenderModals(a))
			}
			return nil
		})
		js.Global().Call("setTimeout", cb, 4000)
	}
}

func setHTML(id, content string) {
	el := js.Global().Get("document").Call("getElementById", id)
	if !el.IsNull() && !el.IsUndefined() {
		el.Set("innerHTML", content)
	}
}

func (a *App) focusTerminal() {
	el := js.Global().Get("document").Call("getElementById", "terminal-input")
	if !el.IsNull() && !el.IsUndefined() {
		el.Call("focus")
	}
}

func (a *App) scrollTerminalBottom() {
	el := js.Global().Get("document").Call("getElementById", "terminal-scrollback")
	if !el.IsNull() && !el.IsUndefined() {
		el.Set("scrollTop", el.Get("scrollHeight"))
	}
}

func (a *App) syncTerminalLayout() {
	doc := js.Global().Get("document")
	if shell := doc.Call("getElementById", "macos-shell"); !shell.IsNull() {
		if a.TerminalMode == "full" {
			shell.Get("classList").Call("add", "terminal-fullscreen")
		} else {
			shell.Get("classList").Call("remove", "terminal-fullscreen")
		}
	}
	if resizer := doc.Call("getElementById", "terminal-resizer"); !resizer.IsNull() {
		if a.TerminalMode == "split" {
			resizer.Get("classList").Call("remove", "hidden")
		} else {
			resizer.Get("classList").Call("add", "hidden")
		}
	}
	if termPane := doc.Call("getElementById", "terminal-pane"); !termPane.IsNull() {
		termPane.Set("className", terminalPaneClass(a))
		if a.TerminalMode == "split" {
			termPane.Get("style").Set("height", fmt.Sprintf("%dpx", a.ClampTerminalHeight(a.TerminalHeight)))
		} else {
			termPane.Get("style").Set("height", "")
		}
	}
	if reopen := doc.Call("getElementById", "terminal-reopen-wrap"); !reopen.IsNull() {
		if a.TerminalMode == "closed" {
			reopen.Get("classList").Call("remove", "hidden")
		} else {
			reopen.Get("classList").Call("add", "hidden")
		}
	}
	setHTML("terminal-win-controls", RenderTerminalControls(a))
	a.refreshTopbar()
}

func (a *App) loadPersistedState() {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return
	}
	t := ls.Call("getItem", storageThemeKey)
	if !t.IsNull() && (t.String() == "light" || t.String() == "dark") {
		a.Theme = t.String()
	}
	th := ls.Call("getItem", storageTermHeightKey)
	if !th.IsNull() && th.String() != "" {
		if h, err := strconv.Atoi(th.String()); err == nil {
			a.TerminalHeight = a.ClampTerminalHeight(h)
		}
	}
	sw := ls.Call("getItem", storageSidebarWidthKey)
	if !sw.IsNull() && sw.String() != "" {
		if w, err := strconv.Atoi(sw.String()); err == nil {
			a.SidebarWidth = a.ClampSidebarWidth(w)
		}
	}
	lw := ls.Call("getItem", storageLessonWidthKey)
	if !lw.IsNull() && lw.String() != "" {
		if w, err := strconv.Atoi(lw.String()); err == nil {
			a.LessonWidth = a.ClampLessonWidth(w)
		}
	}
	raw := ls.Call("getItem", storageCompletedKey)
	if !raw.IsNull() && raw.String() != "" {
		var saved map[string]bool
		if err := json.Unmarshal([]byte(raw.String()), &saved); err == nil {
			a.Completed = saved
		}
	}
}

func (a *App) savePersistedState() {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return
	}
	ls.Call("setItem", storageThemeKey, a.Theme)
	ls.Call("setItem", storageTermHeightKey, strconv.Itoa(a.ClampTerminalHeight(a.TerminalHeight)))
	ls.Call("setItem", storageSidebarWidthKey, strconv.Itoa(a.ClampSidebarWidth(a.SidebarWidth)))
	ls.Call("setItem", storageLessonWidthKey, strconv.Itoa(a.ClampLessonWidth(a.LessonWidth)))
	if data, err := json.Marshal(a.Completed); err == nil {
		ls.Call("setItem", storageCompletedKey, string(data))
	}
}
