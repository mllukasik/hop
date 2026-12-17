# HOP - Handy Operations Picker

Find your scripts, fill in the params, hop.

hop runs commands and scripts defined in `~/.hop/config.yml`. Whatever you
don't pass on the command line, it asks for in a small inline TUI.

## Install

```sh
go install github.com/mllukasik/hop@latest
```

Requires Go 1.26+. Or grab a binary (linux/macOS, amd64/arm64) from
[Releases](https://github.com/mllukasik/hop/releases).

## Quick start

```sh
mkdir -p ~/.hop
cp -r examples/* ~/.hop/
hop
```

`HOP_CONFIG=/path/to/config.yml` overrides the config location.

## Usage

| Command | What happens |
|---|---|
| `hop` | pick a command, then its sub-command, then params |
| `hop rdp` | pick one of `rdp`'s sub-commands |
| `hop rdp evie` | ask only for params without a value |
| `hop rdp evie --host=app02.evie.local --user=jan` | run straight away |

Params with a `default` are never asked for; hop prints
`using defaults: domain=EVIE` instead (`-q` hides it).

Keys: `j`/`k` move, `g`/`G` top/bottom, `/` filter, `enter`/`l` select,
`esc`/`h` back, `q` quit. `secret` params are masked with `*`.

Without a terminal (scripts, pipes) hop never opens the TUI: missing params
are an error such as `missing --user`.

Shell completion, including `choice` values for flags:
`hop completion bash|zsh|fish`.

## Config

```yaml
commands:
  rdp:                         # group: has sub
    description: Remote desktop (RDP)
    sub:
      evie:                    # leaf: has run (inline) or script (file)
        description: Evie app servers
        script: scripts/rdp.sh # relative to the config directory, or ~/...
        root: true             # run through sudo
        params:
          - name: host
            type: choice       # text (default) | secret | choice
            options: [app01.evie.local, app02.evie.local]
          - name: domain
            default: EVIE
```

Params reach the command as environment variables: `host` → `$HOP_HOST`,
`my-param` → `$HOP_MY_PARAM`. They are never passed as arguments, so secrets
don't show up in `ps`. With `root: true` hop runs
`sudo --preserve-env=HOP_... -- <command>`.

`run` is executed with `/bin/sh -c`; `script` must be executable. hop
replaces itself with the command, so the command owns the terminal and its
exit code is hop's exit code.

## Development

Functional core, imperative shell:

```
main.go                  wires the real config, OS and terminal together
internal/
  core/                  pure: no files, terminal, env or exec
    model.go             Node, Param
    parse.go             Parse([]byte) -> ordered, validated tree
    validate.go
    resolve.go           flags -> defaults -> what is still missing
    invocation.go        Build(leaf, values, Env) -> argv + env (+ sudo)
  shell/
    cli/                 cobra tree + flow; depends on System and Prompter interfaces
    tui/                 Bubble Tea picker and text/secret input
    system/              config file, isatty, environment, execve
```

Everything is test-first. `go test ./...` runs unit tests for every package
(the CLI against fake `System`/`Prompter`, the TUI models through
`Update`/`View`) and end-to-end tests that build and run the binary.

## Releases

Versioning is automatic, driven by [Conventional Commits](https://www.conventionalcommits.org/):

- `feat: ...` bumps the minor version (while < 1.0), `fix: ...` the patch;
  `feat!:` or a `BREAKING CHANGE:` footer marks a breaking change.
  `test:`, `chore:`, `docs:`, `ci:` don't trigger a release.
- On every push to `main`, [release-please](https://github.com/googleapis/release-please)
  keeps a release PR open with the next version and the `CHANGELOG.md`.
- Merging that PR tags `vX.Y.Z`, creates the GitHub release, and
  [GoReleaser](https://goreleaser.com) attaches binaries and checksums.

CI (`.github/workflows/ci.yml`) runs `go vet`, `go test -race`, golangci-lint
and a GoReleaser snapshot build on every PR.
