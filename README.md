# LearnGit

**Live Site:** [https://learngit-studio.pages.dev](https://learngit-studio.pages.dev) · **Launch Studio:** [https://learngit-studio.pages.dev/app.html](https://learngit-studio.pages.dev/app.html)

**LearnGit** is a serverless, interactive Git learning studio coded 100% in Go (compiled to WebAssembly) with an Apple macOS Sequoia-inspired interface. Everything runs client-side in your browser — zero backend server, zero external Go dependencies, and zero setup.

## Features

- **Full Simulated Git Engine in Pure Go (`internal/git`)**:
  - `init`, `clone`, `status`, `add`, `restore`, `rm`, `mv`, `commit` (`-m`, `-a`, `--amend`, `--allow-empty`)
  - `log` (`--oneline`, `--all`), `show`, `diff` (`--staged`), `blame`, `reflog`, `rev-parse` (`~N`, `^`, `HEAD@{N}`)
  - `branch` (`-a`, `-d`, `-D`, `-m`), `switch` (`-c`, `-`), `checkout` (`-b`, detached `HEAD`)
  - `merge` (fast-forward, 3-way LCA merge, `--no-ff`, `--squash`, `--abort`, real conflict markers)
  - `rebase` (linear replay, `--continue`, `--abort`, and interactive `git rebase -i` modal)
  - `cherry-pick`, `revert`, `reset` (`--soft`, `--mixed`, `--hard`)
  - `stash` (`push`, `pop`, `apply`, `list`, `drop`, `show`, `clear`)
  - `tag` (lightweight & annotated), `.gitignore` pattern matching
  - Simulated `origin` remote: `remote`, `fetch`, `pull` (`--rebase`), `push` (`-u`, `--force`, `--tags`), plus one-click **Simulate Push**
  - `git bisect` binary-search debugging
- **20-Lesson Curriculum Across 6 Chapters (`internal/lessons`)**:
  - Foundations, Branching & Merging, Time Travel & Undoing, Rewriting & Precision, Remotes & Collaboration, and Git Bisect with live objective checks, hints, and runnable solutions.
- **8 Realistic Practice Repositories (`Repositories` Mode)**:
  - **SwiftWeather iOS** — Multi-file starter app tagged `v1.0.0` with synced `origin/main`
  - **Checkout API** — Diverged branches with merge conflicts on `pricing.go` and `config.yaml`
  - **CloudSync** — Diverged remote (`origin/main` & `origin/feature/offline-cache`) ahead of local commits
  - **DesignSystem** — 5 WIP/typo commits on `feature/glass-cards` ready for `git rebase -i main`
  - **PaymentCore** — 8-commit history tagged `v1.0` with a hidden bug for `git bisect` & `git blame`
  - **Release Train** — `release/2.0` (`v2.0.0`) + `hotfix/memory-leak` for `git cherry-pick` & tagging
  - **Monorepo Rescue** — Uncommitted edits plus a lost commit recoverable via `git reflog`
  - **Empty Scratchpad** — Blank workspace to practice `git init` from scratch
- **Apple macOS Sequoia-Inspired Studio (`internal/ui`, `web/`)**:
  - SF-Symbol-inspired monochrome SVG iconography, Light & Dark appearance, and animated sliding segmented controls
  - Drag-resizable sidebar, article/lesson pane, and terminal split panes (`localStorage` persisted)
  - Full-screen, half-screen, split, and closable macOS terminal (`Ctrl+\``) with Tab autocomplete, `↑`/`↓` command history, and quick-command chips
  - Live SVG Commit & Remote Graphs with Commit Inspector, Working Tree & Staging Inspector, File Editor with 1-click Merge Conflict Resolver (`Accept Ours` / `Theirs` / `Both`), Diff Viewer, Stash & Reflog Time Machine, and `⌘K` Command Reference

## Build & Run Locally

```powershell
# Run all unit, curriculum, and practice-repository tests
go test -v ./...

# Build WebAssembly bundle (Windows PowerShell)
Copy-Item "$(go env GOROOT)\lib\wasm\wasm_exec.js" .\web\wasm_exec.js
$env:GOOS="js"; $env:GOARCH="wasm"; go build -o .\web\learngit.wasm .\cmd\wasm

# Serve static assets locally on http://localhost:8080
go run .\cmd\server
```

## Deployment

LearnGit is hosted on Cloudflare Pages at <https://learngit-studio.pages.dev>. Every push to `main` builds and deploys automatically.

- Build command: `cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/ && GOOS=js GOARCH=wasm go build -o web/learngit.wasm ./cmd/wasm`
- Build output directory: `web`
- Environment variable: `GO_VERSION=1.27.4`
- Cloudflare Web Analytics is enabled in the Pages project settings.
