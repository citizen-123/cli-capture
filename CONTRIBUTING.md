# Contributing

Thanks for wanting to help. This project tracks all work through issues. An issue records a piece of work from the initial idea until a PR closes it. If work is happening, open an issue for it.

## How work moves

```mermaid
flowchart LR
    A[Issue raised] --> B{Needs design<br/>discussion?}
    B -- yes --> C[Discussion, linked<br/>to the issue]
    C --> D{Agreed to<br/>implement?}
    B -- no --> D
    D -- yes --> E[Issue labeled<br/>accepted]
    D -- no --> F[Issue closed<br/>not planned]
    E --> G[PR linked with<br/>Closes #N]
    G --> H[Merged, issue<br/>closes itself]
```

### 1. Raise an issue

Everything starts with an issue, including features, bugs, and documentation fixes. For a one-line typo, one sentence is enough to keep the work visible and track discussion.

State what you want to happen and why. For a bug, include what you ran, what you expected, and what happened instead. If it touches existing behavior, specify the file or command. Existing issues show the level of detail that helps.

Search open issues first. If one already covers your case, comment on it instead of opening a duplicate.

### 2. Discuss it, if it needs discussing

For design questions (such as a new UI concept, a config format, or a change to flow storage), open a [Discussion](https://github.com/citizen-123/cli-capture/discussions) before writing code. Link the Discussion back to the issue and link the issue from the Discussion so neither thread goes orphaned.

The split is deliberate:

- The **issue** is the tracking record with a state, a label, and eventually a PR.
- The **Discussion** is where options, trade-offs, and disagreements happen.

Summarize agreed decisions back on the issue so readers do not need to scan the whole Discussion to know the outcome.

Small, clear changes do not need a Discussion. A bug with a direct fix can go straight from issue to PR.

### 3. Wait for it to be accepted

When a design discussion resolves and maintainers agree on the change, a maintainer labels the issue **`accepted`**. That label confirms the design is settled and a PR will be reviewed on its merits rather than re-litigated from scratch.

Wait for the **`accepted`** label before building a feature. An unaccepted issue has not yet been agreed on by maintainers, and writing a full PR upfront risks wasted effort.

Bugs and documentation fixes do not need `accepted`. You can open a PR directly.

### 4. Open a PR that links the issue

Branch off `main`, keep the change focused on one issue, and add a closing keyword in the PR description:

```text
Closes #12
```

That link closes the issue on merge and lets future readers trace the reasoning behind a change. Maintainers will ask for a linked issue on PRs that omit one.

Before pushing, run the local checks:

```bash
go build ./...
go vet ./...
go test -race ./...
```

CI runs those three checks on every PR. It skips the Go build for documentation-only changes (see `.github/scripts/needs-build.sh`). A docs PR finishing in seconds is expected.

## Labels

| Label | Meaning |
|---|---|
| `accepted` | Agreed to be built; safe to start work |
| `enhancement` | A feature request |
| `bug` | Something is broken |
| `documentation` | Docs only |
| `good first issue` | Small and self-contained; a good place to start |
| `help wanted` | Maintainers welcome outside PRs |

## Working on the code

```bash
git clone https://github.com/citizen-123/cli-capture
cd cli-capture
go build -o cli-capture ./cmd/cli-capture
./cli-capture -- curl https://example.com
```

Read [docs/explanation/architecture.md](docs/explanation/architecture.md) before a first code change, especially the split between transport capture and protocol parsing, which determines which package handles a change. The [docs](docs/) cover `cli-capture` from a user perspective.

Existing code follows three conventions:

- Comments explain *why*, not what.
- New behavior includes tests matching the coverage in `internal/`.
- Run `gofmt` before committing.

## One thing to be careful about

`cli-capture` captures live traffic verbatim, including authorization headers, cookies, tokens, and full request bodies. Session files, HAR exports, and `flagged.txt` contain unredacted payloads.

**Do not paste real captures into issues, Discussions, or PRs.** Use a synthetic capture against a local server, or redact all secrets before posting. Edit history in public threads keeps removed text.

## Publishing a release

Merging a PR does not publish a release. The release workflow runs for `v*` tags and builds Linux, macOS, and Windows binaries for `amd64` and `arm64`. Release binaries embed the version, commit, and build date.

PR checks validate the GoReleaser configuration and build all six release archives without publishing them.

Before a stable release:

1. Merge the reviewed PR after its checks pass.
2. Confirm that the `HOMEBREW_TAP_GITHUB_TOKEN` secret has Contents write access to `citizen-123/homebrew-tap`.
3. Create a new semantic-version tag on the merged commit.
4. Push that tag to trigger the release workflow.

```bash
git switch main
git pull --ff-only
git tag -a v0.2.0 -m "Release v0.2.0"
git push origin v0.2.0
```

The workflow publishes six archives and `checksums.txt` to GitHub Releases. GoReleaser then updates `Casks/cli-capture.rb` in the Homebrew tap with the published URLs and checksums. Do not edit that generated cask for an unpublished version. A prerelease tag leaves the stable cask unchanged.

After the release, check the workflow result and the tap update, then install the published cask:

```bash
brew update
brew upgrade --cask citizen-123/tap/cli-capture
```

A local build in `~/.local/bin` can take precedence over Homebrew, and `type -a cli-capture` shows that order. To check the Homebrew binary directly:

```bash
"$(brew --prefix)/bin/cli-capture" -version
```

The Homebrew binary must report the new version, not `dev`.
