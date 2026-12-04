package git

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Execute parses and runs a terminal command line (shell helper or git command).
func (r *Repo) Execute(cmdLine string) CommandResult {
	cmdLine = strings.TrimSpace(cmdLine)
	if cmdLine == "" {
		return CommandResult{}
	}

	// Support simple `&&` chaining for convenience
	if parts := splitChained(cmdLine); len(parts) > 1 {
		var outputs []string
		for _, p := range parts {
			res := r.Execute(p)
			if res.Output != "" {
				outputs = append(outputs, res.Output)
			}
			if res.IsError {
				return CommandResult{
					Output:  strings.Join(outputs, "\n"),
					IsError: true,
				}
			}
		}
		return CommandResult{Output: strings.Join(outputs, "\n")}
	}

	// Handle output redirection: cmd > file or cmd >> file
	redirPath, appendMode, cleaned := extractRedirection(cmdLine)
	tokens, err := tokenize(cleaned)
	if err != nil {
		return CommandResult{Output: err.Error(), IsError: true}
	}
	if len(tokens) == 0 {
		return CommandResult{}
	}

	if redirPath != "" {
		res := r.dispatch(tokens)
		if res.IsError {
			return res
		}
		text := res.Output
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		if appendMode {
			r.WorkingTree[redirPath] = r.WorkingTree[redirPath] + text
		} else {
			r.WorkingTree[redirPath] = text
		}
		return CommandResult{Output: ""}
	}

	return r.dispatch(tokens)
}

func splitChained(line string) []string {
	var parts []string
	var cur strings.Builder
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble && ch == '&' && i+1 < len(line) && line[i+1] == '&' {
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
			continue
		}
		cur.WriteByte(ch)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		parts = append(parts, s)
	}
	return parts
}

func extractRedirection(line string) (path string, appendMode bool, rest string) {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble && ch == '>' {
			app := false
			after := i + 1
			if after < len(line) && line[after] == '>' {
				app = true
				after++
			}
			target := strings.TrimSpace(line[after:])
			target = strings.Trim(target, `"'`)
			return target, app, strings.TrimSpace(line[:i])
		}
	}
	return "", false, line
}

func tokenize(input string) ([]string, error) {
	var tokens []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	hasToken := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if inSingle {
			if ch == '\'' {
				inSingle = false
			} else {
				cur.WriteByte(ch)
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			} else if ch == '\\' && i+1 < len(input) {
				i++
				if input[i] == 'n' {
					cur.WriteByte('\n')
				} else {
					cur.WriteByte(input[i])
				}
			} else {
				cur.WriteByte(ch)
			}
			continue
		}
		switch ch {
		case ' ', '\t':
			if hasToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				hasToken = false
			}
		case '\'':
			inSingle = true
			hasToken = true
		case '"':
			inDouble = true
			hasToken = true
		case '\\':
			if i+1 < len(input) {
				i++
				cur.WriteByte(input[i])
				hasToken = true
			}
		default:
			cur.WriteByte(ch)
			hasToken = true
		}
	}
	if inSingle || inDouble {
		return nil, fmt.Errorf("syntax error: unterminated quote")
	}
	if hasToken {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}

func (r *Repo) dispatch(tokens []string) CommandResult {
	cmd := tokens[0]
	args := tokens[1:]

	switch cmd {
	case "clear":
		return CommandResult{ClearScreen: true}
	case "pwd":
		return CommandResult{Output: "~/repo"}
	case "ls":
		showAll := len(args) > 0 && (args[0] == "-a" || args[0] == "-la" || args[0] == "-al")
		var names []string
		if showAll && r.Initialized {
			names = append(names, ".git/")
		}
		for p := range r.WorkingTree {
			if !showAll && strings.HasPrefix(p, ".") {
				continue
			}
			names = append(names, p)
		}
		sort.Strings(names)
		return CommandResult{Output: strings.Join(names, "  ")}
	case "cat":
		if len(args) == 0 {
			return CommandResult{Output: "usage: cat <file>", IsError: true}
		}
		c, ok := r.WorkingTree[args[0]]
		if !ok {
			return CommandResult{Output: fmt.Sprintf("cat: %s: No such file", args[0]), IsError: true}
		}
		return CommandResult{Output: strings.TrimRight(c, "\n")}
	case "touch":
		if len(args) == 0 {
			return CommandResult{Output: "usage: touch <file>", IsError: true}
		}
		for _, f := range args {
			if _, ok := r.WorkingTree[f]; !ok {
				r.WorkingTree[f] = ""
			}
		}
		return CommandResult{}
	case "echo":
		return CommandResult{Output: strings.Join(args, " ")}
	case "rm":
		if len(args) == 0 {
			return CommandResult{Output: "usage: rm <file>", IsError: true}
		}
		for _, f := range args {
			if strings.HasPrefix(f, "-") {
				continue
			}
			delete(r.WorkingTree, f)
		}
		return CommandResult{}
	case "mkdir":
		return CommandResult{}
	case "help":
		return CommandResult{Output: helpText()}
	case "git":
		if len(args) == 0 {
			return CommandResult{Output: helpText()}
		}
		return r.dispatchGit(args[0], args[1:])
	default:
		return CommandResult{
			Output:  fmt.Sprintf("%s: command not found. Type 'help' or press Cmd+K for Git commands.", cmd),
			IsError: true,
		}
	}
}

func (r *Repo) dispatchGit(sub string, args []string) CommandResult {
	var out string
	var err error

	switch sub {
	case "help", "--help", "-h":
		return CommandResult{Output: helpText()}

	case "init":
		branch := ""
		for i := 0; i < len(args); i++ {
			if (args[i] == "-b" || args[i] == "--initial-branch") && i+1 < len(args) {
				branch = args[i+1]
				i++
			}
		}
		out = r.Init(branch)

	case "clone":
		url := "https://github.com/learngit/starter.git"
		if len(args) > 0 {
			url = args[0]
		}
		r.Init("main")
		rm := r.EnsureRemote("origin", url)
		if len(rm.Commits) == 0 {
			r.WorkingTree["README.md"] = "# Starter Project\n\nCloned from " + url + "\n"
			_, _ = r.Add([]string{"README.md"})
			_, _ = r.Commit("Initial commit", false, false, false)
			_, _ = r.Push(true, false, false, "origin", "main")
		} else {
			out, err = r.Fetch("origin")
			if err == nil {
				tip := rm.Branches[rm.Default]
				if tip != "" {
					r.Branches[rm.Default] = tip
					r.Upstreams[rm.Default] = "origin/" + rm.Default
					_ = r.checkoutTree(tip)
				}
				out = fmt.Sprintf("Cloning into 'repo'...\n%s", out)
			}
		}
		if out == "" && err == nil {
			out = fmt.Sprintf("Cloning into 'repo' from %s...", url)
		}

	case "status":
		out, err = r.Status()

	case "add":
		out, err = r.Add(args)

	case "restore":
		staged := false
		source := ""
		var paths []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch {
			case a == "--staged" || a == "-S":
				staged = true
			case strings.HasPrefix(a, "--source="):
				source = strings.TrimPrefix(a, "--source=")
			case a == "--source" || a == "-s":
				if i+1 < len(args) {
					source = args[i+1]
					i++
				}
			default:
				paths = append(paths, a)
			}
		}
		out, err = r.Restore(staged, source, paths)

	case "rm":
		cached := false
		var paths []string
		for _, a := range args {
			if a == "--cached" {
				cached = true
			} else if !strings.HasPrefix(a, "-") {
				paths = append(paths, a)
			}
		}
		out, err = r.Rm(cached, paths)

	case "mv":
		if len(args) < 2 {
			err = fmt.Errorf("usage: git mv <source> <destination>")
		} else {
			out, err = r.Mv(args[0], args[1])
		}

	case "commit":
		msg := ""
		stageAll := false
		amend := false
		allowEmpty := false
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch a {
			case "-m":
				if i+1 < len(args) {
					msg = args[i+1]
					i++
				}
			case "-a", "--all":
				stageAll = true
			case "-am":
				stageAll = true
				if i+1 < len(args) {
					msg = args[i+1]
					i++
				}
			case "--amend":
				amend = true
			case "--allow-empty":
				allowEmpty = true
			case "--no-edit":
				// keep existing message
			}
		}
		out, err = r.Commit(msg, stageAll, amend, allowEmpty)

	case "log":
		oneline := false
		all := false
		limit := 0
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch {
			case a == "--oneline":
				oneline = true
			case a == "--all":
				all = true
			case a == "--graph" || a == "--decorate":
				// accepted
			case a == "-n" && i+1 < len(args):
				limit, _ = strconv.Atoi(args[i+1])
				i++
			case strings.HasPrefix(a, "-") && len(a) > 1:
				if n, convErr := strconv.Atoi(a[1:]); convErr == nil {
					limit = n
				}
			}
		}
		out, err = r.Log(oneline, all, limit)

	case "show":
		ref := ""
		if len(args) > 0 {
			ref = args[0]
		}
		out, err = r.Show(ref)

	case "diff":
		staged := false
		var refs []string
		for _, a := range args {
			if a == "--staged" || a == "--cached" {
				staged = true
			} else if !strings.HasPrefix(a, "-") {
				refs = append(refs, a)
			}
		}
		out, err = r.Diff(staged, refs)

	case "blame":
		if len(args) == 0 {
			err = fmt.Errorf("usage: git blame <file>")
		} else {
			out, err = r.Blame(args[0])
		}

	case "reflog":
		out, err = r.ReflogText()

	case "rev-parse":
		if len(args) == 0 {
			err = fmt.Errorf("usage: git rev-parse <rev>")
		} else {
			out, err = r.ResolveRef(args[0])
		}

	case "branch":
		all := false
		del := false
		forceDel := false
		rename := false
		var pos []string
		for _, a := range args {
			switch a {
			case "-a", "--all":
				all = true
			case "-d":
				del = true
			case "-D":
				forceDel = true
			case "-m", "-M":
				rename = true
			case "-v", "--list":
				// list
			default:
				pos = append(pos, a)
			}
		}
		switch {
		case del || forceDel:
			if len(pos) == 0 {
				err = fmt.Errorf("fatal: branch name required")
			} else {
				out, err = r.DeleteBranch(pos[0], forceDel)
			}
		case rename:
			if len(pos) == 1 {
				out, err = r.RenameBranch("", pos[0])
			} else if len(pos) >= 2 {
				out, err = r.RenameBranch(pos[0], pos[1])
			} else {
				err = fmt.Errorf("usage: git branch -m [<old>] <new>")
			}
		case len(pos) == 0:
			out, err = r.BranchList(all)
		default:
			start := ""
			if len(pos) > 1 {
				start = pos[1]
			}
			out, err = r.CreateBranch(pos[0], start)
		}

	case "switch":
		create := false
		var pos []string
		for _, a := range args {
			if a == "-c" || a == "-C" || a == "--create" {
				create = true
			} else {
				pos = append(pos, a)
			}
		}
		if len(pos) == 0 {
			err = fmt.Errorf("fatal: missing branch name")
		} else {
			start := ""
			if len(pos) > 1 {
				start = pos[1]
			}
			out, err = r.SwitchTo(pos[0], create, start, false)
		}

	case "checkout":
		create := false
		doubleDash := false
		var pos []string
		for _, a := range args {
			switch {
			case a == "--":
				doubleDash = true
			case a == "-b" || a == "-B":
				create = true
			default:
				pos = append(pos, a)
			}
		}
		if doubleDash && len(pos) > 0 {
			out, err = r.Restore(false, "", pos)
		} else if len(pos) == 0 {
			err = fmt.Errorf("usage: git checkout [-b] <branch|commit>")
		} else if len(pos) == 2 && !create {
			// `git checkout <ref> <file>` or `git checkout -- <file>`
			if _, inWT := r.WorkingTree[pos[1]]; inWT {
				out, err = r.Restore(false, pos[0], []string{pos[1]})
			} else {
				out, err = r.SwitchTo(pos[0], false, pos[1], true)
			}
		} else {
			start := ""
			if len(pos) > 1 {
				start = pos[1]
			}
			out, err = r.SwitchTo(pos[0], create, start, true)
		}

	case "merge":
		noFF := false
		squash := false
		abort := false
		msg := ""
		var pos []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch a {
			case "--no-ff":
				noFF = true
			case "--squash":
				squash = true
			case "--abort":
				abort = true
			case "-m":
				if i+1 < len(args) {
					msg = args[i+1]
					i++
				}
			default:
				pos = append(pos, a)
			}
		}
		target := ""
		if len(pos) > 0 {
			target = pos[0]
		}
		out, err = r.Merge(target, noFF, squash, abort, msg)

	case "rebase":
		interactive := false
		cont := false
		abort := false
		var pos []string
		for _, a := range args {
			switch a {
			case "-i", "--interactive":
				interactive = true
			case "--continue":
				cont = true
			case "--abort":
				abort = true
			default:
				pos = append(pos, a)
			}
		}
		onto := ""
		if len(pos) > 0 {
			onto = pos[0]
		}
		if interactive {
			if onto == "" {
				err = fmt.Errorf("usage: git rebase -i <upstream>")
			} else if rErr := r.requireInit(); rErr != nil {
				err = rErr
			} else {
				baseID, rErr := r.ResolveRef(onto)
				if rErr != nil {
					err = rErr
				} else {
					commits := r.CommitsBetween(baseID, r.HeadCommitID())
					if len(commits) == 0 {
						out = "Nothing to rebase."
					} else {
						return CommandResult{
							Output: fmt.Sprintf("Opened interactive rebase editor (%d commit(s) onto %s).", len(commits), onto),
							OpenRebase: &InteractiveRebasePrompt{
								BaseRef: onto,
								BaseID:  baseID,
								Commits: commits,
							},
						}
					}
				}
			}
		} else {
			out, err = r.Rebase(onto, cont, abort)
		}

	case "cherry-pick":
		if len(args) == 0 {
			err = fmt.Errorf("usage: git cherry-pick <commit>")
		} else {
			out, err = r.CherryPick(args[0])
		}

	case "revert":
		if len(args) == 0 {
			err = fmt.Errorf("usage: git revert <commit>")
		} else {
			out, err = r.Revert(args[0])
		}

	case "reset":
		mode := "mixed"
		var pos []string
		for _, a := range args {
			switch a {
			case "--soft":
				mode = "soft"
			case "--mixed":
				mode = "mixed"
			case "--hard":
				mode = "hard"
			default:
				pos = append(pos, a)
			}
		}
		if len(pos) >= 2 && pos[0] == "HEAD" {
			out, err = r.ResetFiles(pos[1:])
		} else if len(pos) == 1 {
			if _, resolveErr := r.ResolveRef(pos[0]); resolveErr != nil {
				// Might be `git reset <file>`
				if _, inIdx := r.Index[pos[0]]; inIdx {
					out, err = r.ResetFiles(pos)
				} else {
					out, err = r.Reset(mode, pos[0])
				}
			} else {
				out, err = r.Reset(mode, pos[0])
			}
		} else {
			out, err = r.Reset(mode, "HEAD")
		}

	case "stash":
		stashSub := "push"
		msg := ""
		idx := 0
		var pos []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch {
			case a == "-m" && i+1 < len(args):
				msg = args[i+1]
				i++
			default:
				pos = append(pos, a)
			}
		}
		if len(pos) > 0 {
			stashSub = pos[0]
			if len(pos) > 1 {
				if n, ok := parseStashRef(pos[1]); ok {
					idx = n
				} else if stashSub == "push" || stashSub == "save" {
					msg = pos[1]
				}
			}
		}
		out, err = r.Stash(stashSub, msg, idx)

	case "tag":
		annotated := false
		del := false
		msg := ""
		var pos []string
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch a {
			case "-a":
				annotated = true
			case "-d":
				del = true
			case "-m":
				if i+1 < len(args) {
					msg = args[i+1]
					i++
				}
			default:
				pos = append(pos, a)
			}
		}
		name, target := "", ""
		if len(pos) > 0 {
			name = pos[0]
		}
		if len(pos) > 1 {
			target = pos[1]
		}
		out, err = r.TagCmd(name, target, msg, annotated, del)

	case "remote":
		out, err = r.RemoteCmd(args)

	case "fetch":
		remote := "origin"
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				remote = a
				break
			}
		}
		out, err = r.Fetch(remote)

	case "pull":
		rebase := false
		var pos []string
		for _, a := range args {
			if a == "--rebase" || a == "-r" {
				rebase = true
			} else if !strings.HasPrefix(a, "-") {
				pos = append(pos, a)
			}
		}
		remote, branch := "", ""
		if len(pos) > 0 {
			remote = pos[0]
		}
		if len(pos) > 1 {
			branch = pos[1]
		}
		out, err = r.Pull(rebase, remote, branch)

	case "push":
		setUpstream := false
		force := false
		tags := false
		var pos []string
		for _, a := range args {
			switch a {
			case "-u", "--set-upstream":
				setUpstream = true
			case "-f", "--force", "--force-with-lease":
				force = true
			case "--tags":
				tags = true
			default:
				pos = append(pos, a)
			}
		}
		remote, branch := "", ""
		if len(pos) > 0 {
			remote = pos[0]
		}
		if len(pos) > 1 {
			branch = pos[1]
		}
		out, err = r.Push(setUpstream, force, tags, remote, branch)

	case "bisect":
		if len(args) == 0 {
			err = fmt.Errorf("usage: git bisect [start|bad|good|reset]")
		} else {
			ref := ""
			if len(args) > 1 {
				ref = args[1]
			}
			out, err = r.BisectCmd(args[0], ref)
		}

	case "config":
		out, err = r.handleConfig(args)

	default:
		hint := suggestSubcommand(sub)
		if hint != "" {
			err = fmt.Errorf("git: '%s' is not a git command. Did you mean '%s'?", sub, hint)
		} else {
			err = fmt.Errorf("git: '%s' is not a git command. See 'help' or press Cmd+K.", sub)
		}
	}

	if err != nil {
		return CommandResult{Output: err.Error(), IsError: true}
	}
	return CommandResult{Output: out}
}

func parseStashRef(s string) (int, bool) {
	if strings.HasPrefix(s, "stash@{") && strings.HasSuffix(s, "}") {
		n, err := strconv.Atoi(s[7 : len(s)-1])
		return n, err == nil
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func (r *Repo) handleConfig(args []string) (string, error) {
	var pos []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return fmt.Sprintf("user.name=%s\nuser.email=%s", r.UserName, r.UserEmail), nil
	}
	key := pos[0]
	if len(pos) == 1 {
		switch key {
		case "user.name":
			return r.UserName, nil
		case "user.email":
			return r.UserEmail, nil
		default:
			return "", nil
		}
	}
	val := pos[1]
	switch key {
	case "user.name":
		r.UserName = val
	case "user.email":
		r.UserEmail = val
	}
	return fmt.Sprintf("Set %s = %s", key, val), nil
}

var gitSubcommands = []string{
	"init", "clone", "status", "add", "restore", "rm", "mv", "commit",
	"log", "show", "diff", "blame", "reflog", "rev-parse",
	"branch", "switch", "checkout", "merge", "rebase", "cherry-pick", "revert",
	"reset", "stash", "tag", "remote", "fetch", "pull", "push", "bisect", "config",
}

func suggestSubcommand(bad string) string {
	best := ""
	bestDist := 3
	for _, cand := range gitSubcommands {
		d := levenshtein(bad, cand)
		if d < bestDist {
			bestDist = d
			best = cand
		}
	}
	return best
}

func levenshtein(a, b string) int {
	la, lb := len(a), len(b)
	dp := make([][]int, la+1)
	for i := range dp {
		dp[i] = make([]int, lb+1)
		dp[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			m := dp[i-1][j] + 1
			if dp[i][j-1]+1 < m {
				m = dp[i][j-1] + 1
			}
			if dp[i-1][j-1]+cost < m {
				m = dp[i-1][j-1] + cost
			}
			dp[i][j] = m
		}
	}
	return dp[la][lb]
}

// Autocomplete returns completion candidates for the current terminal input.
func (r *Repo) Autocomplete(input string) []string {
	trimmed := strings.TrimLeft(input, " ")
	fields := strings.Fields(trimmed)
	trailingSpace := strings.HasSuffix(input, " ")

	if len(fields) == 0 {
		return []string{"git ", "ls", "cat ", "help"}
	}
	if len(fields) == 1 && !trailingSpace {
		base := []string{"git", "ls", "cat", "touch", "echo", "rm", "clear", "help", "pwd"}
		return filterPrefix(base, fields[0])
	}
	if fields[0] == "git" {
		if len(fields) == 1 && trailingSpace {
			return append([]string(nil), gitSubcommands...)
		}
		if len(fields) == 2 && !trailingSpace {
			return filterPrefix(gitSubcommands, fields[1])
		}
		// Suggest branches, tags, remotes, or working tree files
		prefix := ""
		if !trailingSpace {
			prefix = fields[len(fields)-1]
		}
		var cands []string
		for b := range r.Branches {
			cands = append(cands, b)
		}
		for t := range r.Tags {
			cands = append(cands, t)
		}
		for rName, rm := range r.RemoteTracking {
			for b := range rm {
				cands = append(cands, rName+"/"+b)
			}
		}
		for f := range r.WorkingTree {
			cands = append(cands, f)
		}
		sort.Strings(cands)
		return filterPrefix(cands, prefix)
	}
	// File completion for cat/touch/rm
	prefix := ""
	if !trailingSpace {
		prefix = fields[len(fields)-1]
	}
	var files []string
	for f := range r.WorkingTree {
		files = append(files, f)
	}
	sort.Strings(files)
	return filterPrefix(files, prefix)
}

func filterPrefix(items []string, prefix string) []string {
	var out []string
	for _, it := range items {
		if strings.HasPrefix(it, prefix) {
			out = append(out, it)
		}
	}
	return out
}

func helpText() string {
	return `LearnGit Simulated Shell — Available Commands:
  Git Basics:    git init, git status, git add, git commit, git restore, git rm, git mv
  Inspection:    git log [--oneline] [--all], git show, git diff [--staged], git blame, git reflog
  Branching:     git branch, git switch [-c], git checkout [-b], git merge [--no-ff|--squash|--abort]
  Rewriting:     git rebase [-i], git cherry-pick, git revert, git reset [--soft|--mixed|--hard]
  Tools:         git stash [push|pop|apply|list|drop], git tag [-a -m], git bisect [start|bad|good|reset]
  Remotes:       git remote [-v|add], git fetch, git pull [--rebase], git push [-u|--force|--tags]
  Shell Utils:   ls, cat <file>, touch <file>, echo "text" > file, rm <file>, clear, help

Tip: Press Tab to autocomplete, Up/Down for command history, or Cmd+K for the Command Reference.`
}
