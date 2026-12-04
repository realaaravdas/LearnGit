package lessons

import (
	"strings"

	"github.com/realaaravdas/LearnGit/internal/git"
)

// Chapters returns all 6 curriculum chapters in order.
func Chapters() []Chapter {
	return []Chapter{
		{ID: "foundations", Title: "1. Foundations", Order: 1},
		{ID: "branching", Title: "2. Branching & Merging", Order: 2},
		{ID: "timetravel", Title: "3. Time Travel & Undoing", Order: 3},
		{ID: "rewriting", Title: "4. Rewriting & Precision", Order: 4},
		{ID: "remotes", Title: "5. Remotes & Collaboration", Order: 5},
		{ID: "poweruser", Title: "6. Power User", Order: 6},
	}
}

// AllLessons returns the complete 20-lesson interactive Git curriculum.
func AllLessons() []Lesson {
	return []Lesson{
		// Chapter 1: Foundations
		{
			ID:        "init-staging",
			Number:    1,
			ChapterID: "foundations",
			Title:     "Init & Staging",
			Subtitle:  "Turn a folder into a Git repository and stage your first files.",
			ConceptHTML: `<p>Every Git project starts with <code>git init</code>, which creates the hidden <code>.git</code> database inside your working directory.</p>
<p>Before saving a snapshot, you move changes from the <strong>Working Tree</strong> into the <strong>Staging Area</strong> (Index) with <code>git add</code>. Use <code>git status</code> anytime to see what is untracked, modified, or staged.</p>`,
			QuickCommands: []string{"git init", "git status", "git add README.md", "git add ."},
			InitialSetup: func(r *git.Repo) {
				r.WorkingTree["README.md"] = "# LearnGit App\n\nA Swift-inspired Git playground.\n"
				r.WorkingTree["main.go"] = "package main\n\nfunc main() {\n\tprintln(\"Hello, Git!\")\n}\n"
			},
			Objectives: []Objective{
				{
					ID:          "repo-init",
					Description: "Initialize the repository with git init",
					Check:       func(r *git.Repo) bool { return r.Initialized },
				},
				{
					ID:          "stage-all",
					Description: "Stage both README.md and main.go into the Index",
					Check: func(r *git.Repo) bool {
						_, a := r.Index["README.md"]
						_, b := r.Index["main.go"]
						return r.Initialized && a && b
					},
				},
			},
			Hints: []string{
				"Start by running `git init` to initialize the repository.",
				"Run `git add .` (or stage files individually with `git add README.md main.go`).",
			},
			Solution: []string{"git init", "git add ."},
		},
		{
			ID:        "first-commits",
			Number:    2,
			ChapterID: "foundations",
			Title:     "First Commits & Log",
			Subtitle:  "Record permanent snapshots and inspect your history.",
			ConceptHTML: `<p>A <strong>commit</strong> permanently records everything currently in the Staging Area along with a descriptive message, author, and parent pointer.</p>
<p>Create commits with <code>git commit -m "message"</code>, then inspect your history with <code>git log</code> or <code>git log --oneline</code>.</p>`,
			QuickCommands: []string{`git commit -m "Initial commit"`, "git status", "git log --oneline", "git add ."},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["README.md"] = "# LearnGit\n"
				r.WorkingTree["app.go"] = "package main\n"
				_, _ = r.Add([]string{"."})
			},
			Objectives: []Objective{
				{
					ID:          "first-commit",
					Description: "Create your first commit on main",
					Check:       func(r *git.Repo) bool { return len(r.Commits) >= 1 && r.HeadCommitID() != "" },
				},
				{
					ID:          "second-commit",
					Description: "Edit or create notes.txt, stage it, and make a second commit",
					Check:       func(r *git.Repo) bool { return len(r.Commits) >= 2 && len(r.StatusList()) == 0 },
				},
			},
			Hints: []string{
				"First commit the already-staged files: `git commit -m \"Initial commit\"`.",
				"Then create a file (e.g. `echo \"v1\" > notes.txt`), stage it (`git add notes.txt`), and commit (`git commit -m \"Add notes\"`).",
			},
			Solution: []string{
				`git commit -m "Initial commit"`,
				`echo "release notes" > notes.txt`,
				"git add notes.txt",
				`git commit -m "Add notes"`,
			},
		},
		{
			ID:        "inspecting-diffs",
			Number:    3,
			ChapterID: "foundations",
			Title:     "Inspecting Diffs",
			Subtitle:  "Compare Working Tree, Staging Area, and HEAD line-by-line.",
			ConceptHTML: `<p><code>git diff</code> shows unstaged differences between your <strong>Working Tree</strong> and the <strong>Staging Area</strong>.</p>
<p><code>git diff --staged</code> shows differences between the <strong>Staging Area</strong> and your last commit (<code>HEAD</code>). Open the <strong>Diff Viewer</strong> tab above to inspect changes visually too.</p>`,
			QuickCommands: []string{"git diff", "git add config.json", "git diff --staged", `git commit -m "Update timeout"`},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["config.json"] = "{\n  \"timeout\": 30,\n  \"retries\": 2\n}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add default config", false, false, false)
				// Unstaged modification
				r.WorkingTree["config.json"] = "{\n  \"timeout\": 60,\n  \"retries\": 3\n}\n"
			},
			Objectives: []Objective{
				{
					ID:          "stage-and-commit-diff",
					Description: "Stage the updated config.json and commit the change",
					Check: func(r *git.Repo) bool {
						return len(r.Commits) >= 2 && strings.Contains(r.HeadTree()["config.json"], `"timeout": 60`)
					},
				},
			},
			Hints: []string{
				"Inspect the change with `git diff` or the Diff Viewer tab.",
				"Run `git add config.json`, check `git diff --staged`, then commit with `git commit -m \"Increase timeout\"`.",
			},
			Solution: []string{"git diff", "git add config.json", "git diff --staged", `git commit -m "Increase timeout"`},
		},
		{
			ID:        "ignoring-removing",
			Number:    4,
			ChapterID: "foundations",
			Title:     "Ignoring & Removing Files",
			Subtitle:  "Keep build artifacts out of Git with .gitignore and clean up tracked files.",
			ConceptHTML: `<p>Create a <code>.gitignore</code> file listing patterns like <code>*.log</code> or <code>build/</code> so temporary files never clutter <code>git status</code> or get staged by <code>git add .</code>.</p>
<p>To stop tracking a file already in Git, use <code>git rm</code> (deletes it) or <code>git rm --cached</code> (untracks it while keeping it on disk).</p>`,
			QuickCommands: []string{`echo "*.log" > .gitignore`, "git rm old.txt", "git add .gitignore", `git commit -m "Ignore logs and remove old.txt"`},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "package main\n"
				r.WorkingTree["old.txt"] = "deprecated file\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial project", false, false, false)
				r.WorkingTree["server.log"] = "2026-12-03 INFO started\n"
			},
			Objectives: []Objective{
				{
					ID:          "ignore-logs",
					Description: "Ignore *.log files using .gitignore",
					Check:       func(r *git.Repo) bool { return r.IsIgnored("server.log") },
				},
				{
					ID:          "remove-old",
					Description: "Remove old.txt with git rm and commit your cleanup",
					Check: func(r *git.Repo) bool {
						head := r.HeadTree()
						_, hasOld := head["old.txt"]
						_, hasIgnore := head[".gitignore"]
						return !hasOld && hasIgnore && len(r.Commits) >= 2
					},
				},
			},
			Hints: []string{
				"Write `*.log` into `.gitignore`: `echo \"*.log\" > .gitignore` (or use the File Editor tab).",
				"Remove `old.txt` via `git rm old.txt`, stage `.gitignore` with `git add .gitignore`, and commit.",
			},
			Solution: []string{`echo "*.log" > .gitignore`, "git rm old.txt", "git add .gitignore", `git commit -m "Add gitignore and remove old.txt"`},
		},

		// Chapter 2: Branching & Merging
		{
			ID:        "branches-switching",
			Number:    5,
			ChapterID: "branching",
			Title:     "Branches & Switching",
			Subtitle:  "Work in parallel on an isolated feature branch.",
			ConceptHTML: `<p>In Git, a <strong>branch</strong> is simply a lightweight movable pointer to a commit. Creating branches lets you build features without disturbing <code>main</code>.</p>
<p>Use <code>git switch -c &lt;name&gt;</code> (or <code>git checkout -b &lt;name&gt;</code>) to create and switch to a branch in one command.</p>`,
			QuickCommands: []string{"git switch -c feature/auth", "git branch", `echo "func Auth() {}" > auth.go`, "git add auth.go", `git commit -m "Add auth stub"`},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["main.go"] = "package main\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Base commit", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "create-branch",
					Description: "Create and switch to a branch named feature/auth",
					Check:       func(r *git.Repo) bool { _, ok := r.Branches["feature/auth"]; return ok && r.CurrentBranch == "feature/auth" },
				},
				{
					ID:          "commit-on-branch",
					Description: "Make a new commit on feature/auth while main stays at the base commit",
					Check: func(r *git.Repo) bool {
						return r.Branches["feature/auth"] != "" && r.Branches["feature/auth"] != r.Branches["main"]
					},
				},
			},
			Hints: []string{
				"Run `git switch -c feature/auth` to create and switch to the new branch.",
				"Create a file (e.g. `echo \"auth\" > auth.go`), `git add auth.go`, and `git commit -m \"Add auth\"`.",
			},
			Solution: []string{"git switch -c feature/auth", `echo "package auth" > auth.go`, "git add auth.go", `git commit -m "Add auth module"`},
		},
		{
			ID:        "fast-forward-merge",
			Number:    6,
			ChapterID: "branching",
			Title:     "Fast-Forward Merge",
			Subtitle:  "Advance main cleanly when history hasn't diverged.",
			ConceptHTML: `<p>When <code>main</code> has no new commits since you branched off, merging <code>feature/ui</code> into <code>main</code> performs a <strong>Fast-Forward</strong>: Git simply slides the <code>main</code> pointer forward to match <code>feature/ui</code>.</p>
<p>After merging, clean up the merged branch with <code>git branch -d feature/ui</code>.</p>`,
			QuickCommands: []string{"git switch main", "git merge feature/ui", "git branch -d feature/ui", "git log --oneline"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["index.html"] = "<h1>Home</h1>\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial site", false, false, false)
				_, _ = r.SwitchTo("feature/ui", true, "", false)
				r.WorkingTree["styles.css"] = "body { font-family: -apple-system; }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add Apple-style typography", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "on-main",
					Description: "Switch back to main",
					Check:       func(r *git.Repo) bool { return r.CurrentBranch == "main" },
				},
				{
					ID:          "ff-merged",
					Description: "Merge feature/ui into main so styles.css is on main",
					Check:       func(r *git.Repo) bool { _, ok := r.HeadTree()["styles.css"]; return r.CurrentBranch == "main" && ok },
				},
				{
					ID:          "cleanup-branch",
					Description: "Delete the merged feature/ui branch with git branch -d feature/ui",
					Check:       func(r *git.Repo) bool { _, exists := r.Branches["feature/ui"]; return !exists },
				},
			},
			Hints: []string{
				"Switch to main first: `git switch main`.",
				"Merge with `git merge feature/ui`, then delete the branch with `git branch -d feature/ui`.",
			},
			Solution: []string{"git switch main", "git merge feature/ui", "git branch -d feature/ui"},
		},
		{
			ID:        "three-way-merge",
			Number:    7,
			ChapterID: "branching",
			Title:     "Three-Way Merge",
			Subtitle:  "Combine two diverged branches with a dedicated merge commit.",
			ConceptHTML: `<p>When both <code>main</code> and <code>feature/api</code> have new commits, Git finds their common ancestor (merge base) and performs a <strong>Three-Way Merge</strong>, creating a new commit with two parents.</p>
<p>You can also force a merge commit even when fast-forward is possible using <code>git merge --no-ff</code>.</p>`,
			QuickCommands: []string{"git log --oneline --all", "git switch main", "git merge feature/api"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["README.md"] = "# Service\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Init service", false, false, false)

				_, _ = r.SwitchTo("feature/api", true, "", false)
				r.WorkingTree["api.go"] = "package api\nfunc Health() bool { return true }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add /health endpoint", false, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
				r.WorkingTree["README.md"] = "# Service v1.1\n"
				_, _ = r.Commit("Update README", true, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "merge-commit",
					Description: "Merge feature/api into main, creating a two-parent merge commit",
					Check: func(r *git.Repo) bool {
						c := r.Commits[r.Branches["main"]]
						return r.CurrentBranch == "main" && c != nil && len(c.Parents) == 2
					},
				},
			},
			Hints: []string{
				"You're already on `main`. Check `git log --oneline --all` to see the diverged branches.",
				"Run `git merge feature/api` to create a 3-way merge commit.",
			},
			Solution: []string{"git merge feature/api"},
		},
		{
			ID:        "merge-conflicts",
			Number:    8,
			ChapterID: "branching",
			Title:     "Resolving Merge Conflicts",
			Subtitle:  "Handle overlapping edits cleanly using the File Editor or terminal.",
			ConceptHTML: `<p>When two branches edit the exact same lines differently, Git pauses the merge and writes conflict markers (<code>&lt;&lt;&lt;&lt;&lt;&lt;&lt;</code>, <code>=======</code>, <code>&gt;&gt;&gt;&gt;&gt;&gt;&gt;</code>) into the file.</p>
<p>Merge <code>feature/pricing</code>, resolve <code>config.txt</code> in the <strong>File Editor</strong> tab (or via terminal), stage it with <code>git add config.txt</code>, and finish with <code>git commit</code>.</p>`,
			QuickCommands: []string{"git merge feature/pricing", "git status", "git add config.txt", `git commit -m "Resolve pricing conflict"`},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["config.txt"] = "app=LearnGit\nplan=free\nregion=us-west\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial config", false, false, false)

				_, _ = r.SwitchTo("feature/pricing", true, "", false)
				r.WorkingTree["config.txt"] = "app=LearnGit\nplan=pro-monthly\nregion=us-west\n"
				_, _ = r.Commit("Set pro-monthly plan", true, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
				r.WorkingTree["config.txt"] = "app=LearnGit\nplan=enterprise\nregion=us-west\n"
				_, _ = r.Commit("Set enterprise plan", true, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "resolved-and-committed",
					Description: "Merge feature/pricing, resolve all conflict markers in config.txt, and commit",
					Check: func(r *git.Repo) bool {
						c := r.Commits[r.Branches["main"]]
						return len(r.Conflicts) == 0 && r.MergeHead == "" && c != nil && len(c.Parents) == 2
					},
				},
			},
			Hints: []string{
				"Start by running `git merge feature/pricing`. Git will report a conflict in `config.txt`.",
				"Open the File Editor tab and click Accept Ours / Theirs / Both (or edit `config.txt`), then run `git add config.txt` and `git commit -m \"Resolve conflict\"`.",
			},
			Solution: []string{
				"git merge feature/pricing",
				`echo "app=LearnGit\nplan=enterprise-pro\nregion=us-west" > config.txt`,
				"git add config.txt",
				`git commit -m "Merge feature/pricing"`,
			},
		},

		// Chapter 3: Time Travel & Undoing
		{
			ID:        "amending-restoring",
			Number:    9,
			ChapterID: "timetravel",
			Title:     "Amending & Restoring",
			Subtitle:  "Fix your most recent commit message and discard accidental edits.",
			ConceptHTML: `<p>Forgot a typo in your last commit message or left out a file? Stage any fixes and run <code>git commit --amend -m "New message"</code> to replace the last commit.</p>
<p>To discard accidental working-tree edits to a tracked file, run <code>git restore &lt;file&gt;</code>.</p>`,
			QuickCommands: []string{"git restore scratch.txt", `git commit --amend -m "Add core engine"`, "git log --oneline"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["engine.go"] = "package engine\n"
				r.WorkingTree["scratch.txt"] = "clean baseline\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("WIP typo mesage", false, false, false)
				// Unstaged accidental edit
				r.WorkingTree["scratch.txt"] = "accidental garbage edit\n"
			},
			Objectives: []Objective{
				{
					ID:          "restore-scratch",
					Description: "Discard accidental edits in scratch.txt using git restore",
					Check:       func(r *git.Repo) bool { return r.WorkingTree["scratch.txt"] == "clean baseline\n" },
				},
				{
					ID:          "amend-msg",
					Description: "Amend the commit message so it no longer contains 'typo'",
					Check: func(r *git.Repo) bool {
						c := r.Commits[r.HeadCommitID()]
						return c != nil && !strings.Contains(strings.ToLower(c.Message), "typo")
					},
				},
			},
			Hints: []string{
				"Restore `scratch.txt` with `git restore scratch.txt`.",
				"Amend the commit message with `git commit --amend -m \"Add core engine\"`.",
			},
			Solution: []string{"git restore scratch.txt", `git commit --amend -m "Add core engine"`},
		},
		{
			ID:        "reset-modes",
			Number:    10,
			ChapterID: "timetravel",
			Title:     "Reset: Soft, Mixed & Hard",
			Subtitle:  "Move branch pointers backward while controlling Staging & Working Tree.",
			ConceptHTML: `<p><code>git reset</code> moves the current branch back to an earlier commit (like <code>HEAD~1</code>):</p>
<ul><li><code>--soft</code>: keeps changes <strong>staged</strong> (great for squashing commits).</li><li><code>--mixed</code> (default): unstages changes but keeps them in your Working Tree.</li><li><code>--hard</code>: discards both staged and working-tree changes.</li></ul>`,
			QuickCommands: []string{"git log --oneline", "git reset --soft HEAD~1", "git status", `git commit -m "Combined feature"`},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "v1\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v1 release", false, false, false)
				r.WorkingTree["app.go"] = "v2\n"
				_, _ = r.Commit("WIP part 1", true, false, false)
				r.WorkingTree["helper.go"] = "helper\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("WIP part 2", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "reset-back",
					Description: "Use git reset --soft HEAD~1 and re-commit with a clean message (keeping helper.go)",
					Check: func(r *git.Repo) bool {
						c := r.Commits[r.HeadCommitID()]
						_, hasHelper := r.HeadTree()["helper.go"]
						return c != nil && hasHelper && !strings.Contains(c.Message, "WIP part 2")
					},
				},
			},
			Hints: []string{
				"Run `git reset --soft HEAD~1` — notice `helper.go` stays staged in `git status`!",
				"Commit the staged changes cleanly with `git commit -m \"Add helper\"`.",
			},
			Solution: []string{"git reset --soft HEAD~1", `git commit -m "Add helper"`},
		},
		{
			ID:        "safe-revert",
			Number:    11,
			ChapterID: "timetravel",
			Title:     "Safe Undo with Revert",
			Subtitle:  "Undo a published commit without rewriting shared history.",
			ConceptHTML: `<p>Unlike <code>git reset</code>, which rewrites history, <code>git revert &lt;commit&gt;</code> creates a <strong>new commit</strong> that applies the exact inverse of an earlier commit. It is the safest way to undo changes already pushed to a shared branch.</p>`,
			QuickCommands: []string{"git log --oneline", "git revert HEAD"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["settings.go"] = "var DebugMode = false\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Production settings", false, false, false)
				r.WorkingTree["settings.go"] = "var DebugMode = true // ACCIDENTAL\n"
				_, _ = r.Commit("Enable debug mode", true, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "revert-created",
					Description: "Revert the latest commit so DebugMode returns to false",
					Check: func(r *git.Repo) bool {
						c := r.Commits[r.HeadCommitID()]
						return len(r.Commits) >= 3 && c != nil && strings.HasPrefix(c.Message, "Revert") && strings.Contains(r.HeadTree()["settings.go"], "false")
					},
				},
			},
			Hints: []string{
				"Check the commit you want to undo with `git log --oneline`.",
				"Run `git revert HEAD` to create an inverse commit.",
			},
			Solution: []string{"git revert HEAD"},
		},
		{
			ID:        "stashing-work",
			Number:    12,
			ChapterID: "timetravel",
			Title:     "Stashing Work in Progress",
			Subtitle:  "Shelve uncommitted edits to switch tasks, then pop them back.",
			ConceptHTML: `<p>Need to switch branches for an urgent fix while half-done? <code>git stash</code> saves your dirty Working Tree onto a stack and cleans your directory.</p>
<p>Switch back later and restore your work with <code>git stash pop</code> (or view saved stashes in the <strong>Stash &amp; Reflog</strong> tab).</p>`,
			QuickCommands: []string{"git status", "git stash", "git switch hotfix", "git switch main", "git stash pop"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "package main\nfunc Run() {}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Base app", false, false, false)
				_, _ = r.CreateBranch("hotfix", "")
				// Dirty working tree
				r.WorkingTree["app.go"] = "package main\nfunc Run() { /* half-finished feature */ }\n"
			},
			Objectives: []Objective{
				{
					ID:          "stashed-and-popped",
					Description: "Stash your dirty edits, switch to hotfix and back to main, then pop your stash",
					Check: func(r *git.Repo) bool {
						return r.CurrentBranch == "main" &&
							len(r.Stashes) == 0 &&
							strings.Contains(r.WorkingTree["app.go"], "half-finished") &&
							r.PrevBranch == "hotfix"
					},
				},
			},
			Hints: []string{
				"Save your edits with `git stash`.",
				"Run `git switch hotfix`, then `git switch main`, and finally `git stash pop`.",
			},
			Solution: []string{"git stash", "git switch hotfix", "git switch main", "git stash pop"},
		},

		// Chapter 4: Rewriting & Precision
		{
			ID:        "linear-rebase",
			Number:    13,
			ChapterID: "rewriting",
			Title:     "Linear History with Rebase",
			Subtitle:  "Replay your feature commits cleanly on top of the latest main.",
			ConceptHTML: `<p><code>git rebase main</code> lifts your feature branch's commits and replays them one-by-one on top of <code>main</code>, producing a clean, linear commit graph with zero merge commits.</p>
<p>You can also try <code>git rebase -i main</code> to interactively pick, reword, squash, or drop commits!</p>`,
			QuickCommands: []string{"git log --oneline --all", "git rebase main", "git rebase -i main"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["core.go"] = "package core\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Core v1", false, false, false)

				_, _ = r.SwitchTo("feature/search", true, "", false)
				r.WorkingTree["search.go"] = "package search\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add search index", false, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
				r.WorkingTree["docs.md"] = "# Docs\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Update docs", false, false, false)

				_, _ = r.SwitchTo("feature/search", false, "", false)
			},
			Objectives: []Objective{
				{
					ID:          "rebased-onto-main",
					Description: "Rebase feature/search onto main so main is an ancestor of feature/search",
					Check: func(r *git.Repo) bool {
						return r.CurrentBranch == "feature/search" &&
							r.IsAncestor(r.Branches["main"], r.Branches["feature/search"]) &&
							r.Branches["feature/search"] != r.Branches["main"]
					},
				},
			},
			Hints: []string{
				"You are currently on `feature/search`. Check `git log --oneline --all`.",
				"Run `git rebase main` to replay your commit on top of `main`.",
			},
			Solution: []string{"git rebase main"},
		},
		{
			ID:        "cherry-picking",
			Number:    14,
			ChapterID: "rewriting",
			Title:     "Cherry-Picking Commits",
			Subtitle:  "Copy one specific bugfix commit onto another branch.",
			ConceptHTML: `<p>Don't want to merge an entire experimental branch, just one specific commit? <code>git cherry-pick &lt;sha&gt;</code> copies that single commit's diff onto your current branch.</p>`,
			QuickCommands: []string{"git log --oneline --all", "git cherry-pick experiment"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "package main\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("App v1", false, false, false)

				_, _ = r.SwitchTo("experiment", true, "", false)
				r.WorkingTree["wip.go"] = "// unfinished\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Experimental WIP", false, false, false)
				r.WorkingTree["bugfix.go"] = "package main\nfunc FixCrash() {}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Fix critical crash", false, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
			},
			Objectives: []Objective{
				{
					ID:          "cherry-picked-fix",
					Description: "Cherry-pick the 'Fix critical crash' commit onto main without bringing wip.go",
					Check: func(r *git.Repo) bool {
						head := r.HeadTree()
						_, hasFix := head["bugfix.go"]
						_, hasWip := head["wip.go"]
						return r.CurrentBranch == "main" && hasFix && !hasWip
					},
				},
			},
			Hints: []string{
				"Run `git log --oneline --all` to find the SHA of 'Fix critical crash' (it's also the tip of `experiment`).",
				"Run `git cherry-pick experiment` (or `git cherry-pick <sha>`).",
			},
			Solution: []string{"git cherry-pick experiment"},
		},
		{
			ID:        "tagging-releases",
			Number:    15,
			ChapterID: "rewriting",
			Title:     "Tagging Releases",
			Subtitle:  "Mark milestone commits with lightweight and annotated tags.",
			ConceptHTML: `<p>Tags give human-friendly names like <code>v1.0.0</code> to specific release commits. <strong>Annotated tags</strong> (<code>git tag -a v1.0.0 -m "Release"</code>) store tagger metadata and a release note, while lightweight tags are simple pointers.</p>`,
			QuickCommands: []string{`git tag -a v1.0.0 -m "First stable release"`, "git tag", "git show v1.0.0"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["version.txt"] = "1.0.0\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Prepare v1.0.0 release", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "annotated-tag",
					Description: "Create an annotated tag named v1.0.0 on HEAD",
					Check: func(r *git.Repo) bool {
						t, ok := r.Tags["v1.0.0"]
						return ok && t.Annotated && t.Target == r.HeadCommitID()
					},
				},
			},
			Hints: []string{
				"Annotated tags require `-a` and `-m`.",
				`Run: git tag -a v1.0.0 -m "Release v1.0.0"`,
			},
			Solution: []string{`git tag -a v1.0.0 -m "Release v1.0.0"`},
		},
		{
			ID:        "rescue-reflog",
			Number:    16,
			ChapterID: "rewriting",
			Title:     "Rescue with Reflog",
			Subtitle:  "Recover 'lost' commits after an accidental git reset --hard.",
			ConceptHTML: `<p>Even if you accidentally run <code>git reset --hard</code> and lose commits from <code>git log</code>, Git's <strong>Reflog</strong> remembers every place <code>HEAD</code> pointed locally.</p>
<p>Run <code>git reflog</code> (or inspect the <strong>Stash &amp; Reflog</strong> tab) to find the lost commit SHA, then restore it with <code>git reset --hard HEAD@{1}</code> or <code>git reset --hard &lt;sha&gt;</code>.</p>`,
			QuickCommands: []string{"git reflog", "git reset --hard HEAD@{1}", "git log --oneline"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "v1\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial commit", false, false, false)
				r.WorkingTree["treasure.txt"] = "Important work worth saving!\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Important feature", false, false, false)
				// Simulate accidental hard reset
				_, _ = r.Reset("hard", "HEAD~1")
			},
			Objectives: []Objective{
				{
					ID:          "rescued-commit",
					Description: "Find the lost commit in reflog and recover treasure.txt onto main",
					Check: func(r *git.Repo) bool {
						_, ok := r.HeadTree()["treasure.txt"]
						return ok && r.CurrentBranch == "main"
					},
				},
			},
			Hints: []string{
				"Run `git reflog` to see `HEAD@{1}` pointing to your 'Important feature' commit.",
				"Run `git reset --hard HEAD@{1}` (or `git reset --hard <sha>`) to bring it back!",
			},
			Solution: []string{"git reflog", "git reset --hard HEAD@{1}"},
		},

		// Chapter 5: Remotes & Collaboration
		{
			ID:                 "remotes-fetch",
			Number:             17,
			ChapterID:          "remotes",
			Title:              "Remotes & Fetching",
			Subtitle:           "Connect to origin and safely download remote updates with git fetch.",
			ConceptHTML: `<p><code>git fetch</code> downloads commits and updates remote-tracking refs like <code>origin/main</code> without touching your local branches or Working Tree.</p>
<p>Inspect what arrived using <code>git log --oneline --all</code> or the <strong>Remote</strong> tab, then merge when ready.</p>`,
			QuickCommands:      []string{"git remote -v", "git fetch origin", "git log --oneline --all", "git merge origin/main"},
			AllowRemoteActions: true,
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["README.md"] = "# Team Repo\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial commit", false, false, false)
				r.EnsureRemote("origin", "https://github.com/learngit/team.git")
				_, _ = r.Push(true, false, false, "origin", "main")
				_, _ = r.SimulateTeammatePush("main", "CHANGELOG.md", "## v1.1\n- Added dark mode\n", "Maya: add CHANGELOG")
			},
			Objectives: []Objective{
				{
					ID:          "fetched-origin",
					Description: "Fetch origin so origin/main reflects Maya's commit",
					Check: func(r *git.Repo) bool {
						rm := r.Remotes["origin"]
						return rm != nil && r.RemoteTracking["origin"]["main"] == rm.Branches["main"]
					},
				},
				{
					ID:          "merged-origin",
					Description: "Merge origin/main into your local main branch",
					Check:       func(r *git.Repo) bool { _, ok := r.HeadTree()["CHANGELOG.md"]; return ok },
				},
			},
			Hints: []string{
				"Run `git fetch origin` to download Maya's new commit into `origin/main`.",
				"Then merge it into your local branch with `git merge origin/main`.",
			},
			Solution: []string{"git fetch origin", "git merge origin/main"},
		},
		{
			ID:                 "push-pull",
			Number:             18,
			ChapterID:          "remotes",
			Title:              "Push & Pull Workflows",
			Subtitle:           "Publish a new feature branch upstream with -u.",
			ConceptHTML: `<p>When you create a local branch and push it with <code>git push -u origin &lt;branch&gt;</code>, Git sets up an <strong>upstream tracking relationship</strong> so future <code>git pull</code> and <code>git push</code> commands need no arguments.</p>`,
			QuickCommands:      []string{"git switch -c feature/login", `echo "login" > login.go`, "git add login.go", `git commit -m "Add login"`, "git push -u origin feature/login"},
			AllowRemoteActions: true,
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "package main\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Base app", false, false, false)
				r.EnsureRemote("origin", "https://github.com/learngit/team.git")
				_, _ = r.Push(true, false, false, "origin", "main")
			},
			Objectives: []Objective{
				{
					ID:          "new-branch-commit",
					Description: "Create feature/login and make a commit on it",
					Check: func(r *git.Repo) bool {
						return r.Branches["feature/login"] != "" && r.Branches["feature/login"] != r.Branches["main"]
					},
				},
				{
					ID:          "pushed-upstream",
					Description: "Push feature/login to origin with -u to set upstream tracking",
					Check: func(r *git.Repo) bool {
						rm := r.Remotes["origin"]
						return rm != nil && rm.Branches["feature/login"] == r.Branches["feature/login"] && r.Upstreams["feature/login"] == "origin/feature/login"
					},
				},
			},
			Hints: []string{
				"Create a branch with `git switch -c feature/login`, edit/create a file, stage it, and commit.",
				"Push and link upstream: `git push -u origin feature/login`.",
			},
			Solution: []string{
				"git switch -c feature/login",
				`echo "package login" > login.go`,
				"git add login.go",
				`git commit -m "Add login handler"`,
				"git push -u origin feature/login",
			},
		},
		{
			ID:                 "diverged-pull-rebase",
			Number:             19,
			ChapterID:          "remotes",
			Title:              "Diverged Remote & Pull Rebase",
			Subtitle:           "Handle non-fast-forward push rejections cleanly.",
			ConceptHTML: `<p>If a teammate pushes to <code>origin/main</code> while you made a local commit, <code>git push</code> is rejected (<em>non-fast-forward</em>).</p>
<p>Run <code>git pull --rebase</code> to replay your local commit neatly on top of <code>origin/main</code>, then <code>git push</code>!</p>`,
			QuickCommands:      []string{"git push", "git pull --rebase", "git push"},
			AllowRemoteActions: true,
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["app.go"] = "package main\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial commit", false, false, false)
				r.EnsureRemote("origin", "https://github.com/learngit/team.git")
				_, _ = r.Push(true, false, false, "origin", "main")
				// Remote advances
				_, _ = r.SimulateTeammatePush("main", "metrics.go", "package metrics\n", "Maya: add metrics")
				// Local advances independently
				r.WorkingTree["ui.go"] = "package ui\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Local UI polish", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "rebased-and-pushed",
					Description: "Integrate origin/main with git pull --rebase and push your commit to origin",
					Check: func(r *git.Repo) bool {
						rm := r.Remotes["origin"]
						head := r.HeadTree()
						_, hasMetrics := head["metrics.go"]
						_, hasUI := head["ui.go"]
						return rm != nil && rm.Branches["main"] == r.Branches["main"] && hasMetrics && hasUI
					},
				},
			},
			Hints: []string{
				"Try `git push` to observe the non-fast-forward rejection.",
				"Run `git pull --rebase` followed by `git push`.",
			},
			Solution: []string{"git pull --rebase", "git push"},
		},

		// Chapter 6: Power User
		{
			ID:        "git-bisect",
			Number:    20,
			ChapterID: "poweruser",
			Title:     "Hunting Bugs with Git Bisect",
			Subtitle:  "Use binary search across commits to pinpoint the exact commit that broke the build.",
			ConceptHTML: `<p>When a bug crept in somewhere across dozens of commits, <code>git bisect</code> runs a binary search:</p>
<ol><li><code>git bisect start</code></li><li><code>git bisect bad HEAD</code></li><li><code>git bisect good &lt;known-good-sha&gt;</code></li></ol>
<p>At each step, inspect <code>calc.go</code> (e.g. with <code>cat calc.go</code>) — if it contains <code>BUG</code>, run <code>git bisect bad</code>, else <code>git bisect good</code>. Finish with <code>git bisect reset</code>.</p>`,
			QuickCommands: []string{"git log --oneline", "git bisect start", "git bisect bad HEAD", "cat calc.go", "git bisect good", "git bisect bad", "git bisect reset"},
			InitialSetup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["calc.go"] = "package calc\nfunc Add(a, b int) int { return a + b }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v1: clean Add", false, false, false)
				_, _ = r.TagCmd("v1.0", "HEAD", "", false, false)

				r.WorkingTree["readme.txt"] = "step 2\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v2: add readme", false, false, false)

				r.WorkingTree["calc.go"] = "package calc\n// BUG: subtracts instead of adds\nfunc Add(a, b int) int { return a - b }\n"
				_, _ = r.Commit("v3: refactor Add", true, false, false)

				r.WorkingTree["style.css"] = "body {}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v4: add styles", false, false, false)

				r.WorkingTree["test.txt"] = "ok\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v5: update notes", false, false, false)
			},
			Objectives: []Objective{
				{
					ID:          "bisect-found",
					Description: "Identify the first bad commit ('v3: refactor Add') using git bisect",
					Check: func(r *git.Repo) bool {
						if r.Bisect == nil || r.Bisect.Found == "" {
							return false
						}
						c := r.Commits[r.Bisect.Found]
						return c != nil && strings.Contains(c.Message, "v3: refactor Add")
					},
				},
			},
			Hints: []string{
				"Start with `git bisect start`, then `git bisect bad HEAD`, then `git bisect good v1.0`.",
				"Check `cat calc.go` at each midpoint: run `git bisect bad` if you see `// BUG`, otherwise `git bisect good`.",
			},
			Solution: []string{
				"git bisect start",
				"git bisect bad HEAD",
				"git bisect good v1.0",
				"git bisect bad",
				"git bisect bad",
				"git bisect good",
			},
		},
	}
}

// SandboxPresets returns 8 realistic simulated repositories for open practice.
func SandboxPresets() []SandboxPreset {
	return []SandboxPreset{
		{
			ID:          "swift-weather",
			Name:        "SwiftWeather iOS",
			Category:    "Starter App",
			RemoteURL:   "https://github.com/apple-sample/swift-weather.git",
			Description: "Multi-file weather app tagged v1.0.0 with a synced origin/main remote.",
			Challenges: []string{
				"Create a feature branch: git switch -c feature/radar",
				"Edit ForecastView.swift in Files, stage, and commit",
				"Push your new branch upstream: git push -u origin feature/radar",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["README.md"] = "# SwiftWeather\n\nMinimal macOS & iOS weather client.\n"
				r.WorkingTree["WeatherApp.swift"] = "import SwiftUI\n\n@main\nstruct WeatherApp: App {\n\tvar body: some Scene {\n\t\tWindowGroup { ForecastView() }\n\t}\n}\n"
				r.WorkingTree["ForecastView.swift"] = "import SwiftUI\n\nstruct ForecastView: View {\n\tlet city = \"Cupertino\"\n\tlet tempF = 68\n}\n"
				r.WorkingTree[".gitignore"] = "*.xcuserstate\n.build/\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial SwiftWeather project", false, false, false)
				r.WorkingTree["ForecastView.swift"] = "import SwiftUI\n\nstruct ForecastView: View {\n\tlet city = \"Cupertino\"\n\tlet tempF = 71\n\tlet condition = \"Clear\"\n}\n"
				_, _ = r.Commit("Add sky condition model", true, false, false)
				_, _ = r.TagCmd("v1.0.0", "HEAD", "First stable release", true, false)
				r.EnsureRemote("origin", "https://github.com/apple-sample/swift-weather.git")
				_, _ = r.Push(true, false, true, "origin", "main")
			},
		},
		{
			ID:          "checkout-conflict",
			Name:        "Checkout API",
			Category:    "Merge Conflict",
			RemoteURL:   "https://github.com/acme/checkout-api.git",
			Description: "Diverged main & feature/apple-pay branches with overlapping edits in pricing.go and config.yaml.",
			Challenges: []string{
				"Run git merge feature/apple-pay to trigger conflicts",
				"Open Files tab and use Accept Ours / Theirs / Both",
				"Stage resolved files with git add . and commit",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["pricing.go"] = "package checkout\n\nconst Currency = \"USD\"\nconst TaxRate = 0.0825\nconst ExpressFee = 9.99\n"
				r.WorkingTree["config.yaml"] = "service: checkout\nretries: 2\npayment_provider: stripe\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Base checkout pricing & config", false, false, false)

				_, _ = r.SwitchTo("feature/apple-pay", true, "", false)
				r.WorkingTree["pricing.go"] = "package checkout\n\nconst Currency = \"USD\"\nconst TaxRate = 0.0850\nconst ExpressFee = 0.00 // Apple Pay promo\n"
				r.WorkingTree["config.yaml"] = "service: checkout\nretries: 3\npayment_provider: apple-pay\n"
				r.WorkingTree["applepay.go"] = "package checkout\n\nfunc AuthorizeApplePay(token string) bool { return token != \"\" }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Integrate Apple Pay express checkout", false, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
				r.WorkingTree["pricing.go"] = "package checkout\n\nconst Currency = \"USD\"\nconst TaxRate = 0.0875\nconst ExpressFee = 7.99\n"
				r.WorkingTree["config.yaml"] = "service: checkout\nretries: 4\npayment_provider: stripe-v3\n"
				_, _ = r.Commit("Update 2026 tax rate & Stripe v3", true, false, false)
			},
		},
		{
			ID:          "cloudsync-remote",
			Name:        "CloudSync",
			Category:    "Diverged Remote",
			RemoteURL:   "https://github.com/acme/cloudsync.git",
			Description: "Remote origin/main & origin/feature/offline-cache have teammate commits ahead of your 2 local commits.",
			Challenges: []string{
				"Inspect remote updates: git fetch origin",
				"Compare branches: git log --oneline --all",
				"Rebase cleanly: git pull --rebase && git push",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["sync.go"] = "package cloudsync\n\nfunc Sync() error { return nil }\n"
				r.WorkingTree["README.md"] = "# CloudSync Engine\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial sync engine", false, false, false)
				r.EnsureRemote("origin", "https://github.com/acme/cloudsync.git")
				_, _ = r.Push(true, false, false, "origin", "main")

				// Teammate pushes to origin/main and origin/feature/offline-cache
				_, _ = r.SimulateTeammatePush("main", "telemetry.go", "package cloudsync\n\nfunc TrackLatency(ms int) {}\n", "Maya: add sync telemetry")
				_, _ = r.SimulateTeammatePush("main", "CHANGELOG.md", "## Unreleased\n- Added latency telemetry\n", "Maya: update changelog")
				_, _ = r.SimulateTeammatePush("feature/offline-cache", "cache.go", "package cloudsync\n\nvar MaxCacheMB = 256\n", "Maya: offline LRU cache")

				// Local unpushed commits
				r.WorkingTree["retry.go"] = "package cloudsync\n\nconst MaxRetries = 5\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add exponential backoff retries", false, false, false)
				r.WorkingTree["README.md"] = "# CloudSync Engine\n\nIncludes automatic backoff retries.\n"
				_, _ = r.Commit("Document retry policy", true, false, false)
			},
		},
		{
			ID:          "design-system-rebase",
			Name:        "DesignSystem",
			Category:    "Interactive Rebase",
			RemoteURL:   "https://github.com/acme/design-system.git",
			Description: "5 messy WIP/typo commits on feature/glass-cards ready for git rebase -i main.",
			Challenges: []string{
				"Open interactive rebase: git rebase -i main",
				"Squash 'fix typo' & 'oops formatting' commits cleanly",
				"Reword the final commit message and execute rebase",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["tokens.css"] = ":root { --radius-card: 14px; }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Base design tokens", false, false, false)

				_, _ = r.SwitchTo("feature/glass-cards", true, "", false)
				r.WorkingTree["card.css"] = ".glass-card { backdrop-filter: blur(20px); }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("WIP: add glass-card blur", false, false, false)

				r.WorkingTree["card.css"] = ".glass-card { backdrop-filter: blur(24px); border-radius: 14px; }\n"
				_, _ = r.Commit("fix typo in radius", true, false, false)

				r.WorkingTree["card.css"] = ".glass-card { backdrop-filter: saturate(180%) blur(24px); border-radius: 14px; }\n"
				_, _ = r.Commit("oops add saturate", true, false, false)

				r.WorkingTree["shadow.css"] = ".elevation-md { box-shadow: 0 8px 24px rgba(0,0,0,0.08); }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add elevation shadow utility", false, false, false)

				r.WorkingTree["shadow.css"] = ".elevation-md { box-shadow: 0 8px 24px rgba(0,0,0,0.10); }\n"
				_, _ = r.Commit("tweak shadow alpha", true, false, false)
			},
		},
		{
			ID:          "payment-bisect",
			Name:        "PaymentCore",
			Category:    "Bug Hunt (Bisect)",
			RemoteURL:   "https://github.com/acme/payment-core.git",
			Description: "8-commit history tagged v1.0 where commit #5 introduced a subtle fee calculation bug in ledger.go.",
			Challenges: []string{
				"Start binary search: git bisect start && git bisect bad HEAD && git bisect good v1.0",
				"Inspect ledger.go at each midpoint (cat ledger.go)",
				"Check line history anytime with git blame ledger.go",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["ledger.go"] = "package ledger\n\nfunc NetAmount(gross, fee int) int {\n\treturn gross - fee\n}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("v1.0: initial ledger math", false, false, false)
				_, _ = r.TagCmd("v1.0", "HEAD", "Baseline good release", true, false)

				r.WorkingTree["currency.go"] = "package ledger\n\nvar Supported = []string{\"USD\", \"EUR\", \"JPY\"}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add multi-currency list", false, false, false)

				r.WorkingTree["audit.go"] = "package ledger\n\nfunc LogEntry(id string) {}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add audit log stub", false, false, false)

				r.WorkingTree["README.md"] = "# PaymentCore\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add README", false, false, false)

				// Commit 5 introduces the bug
				r.WorkingTree["ledger.go"] = "package ledger\n\n// BUG: adds fee instead of subtracting\nfunc NetAmount(gross, fee int) int {\n\treturn gross + fee\n}\n"
				_, _ = r.Commit("Optimize fee rounding", true, false, false)

				r.WorkingTree["metrics.go"] = "package ledger\n\nvar TotalTx int\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add transaction counter", false, false, false)

				r.WorkingTree["audit.go"] = "package ledger\n\nfunc LogEntry(id string) { println(id) }\n"
				_, _ = r.Commit("Implement audit logger", true, false, false)

				r.WorkingTree["README.md"] = "# PaymentCore v1.4\n"
				_, _ = r.Commit("Update docs for v1.4", true, false, false)
			},
		},
		{
			ID:          "release-train",
			Name:        "Release Train",
			Category:    "Cherry-Pick & Tags",
			RemoteURL:   "https://github.com/acme/release-train.git",
			Description: "Active release/2.0 (v2.0.0) branch alongside hotfix/memory-leak with a targeted fix to cherry-pick.",
			Challenges: []string{
				"Inspect branches: git log --oneline --all",
				"Switch to release/2.0 and run git cherry-pick hotfix/memory-leak",
				"Tag the patched release: git tag -a v2.0.1 -m \"Patch leak\"",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["server.go"] = "package server\n\nconst Version = \"2.0.0\"\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Prepare 2.0.0", false, false, false)
				_, _ = r.BranchList(false)
				_, _ = r.CreateBranch("release/2.0", "HEAD")
				_, _ = r.TagCmd("v2.0.0", "HEAD", "Release 2.0.0", true, false)

				_, _ = r.SwitchTo("hotfix/memory-leak", true, "", false)
				r.WorkingTree["experimental.go"] = "package server\n// unrelated wip\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("WIP: experimental metrics", false, false, false)
				r.WorkingTree["pool.go"] = "package server\n\nfunc CloseIdleConns() { /* fix leak */ }\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Fix connection pool memory leak", false, false, false)

				_, _ = r.SwitchTo("main", false, "", false)
				r.WorkingTree["roadmap.md"] = "# 2.1 Roadmap\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Start 2.1 development", false, false, false)
			},
		},
		{
			ID:          "monorepo-rescue",
			Name:        "Monorepo Rescue",
			Category:    "Stash & Reflog",
			RemoteURL:   "https://github.com/acme/monorepo.git",
			Description: "Contains uncommitted edits in api/server.go AND a lost commit recoverable via git reflog.",
			Challenges: []string{
				"Shelve uncommitted work: git stash push -m \"api wip\"",
				"Inspect Stash & Reflog tab or run git reflog",
				"Recover the lost 'Add GraphQL gateway' commit via git cherry-pick or git reset",
			},
			Setup: func(r *git.Repo) {
				r.Init("main")
				r.WorkingTree["api/server.go"] = "package api\n\nfunc Listen() {}\n"
				r.WorkingTree["web/app.ts"] = "export const version = 1;\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Initial monorepo", false, false, false)

				r.WorkingTree["api/graphql.go"] = "package api\n\nfunc GraphQLHandler() {}\n"
				_, _ = r.Add([]string{"."})
				_, _ = r.Commit("Add GraphQL gateway", false, false, false)
				// Simulate accidental reset --hard
				_, _ = r.Reset("hard", "HEAD~1")

				// Add dirty working tree edits
				r.WorkingTree["api/server.go"] = "package api\n\nfunc Listen() { /* WIP timeout tuning */ }\n"
				r.WorkingTree["web/app.ts"] = "export const version = 2;\n"
			},
		},
		{
			ID:          "empty-repo",
			Name:        "Empty Scratchpad",
			Category:    "Blank Workspace",
			RemoteURL:   "(none)",
			Description: "An uninitialized folder with notes.md — practice git init, .gitignore, and first commits from scratch.",
			Challenges: []string{
				"Initialize Git: git init",
				"Create files via File Editor or touch/echo",
				"Stage and commit: git add . && git commit -m \"init\"",
			},
			Setup: func(r *git.Repo) {
				r.WorkingTree["notes.md"] = "# Scratchpad\n\nType git init to begin.\n"
			},
		},
	}
}
