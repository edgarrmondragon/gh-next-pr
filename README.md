# gh-next-pr

A `gh` CLI extension that prints the number the next PR (or issue) will get in any repository you can access.

## Installation

```
gh extension install edgarrmondragon/gh-next-pr
```

## Usage

```
gh next-pr [--json] [[HOST/]OWNER/REPO]
```

Without a repository argument, the repository of the current directory is used. Pass `HOST/OWNER/REPO` for a repository on GitHub Enterprise Server, e.g. `gh next-pr github.example.com/acme/widgets`.

Use `--json` to also get the latest discussion, issue and pull request numbers:

```console
$ gh next-pr --json cli/cli
{"lastDiscussion":15202,"lastIssue":15211,"lastPullRequest":15207,"nextNumber":15212}
```

## Limitations

The next number is one more than the newest discussion, issue or pull request the API returns. GitHub never reuses the numbers of deleted issues or discussions, but the API no longer returns them. If the most recent ones were deleted (spam, for example), the printed number will be too low.

## Acknowledgments

- http://sichard.ca/ (https://github.com/ichard26/next-pr-number) for the idea
- [Jakub Kuczys (@Jackenmen)](https://github.com/Jackenmen) for coming up with the GraphQL query used here
