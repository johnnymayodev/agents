# agent-links

`agent-links` is a Go CLI and TUI that downloads global instructions and skills
from the [agents](../README.md) repository into a managed store, then symlinks
them into the global locations of supported AI coding harnesses.

```text
~/.global-agents/                     the store (default path)
├── .agent-links.json                 what agent-links installed
├── AGENTS.global.md
└── skills/<group>/<name>/SKILL.md
```

The store mirrors the repository layout. The instructions file is not named
`AGENTS.md`, so agents working in a checkout don't load it as project
instructions.

Links are per file and per skill. Existing files, directories, and unrelated
symlinks are never overwritten.

> **Upgrading from 0.5.x:** 0.6.0 no longer links straight from a clone at
> `~/.global-agents`. It only links items it downloaded into its store, which
> it records in `.agent-links.json`. Links into a store without that file are
> no longer shown as managed. To switch:
>
> 1. With 0.5.x, run `agent-links unlink` and clear every link in
>    `agent-links skills`.
> 2. With 0.6.0, open the Settings tab and set a new store path. A clone at
>    `~/.global-agents` is left where it is.
> 3. Download items in the Catalog tab, then link them in the Harnesses tab.

## Run

One-shot, no install, no `PATH` changes:

```sh
curl -fsSL https://raw.githubusercontent.com/johnnymayodev/agents/main/agent-links/run.sh | bash
```

Swap `main` for a tag or commit SHA to pin the script. It downloads the
release binary for this machine, verifies its checksum, caches it, and reads
items from the GitHub repository.

From a clone, run the committed binary instead. It needs no Go and no network,
and it reads items from the clone:

```sh
git clone https://github.com/johnnymayodev/agents.git
```

```sh
cd agents
```

```sh
./agent-links/run.sh
```

`run.sh` verifies `agent-links/bin/agent-links-<target>` against
`agent-links/bin/checksums.txt` and refuses to run a modified binary. If the
clone has no committed binary for this machine, it downloads the release
binary instead. Running `agent-links/bin/agent-links-<target>` directly also
reads items from its clone.

## Install

No Go required. Download the release binary into `~/.local/bin`:

```sh
tag=vX.Y.Z   # a tag from https://github.com/johnnymayodev/agents/releases
```

```sh
target=darwin-arm64   # or darwin-x64, linux-x64, linux-arm64
```

```sh
mkdir -p ~/.local/bin
```

```sh
curl -fsSL -o ~/.local/bin/agent-links \
  "https://github.com/johnnymayodev/agents/releases/download/$tag/agent-links-$target"
```

```sh
chmod +x ~/.local/bin/agent-links
```

With Go 1.27.2+, install from source instead:

```sh
GOBIN=~/.local/bin go install github.com/johnnymayodev/agents/agent-links/cmd/agent-links@latest
```

Or build from a checkout:

```sh
cd agents/agent-links
```

```sh
go build -o ~/.local/bin/agent-links ./cmd/agent-links
```

Make sure `~/.local/bin` is on `PATH`, then check `agent-links --version`.
Cross-build any release target with `sh build.sh <target> [outfile]`:
`darwin-arm64`, `darwin-x64`, `linux-arm64`, `linux-x64`. Linux builds are
static (glibc and musl). No native Windows.

## Usage

```text
agent-links                          download items and link them into harnesses
agent-links --all                    same, offering every supported harness
agent-links --list [--all]           print the detected (or all) instruction targets
agent-links link                     preview and confirm linking all supported harnesses
agent-links unlink                   preview and confirm removal of managed links
agent-links skills [--all]           open the Harnesses tab (non-terminal: skills table)
agent-links skills --list [--all]    print the installed skills matrix
agent-links skills link <skill>      preview and confirm linking one skill
agent-links skills unlink <skill>    preview and confirm unlinking one skill
agent-links catalog                  same as agent-links (non-terminal: catalog --list)
agent-links catalog --list           print every item in the source and its store state
agent-links --help                   print usage
agent-links --version                print the version
```

Options for bare `agent-links` and `catalog`:

```text
--repo owner/name[@ref]              read items from a GitHub repository (ref defaults to main)
--source <path>                      read items from a local checkout (wins over --repo)
```

- Without either option, items come from the committed binary's own clone
  when there is one, otherwise from the saved repository (default
  `johnnymayodev/agents@main`). `--repo` is not saved.
- `--list`, `skills --list`, and `catalog --list` are read-only and
  scriptable.
- Every command links only what the store manifest lists as installed.
- Removing links requires a terminal. Without one, the other commands fall
  back to plain-text prompts and require a typed `yes` to apply: bare
  `agent-links` asks whether to manage instructions or skills, and `catalog`
  prints `catalog --list`. Downloading, updating, and deleting items, and
  Settings, are terminal-only.
- `HOME` must be absolute.

### Tabs

In a terminal, `agent-links` and `catalog` open on the Catalog tab and
`skills` opens on the Harnesses tab. Every change goes through a review
screen that shows the exact plan before anything happens.

- **Catalog** lists `AGENTS.global.md` and every skill in the source, grouped
  by folder. Mark items to download (`[+]`), update (`[↑]`), or delete
  (`[-]`). `↑ update` means the source has different content, and `(local
  edits)` means the store copy changed since it was installed; the review
  warns before those edits are lost. Deleting an item removes its managed
  links in every harness first. A file already in the store that matches the
  source is recorded as installed without copying. If the download fails, the
  tab shows installed items only.
- **Harnesses** is a matrix of installed items (rows) by harnesses
  (columns). `AGENTS.global.md` is the first row. Toggle cells to link or
  unlink.
- **Settings** shows the store path and the repository. Changing the store
  path moves the store and repoints every harness symlink into it, in one
  reviewed plan. Changing the repository downloads the new catalog.

| Screen     | Keys                                                                                   |
| ---------- | -------------------------------------------------------------------------------------- |
| Any tab    | `tab`/`shift+tab` or `1`-`3` switch tabs, `q` quit, `?` more help                      |
| Catalog    | `↑`/`↓` move, `space` download or delete, `u` update, `U` update all, `r` reset, `enter` review |
| Harnesses  | `↑`/`↓` items, `←`/`→` harnesses, `space` toggle, `a` all, `n` none, `r` reset, `enter` review |
| Settings   | `↑`/`↓` move, `enter` edit; while editing, `enter` review and `esc` cancel             |
| Review     | `enter` apply, `esc` back, `pgup`/`pgdown` scroll, `ctrl+c` cancel                     |

With pending changes, switching tabs is blocked and `q` asks again before
quitting.

## Store and config

The config file is `${XDG_CONFIG_HOME:-~/.config}/agent-links/config.json`
(absolute `XDG_CONFIG_HOME` only):

```json
{ "store": "/Users/me/.global-agents", "repo": "johnnymayodev/agents@main" }
```

A missing file means the defaults: the store at `~/.global-agents` and the
repository `johnnymayodev/agents@main`. The Settings tab writes this file.

- `.agent-links.json` in the store records each installed item with its
  source and content hash. agent-links only overwrites or deletes items listed
  there, so a hand-made file in the store is never touched.
- Repositories download as one tarball from `codeload.github.com`. Only
  `AGENTS.global.md` and `skills/` are kept. Links, unsafe paths, and
  oversized archives are rejected.
- Skill names must be unique across groups, because harness skill
  directories are flat. A duplicate shows as unavailable in the Catalog.
- A new store path must be absolute or start with `~/`, outside the current
  store, and either missing or an empty directory. Across filesystems the
  store is copied and checked, and the old copy is removed last. If any step
  fails, the earlier steps are undone.
- If the store is a git clone or a symlink, Settings asks for a different
  path. Setting one leaves the clone and its links where they are.

## Supported harnesses

| Harness      | Instructions                                             | Skills                         |
| ------------ | -------------------------------------------------------- | ------------------------------ |
| Claude Code  | `~/.claude/CLAUDE.md`                                     | `~/.claude/skills`           |
| Codex        | `$CODEX_HOME/AGENTS.md` (default `~/.codex/AGENTS.md`)    | `~/.agents/skills`           |
| Cursor       | —                                                         | `~/.cursor/skills`           |
| OpenCode     | `~/.config/opencode/AGENTS.md`                            | `~/.config/opencode/skills`  |
| Pi           | `~/.pi/agent/AGENTS.md`                                   | `~/.pi/agent/skills`         |
| omp          | `<agent dir>/AGENTS.md` (default `~/.omp/agent/...`)      | `<agent dir>/skills`         |
| Grok         | `~/.grok/AGENTS.md`                                       | `~/.grok/skills`             |
| Hermes Agent | `$HERMES_HOME/AGENTS.md` (default `~/.hermes/AGENTS.md`)  | `$HERMES_HOME/skills`        |
| Muse Code    | `$XDG_CONFIG_HOME/muse/AGENTS.md`                         | `$XDG_CONFIG_HOME/muse/skills` |
| Antigravity  | `~/.gemini/AGENTS.md`                                     | `~/.gemini/config/skills`    |

- Only detected harnesses appear unless you pass `--all`. A harness counts as
  detected when its instructions file is already a managed link, its
  executable is on `PATH`, or its config directory exists.
- Cursor has no global instructions file; its instructions cell is
  unavailable.
- OMP follows `PI_CONFIG_DIR`, `OMP_PROFILE`/`PI_PROFILE`, and
  `PI_CODING_AGENT_DIR`; Hermes follows `HERMES_HOME`; Muse Code follows an
  absolute `XDG_CONFIG_HOME`.
- Claude reserves the skill names `synced` and the `anthropic-skills` namespace.
- A non-empty `$CODEX_HOME/AGENTS.override.md` takes precedence over `AGENTS.md`.

## Skills

- A skill is a `skills/<group>/<name>` directory with a regular `SKILL.md`;
  the directory name is the skill name.
- The whole directory is linked, so scripts, references, and assets come along.
- Frontmatter is not parsed; each harness validates its own metadata.
- Conflict cells (`!`) are never overwritten; unavailable cells (`–`) show a
  reason.
- Links are created before any removal, so a failed create leaves existing links
  in place.

## Exit codes

| Code | Meaning                                                                      |
| ---- | ---------------------------------------------------------------------------- |
| `0`  | Success, cancellation, declined confirmation, or nothing to do               |
| `1`  | Runtime or validation error (bad `HOME` or config, broken store, conflict, no TTY, `catalog --list` offline) |
| `2`  | Invalid command or arguments                                                 |

The runner passes these through and adds `1` (checksum mismatch or failed
download), `2` (unsupported platform), `126`/`127` (cannot launch or missing
utility), and `129`/`130`/`143` (signal).

## Development

```sh
cd agents/agent-links
go run ./cmd/agent-links --source ..

gofmt -l .
go vet ./...
go test ./...
go build ./...
```

Tests are hermetic; point `HOME` at a temp directory for manual runs.

## Releases and security

- Releases are tag-driven; bump `version=` in `run.sh` and push the matching
  `vX.Y.Z` tag. The release workflow then opens a PR that commits the
  binaries to `bin/`.
- Verify any asset with
  `gh attestation verify <file> --repo johnnymayodev/agents`.
- See [`SECURITY.md`](SECURITY.md) for reporting and what checksums prove.
