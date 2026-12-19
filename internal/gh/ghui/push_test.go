package ghui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aviator-co/av/internal/git/gittest"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/stretchr/testify/require"
)

func TestRunGitPushNoVerify(t *testing.T) {
	repo := gittest.NewTempRepo(t)
	branch := repo.CurrentBranch(t)
	initial := repo.GetCommitAtRef(t, branch)
	first := repo.CommitFile(t, "file.txt", "first")
	require.NotEqual(t, initial, first)

	hooks := t.TempDir()
	repo.Git(t, "config", "core.hooksPath", hooks)
	marker := filepath.Join(repo.RepoDir, "pre-push-ran")
	hook := []byte("#!/bin/sh\ntouch pre-push-ran\nexit 1\n")
	require.NoError(t, os.WriteFile(filepath.Join(hooks, "pre-push"), hook, 0o755))

	push := func(remote, local plumbing.Hash, noVerify bool) error {
		vm := NewGitHubPushModel(repo.AsAvGitRepo(), nil, nil, "yes", noVerify, nil, nil)
		vm.pushCandidates = []pushCandidate{{
			branch:       branch,
			remoteCommit: &object.Commit{Hash: remote},
			localCommit:  &object.Commit{Hash: local},
		}}
		return vm.runGitPush()
	}
	checkRemote := func(want plumbing.Hash) {
		t.Helper()
		refs := repo.Git(t, "ls-remote", "origin", branch.String())
		require.Equal(t, want.String()+"\t"+branch.String()+"\n", refs)
	}

	require.Error(t, push(initial, first, false))
	require.FileExists(t, marker)
	checkRemote(initial)

	require.NoError(t, os.Remove(marker))
	require.NoError(t, push(initial, first, true))
	require.NoFileExists(t, marker)
	checkRemote(first)

	second := repo.CommitFile(t, "file.txt", "second")
	require.NotEqual(t, first, second)
	require.Error(t, push(first, second, false))
	require.FileExists(t, marker)
	checkRemote(first)
}
