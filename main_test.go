package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockGraphQL(t *testing.T, repo repository.Repository, responseJSON string) {
	t.Setenv("GH_TOKEN", "abc123")
	t.Setenv("GH_CONFIG_DIR", t.TempDir())
	t.Cleanup(gock.Off)

	expectedBody, err := json.Marshal(map[string]interface{}{
		"query":     nextNumberQuery,
		"variables": map[string]interface{}{"owner": repo.Owner, "name": repo.Name},
	})
	require.NoError(t, err)

	gock.New("https://api.github.com").
		Post("/graphql").
		MatchHeader("Authorization", "token abc123").
		BodyString(string(expectedBody)).
		Reply(200).
		JSON(responseJSON)
}

func TestNextPullRequest(t *testing.T) {
	repo := repository.Repository{
		Host:  "github.com",
		Owner: "edgarrmondragon",
		Name:  "gh-next-pr",
	}

	mockGraphQL(t, repo, `{
  "data": {
    "repository": {
      "discussions": {
        "nodes": [
          {
            "number": 100
          }
        ]
      },
      "issues": {
        "nodes": [
          {
            "number": 10
          }
        ]
      },
      "pullRequests": {
        "nodes": [
          {
            "number": 1000
          }
        ]
      }
    }
  }
}`)

	next, err := getNextNumber(repo)
	assert.NoError(t, err)
	assert.Equal(t, 1001, next.NextNumber)
	assert.True(t, gock.IsDone(), "unmatched mocks: %v", gock.Pending())
}

func TestNextPullRequestFreshRepo(t *testing.T) {
	repo := repository.Repository{
		Host:  "github.com",
		Owner: "edgarrmondragon",
		Name:  "gh-next-pr",
	}
	mockGraphQL(t, repo, `{
  "data": {
    "repository": {
      "discussions": { "nodes": [] },
      "issues": { "nodes": [] },
      "pullRequests": { "nodes": [] }
    }
  }
}`)

	data, err := getNextNumber(repo)
	assert.NoError(t, err)
	assert.Equal(t, 1, data.NextNumber)
	assert.True(t, gock.IsDone(), "unmatched mocks: %v", gock.Pending())
}

var lastNumberTests = []struct {
	name  string
	nodes []node
	want  int
}{
	{"empty", []node{}, 0},
	{"first-wins", []node{{Number: 33}, {Number: 44}}, 33},
	{"non-empty", []node{{Number: 10}}, 10},
}

func TestLastNumber(t *testing.T) {
	for _, tt := range lastNumberTests {
		t.Run(tt.name, func(t *testing.T) {
			got := lastNumber(tt.nodes)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{arg}, &stdout, &stderr)
			assert.Equal(t, 0, code)
			assert.Contains(t, stdout.String(), "Usage:")
			assert.Contains(t, stdout.String(), "-json")
			assert.Empty(t, stderr.String())
		})
	}
}

func TestRunUsageErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"too many args", []string{"cli/cli", "extra"}, "expected at most one repository, got 2 arguments"},
		{"too many args after flag", []string{"cli/cli", "--json", "extra"}, "expected at most one repository, got 2 arguments"},
		{"unknown flag", []string{"--nope"}, "flag provided but not defined: -nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			assert.Equal(t, 2, code)
			assert.Empty(t, stdout.String())
			assert.Contains(t, stderr.String(), tt.wantErr)
			assert.Contains(t, stderr.String(), "Usage:")
		})
	}
}

func TestRunInvalidRepo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"not-a-repo"}, &stdout, &stderr)
	assert.Equal(t, 1, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), `gh next-pr: expected the "[HOST/]OWNER/REPO" format`)
}

func TestRunPrintsNextNumber(t *testing.T) {
	repo := repository.Repository{Host: "github.com", Owner: "cli", Name: "cli"}
	mockGraphQL(t, repo, `{"data": {"repository": {
  "discussions": {"nodes": [{"number": 5}]},
  "issues": {"nodes": [{"number": 7}]},
  "pullRequests": {"nodes": [{"number": 6}]}
}}}`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"cli/cli"}, &stdout, &stderr)
	assert.Equal(t, 0, code, stderr.String())
	assert.Equal(t, "8\n", stdout.String())
	assert.True(t, gock.IsDone(), "unmatched mocks: %v", gock.Pending())
}

func TestRunJSON(t *testing.T) {
	const response = `{"data": {"repository": {
  "discussions": {"nodes": [{"number": 5}]},
  "issues": {"nodes": [{"number": 7}]},
  "pullRequests": {"nodes": [{"number": 6}]}
}}}`
	const want = `{"lastDiscussion":5,"lastIssue":7,"lastPullRequest":6,"nextNumber":8}` + "\n"
	repo := repository.Repository{Host: "github.com", Owner: "cli", Name: "cli"}

	for _, args := range [][]string{
		{"--json", "cli/cli"},
		{"cli/cli", "--json"},
		{"--json", "--", "cli/cli"},
	} {
		t.Run(fmt.Sprint(args), func(t *testing.T) {
			mockGraphQL(t, repo, response)

			var stdout, stderr bytes.Buffer
			code := run(args, &stdout, &stderr)
			assert.Equal(t, 0, code, stderr.String())
			assert.Equal(t, want, stdout.String())
			assert.True(t, gock.IsDone(), "unmatched mocks: %v", gock.Pending())
		})
	}
}
