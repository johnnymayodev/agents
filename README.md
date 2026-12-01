<img src="assets/icon.svg" width="64" height="64" alt="">

# agents

My AI coding agent setup in one place: global instructions, shared skills, and
the tool that links them into every harness.

| Path                                       | What it is                                                                  |
| ------------------------------------------ | --------------------------------------------------------------------------- |
| [`AGENTS.global.md`](AGENTS.global.md)     | My global instructions for every agent and harness                          |
| [`skills/global/`](skills/global)          | Global skills, one `<name>/SKILL.md` directory each, installed everywhere   |
| [`skills/`](skills)                        | Other skill groups (for example per language or service), not installed globally |
| [`agent-links/`](agent-links)              | Go CLI/TUI that symlinks the instructions and skills into each harness      |
| [`AGENTS.md`](AGENTS.md)                   | Instructions for agents working on this repository                         |

The global instructions are deliberately not named `AGENTS.md`, so agents
working in this repository don't load them as project instructions.

This repository merges the former `AGENTS.md`, `SKILLS.md`, and
`Global-AGENTS.md` repositories, with their history.

## Setup

Clone the repository as the shared source directory that `agent-links` reads:

```sh
git clone https://github.com/johnnymayodev/agents.git ~/.global-agents
```

Already keep it somewhere else? Symlink it instead:

```sh
ln -s /path/to/agents ~/.global-agents
```

Then run `agent-links` to link `AGENTS.global.md` and the global skills into
your harnesses. See [`agent-links/README.md`](agent-links/README.md) for
installation, commands, and supported harnesses. To update, `git pull` in the
checkout. The links point into it, so changes apply right away.

### Without agent-links

- **Instructions:** copy `AGENTS.global.md` to wherever your harness
  reads global instructions (for example `~/.claude/CLAUDE.md` or
  `~/.codex/AGENTS.md`). To use the defaults in one project, append the file to
  that project's `AGENTS.md`.
- **Skills:** copy any `skills/<group>/<name>` directory into your harness's skills
  directory.

## Credits

Some skills are copies or adaptations from these sources:

- [tstack](https://github.com/t3dotgg/tstack) by [Theo Browne - t3dotgg](https://github.com/t3dotgg)
- [i-have-adhd](https://github.com/ayghri/i-have-adhd) by [Ayoub Ghriss - ayghri](https://github.com/ayghri)
- [andrej-karpathy-skills](https://github.com/multica-ai/andrej-karpathy-skills) by [multica-ai](https://github.com/multica-ai)

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE).
