package git

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Commit represents a snapshot in the simulated Git object database.
type Commit struct {
	ID        string
	Parents   []string
	Message   string
	Author    string
	Email     string
	Timestamp int64
	Seq       int
	Tree      map[string]string
}

// Tag represents a lightweight or annotated Git tag.
type Tag struct {
	Name       string
	Target     string
	Annotated  bool
	Message    string
	Tagger     string
	Timestamp  int64
}

// StashEntry holds saved working tree and index state.
type StashEntry struct {
	Index       int
	Branch      string
	BaseCommit  string
	Message     string
	WorkingTree map[string]string
	IndexTree   map[string]string
}

// ReflogEntry records a movement of HEAD or a branch tip.
type ReflogEntry struct {
	Hash    string
	Action  string
	Message string
	Seq     int
}

// RebaseState tracks an in-progress rebase (standard or interactive).
type RebaseState struct {
	Active       bool
	Onto         string
	OntoName     string
	OrigBranch   string
	OrigHead     string
	Remaining    []RebaseStep
	Current      *RebaseStep
	Applied      int
}

// RebaseStep represents one commit action during rebase.
type RebaseStep struct {
	Action   string // "pick", "reword", "squash", "drop"
	CommitID string
	Message  string
}

// BisectState tracks an active git bisect session.
type BisectState struct {
	Active     bool
	OrigHead   string
	OrigBranch string
	Bad        string
	Good       []string
	Current    string
	Candidates []string
	Steps      int
	Found      string
}

// Remote represents an in-memory remote repository (e.g., origin).
type Remote struct {
	Name        string
	URL         string
	Commits     map[string]*Commit
	CommitOrder []string
	Branches    map[string]string
	Tags        map[string]*Tag
	Default     string
}

// FileChangeKind classifies working tree / staging changes.
type FileChangeKind string

const (
	ChangeUnmodified FileChangeKind = "unmodified"
	ChangeModified   FileChangeKind = "modified"
	ChangeAdded      FileChangeKind = "added"
	ChangeDeleted    FileChangeKind = "deleted"
	ChangeUntracked  FileChangeKind = "untracked"
	ChangeConflict   FileChangeKind = "conflict"
)

// FileStatus summarizes a file's state across HEAD, Index, and WorkingTree.
type FileStatus struct {
	Path      string
	Staged    FileChangeKind
	Unstaged  FileChangeKind
	Ignored   bool
	InConflict bool
}

// LineKind classifies a line inside a unified diff hunk.
type LineKind string

const (
	LineContext LineKind = "context"
	LineAdd     LineKind = "add"
	LineDelete  LineKind = "delete"
)

// DiffLine represents a single line in a diff output.
type DiffLine struct {
	Kind    LineKind
	OldNum  int
	NewNum  int
	Content string
}

// FileDiff represents the diff of a single file between two states.
type FileDiff struct {
	Path    string
	OldPath string
	Status  string // "modified", "added", "deleted"
	Lines   []DiffLine
}

// CommandResult is returned by CLI and engine invocations.
type CommandResult struct {
	Output      string
	IsError     bool
	ClearScreen bool
	OpenRebase  *InteractiveRebasePrompt
}

// InteractiveRebasePrompt triggers the interactive rebase modal in the UI.
type InteractiveRebasePrompt struct {
	BaseRef string
	BaseID  string
	Commits []*Commit
}

// Repo holds the full simulated state of a Git repository and working directory.
type Repo struct {
	Initialized    bool
	DefaultBranch  string
	UserName       string
	UserEmail      string
	HeadRef        string // "branch" or "detached"
	CurrentBranch  string
	DetachedHead   string
	PrevBranch     string
	Commits        map[string]*Commit
	CommitOrder    []string
	Branches       map[string]string
	Upstreams      map[string]string
	Tags           map[string]*Tag
	WorkingTree    map[string]string
	Index          map[string]string
	Conflicts      map[string]bool
	MergeHead      string
	MergeMessage   string
	CherryPickHead string
	RebaseState    *RebaseState
	Remotes        map[string]*Remote
	RemoteTracking map[string]map[string]string
	Stashes        []*StashEntry
	Reflog         []*ReflogEntry
	Bisect         *BisectState
	Clock          int64
	Seq            int
}

// NewRepo creates an uninitialized simulated repository with sensible defaults.
func NewRepo() *Repo {
	return &Repo{
		Initialized:    false,
		DefaultBranch:  "main",
		UserName:       "Alex Rivera",
		UserEmail:      "alex@learngit.dev",
		HeadRef:        "branch",
		CurrentBranch:  "main",
		Commits:        make(map[string]*Commit),
		Branches:       make(map[string]string),
		Upstreams:      make(map[string]string),
		Tags:           make(map[string]*Tag),
		WorkingTree:    make(map[string]string),
		Index:          make(map[string]string),
		Conflicts:      make(map[string]bool),
		Remotes:        make(map[string]*Remote),
		RemoteTracking: make(map[string]map[string]string),
		Clock:          1764800000,
	}
}

// CloneMap creates a shallow copy of a string map.
func CloneMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// CloneCommit deep-copies a Commit.
func CloneCommit(c *Commit) *Commit {
	if c == nil {
		return nil
	}
	parents := make([]string, len(c.Parents))
	copy(parents, c.Parents)
	return &Commit{
		ID:        c.ID,
		Parents:   parents,
		Message:   c.Message,
		Author:    c.Author,
		Email:     c.Email,
		Timestamp: c.Timestamp,
		Seq:       c.Seq,
		Tree:      CloneMap(c.Tree),
	}
}

// computeCommitID generates a deterministic 7-char SHA-1 hex identifier.
func computeCommitID(parents []string, message, author string, ts int64, seq int, tree map[string]string) string {
	h := sha1.New()
	fmt.Fprintf(h, "commit:%d:%d:%s:%s:%s:", ts, seq, author, message, strings.Join(parents, ","))
	keys := make([]string, 0, len(tree))
	for k := range tree {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(h, "%s=%s\x00", k, tree[k])
	}
	sum := hex.EncodeToString(h.Sum(nil))
	return sum[:7]
}

// HeadCommitID returns the commit ID that HEAD currently resolves to, or "" if unborn.
func (r *Repo) HeadCommitID() string {
	if !r.Initialized {
		return ""
	}
	if r.HeadRef == "detached" {
		return r.DetachedHead
	}
	return r.Branches[r.CurrentBranch]
}

// HeadLabel returns the human-readable HEAD label (branch name or detached short SHA).
func (r *Repo) HeadLabel() string {
	if !r.Initialized {
		return "no-repo"
	}
	if r.HeadRef == "detached" {
		if r.DetachedHead == "" {
			return "detached"
		}
		return "detached@" + r.DetachedHead
	}
	return r.CurrentBranch
}

// HeadTree returns the file tree of the HEAD commit (or empty map if unborn).
func (r *Repo) HeadTree() map[string]string {
	id := r.HeadCommitID()
	if id == "" {
		return map[string]string{}
	}
	c := r.Commits[id]
	if c == nil {
		return map[string]string{}
	}
	return CloneMap(c.Tree)
}

func (r *Repo) recordReflog(hash, action, msg string) {
	if hash == "" {
		return
	}
	r.Seq++
	entry := &ReflogEntry{
		Hash:    hash,
		Action:  action,
		Message: msg,
		Seq:     r.Seq,
	}
	// Prepend so index 0 is always HEAD@{0}
	r.Reflog = append([]*ReflogEntry{entry}, r.Reflog...)
}

func (r *Repo) setHeadTarget(commitID string) {
	if r.HeadRef == "detached" {
		r.DetachedHead = commitID
	} else {
		r.Branches[r.CurrentBranch] = commitID
	}
}
