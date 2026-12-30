package actions_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aviator-co/av/internal/actions"
	"github.com/aviator-co/av/internal/config"
	"github.com/aviator-co/av/internal/gh"
	"github.com/aviator-co/av/internal/git/gittest"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreatePullRequestUsesTemplate(t *testing.T) {
	// The directories where GitHub looks for a pull request template.
	for _, dir := range []string{".", ".github", "docs"} {
		t.Run(dir, func(t *testing.T) {
			// Leave the title and body as av wrote them.
			t.Setenv("GIT_EDITOR", "true")

			var body string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, _ := io.ReadAll(r.Body)
				if !strings.Contains(string(data), "createPullRequest") {
					_, _ = io.WriteString(w, `{"data":{"repository":{"pullRequests":{"nodes":[]}}}}`)
					return
				}
				var req struct {
					Variables struct {
						Input struct {
							Body string `json:"body"`
						} `json:"input"`
					} `json:"variables"`
				}
				_ = json.Unmarshal(data, &req)
				body = req.Variables.Input.Body
				_, _ = io.WriteString(w, `{"data":{"createPullRequest":{"pullRequest":{"id":"PR_1","number":1}}}}`)
			}))
			t.Cleanup(server.Close)

			oldBaseURL := config.Av.GitHub.BaseURL
			config.Av.GitHub.BaseURL = server.URL
			t.Cleanup(func() { config.Av.GitHub.BaseURL = oldBaseURL })

			repo := gittest.NewTempRepo(t)
			require.NoError(t, os.MkdirAll(filepath.Join(repo.RepoDir, dir), 0o755))
			repo.CreateFile(t, dir+"/pull_request_template.md", "## What changed\n")
			repo.CreateRef(t, plumbing.NewBranchReferenceName("feature"))
			repo.CheckoutBranch(t, plumbing.NewBranchReferenceName("feature"))
			repo.CommitFile(t, "file", "hello\n")

			client, err := gh.NewClient(t.Context(), "token")
			require.NoError(t, err)
			tx := repo.OpenDB(t).WriteTx()
			defer tx.Abort()

			_, err = actions.CreatePullRequest(t.Context(), repo.AsAvGitRepo(), client, tx,
				actions.CreatePullRequestOpts{
					BranchName:    "feature",
					NoPush:        true,
					NoOpenBrowser: true,
				})
			require.NoError(t, err)
			assert.Contains(t, body, "## What changed")
		})
	}
}
