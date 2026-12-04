package git

import (
	"fmt"
	"sort"
	"strings"
)

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// lcsOps computes edit operations ("=", "-", "+") between slices a and b.
type editOp struct {
	kind   LineKind
	oldIdx int
	newIdx int
	text   string
}

func computeEditOps(a, b []string) []editOp {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var ops []editOp
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, editOp{kind: LineContext, oldIdx: i + 1, newIdx: j + 1, text: a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, editOp{kind: LineDelete, oldIdx: i + 1, text: a[i]})
			i++
		} else {
			ops = append(ops, editOp{kind: LineAdd, newIdx: j + 1, text: b[j]})
			j++
		}
	}
	for i < n {
		ops = append(ops, editOp{kind: LineDelete, oldIdx: i + 1, text: a[i]})
		i++
	}
	for j < m {
		ops = append(ops, editOp{kind: LineAdd, newIdx: j + 1, text: b[j]})
		j++
	}
	return ops
}

// ComputeFileDiff produces line-by-line diff information between oldContent and newContent.
func ComputeFileDiff(path, oldContent, newContent string, existedOld, existedNew bool) *FileDiff {
	status := "modified"
	if !existedOld && existedNew {
		status = "added"
	} else if existedOld && !existedNew {
		status = "deleted"
	}
	oldLines := splitLines(oldContent)
	newLines := splitLines(newContent)
	ops := computeEditOps(oldLines, newLines)
	lines := make([]DiffLine, 0, len(ops))
	for _, op := range ops {
		lines = append(lines, DiffLine{
			Kind:    op.kind,
			OldNum:  op.oldIdx,
			NewNum:  op.newIdx,
			Content: op.text,
		})
	}
	return &FileDiff{
		Path:    path,
		OldPath: path,
		Status:  status,
		Lines:   lines,
	}
}

// ComputeTreeDiff diffs two snapshots (oldTree -> newTree).
func ComputeTreeDiff(oldTree, newTree map[string]string) []*FileDiff {
	pathSet := make(map[string]struct{})
	for p := range oldTree {
		pathSet[p] = struct{}{}
	}
	for p := range newTree {
		pathSet[p] = struct{}{}
	}
	paths := make([]string, 0, len(pathSet))
	for p := range pathSet {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var diffs []*FileDiff
	for _, p := range paths {
		ov, okO := oldTree[p]
		nv, okN := newTree[p]
		if okO && okN && ov == nv {
			continue
		}
		diffs = append(diffs, ComputeFileDiff(p, ov, nv, okO, okN))
	}
	return diffs
}

// FormatUnifiedDiff renders FileDiff entries as classic unified diff text.
func FormatUnifiedDiff(diffs []*FileDiff) string {
	if len(diffs) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, d := range diffs {
		if i > 0 {
			sb.WriteByte('\n')
		}
		aPath := "a/" + d.Path
		bPath := "b/" + d.Path
		if d.Status == "added" {
			aPath = "/dev/null"
		} else if d.Status == "deleted" {
			bPath = "/dev/null"
		}
		fmt.Fprintf(&sb, "diff --git a/%s b/%s\n", d.Path, d.Path)
		fmt.Fprintf(&sb, "--- %s\n", aPath)
		fmt.Fprintf(&sb, "+++ %s\n", bPath)
		oldCount, newCount := 0, 0
		for _, l := range d.Lines {
			if l.Kind == LineContext || l.Kind == LineDelete {
				oldCount++
			}
			if l.Kind == LineContext || l.Kind == LineAdd {
				newCount++
			}
		}
		fmt.Fprintf(&sb, "@@ -1,%d +1,%d @@\n", oldCount, newCount)
		for _, l := range d.Lines {
			switch l.Kind {
			case LineContext:
				sb.WriteString(" " + l.Content + "\n")
			case LineAdd:
				sb.WriteString("+" + l.Content + "\n")
			case LineDelete:
				sb.WriteString("-" + l.Content + "\n")
			}
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

// Merge3Way performs a line-level 3-way merge of base -> (ours, theirs).
// Returns merged content and whether any conflict occurred.
func Merge3Way(base, ours, theirs, oursLabel, theirsLabel string) (string, bool) {
	if ours == theirs {
		return ours, false
	}
	if ours == base {
		return theirs, false
	}
	if theirs == base {
		return ours, false
	}

	baseLines := splitLines(base)
	oursLines := splitLines(ours)
	theirsLines := splitLines(theirs)

	// Map each base line index (0..len(baseLines)-1) to edits from base->ours and base->theirs.
	type hunk struct {
		start int // inclusive base line index
		end   int // exclusive base line index
		lines []string
	}

	extractHunks := func(target []string) []hunk {
		ops := computeEditOps(baseLines, target)
		var hunks []hunk
		basePos := 0
		var cur *hunk
		for _, op := range ops {
			switch op.kind {
			case LineContext:
				if cur != nil {
					cur.end = basePos
					hunks = append(hunks, *cur)
					cur = nil
				}
				basePos++
			case LineDelete:
				if cur == nil {
					cur = &hunk{start: basePos}
				}
				basePos++
			case LineAdd:
				if cur == nil {
					cur = &hunk{start: basePos}
				}
				cur.lines = append(cur.lines, op.text)
			}
		}
		if cur != nil {
			cur.end = basePos
			hunks = append(hunks, *cur)
		}
		return hunks
	}

	oursHunks := extractHunks(oursLines)
	theirsHunks := extractHunks(theirsLines)

	var out []string
	hasConflict := false
	pos := 0
	oi, ti := 0, 0

	hunksConflict := func(a, b hunk) bool {
		// Pure insertions at exact same point conflict unless identical
		if a.start == a.end && b.start == b.end {
			return a.start == b.start && strings.Join(a.lines, "\n") != strings.Join(b.lines, "\n")
		}
		// Overlapping or touching ranges
		return a.start < b.end && b.start < a.end || (a.start == b.start && a.end == b.end)
	}

	for oi < len(oursHunks) || ti < len(theirsHunks) {
		if oi < len(oursHunks) && ti < len(theirsHunks) && hunksConflict(oursHunks[oi], theirsHunks[ti]) {
			// Merge overlapping/adjacent conflicting hunks
			oh := oursHunks[oi]
			th := theirsHunks[ti]
			start := oh.start
			if th.start < start {
				start = th.start
			}
			end := oh.end
			if th.end > end {
				end = th.end
			}
			for pos < start {
				out = append(out, baseLines[pos])
				pos++
			}
			// Reconstruct each side across [start, end)
			oursSeg := sliceSideLines(baseLines, start, end, oh)
			theirsSeg := sliceSideLines(baseLines, start, end, th)
			if strings.Join(oursSeg, "\n") == strings.Join(theirsSeg, "\n") {
				out = append(out, oursSeg...)
			} else {
				hasConflict = true
				out = append(out, fmt.Sprintf("<<<<<<< %s", oursLabel))
				out = append(out, oursSeg...)
				out = append(out, "=======")
				out = append(out, theirsSeg...)
				out = append(out, fmt.Sprintf(">>>>>>> %s", theirsLabel))
			}
			pos = end
			oi++
			ti++
			continue
		}

		// Pick whichever hunk comes earlier
		pickOurs := false
		if ti >= len(theirsHunks) {
			pickOurs = true
		} else if oi < len(oursHunks) {
			if oursHunks[oi].start < theirsHunks[ti].start ||
				(oursHunks[oi].start == theirsHunks[ti].start && oursHunks[oi].end <= theirsHunks[ti].start) {
				pickOurs = true
			}
		}

		if pickOurs {
			h := oursHunks[oi]
			for pos < h.start {
				out = append(out, baseLines[pos])
				pos++
			}
			out = append(out, h.lines...)
			pos = h.end
			oi++
		} else {
			h := theirsHunks[ti]
			for pos < h.start {
				out = append(out, baseLines[pos])
				pos++
			}
			out = append(out, h.lines...)
			pos = h.end
			ti++
		}
	}

	for pos < len(baseLines) {
		out = append(out, baseLines[pos])
		pos++
	}

	if len(out) == 0 {
		return "", hasConflict
	}
	res := strings.Join(out, "\n")
	if strings.HasSuffix(ours, "\n") || strings.HasSuffix(theirs, "\n") || strings.HasSuffix(base, "\n") {
		res += "\n"
	}
	return res, hasConflict
}

func sliceSideLines(baseLines []string, start, end int, h struct {
	start int
	end   int
	lines []string
}) []string {
	var seg []string
	for i := start; i < h.start; i++ {
		seg = append(seg, baseLines[i])
	}
	seg = append(seg, h.lines...)
	for i := h.end; i < end; i++ {
		seg = append(seg, baseLines[i])
	}
	return seg
}
