package git

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

func (r *Repo) requireInit() error {
	if !r.Initialized {
		return fmt.Errorf("fatal: not a git repository (or any of the parent directories): .git")
	}
	return nil
}

func (r *Repo) nextTimestamp() int64 {
	r.Clock += 60
	return r.Clock
}

func (r *Repo) createCommit(parents []string, message string, tree map[string]string) *Commit {
	r.Seq++
	ts := r.nextTimestamp()
	id := computeCommitID(parents, message, r.UserName, ts, r.Seq, tree)
	c := &Commit{
		ID:        id,
		Parents:   parents,
		Message:   message,
		Author:    r.UserName,
		Email:     r.UserEmail,
		Timestamp: ts,
		Seq:       r.Seq,
		Tree:      CloneMap(tree),
	}
	r.Commits[id] = c
	r.CommitOrder = append(r.CommitOrder, id)
	return c
}

// Init initializes the repository (like `git init`).
func (r *Repo) Init(defaultBranch string) string {
	if defaultBranch == "" {
		defaultBranch = r.DefaultBranch
		if defaultBranch == "" {
			defaultBranch = "main"
		}
	}
	if r.Initialized {
		return fmt.Sprintf("Reinitialized existing Git repository in ~/repo/.git/ (branch %s)", r.CurrentBranch)
	}
	r.Initialized = true
	r.DefaultBranch = defaultBranch
	r.HeadRef = "branch"
	r.CurrentBranch = defaultBranch
	if r.Branches == nil {
		r.Branches = make(map[string]string)
	}
	return fmt.Sprintf("Initialized empty Git repository in ~/repo/.git/ (initial branch '%s')", defaultBranch)
}

// parseGitignore returns non-empty patterns from .gitignore in working tree.
func (r *Repo) gitignorePatterns() []string {
	raw, ok := r.WorkingTree[".gitignore"]
	if !ok {
		return nil
	}
	var pats []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pats = append(pats, line)
	}
	return pats
}

// IsIgnored checks whether a path matches .gitignore (note: tracked files are never ignored).
func (r *Repo) IsIgnored(path string) bool {
	if _, inHead := r.HeadTree()[path]; inHead {
		return false
	}
	if _, inIdx := r.Index[path]; inIdx {
		return false
	}
	pats := r.gitignorePatterns()
	for _, pat := range pats {
		p := strings.TrimPrefix(pat, "./")
		p = strings.TrimPrefix(p, "/")
		if strings.HasSuffix(p, "/") {
			dir := strings.TrimSuffix(p, "/")
			if path == dir || strings.HasPrefix(path, dir+"/") {
				return true
			}
			continue
		}
		if matched, _ := filepath.Match(p, path); matched {
			return true
		}
		if matched, _ := filepath.Match(p, filepath.Base(path)); matched {
			return true
		}
		if strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// StatusList returns sorted per-file status across HEAD, Index, and WorkingTree.
func (r *Repo) StatusList() []FileStatus {
	head := r.HeadTree()
	pathsMap := make(map[string]struct{})
	for p := range head {
		pathsMap[p] = struct{}{}
	}
	for p := range r.Index {
		pathsMap[p] = struct{}{}
	}
	for p := range r.WorkingTree {
		pathsMap[p] = struct{}{}
	}
	paths := make([]string, 0, len(pathsMap))
	for p := range pathsMap {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var out []FileStatus
	for _, p := range paths {
		hv, inH := head[p]
		iv, inI := r.Index[p]
		wv, inW := r.WorkingTree[p]

		fs := FileStatus{
			Path:       p,
			Staged:     ChangeUnmodified,
			Unstaged:   ChangeUnmodified,
			InConflict: r.Conflicts[p],
		}

		if fs.InConflict {
			fs.Staged = ChangeConflict
			fs.Unstaged = ChangeConflict
			out = append(out, fs)
			continue
		}

		if !inH && !inI && inW {
			if r.IsIgnored(p) {
				fs.Ignored = true
			} else {
				fs.Unstaged = ChangeUntracked
			}
			out = append(out, fs)
			continue
		}

		// Staged change: HEAD vs Index
		if !inH && inI {
			fs.Staged = ChangeAdded
		} else if inH && !inI {
			fs.Staged = ChangeDeleted
		} else if inH && inI && hv != iv {
			fs.Staged = ChangeModified
		}

		// Unstaged change: Index vs WorkingTree
		if inI && !inW {
			fs.Unstaged = ChangeDeleted
		} else if inI && inW && iv != wv {
			fs.Unstaged = ChangeModified
		} else if !inI && inW {
			if r.IsIgnored(p) {
				fs.Ignored = true
			} else {
				fs.Unstaged = ChangeUntracked
			}
		}

		if fs.Staged != ChangeUnmodified || fs.Unstaged != ChangeUnmodified {
			out = append(out, fs)
		}
	}
	return out
}

// Status renders `git status`.
func (r *Repo) Status() (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	var sb strings.Builder
	if r.HeadRef == "detached" {
		fmt.Fprintf(&sb, "HEAD detached at %s\n", r.DetachedHead)
	} else {
		fmt.Fprintf(&sb, "On branch %s\n", r.CurrentBranch)
		if up, ok := r.Upstreams[r.CurrentBranch]; ok {
			r.writeTrackingSummary(&sb, r.CurrentBranch, up)
		}
	}
	if r.HeadCommitID() == "" {
		sb.WriteString("\nNo commits yet\n")
	}
	if r.MergeHead != "" {
		if len(r.Conflicts) > 0 {
			sb.WriteString("You have unmerged paths.\n  (fix conflicts and run \"git commit\")\n  (use \"git merge --abort\" to abort the merge)\n")
		} else {
			sb.WriteString("All conflicts fixed but you are still merging.\n  (use \"git commit\" to conclude merge)\n")
		}
	}
	if r.RebaseState != nil && r.RebaseState.Active {
		fmt.Fprintf(&sb, "interactive rebase in progress; onto %s\n", r.RebaseState.Onto)
		sb.WriteString("  (fix conflicts, \"git add\" them, and run \"git rebase --continue\")\n")
	}
	if r.Bisect != nil && r.Bisect.Active {
		fmt.Fprintf(&sb, "You are currently bisecting (HEAD at %s).\n", r.Bisect.Current)
	}

	statuses := r.StatusList()
	var conflicts, staged, unstaged, untracked []FileStatus
	for _, s := range statuses {
		if s.Ignored {
			continue
		}
		if s.InConflict {
			conflicts = append(conflicts, s)
			continue
		}
		if s.Staged != ChangeUnmodified {
			staged = append(staged, s)
		}
		if s.Unstaged == ChangeUntracked {
			untracked = append(untracked, s)
		} else if s.Unstaged != ChangeUnmodified {
			unstaged = append(unstaged, s)
		}
	}

	if len(conflicts) > 0 {
		sb.WriteString("\nUnmerged paths:\n")
		for _, s := range conflicts {
			fmt.Fprintf(&sb, "  both modified:   %s\n", s.Path)
		}
	}
	if len(staged) > 0 {
		sb.WriteString("\nChanges to be committed:\n")
		for _, s := range staged {
			fmt.Fprintf(&sb, "  %-10s %s\n", string(s.Staged)+":", s.Path)
		}
	}
	if len(unstaged) > 0 {
		sb.WriteString("\nChanges not staged for commit:\n")
		for _, s := range unstaged {
			fmt.Fprintf(&sb, "  %-10s %s\n", string(s.Unstaged)+":", s.Path)
		}
	}
	if len(untracked) > 0 {
		sb.WriteString("\nUntracked files:\n")
		for _, s := range untracked {
			fmt.Fprintf(&sb, "  %s\n", s.Path)
		}
	}

	if len(conflicts) == 0 && len(staged) == 0 && len(unstaged) == 0 && len(untracked) == 0 {
		sb.WriteString("\nnothing to commit, working tree clean")
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

func (r *Repo) writeTrackingSummary(sb *strings.Builder, branch, upstream string) {
	localID := r.Branches[branch]
	upID, err := r.ResolveRef(upstream)
	if err != nil || upID == "" || localID == "" {
		return
	}
	if localID == upID {
		fmt.Fprintf(sb, "Your branch is up to date with '%s'.\n", upstream)
		return
	}
	ahead := len(r.CommitsBetween(upID, localID))
	behind := len(r.CommitsBetween(localID, upID))
	if ahead > 0 && behind == 0 {
		fmt.Fprintf(sb, "Your branch is ahead of '%s' by %d commit(s).\n", upstream, ahead)
	} else if behind > 0 && ahead == 0 {
		fmt.Fprintf(sb, "Your branch is behind '%s' by %d commit(s).\n", upstream, behind)
	} else if ahead > 0 && behind > 0 {
		fmt.Fprintf(sb, "Your branch and '%s' have diverged (%d ahead, %d behind).\n", upstream, ahead, behind)
	}
}

// Add stages matching paths (`.`, `-A`, `--all`, or specific files/globs).
func (r *Repo) Add(paths []string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", fmt.Errorf("Nothing specified, nothing added.\nMaybe you wanted to say 'git add .'?")
	}

	stageAll := false
	for _, p := range paths {
		if p == "." || p == "-A" || p == "--all" {
			stageAll = true
		}
	}

	if stageAll {
		// Stage all modified/untracked non-ignored files, and stage deletions
		for p, content := range r.WorkingTree {
			if r.IsIgnored(p) {
				continue
			}
			if r.Conflicts[p] {
				if hasConflictMarkers(content) {
					return "", fmt.Errorf("error: '%s' still contains conflict markers (<<<<<<< / ======= / >>>>>>>). Resolve them before staging", p)
				}
				delete(r.Conflicts, p)
			}
			r.Index[p] = content
		}
		for p := range r.Index {
			if _, ok := r.WorkingTree[p]; !ok {
				delete(r.Index, p)
				delete(r.Conflicts, p)
			}
		}
		return "Staged all changes.", nil
	}

	var staged []string
	for _, target := range paths {
		target = strings.TrimPrefix(target, "./")
		matchedAny := false
		if content, ok := r.WorkingTree[target]; ok {
			matchedAny = true
			if r.Conflicts[target] && hasConflictMarkers(content) {
				return "", fmt.Errorf("error: '%s' still contains conflict markers. Resolve them before running git add", target)
			}
			delete(r.Conflicts, target)
			r.Index[target] = content
			staged = append(staged, target)
			continue
		}
		// Check if deleted from working tree but present in index
		if _, ok := r.Index[target]; ok {
			matchedAny = true
			delete(r.Index, target)
			delete(r.Conflicts, target)
			staged = append(staged, target)
			continue
		}
		// Directory or glob match
		for p, content := range r.WorkingTree {
			if r.IsIgnored(p) {
				continue
			}
			if strings.HasPrefix(p, strings.TrimSuffix(target, "/")+"/") || matchGlob(target, p) {
				matchedAny = true
				delete(r.Conflicts, p)
				r.Index[p] = content
				staged = append(staged, p)
			}
		}
		if !matchedAny {
			return "", fmt.Errorf("fatal: pathspec '%s' did not match any files", target)
		}
	}
	return fmt.Sprintf("Staged: %s", strings.Join(staged, ", ")), nil
}

func hasConflictMarkers(content string) bool {
	return strings.Contains(content, "<<<<<<< ") &&
		strings.Contains(content, "\n=======\n") &&
		strings.Contains(content, "\n>>>>>>> ")
}

func matchGlob(pattern, path string) bool {
	ok, _ := filepath.Match(pattern, path)
	return ok
}

// Restore implements `git restore [--staged] [--source=<ref>] <paths...>`.
func (r *Repo) Restore(staged bool, source string, paths []string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", fmt.Errorf("fatal: you must specify path(s) to restore")
	}

	var srcTree map[string]string
	if source != "" {
		id, err := r.ResolveRef(source)
		if err != nil {
			return "", err
		}
		srcTree = r.Commits[id].Tree
	} else if staged {
		srcTree = r.HeadTree()
	} else {
		srcTree = r.Index
	}

	var restored []string
	for _, p := range paths {
		if p == "." {
			if staged {
				r.Index = CloneMap(srcTree)
			} else {
				for k := range r.WorkingTree {
					if _, inIdx := srcTree[k]; inIdx {
						r.WorkingTree[k] = srcTree[k]
					}
				}
				for k, v := range srcTree {
					r.WorkingTree[k] = v
				}
			}
			return "Restored all paths.", nil
		}

		v, inSrc := srcTree[p]
		if staged {
			if inSrc {
				r.Index[p] = v
			} else {
				delete(r.Index, p)
			}
			restored = append(restored, p)
		} else {
			if !inSrc {
				return "", fmt.Errorf("error: pathspec '%s' did not match any tracked file", p)
			}
			r.WorkingTree[p] = v
			restored = append(restored, p)
		}
	}
	if staged {
		return fmt.Sprintf("Unstaged: %s", strings.Join(restored, ", ")), nil
	}
	return fmt.Sprintf("Restored working tree: %s", strings.Join(restored, ", ")), nil
}

// Rm removes files from working tree and index (`git rm [--cached] <paths...>`).
func (r *Repo) Rm(cached bool, paths []string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", fmt.Errorf("fatal: specify a file to remove")
	}
	var removed []string
	for _, p := range paths {
		_, inIdx := r.Index[p]
		_, inWT := r.WorkingTree[p]
		if !inIdx && !inWT {
			return "", fmt.Errorf("fatal: pathspec '%s' did not match any files", p)
		}
		delete(r.Index, p)
		delete(r.Conflicts, p)
		if !cached {
			delete(r.WorkingTree, p)
		}
		removed = append(removed, p)
	}
	return fmt.Sprintf("rm '%s'", strings.Join(removed, "', '")), nil
}

// Mv renames/moves a tracked file (`git mv <src> <dst>`).
func (r *Repo) Mv(src, dst string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	v, ok := r.WorkingTree[src]
	if !ok {
		return "", fmt.Errorf("fatal: bad source, source=%s, destination=%s", src, dst)
	}
	delete(r.WorkingTree, src)
	delete(r.Index, src)
	r.WorkingTree[dst] = v
	r.Index[dst] = v
	return fmt.Sprintf("Renamed %s -> %s", src, dst), nil
}

// Commit creates a new commit (`git commit [-m msg] [-a] [--amend] [--allow-empty]`).
func (r *Repo) Commit(message string, stageAllTracked, amend, allowEmpty bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(r.Conflicts) > 0 {
		return "", fmt.Errorf("error: Committing is not possible because you have unmerged files.\nhint: Fix them up, then run 'git add <file>' and 'git commit'")
	}

	if stageAllTracked {
		for p := range r.Index {
			if wv, ok := r.WorkingTree[p]; ok {
				r.Index[p] = wv
			} else {
				delete(r.Index, p)
			}
		}
	}

	headID := r.HeadCommitID()
	if amend {
		if headID == "" {
			return "", fmt.Errorf("fatal: You have nothing to amend")
		}
		prev := r.Commits[headID]
		if message == "" {
			message = prev.Message
		}
		parents := make([]string, len(prev.Parents))
		copy(parents, prev.Parents)
		c := r.createCommit(parents, message, r.Index)
		r.setHeadTarget(c.ID)
		r.recordReflog(c.ID, "commit (amend)", message)
		return fmt.Sprintf("[%s %s] %s", r.HeadLabel(), c.ID, c.Message), nil
	}

	if message == "" && r.MergeMessage != "" {
		message = r.MergeMessage
	}
	if strings.TrimSpace(message) == "" {
		return "", fmt.Errorf("error: please provide a commit message with -m \"...\"")
	}

	// Check if anything changed vs HEAD (unless merging or --allow-empty)
	if headID != "" && r.MergeHead == "" && !allowEmpty {
		if mapsEqual(r.Commits[headID].Tree, r.Index) {
			return "", fmt.Errorf("nothing to commit (use \"git add\" to stage changes, or \"--allow-empty\")")
		}
	}
	if headID == "" && len(r.Index) == 0 && !allowEmpty {
		return "", fmt.Errorf("nothing staged to commit (use \"git add <file>\" first)")
	}

	var parents []string
	if headID != "" {
		parents = append(parents, headID)
	}
	if r.MergeHead != "" {
		parents = append(parents, r.MergeHead)
	}

	c := r.createCommit(parents, message, r.Index)
	r.setHeadTarget(c.ID)
	r.MergeHead = ""
	r.MergeMessage = ""
	r.CherryPickHead = ""
	r.recordReflog(c.ID, "commit", message)

	if headID == "" {
		return fmt.Sprintf("[%s (root-commit) %s] %s", r.HeadLabel(), c.ID, c.Message), nil
	}
	return fmt.Sprintf("[%s %s] %s", r.HeadLabel(), c.ID, c.Message), nil
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

// Log formats commit history (`git log [--oneline] [--all] [-n N]`).
func (r *Repo) Log(oneline, all bool, limit int) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	var tips []string
	if all {
		for _, id := range r.Branches {
			tips = append(tips, id)
		}
		for _, rm := range r.RemoteTracking {
			for _, id := range rm {
				tips = append(tips, id)
			}
		}
		if h := r.HeadCommitID(); h != "" {
			tips = append(tips, h)
		}
	} else {
		h := r.HeadCommitID()
		if h == "" {
			return "", fmt.Errorf("fatal: your current branch '%s' does not have any commits yet", r.CurrentBranch)
		}
		tips = append(tips, h)
	}

	reachable := r.ReachableFrom(tips...)
	if len(reachable) == 0 {
		return "No commits yet.", nil
	}

	// Order newest first by Seq
	var commits []*Commit
	for id := range reachable {
		if c := r.Commits[id]; c != nil {
			commits = append(commits, c)
		}
	}
	sort.Slice(commits, func(i, j int) bool {
		return commits[i].Seq > commits[j].Seq
	})
	if limit > 0 && len(commits) > limit {
		commits = commits[:limit]
	}

	var sb strings.Builder
	for i, c := range commits {
		decos := r.commitDecorations(c.ID)
		decoStr := ""
		if len(decos) > 0 {
			decoStr = " (" + strings.Join(decos, ", ") + ")"
		}
		if oneline {
			fmt.Fprintf(&sb, "%s%s %s\n", c.ID, decoStr, c.Message)
		} else {
			if i > 0 {
				sb.WriteByte('\n')
			}
			fmt.Fprintf(&sb, "commit %s%s\n", c.ID, decoStr)
			if len(c.Parents) > 1 {
				fmt.Fprintf(&sb, "Merge: %s\n", strings.Join(c.Parents, " "))
			}
			fmt.Fprintf(&sb, "Author: %s <%s>\n\n    %s\n", c.Author, c.Email, c.Message)
		}
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

func (r *Repo) commitDecorations(commitID string) []string {
	var decos []string
	headID := r.HeadCommitID()
	if headID == commitID {
		if r.HeadRef == "detached" {
			decos = append(decos, "HEAD")
		} else {
			decos = append(decos, "HEAD -> "+r.CurrentBranch)
		}
	}
	var branches []string
	for b, id := range r.Branches {
		if id == commitID && !(r.HeadRef == "branch" && b == r.CurrentBranch) {
			branches = append(branches, b)
		}
	}
	sort.Strings(branches)
	decos = append(decos, branches...)

	var remotes []string
	for rName, rm := range r.RemoteTracking {
		for b, id := range rm {
			if id == commitID {
				remotes = append(remotes, rName+"/"+b)
			}
		}
	}
	sort.Strings(remotes)
	decos = append(decos, remotes...)

	var tags []string
	for name, t := range r.Tags {
		if t.Target == commitID {
			tags = append(tags, "tag: "+name)
		}
	}
	sort.Strings(tags)
	decos = append(decos, tags...)
	return decos
}

// Show displays commit details and diff (`git show [ref]`).
func (r *Repo) Show(ref string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if ref == "" {
		ref = "HEAD"
	}
	// Annotated tag support
	if tag, ok := r.Tags[ref]; ok && tag.Annotated {
		id, err := r.ResolveRef(ref)
		if err != nil {
			return "", err
		}
		commitOut, _ := r.Show(id)
		return fmt.Sprintf("tag %s\nTagger: %s\n\n%s\n\n%s", tag.Name, tag.Tagger, tag.Message, commitOut), nil
	}

	id, err := r.ResolveRef(ref)
	if err != nil {
		return "", err
	}
	c := r.Commits[id]
	var parentTree map[string]string
	if len(c.Parents) > 0 && r.Commits[c.Parents[0]] != nil {
		parentTree = r.Commits[c.Parents[0]].Tree
	} else {
		parentTree = map[string]string{}
	}
	diffs := ComputeTreeDiff(parentTree, c.Tree)
	var sb strings.Builder
	fmt.Fprintf(&sb, "commit %s\nAuthor: %s <%s>\n\n    %s\n", c.ID, c.Author, c.Email, c.Message)
	if u := FormatUnifiedDiff(diffs); u != "" {
		sb.WriteString("\n" + u)
	}
	return sb.String(), nil
}

// Diff computes unified diff (`git diff [--staged] [r1 [r2]]`).
func (r *Repo) Diff(staged bool, refs []string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	var oldTree, newTree map[string]string
	switch len(refs) {
	case 0:
		if staged {
			oldTree = r.HeadTree()
			newTree = r.Index
		} else {
			oldTree = r.Index
			newTree = r.WorkingTree
		}
	case 1:
		id, err := r.ResolveRef(refs[0])
		if err != nil {
			return "", err
		}
		oldTree = r.Commits[id].Tree
		newTree = r.WorkingTree
	default:
		id1, err := r.ResolveRef(refs[0])
		if err != nil {
			return "", err
		}
		id2, err := r.ResolveRef(refs[1])
		if err != nil {
			return "", err
		}
		oldTree = r.Commits[id1].Tree
		newTree = r.Commits[id2].Tree
	}
	diffs := ComputeTreeDiff(oldTree, newTree)
	if len(diffs) == 0 {
		return "", nil
	}
	return FormatUnifiedDiff(diffs), nil
}

// Blame attributes each line of a file to the earliest/most recent commit introducing it.
func (r *Repo) Blame(path string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	headID := r.HeadCommitID()
	if headID == "" {
		return "", fmt.Errorf("fatal: no commits yet")
	}
	curContent, ok := r.Commits[headID].Tree[path]
	if !ok {
		return "", fmt.Errorf("fatal: no such path '%s' in HEAD", path)
	}

	// Collect first-parent chain oldest -> newest
	var chain []*Commit
	cur := headID
	for cur != "" {
		c := r.Commits[cur]
		if c == nil {
			break
		}
		chain = append([]*Commit{c}, chain...)
		if len(c.Parents) == 0 {
			break
		}
		cur = c.Parents[0]
	}

	lines := splitLines(curContent)
	var sb strings.Builder
	for i, line := range lines {
		owner := r.Commits[headID]
		for _, c := range chain {
			if content, exists := c.Tree[path]; exists {
				cLines := splitLines(content)
				found := false
				for _, cl := range cLines {
					if cl == line {
						found = true
						break
					}
				}
				if found {
					owner = c
					break
				}
			}
		}
		fmt.Fprintf(&sb, "%s (%-12s %3d) %s\n", owner.ID, owner.Author, i+1, line)
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

// ReflogText formats HEAD reflog (`git reflog`).
func (r *Repo) ReflogText() (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(r.Reflog) == 0 {
		return "Reflog is empty.", nil
	}
	var sb strings.Builder
	for i, e := range r.Reflog {
		fmt.Fprintf(&sb, "%s HEAD@{%d}: %s: %s\n", e.Hash, i, e.Action, e.Message)
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

// BranchList returns formatted `git branch [-a]` output.
func (r *Repo) BranchList(all bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	var sb strings.Builder
	if r.HeadRef == "detached" {
		fmt.Fprintf(&sb, "* (HEAD detached at %s)\n", r.DetachedHead)
	}
	names := make([]string, 0, len(r.Branches))
	for name := range r.Branches {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		prefix := "  "
		if r.HeadRef == "branch" && r.CurrentBranch == name {
			prefix = "* "
		}
		fmt.Fprintf(&sb, "%s%s\n", prefix, name)
	}
	if all {
		var remotes []string
		for rName, rm := range r.RemoteTracking {
			for b := range rm {
				remotes = append(remotes, fmt.Sprintf("remotes/%s/%s", rName, b))
			}
		}
		sort.Strings(remotes)
		for _, rn := range remotes {
			fmt.Fprintf(&sb, "  %s\n", rn)
		}
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

// CreateBranch creates a branch pointing to targetRef (or HEAD).
func (r *Repo) CreateBranch(name, targetRef string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if name == "" || strings.ContainsAny(name, " \t~^:") {
		return "", fmt.Errorf("fatal: '%s' is not a valid branch name", name)
	}
	if _, exists := r.Branches[name]; exists {
		return "", fmt.Errorf("fatal: a branch named '%s' already exists", name)
	}
	targetID := r.HeadCommitID()
	if targetRef != "" {
		var err error
		targetID, err = r.ResolveRef(targetRef)
		if err != nil {
			return "", err
		}
	}
	if targetID == "" {
		return "", fmt.Errorf("fatal: not a valid object name: 'HEAD' (make an initial commit first)")
	}
	r.Branches[name] = targetID
	return fmt.Sprintf("Created branch '%s' at %s", name, targetID), nil
}

// DeleteBranch deletes a branch (`git branch -d/-D <name>`).
func (r *Repo) DeleteBranch(name string, force bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if r.HeadRef == "branch" && r.CurrentBranch == name {
		return "", fmt.Errorf("error: Cannot delete branch '%s' checked out at current worktree", name)
	}
	id, ok := r.Branches[name]
	if !ok {
		return "", fmt.Errorf("error: branch '%s' not found", name)
	}
	if !force {
		headID := r.HeadCommitID()
		if !r.IsAncestor(id, headID) {
			return "", fmt.Errorf("error: The branch '%s' is not fully merged.\nIf you are sure you want to delete it, run 'git branch -D %s'", name, name)
		}
	}
	delete(r.Branches, name)
	delete(r.Upstreams, name)
	return fmt.Sprintf("Deleted branch %s (was %s).", name, id), nil
}

// RenameBranch renames current or named branch (`git branch -m`).
func (r *Repo) RenameBranch(oldName, newName string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if oldName == "" {
		oldName = r.CurrentBranch
	}
	if newName == "" {
		return "", fmt.Errorf("fatal: missing new branch name")
	}
	if _, exists := r.Branches[newName]; exists {
		return "", fmt.Errorf("fatal: a branch named '%s' already exists", newName)
	}
	id, ok := r.Branches[oldName]
	if ok {
		delete(r.Branches, oldName)
		r.Branches[newName] = id
	}
	if up, hasUp := r.Upstreams[oldName]; hasUp {
		delete(r.Upstreams, oldName)
		r.Upstreams[newName] = up
	}
	if r.CurrentBranch == oldName {
		r.CurrentBranch = newName
	}
	return fmt.Sprintf("Renamed branch '%s' to '%s'", oldName, newName), nil
}

// SwitchTo switches to branch or commit (checkout/switch).
func (r *Repo) SwitchTo(target string, create bool, startPoint string, allowDetached bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(r.Conflicts) > 0 {
		return "", fmt.Errorf("error: you need to resolve your current index first (unmerged files)")
	}

	if target == "-" {
		if r.PrevBranch == "" {
			return "", fmt.Errorf("fatal: no previous branch to switch to")
		}
		target = r.PrevBranch
	}

	if create {
		if _, err := r.CreateBranch(target, startPoint); err != nil {
			return "", err
		}
	}

	// Branch exists
	if targetID, ok := r.Branches[target]; ok {
		if err := r.checkoutTree(targetID); err != nil {
			return "", err
		}
		if r.HeadRef == "branch" && r.CurrentBranch != target {
			r.PrevBranch = r.CurrentBranch
		}
		r.HeadRef = "branch"
		r.CurrentBranch = target
		r.recordReflog(targetID, "checkout", "moving to "+target)
		return fmt.Sprintf("Switched to branch '%s'", target), nil
	}

	// Remote tracking branch DWIM (e.g. git switch feature when origin/feature exists)
	if !create && !allowDetached {
		if id, ok := r.RemoteTracking["origin"][target]; ok {
			r.Branches[target] = id
			r.Upstreams[target] = "origin/" + target
			if err := r.checkoutTree(id); err != nil {
				return "", err
			}
			r.PrevBranch = r.CurrentBranch
			r.HeadRef = "branch"
			r.CurrentBranch = target
			r.recordReflog(id, "checkout", "tracking origin/"+target)
			return fmt.Sprintf("Branch '%s' set up to track remote branch '%s' from 'origin'.\nSwitched to a new branch '%s'", target, target, target), nil
		}
	}

	if !allowDetached {
		return "", fmt.Errorf("fatal: invalid reference: %s", target)
	}

	// Detached HEAD checkout
	targetID, err := r.ResolveRef(target)
	if err != nil {
		return "", fmt.Errorf("error: pathspec '%s' did not match any branch, tag, or commit", target)
	}
	if err := r.checkoutTree(targetID); err != nil {
		return "", err
	}
	if r.HeadRef == "branch" {
		r.PrevBranch = r.CurrentBranch
	}
	r.HeadRef = "detached"
	r.DetachedHead = targetID
	r.CurrentBranch = ""
	r.recordReflog(targetID, "checkout", "moving to "+target)
	return fmt.Sprintf("Note: switching to '%s'.\nYou are in 'detached HEAD' state at %s.", target, targetID), nil
}

func (r *Repo) checkoutTree(targetCommitID string) error {
	targetCommit := r.Commits[targetCommitID]
	if targetCommit == nil {
		return fmt.Errorf("fatal: commit '%s' not found", targetCommitID)
	}
	headTree := r.HeadTree()
	// Check if local uncommitted changes would be overwritten by target commit
	for path, wtVal := range r.WorkingTree {
		if r.IsIgnored(path) {
			continue
		}
		hv, inHead := headTree[path]
		tv, inTarget := targetCommit.Tree[path]
		idxVal, inIdx := r.Index[path]
		dirty := (inHead && wtVal != hv) || (inIdx && idxVal != hv) || (!inHead && inIdx)
		if dirty && (!inTarget || tv != wtVal) && tv != hv {
			return fmt.Errorf("error: Your local changes to the following files would be overwritten by checkout:\n\t%s\nPlease commit your changes or stash them before you switch branches", path)
		}
	}

	// Apply target tree while preserving non-conflicting untracked files
	nextWT := CloneMap(targetCommit.Tree)
	for path, wtVal := range r.WorkingTree {
		_, inHead := headTree[path]
		_, inIdx := r.Index[path]
		if !inHead && !inIdx {
			if _, inTarget := nextWT[path]; !inTarget {
				nextWT[path] = wtVal
			}
		}
	}
	r.WorkingTree = nextWT
	r.Index = CloneMap(targetCommit.Tree)
	return nil
}

// Merge merges targetRef into HEAD (`git merge [--no-ff] [--squash] [--abort] <ref>`).
func (r *Repo) Merge(targetRef string, noFF, squash, abort bool, customMsg string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if abort {
		if r.MergeHead == "" && len(r.Conflicts) == 0 {
			return "", fmt.Errorf("fatal: There is no merge to abort (MERGE_HEAD missing)")
		}
		headID := r.HeadCommitID()
		if headID != "" {
			headTree := r.Commits[headID].Tree
			r.WorkingTree = CloneMap(headTree)
			r.Index = CloneMap(headTree)
		}
		r.MergeHead = ""
		r.MergeMessage = ""
		r.Conflicts = make(map[string]bool)
		return "Merge aborted; working tree restored to HEAD.", nil
	}

	if r.MergeHead != "" {
		return "", fmt.Errorf("error: Merging is not possible because you have unmerged files")
	}
	if targetRef == "" {
		return "", fmt.Errorf("fatal: specify a branch or commit to merge")
	}

	theirsID, err := r.ResolveRef(targetRef)
	if err != nil {
		return "", err
	}
	oursID := r.HeadCommitID()
	if oursID == "" {
		return "", fmt.Errorf("fatal: cannot merge into unborn HEAD")
	}
	if oursID == theirsID || r.IsAncestor(theirsID, oursID) {
		return "Already up to date.", nil
	}

	// Fast-forward check
	if r.IsAncestor(oursID, theirsID) && !noFF && !squash {
		if err := r.checkoutTree(theirsID); err != nil {
			return "", err
		}
		r.setHeadTarget(theirsID)
		r.recordReflog(theirsID, "merge "+targetRef, "Fast-forward")
		return fmt.Sprintf("Updating %s..%s\nFast-forward", oursID, theirsID), nil
	}

	// 3-way merge using Lowest Common Ancestor
	baseID := r.LowestCommonAncestor(oursID, theirsID)
	baseTree := map[string]string{}
	if baseID != "" && r.Commits[baseID] != nil {
		baseTree = r.Commits[baseID].Tree
	}
	oursTree := r.Commits[oursID].Tree
	theirsTree := r.Commits[theirsID].Tree

	mergedTree, conflictedFiles := mergeTrees3Way(baseTree, oursTree, theirsTree, r.HeadLabel(), targetRef)

	if squash {
		if len(conflictedFiles) > 0 {
			r.WorkingTree = mergedTree
			r.Index = CloneMap(oursTree)
			for _, f := range conflictedFiles {
				r.Conflicts[f] = true
			}
			return fmt.Sprintf("Squash merge paused due to conflicts in: %s", strings.Join(conflictedFiles, ", ")), nil
		}
		r.WorkingTree = CloneMap(mergedTree)
		r.Index = CloneMap(mergedTree)
		return fmt.Sprintf("Squash commit -- not updating HEAD\nAutomatic squash went well; stopped before committing as requested"), nil
	}

	if len(conflictedFiles) > 0 {
		r.WorkingTree = CloneMap(mergedTree)
		r.Index = CloneMap(oursTree)
		for _, f := range conflictedFiles {
			r.Conflicts[f] = true
		}
		r.MergeHead = theirsID
		r.MergeMessage = fmt.Sprintf("Merge branch '%s'", targetRef)
		var sb strings.Builder
		for _, f := range conflictedFiles {
			fmt.Fprintf(&sb, "CONFLICT (content): Merge conflict in %s\n", f)
		}
		sb.WriteString("Automatic merge failed; fix conflicts and then commit the result.")
		return sb.String(), nil
	}

	msg := customMsg
	if msg == "" {
		msg = fmt.Sprintf("Merge branch '%s'", targetRef)
	}
	r.WorkingTree = CloneMap(mergedTree)
	r.Index = CloneMap(mergedTree)
	c := r.createCommit([]string{oursID, theirsID}, msg, mergedTree)
	r.setHeadTarget(c.ID)
	r.recordReflog(c.ID, "merge "+targetRef, msg)
	return fmt.Sprintf("Merge made by the 'ort' strategy.\n[%s %s] %s", r.HeadLabel(), c.ID, c.Message), nil
}

func mergeTrees3Way(baseTree, oursTree, theirsTree map[string]string, oursLabel, theirsLabel string) (map[string]string, []string) {
	allPaths := make(map[string]struct{})
	for p := range baseTree {
		allPaths[p] = struct{}{}
	}
	for p := range oursTree {
		allPaths[p] = struct{}{}
	}
	for p := range theirsTree {
		allPaths[p] = struct{}{}
	}
	paths := make([]string, 0, len(allPaths))
	for p := range allPaths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	merged := make(map[string]string)
	var conflicts []string
	for _, p := range paths {
		bv, inB := baseTree[p]
		ov, inO := oursTree[p]
		tv, inT := theirsTree[p]

		if inO && inT && ov == tv {
			merged[p] = ov
			continue
		}
		if !inO && !inT {
			continue
		}
		// One side unchanged from base
		if inB == inO && (!inB || bv == ov) {
			if inT {
				merged[p] = tv
			}
			continue
		}
		if inB == inT && (!inB || bv == tv) {
			if inO {
				merged[p] = ov
			}
			continue
		}
		// Both sides added or modified
		if inO && inT {
			out, conflict := Merge3Way(bv, ov, tv, oursLabel, theirsLabel)
			merged[p] = out
			if conflict {
				conflicts = append(conflicts, p)
			}
			continue
		}
		// Modify/delete conflict: keep existing side and mark conflict
		if inO {
			merged[p] = ov
		} else if inT {
			merged[p] = tv
		}
		conflicts = append(conflicts, p)
	}
	return merged, conflicts
}

// Rebase replays commits from current branch onto ontoRef.
func (r *Repo) Rebase(ontoRef string, cont, abort bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if abort {
		if r.RebaseState == nil || !r.RebaseState.Active {
			return "", fmt.Errorf("fatal: No rebase in progress?")
		}
		orig := r.RebaseState.OrigHead
		if r.RebaseState.OrigBranch != "" {
			r.HeadRef = "branch"
			r.CurrentBranch = r.RebaseState.OrigBranch
			r.Branches[r.CurrentBranch] = orig
		} else {
			r.HeadRef = "detached"
			r.DetachedHead = orig
		}
		if c := r.Commits[orig]; c != nil {
			r.WorkingTree = CloneMap(c.Tree)
			r.Index = CloneMap(c.Tree)
		}
		r.Conflicts = make(map[string]bool)
		r.RebaseState = nil
		return "Rebase aborted.", nil
	}

	if cont {
		if r.RebaseState == nil || !r.RebaseState.Active {
			return "", fmt.Errorf("fatal: No rebase in progress?")
		}
		if len(r.Conflicts) > 0 {
			return "", fmt.Errorf("error: you must resolve all conflicts and run 'git add' before 'git rebase --continue'")
		}
		// Commit current paused step
		curStep := r.RebaseState.Current
		msg := curStep.Message
		parent := r.HeadCommitID()
		c := r.createCommit([]string{parent}, msg, r.Index)
		r.setHeadTarget(c.ID)
		r.RebaseState.Current = nil
		r.RebaseState.Applied++
		return r.runRebaseSteps()
	}

	if r.RebaseState != nil && r.RebaseState.Active {
		return "", fmt.Errorf("fatal: a rebase is already in progress")
	}
	if ontoRef == "" {
		return "", fmt.Errorf("fatal: specify an upstream branch/commit to rebase onto")
	}

	headID := r.HeadCommitID()
	ontoID, err := r.ResolveRef(ontoRef)
	if err != nil {
		return "", err
	}
	if headID == "" {
		return "", fmt.Errorf("fatal: current branch has no commits")
	}
	if r.IsAncestor(ontoID, headID) {
		return fmt.Sprintf("Current branch %s is up to date.", r.HeadLabel()), nil
	}

	lca := r.LowestCommonAncestor(headID, ontoID)
	toReplay := r.CommitsBetween(lca, headID)
	steps := make([]RebaseStep, 0, len(toReplay))
	for _, c := range toReplay {
		if len(c.Parents) > 1 {
			continue // skip merge commits during linear rebase
		}
		steps = append(steps, RebaseStep{
			Action:   "pick",
			CommitID: c.ID,
			Message:  c.Message,
		})
	}

	return r.startRebaseWithSteps(ontoID, ontoRef, steps)
}

func (r *Repo) startRebaseWithSteps(ontoID, ontoName string, steps []RebaseStep) (string, error) {
	origHead := r.HeadCommitID()
	origBranch := ""
	if r.HeadRef == "branch" {
		origBranch = r.CurrentBranch
	}

	r.RebaseState = &RebaseState{
		Active:     true,
		Onto:       ontoID,
		OntoName:   ontoName,
		OrigBranch: origBranch,
		OrigHead:   origHead,
		Remaining:  steps,
	}

	ontoCommit := r.Commits[ontoID]
	r.setHeadTarget(ontoID)
	r.WorkingTree = CloneMap(ontoCommit.Tree)
	r.Index = CloneMap(ontoCommit.Tree)
	return r.runRebaseSteps()
}

// ApplyInteractiveRebase executes user-chosen pick/reword/squash/drop steps from the UI modal.
func (r *Repo) ApplyInteractiveRebase(baseRef string, steps []RebaseStep) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	baseID, err := r.ResolveRef(baseRef)
	if err != nil {
		return "", err
	}
	return r.startRebaseWithSteps(baseID, baseRef, steps)
}

func (r *Repo) runRebaseSteps() (string, error) {
	rs := r.RebaseState
	for len(rs.Remaining) > 0 {
		step := rs.Remaining[0]
		rs.Remaining = rs.Remaining[1:]

		if step.Action == "drop" {
			continue
		}
		orig := r.Commits[step.CommitID]
		if orig == nil {
			continue
		}
		var parentTree map[string]string
		if len(orig.Parents) > 0 && r.Commits[orig.Parents[0]] != nil {
			parentTree = r.Commits[orig.Parents[0]].Tree
		} else {
			parentTree = map[string]string{}
		}
		curID := r.HeadCommitID()
		curTree := r.Commits[curID].Tree

		merged, conflicts := mergeTrees3Way(parentTree, curTree, orig.Tree, "HEAD", orig.ID)
		if len(conflicts) > 0 {
			r.WorkingTree = CloneMap(merged)
			r.Index = CloneMap(curTree)
			for _, f := range conflicts {
				r.Conflicts[f] = true
			}
			rs.Current = &step
			return fmt.Sprintf("CONFLICT during rebase of %s (%s)\nResolve conflicts, 'git add' files, then 'git rebase --continue'.", orig.ID, orig.Message), nil
		}

		if step.Action == "squash" && rs.Applied > 0 {
			prevCommit := r.Commits[curID]
			combinedMsg := prevCommit.Message + "\n\n" + step.Message
			if step.Message == "" {
				combinedMsg = prevCommit.Message
			}
			var prevParents []string
			prevParents = append(prevParents, prevCommit.Parents...)
			c := r.createCommit(prevParents, combinedMsg, merged)
			r.setHeadTarget(c.ID)
		} else {
			msg := step.Message
			if msg == "" {
				msg = orig.Message
			}
			c := r.createCommit([]string{curID}, msg, merged)
			r.setHeadTarget(c.ID)
			rs.Applied++
		}
		r.WorkingTree = CloneMap(merged)
		r.Index = CloneMap(merged)
	}

	finalID := r.HeadCommitID()
	ontoName := rs.OntoName
	r.RebaseState = nil
	r.recordReflog(finalID, "rebase (finish)", "returning to "+r.HeadLabel())
	return fmt.Sprintf("Successfully rebased and updated %s onto %s.", r.HeadLabel(), ontoName), nil
}

// CherryPick applies the changes of commitRef onto HEAD.
func (r *Repo) CherryPick(commitRef string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	targetID, err := r.ResolveRef(commitRef)
	if err != nil {
		return "", err
	}
	target := r.Commits[targetID]
	var baseTree map[string]string
	if len(target.Parents) > 0 && r.Commits[target.Parents[0]] != nil {
		baseTree = r.Commits[target.Parents[0]].Tree
	} else {
		baseTree = map[string]string{}
	}
	headID := r.HeadCommitID()
	headTree := r.HeadTree()
	merged, conflicts := mergeTrees3Way(baseTree, headTree, target.Tree, r.HeadLabel(), target.ID)
	if len(conflicts) > 0 {
		r.WorkingTree = CloneMap(merged)
		r.Index = CloneMap(headTree)
		for _, f := range conflicts {
			r.Conflicts[f] = true
		}
		r.CherryPickHead = target.ID
		r.MergeMessage = target.Message
		return fmt.Sprintf("CONFLICT (content): Cherry-pick conflict in %s\nFix conflicts, run 'git add', and 'git commit'.", strings.Join(conflicts, ", ")), nil
	}

	var parents []string
	if headID != "" {
		parents = []string{headID}
	}
	c := r.createCommit(parents, target.Message, merged)
	r.setHeadTarget(c.ID)
	r.WorkingTree = CloneMap(merged)
	r.Index = CloneMap(merged)
	r.recordReflog(c.ID, "cherry-pick", target.Message)
	return fmt.Sprintf("[%s %s] %s", r.HeadLabel(), c.ID, c.Message), nil
}

// Revert creates a new commit inverting the changes introduced by commitRef.
func (r *Repo) Revert(commitRef string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	targetID, err := r.ResolveRef(commitRef)
	if err != nil {
		return "", err
	}
	target := r.Commits[targetID]
	var parentTree map[string]string
	if len(target.Parents) > 0 && r.Commits[target.Parents[0]] != nil {
		parentTree = r.Commits[target.Parents[0]].Tree
	} else {
		parentTree = map[string]string{}
	}
	headID := r.HeadCommitID()
	headTree := r.HeadTree()
	// Reverse 3-way merge: base = target.Tree, ours = headTree, theirs = parentTree
	merged, conflicts := mergeTrees3Way(target.Tree, headTree, parentTree, r.HeadLabel(), "parent of "+target.ID)
	if len(conflicts) > 0 {
		r.WorkingTree = CloneMap(merged)
		r.Index = CloneMap(headTree)
		for _, f := range conflicts {
			r.Conflicts[f] = true
		}
		r.MergeMessage = fmt.Sprintf("Revert \"%s\"", target.Message)
		return fmt.Sprintf("CONFLICT: could not revert %s cleanly in %s", target.ID, strings.Join(conflicts, ", ")), nil
	}

	msg := fmt.Sprintf("Revert \"%s\"", target.Message)
	c := r.createCommit([]string{headID}, msg, merged)
	r.setHeadTarget(c.ID)
	r.WorkingTree = CloneMap(merged)
	r.Index = CloneMap(merged)
	r.recordReflog(c.ID, "revert", msg)
	return fmt.Sprintf("[%s %s] %s", r.HeadLabel(), c.ID, c.Message), nil
}

// Reset implements `git reset [--soft|--mixed|--hard] [ref]`.
func (r *Repo) Reset(mode, ref string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if ref == "" {
		ref = "HEAD"
	}
	targetID, err := r.ResolveRef(ref)
	if err != nil {
		return "", err
	}
	target := r.Commits[targetID]
	r.setHeadTarget(targetID)
	r.MergeHead = ""
	r.MergeMessage = ""
	r.Conflicts = make(map[string]bool)

	switch mode {
	case "soft":
		// Keep Index and WorkingTree intact
	case "mixed", "":
		r.Index = CloneMap(target.Tree)
	case "hard":
		r.Index = CloneMap(target.Tree)
		r.WorkingTree = CloneMap(target.Tree)
	default:
		return "", fmt.Errorf("fatal: unknown reset mode '%s'", mode)
	}
	r.recordReflog(targetID, "reset", "moving to "+ref)
	return fmt.Sprintf("HEAD is now at %s %s", target.ID, target.Message), nil
}

// ResetFiles unstages paths from Index back to HEAD (`git reset HEAD <file>`).
func (r *Repo) ResetFiles(paths []string) (string, error) {
	return r.Restore(true, "HEAD", paths)
}

// Stash implements `git stash [push|pop|apply|list|drop|show|clear]`.
func (r *Repo) Stash(sub string, message string, idx int) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if sub == "" {
		sub = "push"
	}
	switch sub {
	case "push", "save":
		statuses := r.StatusList()
		hasDirty := false
		for _, s := range statuses {
			if !s.Ignored && (s.Staged != ChangeUnmodified || (s.Unstaged != ChangeUnmodified && s.Unstaged != ChangeUntracked)) {
				hasDirty = true
				break
			}
		}
		if !hasDirty {
			return "No local changes to save", nil
		}
		headID := r.HeadCommitID()
		if message == "" {
			msgHead := ""
			if c := r.Commits[headID]; c != nil {
				msgHead = c.Message
			}
			message = fmt.Sprintf("WIP on %s: %s %s", r.HeadLabel(), headID, msgHead)
		} else {
			message = fmt.Sprintf("On %s: %s", r.HeadLabel(), message)
		}
		entry := &StashEntry{
			Branch:      r.HeadLabel(),
			BaseCommit:  headID,
			Message:     message,
			WorkingTree: CloneMap(r.WorkingTree),
			IndexTree:   CloneMap(r.Index),
		}
		r.Stashes = append([]*StashEntry{entry}, r.Stashes...)
		for i, st := range r.Stashes {
			st.Index = i
		}
		// Reset working tree & index to HEAD (keeping untracked files)
		headTree := r.HeadTree()
		nextWT := CloneMap(headTree)
		for p, v := range r.WorkingTree {
			if _, inHead := headTree[p]; !inHead {
				if _, inIdx := r.Index[p]; !inIdx {
					nextWT[p] = v
				}
			}
		}
		r.WorkingTree = nextWT
		r.Index = CloneMap(headTree)
		return fmt.Sprintf("Saved working directory and index state %s", message), nil

	case "list":
		if len(r.Stashes) == 0 {
			return "", nil
		}
		var sb strings.Builder
		for i, st := range r.Stashes {
			fmt.Fprintf(&sb, "stash@{%d}: %s\n", i, st.Message)
		}
		return strings.TrimRight(sb.String(), "\n"), nil

	case "apply", "pop":
		if idx < 0 || idx >= len(r.Stashes) {
			return "", fmt.Errorf("error: stash@{%d} is not a valid reference", idx)
		}
		st := r.Stashes[idx]
		var baseTree map[string]string
		if c := r.Commits[st.BaseCommit]; c != nil {
			baseTree = c.Tree
		} else {
			baseTree = map[string]string{}
		}
		merged, conflicts := mergeTrees3Way(baseTree, r.WorkingTree, st.WorkingTree, r.HeadLabel(), fmt.Sprintf("stash@{%d}", idx))
		r.WorkingTree = merged
		if len(conflicts) > 0 {
			for _, f := range conflicts {
				r.Conflicts[f] = true
			}
			return fmt.Sprintf("CONFLICT while applying stash in %s", strings.Join(conflicts, ", ")), nil
		}
		if sub == "pop" {
			r.Stashes = append(r.Stashes[:idx], r.Stashes[idx+1:]...)
			for i, s := range r.Stashes {
				s.Index = i
			}
			return fmt.Sprintf("Dropped stash@{%d} and applied changes to working tree.", idx), nil
		}
		return fmt.Sprintf("Applied stash@{%d} to working tree.", idx), nil

	case "drop":
		if idx < 0 || idx >= len(r.Stashes) {
			return "", fmt.Errorf("error: stash@{%d} is not a valid reference", idx)
		}
		r.Stashes = append(r.Stashes[:idx], r.Stashes[idx+1:]...)
		for i, s := range r.Stashes {
			s.Index = i
		}
		return fmt.Sprintf("Dropped stash@{%d}", idx), nil

	case "show":
		if idx < 0 || idx >= len(r.Stashes) {
			return "", fmt.Errorf("error: stash@{%d} is not a valid reference", idx)
		}
		st := r.Stashes[idx]
		var baseTree map[string]string
		if c := r.Commits[st.BaseCommit]; c != nil {
			baseTree = c.Tree
		} else {
			baseTree = map[string]string{}
		}
		return FormatUnifiedDiff(ComputeTreeDiff(baseTree, st.WorkingTree)), nil

	case "clear":
		r.Stashes = nil
		return "Cleared all stash entries.", nil

	default:
		return "", fmt.Errorf("fatal: unknown stash subcommand '%s'", sub)
	}
}

// Tag implements `git tag` operations.
func (r *Repo) TagCmd(name, targetRef, message string, annotated, del bool) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if del {
		if _, ok := r.Tags[name]; !ok {
			return "", fmt.Errorf("error: tag '%s' not found", name)
		}
		delete(r.Tags, name)
		return fmt.Sprintf("Deleted tag '%s'", name), nil
	}
	if name == "" {
		names := make([]string, 0, len(r.Tags))
		for k := range r.Tags {
			names = append(names, k)
		}
		sort.Strings(names)
		return strings.Join(names, "\n"), nil
	}
	if _, exists := r.Tags[name]; exists {
		return "", fmt.Errorf("fatal: tag '%s' already exists", name)
	}
	if targetRef == "" {
		targetRef = "HEAD"
	}
	id, err := r.ResolveRef(targetRef)
	if err != nil {
		return "", err
	}
	r.Tags[name] = &Tag{
		Name:      name,
		Target:    id,
		Annotated: annotated || message != "",
		Message:   message,
		Tagger:    r.UserName,
		Timestamp: r.nextTimestamp(),
	}
	return fmt.Sprintf("Created tag '%s' -> %s", name, id), nil
}

// EnsureRemote creates or returns an in-memory remote.
func (r *Repo) EnsureRemote(name, url string) *Remote {
	if rm, ok := r.Remotes[name]; ok {
		return rm
	}
	if url == "" {
		url = fmt.Sprintf("https://github.com/learngit/%s.git", name)
	}
	rm := &Remote{
		Name:     name,
		URL:      url,
		Commits:  make(map[string]*Commit),
		Branches: make(map[string]string),
		Tags:     make(map[string]*Tag),
		Default:  "main",
	}
	r.Remotes[name] = rm
	if r.RemoteTracking[name] == nil {
		r.RemoteTracking[name] = make(map[string]string)
	}
	return rm
}

// RemoteCmd implements `git remote [-v | add <name> <url> | remove <name>]`.
func (r *Repo) RemoteCmd(args []string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if len(args) == 0 || (len(args) == 1 && args[0] == "-v") {
		verbose := len(args) == 1 && args[0] == "-v"
		names := make([]string, 0, len(r.Remotes))
		for k := range r.Remotes {
			names = append(names, k)
		}
		sort.Strings(names)
		var sb strings.Builder
		for _, n := range names {
			rm := r.Remotes[n]
			if verbose {
				fmt.Fprintf(&sb, "%s\t%s (fetch)\n%s\t%s (push)\n", n, rm.URL, n, rm.URL)
			} else {
				fmt.Fprintf(&sb, "%s\n", n)
			}
		}
		return strings.TrimRight(sb.String(), "\n"), nil
	}
	switch args[0] {
	case "add":
		if len(args) < 3 {
			return "", fmt.Errorf("usage: git remote add <name> <url>")
		}
		name, url := args[1], args[2]
		if _, exists := r.Remotes[name]; exists {
			return "", fmt.Errorf("error: remote %s already exists", name)
		}
		r.EnsureRemote(name, url)
		return fmt.Sprintf("Added remote '%s' (%s)", name, url), nil
	case "remove", "rm":
		if len(args) < 2 {
			return "", fmt.Errorf("usage: git remote remove <name>")
		}
		name := args[1]
		if _, exists := r.Remotes[name]; !exists {
			return "", fmt.Errorf("error: No such remote: '%s'", name)
		}
		delete(r.Remotes, name)
		delete(r.RemoteTracking, name)
		return fmt.Sprintf("Removed remote '%s'", name), nil
	default:
		return "", fmt.Errorf("error: unknown remote subcommand '%s'", args[0])
	}
}

func (r *Repo) copyCommitsFromRemote(rm *Remote, tipID string) {
	if tipID == "" {
		return
	}
	visited := map[string]bool{}
	var collect func(id string)
	var ordered []*Commit
	collect = func(id string) {
		if id == "" || visited[id] {
			return
		}
		visited[id] = true
		c := rm.Commits[id]
		if c == nil {
			return
		}
		for _, p := range c.Parents {
			collect(p)
		}
		ordered = append(ordered, c)
	}
	collect(tipID)
	for _, c := range ordered {
		if _, exists := r.Commits[c.ID]; !exists {
			r.Commits[c.ID] = CloneCommit(c)
			r.CommitOrder = append(r.CommitOrder, c.ID)
			if c.Seq > r.Seq {
				r.Seq = c.Seq
			}
			if c.Timestamp > r.Clock {
				r.Clock = c.Timestamp
			}
		}
	}
}

func (r *Repo) copyCommitsToRemote(rm *Remote, tipID string) {
	if tipID == "" {
		return
	}
	visited := map[string]bool{}
	var ordered []*Commit
	var collect func(id string)
	collect = func(id string) {
		if id == "" || visited[id] {
			return
		}
		visited[id] = true
		c := r.Commits[id]
		if c == nil {
			return
		}
		for _, p := range c.Parents {
			collect(p)
		}
		ordered = append(ordered, c)
	}
	collect(tipID)
	for _, c := range ordered {
		if _, exists := rm.Commits[c.ID]; !exists {
			rm.Commits[c.ID] = CloneCommit(c)
			rm.CommitOrder = append(rm.CommitOrder, c.ID)
		}
	}
}

// Fetch downloads objects and updates remote-tracking refs (`git fetch [remote]`).
func (r *Repo) Fetch(remoteName string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if remoteName == "" {
		remoteName = "origin"
	}
	rm, ok := r.Remotes[remoteName]
	if !ok {
		return "", fmt.Errorf("fatal: '%s' does not appear to be a git repository", remoteName)
	}
	if r.RemoteTracking[remoteName] == nil {
		r.RemoteTracking[remoteName] = make(map[string]string)
	}
	var updated []string
	branches := make([]string, 0, len(rm.Branches))
	for b := range rm.Branches {
		branches = append(branches, b)
	}
	sort.Strings(branches)
	for _, b := range branches {
		tip := rm.Branches[b]
		r.copyCommitsFromRemote(rm, tip)
		oldTip := r.RemoteTracking[remoteName][b]
		if oldTip != tip {
			r.RemoteTracking[remoteName][b] = tip
			updated = append(updated, fmt.Sprintf("   %s -> %s/%s (%s)", shortOrNew(oldTip), remoteName, b, tip))
		}
	}
	for tName, tag := range rm.Tags {
		r.copyCommitsFromRemote(rm, tag.Target)
		if _, exists := r.Tags[tName]; !exists {
			tCopy := *tag
			r.Tags[tName] = &tCopy
			updated = append(updated, fmt.Sprintf(" * [new tag] %s -> %s", tName, tName))
		}
	}
	if len(updated) == 0 {
		return fmt.Sprintf("From %s\nAlready up to date.", rm.URL), nil
	}
	return fmt.Sprintf("From %s\n%s", rm.URL, strings.Join(updated, "\n")), nil
}

func shortOrNew(id string) string {
	if id == "" {
		return "[new branch]"
	}
	return id
}

// Pull fetches from remote and merges or rebases (`git pull [--rebase] [remote] [branch]`).
func (r *Repo) Pull(rebase bool, remoteName, branchName string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if remoteName == "" {
		remoteName = "origin"
	}
	if branchName == "" {
		branchName = r.CurrentBranch
	}
	fetchOut, err := r.Fetch(remoteName)
	if err != nil {
		return "", err
	}
	trackRef := remoteName + "/" + branchName
	if _, err := r.ResolveRef(trackRef); err != nil {
		return "", fmt.Errorf("%s\nfatal: couldn't find remote ref %s", fetchOut, branchName)
	}
	var integrateOut string
	if rebase {
		integrateOut, err = r.Rebase(trackRef, false, false)
	} else {
		integrateOut, err = r.Merge(trackRef, false, false, false, "")
	}
	if err != nil {
		return "", err
	}
	return fetchOut + "\n" + integrateOut, nil
}

// Push uploads local branch (and optionally tags) to remote (`git push [-u] [--force] [--tags] [remote] [branch]`).
func (r *Repo) Push(setUpstream, force, tags bool, remoteName, branchName string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	if remoteName == "" {
		remoteName = "origin"
	}
	rm, ok := r.Remotes[remoteName]
	if !ok {
		return "", fmt.Errorf("fatal: '%s' does not appear to be a git repository", remoteName)
	}
	if branchName == "" {
		if r.HeadRef == "detached" {
			return "", fmt.Errorf("fatal: you are not currently on a branch")
		}
		branchName = r.CurrentBranch
	}

	var pushedLines []string
	if !tags || branchName != "" {
		localID, ok := r.Branches[branchName]
		if !ok || localID == "" {
			return "", fmt.Errorf("error: src refspec %s does not match any commit", branchName)
		}
		remoteTip := rm.Branches[branchName]
		if remoteTip != "" && remoteTip != localID && !r.IsAncestor(remoteTip, localID) && !force {
			return "", fmt.Errorf("To %s\n ! [rejected]        %s -> %s (non-fast-forward)\nerror: failed to push some refs\nhint: Updates were rejected because the remote contains work that you do not have locally.\nhint: Run 'git pull' (or 'git pull --rebase') before pushing again.", rm.URL, branchName, branchName)
		}
		r.copyCommitsToRemote(rm, localID)
		rm.Branches[branchName] = localID
		if r.RemoteTracking[remoteName] == nil {
			r.RemoteTracking[remoteName] = make(map[string]string)
		}
		r.RemoteTracking[remoteName][branchName] = localID
		if setUpstream {
			r.Upstreams[branchName] = remoteName + "/" + branchName
		}
		if remoteTip == "" {
			pushedLines = append(pushedLines, fmt.Sprintf(" * [new branch]      %s -> %s", branchName, branchName))
		} else if remoteTip == localID {
			pushedLines = append(pushedLines, "Everything up-to-date")
		} else if force && !r.IsAncestor(remoteTip, localID) {
			pushedLines = append(pushedLines, fmt.Sprintf(" + %s...%s %s -> %s (forced update)", remoteTip, localID, branchName, branchName))
		} else {
			pushedLines = append(pushedLines, fmt.Sprintf("   %s..%s  %s -> %s", remoteTip, localID, branchName, branchName))
		}
	}

	if tags {
		for tName, tag := range r.Tags {
			if _, exists := rm.Tags[tName]; !exists {
				r.copyCommitsToRemote(rm, tag.Target)
				tCopy := *tag
				rm.Tags[tName] = &tCopy
				pushedLines = append(pushedLines, fmt.Sprintf(" * [new tag]         %s -> %s", tName, tName))
			}
		}
	}
	return fmt.Sprintf("To %s\n%s", rm.URL, strings.Join(pushedLines, "\n")), nil
}

// SimulateTeammatePush adds a commit directly onto origin/<branch> (without fetching locally)
// so users can practice `git fetch`, `git pull`, `git pull --rebase`, and non-fast-forward rejections.
func (r *Repo) SimulateTeammatePush(branch, file, content, message string) (string, error) {
	if !r.Initialized {
		return "", fmt.Errorf("initialize a repository first")
	}
	rm := r.EnsureRemote("origin", "https://github.com/learngit/demo.git")
	if branch == "" {
		branch = r.CurrentBranch
		if branch == "" {
			branch = "main"
		}
	}
	tip := rm.Branches[branch]
	var tree map[string]string
	var parents []string
	if tip != "" && rm.Commits[tip] != nil {
		tree = CloneMap(rm.Commits[tip].Tree)
		parents = []string{tip}
	} else if headID := r.HeadCommitID(); headID != "" {
		r.copyCommitsToRemote(rm, headID)
		tree = CloneMap(r.Commits[headID].Tree)
		parents = []string{headID}
	} else {
		tree = make(map[string]string)
	}
	tree[file] = content
	r.Seq++
	ts := r.nextTimestamp()
	author := "Maya Lin"
	id := computeCommitID(parents, message, author, ts, r.Seq, tree)
	c := &Commit{
		ID:        id,
		Parents:   parents,
		Message:   message,
		Author:    author,
		Email:     "maya@learngit.dev",
		Timestamp: ts,
		Seq:       r.Seq,
		Tree:      tree,
	}
	rm.Commits[id] = c
	rm.CommitOrder = append(rm.CommitOrder, id)
	rm.Branches[branch] = id
	return fmt.Sprintf("Teammate Maya pushed %s (%s) to origin/%s", id, message, branch), nil
}

// Bisect implements `git bisect [start|bad|good|reset]`.
func (r *Repo) BisectCmd(sub, ref string) (string, error) {
	if err := r.requireInit(); err != nil {
		return "", err
	}
	switch sub {
	case "start":
		origBranch := ""
		if r.HeadRef == "branch" {
			origBranch = r.CurrentBranch
		}
		r.Bisect = &BisectState{
			Active:     true,
			OrigHead:   r.HeadCommitID(),
			OrigBranch: origBranch,
		}
		return "Bisecting: mark a bad commit ('git bisect bad [rev]') and a known good commit ('git bisect good [rev]').", nil

	case "reset":
		if r.Bisect == nil || !r.Bisect.Active {
			return "No bisect session active.", nil
		}
		origBranch := r.Bisect.OrigBranch
		origHead := r.Bisect.OrigHead
		r.Bisect = nil
		if origBranch != "" {
			r.HeadRef = "branch"
			r.CurrentBranch = origBranch
			r.DetachedHead = ""
			if id := r.Branches[origBranch]; id != "" {
				_ = r.checkoutTree(id)
			}
			return fmt.Sprintf("We are back on branch %s.", origBranch), nil
		}
		if origHead != "" {
			r.HeadRef = "detached"
			r.DetachedHead = origHead
			_ = r.checkoutTree(origHead)
		}
		return "Bisect state reset.", nil

	case "bad", "good":
		if r.Bisect == nil || !r.Bisect.Active {
			return "", fmt.Errorf("error: you need to start by \"git bisect start\"")
		}
		if ref == "" {
			ref = "HEAD"
		}
		id, err := r.ResolveRef(ref)
		if err != nil {
			return "", err
		}
		if sub == "bad" {
			r.Bisect.Bad = id
		} else {
			r.Bisect.Good = append(r.Bisect.Good, id)
		}
		if r.Bisect.Bad == "" || len(r.Bisect.Good) == 0 {
			return fmt.Sprintf("Marked %s as %s. Now mark a %s commit.", id, sub, oppositeLabel(sub)), nil
		}

		// Collect candidates between good commits (exclusive) and bad commit (inclusive)
		excluded := make(map[string]bool)
		for _, g := range r.Bisect.Good {
			for anc := range r.ancestorDistances(g) {
				excluded[anc] = true
			}
		}
		var chain []*Commit
		for _, cid := range r.CommitOrder {
			if !excluded[cid] && r.IsAncestor(cid, r.Bisect.Bad) {
				chain = append(chain, r.Commits[cid])
			}
		}
		if len(chain) == 0 {
			return "", fmt.Errorf("error: no suspect commits found between good and bad")
		}
		if len(chain) == 1 {
			culprit := chain[0]
			r.Bisect.Found = culprit.ID
			r.Bisect.Current = culprit.ID
			return fmt.Sprintf("%s is the first bad commit\ncommit %s\nAuthor: %s\n\n    %s", culprit.ID, culprit.ID, culprit.Author, culprit.Message), nil
		}
		mid := chain[len(chain)/2]
		if mid.ID == r.Bisect.Bad && len(chain) >= 2 {
			mid = chain[(len(chain)-1)/2]
		}
		r.Bisect.Current = mid.ID
		r.Bisect.Steps++
		r.HeadRef = "detached"
		r.DetachedHead = mid.ID
		if c := r.Commits[mid.ID]; c != nil {
			r.WorkingTree = CloneMap(c.Tree)
			r.Index = CloneMap(c.Tree)
		}
		return fmt.Sprintf("Bisecting: %d revisions left to test after this (roughly %d steps)\n[%s] %s", len(chain), bitLen(len(chain)), mid.ID, mid.Message), nil

	default:
		return "", fmt.Errorf("usage: git bisect [start|bad|good|reset]")
	}
}

func oppositeLabel(s string) string {
	if s == "bad" {
		return "good"
	}
	return "bad"
}

func bitLen(n int) int {
	b := 0
	for n > 1 {
		n >>= 1
		b++
	}
	return b
}
