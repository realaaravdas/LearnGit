package git

import (
	"fmt"
	"strconv"
	"strings"
)

// ResolveRef resolves Git revisions: HEAD, branches, tags, remote-tracking refs,
// short SHA prefixes, reflog syntax HEAD@{N}, and ancestry modifiers ~N / ^ / ^N.
func (r *Repo) ResolveRef(spec string) (string, error) {
	if !r.Initialized {
		return "", fmt.Errorf("fatal: not a git repository")
	}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", fmt.Errorf("fatal: empty revision")
	}

	// Reflog syntax: HEAD@{N}
	if strings.HasPrefix(spec, "HEAD@{") && strings.HasSuffix(spec, "}") {
		numStr := spec[len("HEAD@{") : len(spec)-1]
		idx, err := strconv.Atoi(numStr)
		if err != nil || idx < 0 || idx >= len(r.Reflog) {
			return "", fmt.Errorf("fatal: log for 'HEAD' only has %d entries", len(r.Reflog))
		}
		return r.Reflog[idx].Hash, nil
	}

	// Separate base ref from trailing ~ / ^ modifiers
	modIdx := strings.IndexAny(spec, "~^")
	base := spec
	mods := ""
	if modIdx >= 0 {
		base = spec[:modIdx]
		mods = spec[modIdx:]
	}

	cur, err := r.resolveBaseRef(base)
	if err != nil {
		return "", err
	}

	// Walk modifiers left-to-right
	i := 0
	for i < len(mods) {
		ch := mods[i]
		i++
		num := 1
		start := i
		for i < len(mods) && mods[i] >= '0' && mods[i] <= '9' {
			i++
		}
		if i > start {
			n, err := strconv.Atoi(mods[start:i])
			if err != nil {
				return "", fmt.Errorf("fatal: invalid revision %q", spec)
			}
			num = n
		}
		c := r.Commits[cur]
		if c == nil {
			return "", fmt.Errorf("fatal: ambiguous argument '%s': unknown revision", spec)
		}
		if ch == '^' {
			if num == 0 {
				continue
			}
			if num > len(c.Parents) {
				return "", fmt.Errorf("fatal: ambiguous argument '%s': unknown revision", spec)
			}
			cur = c.Parents[num-1]
		} else if ch == '~' {
			for step := 0; step < num; step++ {
				c = r.Commits[cur]
				if c == nil || len(c.Parents) == 0 {
					return "", fmt.Errorf("fatal: ambiguous argument '%s': unknown revision", spec)
				}
				cur = c.Parents[0]
			}
		}
	}
	return cur, nil
}

func (r *Repo) resolveBaseRef(base string) (string, error) {
	if base == "HEAD" || base == "@" {
		id := r.HeadCommitID()
		if id == "" {
			return "", fmt.Errorf("fatal: ambiguous argument 'HEAD': unknown revision or unborn branch")
		}
		return id, nil
	}
	if base == "MERGE_HEAD" && r.MergeHead != "" {
		return r.MergeHead, nil
	}
	if id, ok := r.Branches[base]; ok {
		return id, nil
	}
	if tag, ok := r.Tags[base]; ok {
		return tag.Target, nil
	}
	// Remote tracking ref, e.g. origin/main
	if parts := strings.SplitN(base, "/", 2); len(parts) == 2 {
		if rm, ok := r.RemoteTracking[parts[0]]; ok {
			if id, ok := rm[parts[1]]; ok {
				return id, nil
			}
		}
	}
	if _, ok := r.Commits[base]; ok {
		return base, nil
	}
	// Short SHA prefix match
	if len(base) >= 4 {
		var matches []string
		for id := range r.Commits {
			if strings.HasPrefix(id, base) {
				matches = append(matches, id)
			}
		}
		if len(matches) == 1 {
			return matches[0], nil
		}
		if len(matches) > 1 {
			return "", fmt.Errorf("fatal: short SHA1 %s is ambiguous", base)
		}
	}
	return "", fmt.Errorf("fatal: ambiguous argument '%s': unknown revision", base)
}

// IsAncestor returns true if ancestorID is an ancestor of descendantID (or equal).
func (r *Repo) IsAncestor(ancestorID, descendantID string) bool {
	if ancestorID == "" || descendantID == "" {
		return false
	}
	if ancestorID == descendantID {
		return true
	}
	visited := map[string]bool{descendantID: true}
	queue := []string{descendantID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		c := r.Commits[cur]
		if c == nil {
			continue
		}
		for _, p := range c.Parents {
			if p == ancestorID {
				return true
			}
			if !visited[p] {
				visited[p] = true
				queue = append(queue, p)
			}
		}
	}
	return false
}

// LowestCommonAncestor returns the merge base of commitA and commitB.
func (r *Repo) LowestCommonAncestor(commitA, commitB string) string {
	if commitA == "" || commitB == "" {
		return ""
	}
	ancA := r.ancestorDistances(commitA)
	ancB := r.ancestorDistances(commitB)
	bestID := ""
	bestScore := int(^uint(0) >> 1)
	bestSeq := -1
	for id, distA := range ancA {
		if distB, ok := ancB[id]; ok {
			score := distA + distB
			seq := 0
			if c := r.Commits[id]; c != nil {
				seq = c.Seq
			}
			if score < bestScore || (score == bestScore && seq > bestSeq) {
				bestScore = score
				bestID = id
				bestSeq = seq
			}
		}
	}
	return bestID
}

func (r *Repo) ancestorDistances(start string) map[string]int {
	dist := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		d := dist[cur]
		c := r.Commits[cur]
		if c == nil {
			continue
		}
		for _, p := range c.Parents {
			if _, seen := dist[p]; !seen {
				dist[p] = d + 1
				queue = append(queue, p)
			}
		}
	}
	return dist
}

// FirstParentRange returns commits reachable from headID along any parents but excluding baseID's ancestors,
// ordered oldest-to-newest for replay (rebase / cherry-pick).
func (r *Repo) CommitsBetween(baseID, headID string) []*Commit {
	excluded := make(map[string]bool)
	if baseID != "" {
		for id := range r.ancestorDistances(baseID) {
			excluded[id] = true
		}
	}
	var list []*Commit
	for _, id := range r.CommitOrder {
		if !excluded[id] && r.IsAncestor(id, headID) {
			if c := r.Commits[id]; c != nil {
				list = append(list, c)
			}
		}
	}
	return list
}

// ReachableFrom returns the set of all commit IDs reachable from the given tips.
func (r *Repo) ReachableFrom(tips ...string) map[string]bool {
	seen := make(map[string]bool)
	var queue []string
	for _, t := range tips {
		if t != "" && !seen[t] {
			seen[t] = true
			queue = append(queue, t)
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		c := r.Commits[cur]
		if c == nil {
			continue
		}
		for _, p := range c.Parents {
			if !seen[p] {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}
	return seen
}
