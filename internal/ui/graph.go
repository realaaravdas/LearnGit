package ui

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"github.com/realaaravdas/LearnGit/internal/git"
)

var laneColors = []string{
	"#007AFF", // Apple Blue
	"#34C759", // Apple Green
	"#5856D6", // Apple Indigo
	"#FF9500", // Apple Orange
	"#FF2D55", // Apple Pink
	"#30B0C7", // Apple Teal
}

type graphNode struct {
	commit    *git.Commit
	row       int
	lane      int
	color     string
	reachable bool
}

// RenderCommitGraphSVG renders the local repository commit DAG as an interactive SVG.
func RenderCommitGraphSVG(r *git.Repo, selectedCommitID string) string {
	if !r.Initialized {
		return fmt.Sprintf(`<div class="empty-state">
			<div class="empty-icon">%s</div>
			<div class="empty-title">Not a Git Repository</div>
			<div class="empty-subtitle">Run <code>git init</code> in the terminal to initialize <code>.git</code> and start tracking snapshots.</div>
		</div>`, iconBranch)
	}
	if len(r.Commits) == 0 {
		return fmt.Sprintf(`<div class="empty-state">
			<div class="empty-icon">%s</div>
			<div class="empty-title">No Commits Yet on <code>%s</code></div>
			<div class="empty-subtitle">Stage files with <code>git add .</code> and record your first snapshot with <code>git commit -m "Initial commit"</code>.</div>
		</div>`, iconBranch, html.EscapeString(r.CurrentBranch))
	}

	// Determine reachable commits from all branches, tags, remote-tracking refs, and HEAD
	var tips []string
	if h := r.HeadCommitID(); h != "" {
		tips = append(tips, h)
	}
	for _, id := range r.Branches {
		tips = append(tips, id)
	}
	for _, rm := range r.RemoteTracking {
		for _, id := range rm {
			tips = append(tips, id)
		}
	}
	for _, t := range r.Tags {
		tips = append(tips, t.Target)
	}
	reachable := r.ReachableFrom(tips...)

	// Sort commits newest-first by Seq
	commits := make([]*git.Commit, 0, len(r.Commits))
	for _, c := range r.Commits {
		commits = append(commits, c)
	}
	sort.Slice(commits, func(i, j int) bool {
		return commits[i].Seq > commits[j].Seq
	})

	// Assign lanes: walk from main/HEAD/branches down first-parent chains
	commitLane := make(map[string]int)
	nextLane := 0
	assignChain := func(startID string) {
		cur := startID
		lane := -1
		for cur != "" {
			if _, ok := commitLane[cur]; ok {
				break
			}
			if lane == -1 {
				lane = nextLane
				nextLane++
			}
			commitLane[cur] = lane
			c := r.Commits[cur]
			if c == nil || len(c.Parents) == 0 {
				break
			}
			cur = c.Parents[0]
		}
	}

	if mainID, ok := r.Branches[r.DefaultBranch]; ok {
		assignChain(mainID)
	}
	if r.HeadRef == "branch" && r.CurrentBranch != "" {
		if id, ok := r.Branches[r.CurrentBranch]; ok {
			assignChain(id)
		}
	} else if r.HeadCommitID() != "" {
		assignChain(r.HeadCommitID())
	}

	bNames := make([]string, 0, len(r.Branches))
	for b := range r.Branches {
		bNames = append(bNames, b)
	}
	sort.Strings(bNames)
	for _, b := range bNames {
		assignChain(r.Branches[b])
	}
	for _, rm := range r.RemoteTracking {
		for _, id := range rm {
			assignChain(id)
		}
	}
	for _, c := range commits {
		assignChain(c.ID)
	}

	nodes := make(map[string]*graphNode, len(commits))
	maxLane := 0
	for idx, c := range commits {
		lane := commitLane[c.ID]
		if lane > maxLane {
			maxLane = lane
		}
		nodes[c.ID] = &graphNode{
			commit:    c,
			row:       idx,
			lane:      lane,
			color:     laneColors[lane%len(laneColors)],
			reachable: reachable[c.ID],
		}
	}

	rowH := 52
	laneW := 28
	padLeft := 28
	padTop := 28
	graphAreaW := padLeft + (maxLane+1)*laneW + 18
	svgW := graphAreaW + 460
	svgH := padTop + len(commits)*rowH + 16

	nodeX := func(n *graphNode) int { return padLeft + n.lane*laneW }
	nodeY := func(n *graphNode) int { return padTop + n.row*rowH }

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg class="commit-graph-svg" viewBox="0 0 %d %d" width="100%%" style="min-width:420px;height:%dpx" xmlns="http://www.w3.org/2000/svg">`, svgW, svgH, svgH)

	// Draw edges first
	for _, c := range commits {
		child := nodes[c.ID]
		cx, cy := nodeX(child), nodeY(child)
		for pIdx, pid := range c.Parents {
			parent, ok := nodes[pid]
			if !ok {
				continue
			}
			px, py := nodeX(parent), nodeY(parent)
			strokeColor := child.color
			if pIdx > 0 {
				strokeColor = parent.color
			}
			opacity := "0.85"
			dash := ""
			if !child.reachable || !parent.reachable {
				opacity = "0.32"
				dash = ` stroke-dasharray="4 4"`
			}
			if cx == px {
				fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="2.5" stroke-opacity="%s" stroke-linecap="round"%s/>`,
					cx, cy, px, py, strokeColor, opacity, dash)
			} else {
				midY1 := cy + (py-cy)/2
				midY2 := cy + (py-cy)/2
				fmt.Fprintf(&sb, `<path d="M %d %d C %d %d, %d %d, %d %d" fill="none" stroke="%s" stroke-width="2.5" stroke-opacity="%s" stroke-linecap="round"%s/>`,
					cx, cy, cx, midY1, px, midY2, px, py, strokeColor, opacity, dash)
			}
		}
	}

	headID := r.HeadCommitID()

	// Draw commit nodes and labels
	for _, c := range commits {
		n := nodes[c.ID]
		x, y := nodeX(n), nodeY(n)
		isHead := c.ID == headID
		isSelected := c.ID == selectedCommitID
		isMerge := len(c.Parents) > 1
		opacity := "1"
		if !n.reachable {
			opacity = "0.42"
		}

		fmt.Fprintf(&sb, `<g class="graph-node" data-action="select-commit" data-commit="%s" opacity="%s" style="cursor:pointer">`, html.EscapeString(c.ID), opacity)
		// Subtle hover/selection row highlight
		rowFill := "transparent"
		if isSelected {
			rowFill = "var(--graph-selected-bg)"
		}
		fmt.Fprintf(&sb, `<rect x="4" y="%d" width="%d" height="%d" rx="10" fill="%s" class="graph-row-bg"/>`,
			y-22, svgW-12, 44, rowFill)

		if isHead {
			fmt.Fprintf(&sb, `<circle cx="%d" cy="%d" r="12" fill="none" stroke="%s" stroke-width="2" stroke-opacity="0.45"/>`, x, y, n.color)
		}
		if isMerge {
			fmt.Fprintf(&sb, `<circle cx="%d" cy="%d" r="8" fill="var(--surface-elevated)" stroke="%s" stroke-width="3"/>`, x, y, n.color)
			fmt.Fprintf(&sb, `<circle cx="%d" cy="%d" r="3" fill="%s"/>`, x, y, n.color)
		} else {
			fill := n.color
			if !n.reachable {
				fill = "var(--surface-elevated)"
			}
			fmt.Fprintf(&sb, `<circle cx="%d" cy="%d" r="7" fill="%s" stroke="var(--surface-elevated)" stroke-width="2.5"/>`, x, y, fill)
		}

		// Commit SHA badge
		textX := graphAreaW
		fmt.Fprintf(&sb, `<text x="%d" y="%d" class="graph-sha">%s</text>`, textX, y+4, html.EscapeString(c.ID))

		// Ref pills (HEAD, branches, remotes, tags)
		pillX := textX + 64
		pills := buildCommitPills(r, c.ID)
		for _, p := range pills {
			pw := len(p.label)*7 + 16
			fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%d" height="20" rx="6" fill="%s" stroke="%s" stroke-width="1"/>`,
				pillX, y-10, pw, p.bg, p.border)
			fmt.Fprintf(&sb, `<text x="%d" y="%d" fill="%s" class="graph-pill-text">%s</text>`,
				pillX+8, y+4, p.fg, html.EscapeString(p.label))
			pillX += pw + 6
		}

		// Commit message
		msg := strings.Split(c.Message, "\n")[0]
		if len(msg) > 48 {
			msg = msg[:45] + "..."
		}
		fmt.Fprintf(&sb, `<text x="%d" y="%d" class="graph-msg">%s</text>`, pillX+2, y+4, html.EscapeString(msg))
		sb.WriteString(`</g>`)
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}

type refPill struct {
	label  string
	bg     string
	fg     string
	border string
}

func buildCommitPills(r *git.Repo, commitID string) []refPill {
	var pills []refPill
	headID := r.HeadCommitID()

	if headID == commitID {
		if r.HeadRef == "detached" {
			pills = append(pills, refPill{
				label:  "HEAD (detached)",
				bg:     "rgba(255,149,0,0.16)",
				fg:     "#CC7700",
				border: "rgba(255,149,0,0.45)",
			})
		} else {
			pills = append(pills, refPill{
				label:  "HEAD → " + r.CurrentBranch,
				bg:     "rgba(0,122,255,0.16)",
				fg:     "#007AFF",
				border: "rgba(0,122,255,0.45)",
			})
		}
	}

	var branches []string
	for b, id := range r.Branches {
		if id == commitID && !(r.HeadRef == "branch" && b == r.CurrentBranch) {
			branches = append(branches, b)
		}
	}
	sort.Strings(branches)
	for _, b := range branches {
		pills = append(pills, refPill{
			label:  b,
			bg:     "rgba(52,199,89,0.15)",
			fg:     "#248A3D",
			border: "rgba(52,199,89,0.42)",
		})
	}

	var remotes []string
	for rName, rm := range r.RemoteTracking {
		for b, id := range rm {
			if id == commitID {
				remotes = append(remotes, rName+"/"+b)
			}
		}
	}
	sort.Strings(remotes)
	for _, rn := range remotes {
		pills = append(pills, refPill{
			label:  rn,
			bg:     "rgba(88,86,214,0.15)",
			fg:     "#5856D6",
			border: "rgba(88,86,214,0.42)",
		})
	}

	var tags []string
	for name, t := range r.Tags {
		if t.Target == commitID {
			tags = append(tags, name)
		}
	}
	sort.Strings(tags)
	for _, tn := range tags {
		pills = append(pills, refPill{
			label:  "tag: " + tn,
			bg:     "rgba(255,149,0,0.14)",
			fg:     "#B25000",
			border: "rgba(255,149,0,0.4)",
		})
	}
	return pills
}

// RenderRemoteGraphSVG renders a remote repository's branch & commit tree.
func RenderRemoteGraphSVG(rm *git.Remote) string {
	if rm == nil || len(rm.Commits) == 0 {
		return fmt.Sprintf(`<div class="empty-state">
			<div class="empty-icon">%s</div>
			<div class="empty-title">Remote Repository is Empty</div>
			<div class="empty-subtitle">Push a local branch with <code>git push -u origin main</code> or trigger a simulated teammate push.</div>
		</div>`, iconCloud)
	}
	// Construct a temporary read-only view Repo from Remote
	view := git.NewRepo()
	view.Initialized = true
	view.DefaultBranch = rm.Default
	view.Commits = rm.Commits
	view.CommitOrder = rm.CommitOrder
	view.Branches = rm.Branches
	view.Tags = rm.Tags
	view.HeadRef = "detached"
	view.DetachedHead = ""
	return RenderCommitGraphSVG(view, "")
}
