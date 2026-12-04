package lessons

import "testing"

import "github.com/realaaravdas/LearnGit/internal/git"

func TestAllLessonSolutionsPassObjectives(t *testing.T) {
	all := AllLessons()
	if len(all) != 20 {
		t.Fatalf("expected 20 lessons, got %d", len(all))
	}

	for _, l := range all {
		t.Run(l.ID, func(t *testing.T) {
			r := git.NewRepo()
			if l.InitialSetup != nil {
				l.InitialSetup(r)
			}
			for _, cmd := range l.Solution {
				res := r.Execute(cmd)
				if res.IsError {
					t.Fatalf("lesson %s solution cmd %q failed: %s", l.ID, cmd, res.Output)
				}
			}
			for _, obj := range l.Objectives {
				if !obj.Check(r) {
					t.Fatalf("lesson %s objective %q (%s) not satisfied after running solution", l.ID, obj.ID, obj.Description)
				}
			}
		})
	}
}

func TestSandboxPresetsInitializeCleanly(t *testing.T) {
	presets := SandboxPresets()
	if len(presets) != 8 {
		t.Fatalf("expected 8 fake repositories, got %d", len(presets))
	}
	for _, p := range presets {
		t.Run(p.ID, func(t *testing.T) {
			r := git.NewRepo()
			p.Setup(r)
			if p.ID == "empty-repo" {
				if r.Initialized {
					t.Fatalf("expected empty-repo to be uninitialized")
				}
				if _, ok := r.WorkingTree["notes.md"]; !ok {
					t.Fatalf("expected notes.md in empty-repo")
				}
				return
			}
			if !r.Initialized || r.HeadCommitID() == "" {
				t.Fatalf("preset %s failed to initialize commit", p.ID)
			}
		})
	}
}
