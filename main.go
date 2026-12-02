package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type node struct {
	Number int `json:"number"`
}

type response struct {
	Repository struct {
		Discussions struct {
			Nodes []node `json:"nodes"`
		} `json:"discussions"`
		Issues struct {
			Nodes []node `json:"nodes"`
		} `json:"issues"`
		PullRequests struct {
			Nodes []node `json:"nodes"`
		} `json:"pullRequests"`
	} `json:"repository"`
}

type data struct {
	LastDiscussion  int `json:"lastDiscussion"`
	LastIssue       int `json:"lastIssue"`
	LastPullRequest int `json:"lastPullRequest"`
	NextNumber      int `json:"nextNumber"`
}

const nextNumberQuery = `query($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) {
    discussions(orderBy: {field: CREATED_AT, direction: DESC}, first: 1) { nodes { number } }
    issues(orderBy: {field: CREATED_AT, direction: DESC}, first: 1) { nodes { number } }
    pullRequests(orderBy: {field: CREATED_AT, direction: DESC}, first: 1) { nodes { number } }
  }
}`

func lastNumber(nodes []node) int {
	if len(nodes) > 0 {
		return nodes[0].Number
	}
	return 0
}

func getNextNumber(repo repository.Repository) (data, error) {
	client, err := api.NewGraphQLClient(api.ClientOptions{Host: repo.Host})
	if err != nil {
		return data{}, err
	}

	vars := map[string]interface{}{"owner": repo.Owner, "name": repo.Name}

	resp := &response{}
	err = client.Do(nextNumberQuery, vars, resp)
	if err != nil {
		return data{}, err
	}

	data := data{
		LastDiscussion:  lastNumber(resp.Repository.Discussions.Nodes),
		LastIssue:       lastNumber(resp.Repository.Issues.Nodes),
		LastPullRequest: lastNumber(resp.Repository.PullRequests.Nodes),
	}
	data.NextNumber = 1 + max(data.LastDiscussion, data.LastIssue, data.LastPullRequest)
	return data, nil
}

const usage = `Print the number the next issue, pull request or discussion will get.

Usage:
  gh next-pr [[HOST/]OWNER/REPO]

Without a repository argument, the repository of the current directory is used.
`

// run is the testable entry point: it returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gh next-pr", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {} // printed below, to stdout for --help and stderr otherwise
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprint(stderr, usage)
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "gh next-pr: expected at most one repository, got %d arguments\n\n", fs.NArg())
		fmt.Fprint(stderr, usage)
		return 2
	}

	var repo repository.Repository
	var err error
	if fs.NArg() == 1 {
		repo, err = repository.Parse(fs.Arg(0))
	} else {
		repo, err = repository.Current()
	}
	if err != nil {
		fmt.Fprintln(stderr, "gh next-pr:", err)
		return 1
	}

	data, err := getNextNumber(repo)
	if err != nil {
		fmt.Fprintln(stderr, "gh next-pr:", err)
		return 1
	}
	fmt.Fprintln(stdout, data.NextNumber)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
