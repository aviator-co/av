package reorder

import (
	"testing"

	"github.com/aviator-co/av/internal/git/gittest"
	"github.com/stretchr/testify/require"
)

func TestEditorHashMapping(t *testing.T) {
	fullTrunk := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	fullPick := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	shortToFull := make(map[string]string)
	for _, cmd := range []Cmd{
		StackBranchCmd{Name: "one", Trunk: "main@" + fullTrunk},
		PickCmd{Commit: fullPick},
	} {
		cmd.EditorString(shortToFull)
	}

	require.Equal(t, fullTrunk, shortToFull["aaaaaaa"])
	require.Equal(t, fullPick, shortToFull["bbbbbbb"])
}

func TestEditPlanKeepsHashInBranchNames(t *testing.T) {
	// Leave the plan as av wrote it.
	t.Setenv("GIT_EDITOR", "true")
	repo := gittest.NewTempRepo(t)
	plan := []Cmd{
		StackBranchCmd{Name: "fix#1", Trunk: "main"},
		StackBranchCmd{Name: "issue#2", Parent: "fix#1", Comment: "second"},
	}

	got, err := EditPlan(t.Context(), repo.AsAvGitRepo(), plan)
	require.NoError(t, err)
	require.Equal(t, []Cmd{
		StackBranchCmd{Name: "fix#1", Trunk: "main"},
		StackBranchCmd{Name: "issue#2", Parent: "fix#1"},
	}, got)
}
