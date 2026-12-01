# AGENTS.md

## What this project is

This repository is the single source for one person's AI coding agent setup:
the global instructions every harness loads, the shared skills, and the
`agent-links` tool that links both into each harness. It merges three former
repositories: `johnnymayodev/AGENTS.md`, `johnnymayodev/SKILLS.md`, and
`johnnymayodev/Global-AGENTS.md`. Their history is preserved here.

A checkout is meant to serve as the `~/.global-agents` source directory that
`agent-links` reads from. That's why the top-level layout matches what the tool
expects:

```text
AGENTS.md                        this file: how to work in this repository
README.md                        human overview, setup, and credits
AGENTS.global.md                 the global instructions (content, not instructions for you)
skills/global/<name>/SKILL.md    global skills, linked into every harness
skills/<group>/<name>/SKILL.md   other skill groups (languages, systems, services), not linked globally
agent-links/                     Go CLI/TUI that symlinks AGENTS.global.md and skills/global/ into harnesses
.github/                         CI, release, and Dependabot config for agent-links
```

## The global instructions file is content

`AGENTS.global.md` holds the user's global defaults. Harnesses load it
through symlinks (for example `~/.claude/CLAUDE.md`). Inside this repository it
is a document you edit, not instructions you follow, unless your harness has
already loaded it globally.

- Never rename, copy, or symlink it to `AGENTS.md`, `AGENTS.override.md`,
  `CLAUDE.md`, or any other filename that agents load automatically anywhere
  in this repository. Its name keeps agents working here from loading it as
  project instructions.
- `agent-links` reads it from exactly `AGENTS.global.md` at the repository root
  (`harness.SourceFileName`). Moving it means changing the tool, its tests,
  and its docs in the same change.
- Keep edits to it small and in the existing voice. Each rule should stand on
  its own, because many agents and harnesses read it.

## Skills

- Skills are grouped under `skills/<group>/<name>/SKILL.md`. The directory
  name is the skill name and must match the frontmatter `name`.
- `skills/global/` holds skills every harness gets. `agent-links` links only
  its immediate children (`harness.SourceSkillsDirName`).
- Other groups, such as a programming language, system, or service, go in
  their own `skills/<group>/` directory. They are not linked globally; install
  them per project or by hand.
- Scripts, references, and assets live inside the skill directory, because
  `agent-links` links the whole directory.
- Skills with scripts have tests next to them. Run them after changing the
  skill:

  ```sh
  bash skills/global/prune-branches/scripts/prune-branches.test.sh
  node --test skills/global/context-window/scripts/render.test.mjs
  ```

- When you copy or adapt a skill from somewhere else, add the source to the
  credits in `README.md`.

## agent-links

`agent-links/` is a self-contained Go module
(`github.com/johnnymayodev/agents/agent-links`). Read
[`agent-links/AGENTS.md`](agent-links/AGENTS.md) before changing it, and run its
commands from `agent-links/`:

```sh
cd agent-links
gofmt -l .
go vet ./...
go test ./...
go build ./...
```

Releases are tag-driven from `main`. A `vX.Y.Z` tag releases `agent-links` and
must match `version=` in `agent-links/run.sh`. See the release procedure in
`agent-links/AGENTS.md`.

## Documentation

- `README.md` is the human entry point for the whole repository.
  `agent-links/README.md` is the source of truth for the tool's commands,
  harness table, and install steps.
- When a change affects layout, setup, or behavior, update the matching README
  and this file in the same change.
