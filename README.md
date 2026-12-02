# gh-next-pr

A `gh` CLI extension that prints the number the next PR (or issue) will get in any repository you can access.

## Installation

```
gh extension install edgarrmondragon/gh-next-pr
```

## Usage

```
gh next-pr [owner/repo]
```

Use `--json` to also get the latest discussion, issue and pull request numbers:

```console
$ gh next-pr --json cli/cli
{"lastDiscussion":15202,"lastIssue":15211,"lastPullRequest":15207,"nextNumber":15212}
```

## Acknowledgments

- http://sichard.ca/ (https://github.com/ichard26/next-pr-number) for the idea
- [Jakub Kuczys (@Jackenmen)](https://github.com/Jackenmen) for coming up with the GraphQL query used here
