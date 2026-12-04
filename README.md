# LearnGit

**LearnGit** is a serverless, interactive Git learning studio coded 100% in Go (compiled to WebAssembly) with an Apple macOS-inspired user interface. Everything runs client-side in your browser — no backend server, no external Go dependencies, and zero setup.

## Features

- **Full Simulated Git Engine in Pure Go (`internal/git`)**:
  - `init`, `clone`, `status`, `add`, `restore`, `rm`, `mv`, `commit` (`-m`, `-a`, `--amend`, `--allow-empty`)
  - `log` (`--oneline`, `--all`), `show`, `diff` (`--staged`), `blame`, `reflog`, `rev-parse`
  - `branch` (`-a`, `-d`, `-D`, `-m`), `switch` (`-c`, `-`), `checkout` (`-b`, detached HEAD)
  - `merge` (fast-forward, 3-way LCA merge, `--no-ff`, `--squash`, `--abort`, real conflict markers)
  - `rebase` (linear replay, `--continue`, `--abort`, and interactive `git rebase -i` sheet)
  - `cherry-pick`, `revert`, `reset` (`--soft`, `--mixed`, `--hard`)
  - `stash` (`push`, `pop`, `apply`, `list`, `drop`, `show`, `clear`)
  - `tag` (lightweight & annotated), `.gitignore` pattern matching
  - Simulated `origin` remote: `remote`, `fetch`, `pull` (`--rebase`), `push` (`-u`, `--force`, `--tags`), plus one-click **Simulate Teammate Push**
  - `git bisect` binary-search debugging
- **20-Lesson Interactive Curriculum Across 6 Chapters (`internal/lessons`)** + 4 Sandbox Presets
- **Apple-Inspired Interface (`internal/ui`, `web/`)**:
  - Live interactive SVG Commit Graph & Remote Graph
  - Built-in File Editor with one-click Merge Conflict Resolver (`Accept Ours` / `Theirs` / `Both`)
  - Live Unstaged & Staged Diff Viewer, Stash & Reflog Time Machine
  - macOS Terminal with Tab autocomplete, Up/Down command history, and clickable quick-command chips
  - Spotlight-style `⌘K` Command Reference & Light/Dark mode

## Build & Run Locally

```powershell
# Run all unit & curriculum tests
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
