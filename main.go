package main

import (
	"encoding/json/v2"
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

	vars := map[string]any{"owner": repo.Owner, "name": repo.Name}

	resp := &response{}
	err = client.Do(nextNumberQuery, vars, resp)
	if err != nil {
		return data{}, err
	}

	result := data{
		LastDiscussion:  lastNumber(resp.Repository.Discussions.Nodes),
		LastIssue:       lastNumber(resp.Repository.Issues.Nodes),
		LastPullRequest: lastNumber(resp.Repository.PullRequests.Nodes),
	}
	result.NextNumber = 1 + max(result.LastDiscussion, result.LastIssue, result.LastPullRequest)
	return result, nil
}

const usage = `Print the number the next issue, pull request or discussion will get.

Usage:
  gh next-pr [--json] [[HOST/]OWNER/REPO]

Without a repository argument, the repository of the current directory is used.

Flags:
`

// run is the testable entry point: it returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gh next-pr", flag.ContinueOnError)
	jsonOutput := fs.Bool("json", false, "print the last discussion, issue and pull request numbers along with the next number as JSON")
	fs.SetOutput(stderr)
	fs.Usage = func() {} // printed below, to stdout for --help and stderr otherwise
	printUsage := func(w io.Writer) {
		fmt.Fprint(w, usage)
		fs.SetOutput(w)
		fs.PrintDefaults()
		fs.SetOutput(stderr)
	}

	// Accept flags before or after the repository argument.
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				printUsage(stdout)
				return 0
			}
			printUsage(stderr)
			return 2
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		// After "--", everything is positional.
		if len(args) > len(rest) && args[len(args)-len(rest)-1] == "--" {
			positional = append(positional, rest...)
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
	if len(positional) > 1 {
		fmt.Fprintf(stderr, "gh next-pr: expected at most one repository, got %d arguments\n\n", len(positional))
		printUsage(stderr)
		return 2
	}

	var repo repository.Repository
	var err error
	if len(positional) == 1 {
		repo, err = repository.Parse(positional[0])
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
	if *jsonOutput {
		out, err := json.Marshal(data)
		if err != nil {
			fmt.Fprintln(stderr, "gh next-pr:", err)
			return 1
		}
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	fmt.Fprintln(stdout, data.NextNumber)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
