package git

import (
	"strings"
	"testing"
)

func mustExec(t *testing.T, r *Repo, cmd string) CommandResult {
	t.Helper()
	res := r.Execute(cmd)
	if res.IsError {
		t.Fatalf("command %q failed unexpectedly: %s", cmd, res.Output)
	}
	return res
}

func TestBasicsAndGitignore(t *testing.T) {
	r := NewRepo()
	mustExec(t, r, "git init")
	r.WorkingTree["README.md"] = "# LearnGit\n"
	r.WorkingTree[".gitignore"] = "*.log\ndist/\n"
	r.WorkingTree["debug.log"] = "secret log\n"
	r.WorkingTree["dist/app.js"] = "compiled\n"

	st := mustExec(t, r, "git status")
	if strings.Contains(st.Output, "debug.log") || strings.Contains(st.Output, "dist/app.js") {
		t.Fatalf("expected ignored files to be hidden from git status, got:\n%s", st.Output)
	}

	mustExec(t, r, "git add .")
	if _, ok := r.Index["debug.log"]; ok {
		t.Fatalf("debug.log should not be staged")
	}
	mustExec(t, r, `git commit -m "initial commit"`)

	if len(r.Commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(r.Commits))
	}
	logRes := mustExec(t, r, "git log --oneline")
	if !strings.Contains(logRes.Output, "initial commit") {
		t.Fatalf("unexpected log: %s", logRes.Output)
	}
}

func TestBranchFastForwardAndThreeWayMergeConflict(t *testing.T) {
	r := NewRepo()
	mustExec(t, r, "git init")
	r.WorkingTree["app.txt"] = "line1\nline2\nline3\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "base"`)

	// Fast-forward test
	mustExec(t, r, "git switch -c ff-feat")
	r.WorkingTree["extra.txt"] = "hello\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "ff commit"`)
	mustExec(t, r, "git switch main")
	ffRes := mustExec(t, r, "git merge ff-feat")
	if !strings.Contains(ffRes.Output, "Fast-forward") {
		t.Fatalf("expected Fast-forward, got %s", ffRes.Output)
	}

	// Conflict test
	mustExec(t, r, "git switch -c feat-a")
	r.WorkingTree["app.txt"] = "line1\nfrom feat-a\nline3\n"
	mustExec(t, r, `git commit -am "feat-a change"`)

	mustExec(t, r, "git switch main")
	r.WorkingTree["app.txt"] = "line1\nfrom main\nline3\n"
	mustExec(t, r, `git commit -am "main change"`)

	mergeRes := mustExec(t, r, "git merge feat-a")
	if !strings.Contains(mergeRes.Output, "CONFLICT") {
		t.Fatalf("expected conflict, got:\n%s", mergeRes.Output)
	}
	if !r.Conflicts["app.txt"] {
		t.Fatalf("expected app.txt to be marked conflicted")
	}
	if !strings.Contains(r.WorkingTree["app.txt"], "<<<<<<<") {
		t.Fatalf("expected conflict markers in app.txt, got:\n%s", r.WorkingTree["app.txt"])
	}

	// Attempting commit before resolution must fail
	if res := r.Execute(`git commit -m "fail"`); !res.IsError {
		t.Fatalf("expected commit to fail while conflicts exist")
	}

	// Resolve and commit
	r.WorkingTree["app.txt"] = "line1\nresolved line\nline3\n"
	mustExec(t, r, "git add app.txt")
	mustExec(t, r, `git commit -m "resolve conflict"`)
	if len(r.Conflicts) != 0 {
		t.Fatalf("expected conflicts cleared")
	}
}

func TestRebaseCherryPickRevertReset(t *testing.T) {
	r := NewRepo()
	mustExec(t, r, "git init")
	r.WorkingTree["a.txt"] = "v1\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "c1"`)

	mustExec(t, r, "git switch -c topic")
	r.WorkingTree["b.txt"] = "topic1\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "topic-c1"`)
	topicCommitID := r.HeadCommitID()

	mustExec(t, r, "git switch main")
	r.WorkingTree["c.txt"] = "main2\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "c2"`)

	// Rebase topic onto main
	mustExec(t, r, "git switch topic")
	mustExec(t, r, "git rebase main")
	mainID := r.Branches["main"]
	if !r.IsAncestor(mainID, r.Branches["topic"]) {
		t.Fatalf("expected main to be ancestor of topic after rebase")
	}

	// Cherry-pick & revert
	mustExec(t, r, "git switch main")
	r.WorkingTree["d.txt"] = "cherry\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "c3"`)
	c3 := r.HeadCommitID()
	mustExec(t, r, "git switch topic")
	mustExec(t, r, "git cherry-pick "+c3)
	if _, ok := r.WorkingTree["d.txt"]; !ok {
		t.Fatalf("expected d.txt after cherry-pick")
	}
	mustExec(t, r, "git revert HEAD")
	if _, ok := r.WorkingTree["d.txt"]; ok {
		t.Fatalf("expected d.txt removed after revert")
	}

	// Reset & reflog recovery
	beforeReset := r.HeadCommitID()
	mustExec(t, r, "git reset --hard HEAD~2")
	if r.HeadCommitID() == beforeReset {
		t.Fatalf("expected HEAD to move back")
	}
	reflogRes := mustExec(t, r, "git reflog")
	if !strings.Contains(reflogRes.Output, beforeReset) {
		t.Fatalf("expected %s in reflog, got:\n%s", beforeReset, reflogRes.Output)
	}
	mustExec(t, r, "git reset --hard "+beforeReset)
	if r.HeadCommitID() != beforeReset {
		t.Fatalf("expected reflog recovery to restore %s", beforeReset)
	}
	_ = topicCommitID
}

func TestStashRemotesAndBisect(t *testing.T) {
	r := NewRepo()
	mustExec(t, r, "git init")
	r.WorkingTree["app.go"] = "package main\nfunc v() int { return 1 }\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "good v1"`)
	goodID := r.HeadCommitID()

	// Stash test
	r.WorkingTree["app.go"] = "package main\n// wip\nfunc v() int { return 1 }\n"
	mustExec(t, r, `git stash push -m "wip comment"`)
	if strings.Contains(r.WorkingTree["app.go"], "// wip") {
		t.Fatalf("expected working tree cleaned after stash")
	}
	mustExec(t, r, "git stash pop")
	if !strings.Contains(r.WorkingTree["app.go"], "// wip") {
		t.Fatalf("expected stash pop to restore change")
	}
	mustExec(t, r, `git commit -am "commit 2"`)

	// Buggy commit & good commit 4
	r.WorkingTree["app.go"] = "package main\n// BUG\nfunc v() int { return 0 }\n"
	mustExec(t, r, `git commit -am "introduce bug"`)
	bugID := r.HeadCommitID()

	r.WorkingTree["extra.go"] = "package main\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "commit 4"`)

	// Bisect
	mustExec(t, r, "git bisect start")
	mustExec(t, r, "git bisect bad HEAD")
	res := mustExec(t, r, "git bisect good "+goodID)
	for !strings.Contains(res.Output, "first bad commit") {
		if strings.Contains(r.WorkingTree["app.go"], "BUG") {
			res = mustExec(t, r, "git bisect bad")
		} else {
			res = mustExec(t, r, "git bisect good")
		}
	}
	if !strings.Contains(res.Output, bugID) {
		t.Fatalf("expected bisect to find %s, got:\n%s", bugID, res.Output)
	}
	mustExec(t, r, "git bisect reset")

	// Remote push / teammate push / pull --rebase
	mustExec(t, r, "git remote add origin https://github.com/learngit/demo.git")
	mustExec(t, r, "git push -u origin main")
	if _, err := r.SimulateTeammatePush("main", "team.txt", "hi\n", "teammate commit"); err != nil {
		t.Fatalf("teammate push failed: %v", err)
	}
	// Create local diverging commit
	r.WorkingTree["local.txt"] = "mine\n"
	mustExec(t, r, "git add .")
	mustExec(t, r, `git commit -m "local work"`)

	if pushErr := r.Execute("git push"); !pushErr.IsError {
		t.Fatalf("expected non-fast-forward push rejection")
	}
	mustExec(t, r, "git pull --rebase")
	mustExec(t, r, "git push")
}
