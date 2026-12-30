---
title: Install the Mergeway CLI agent skill
description: Install the Mergeway CLI skill in Codex, Claude Code, or another coding agent that supports Agent Skills.
type: docs
mode: how-to
weight: 100
bookToC: true
---

# Install the Mergeway CLI agent skill

The `mergeway-cli` skill gives your AI coding agent instructions for discovering entity schemas, reading and modifying records, supplying YAML or JSON through standard input, and validating repository changes. It consists of a single [`SKILL.md` file](/skills/mergeway-cli/SKILL.md).

## 1. Install the CLI

Follow the [Mergeway tools installation guide](/docs/how-to/install/) and make sure `mergeway-cli` is available in the environment where your agent runs:

```sh
mergeway-cli version
```

## 2. Choose where to install the skill

Install it in your repository to share it with collaborators, or in your personal skills directory to use it across projects.

| Agent | Project directory | Personal directory |
| --- | --- | --- |
| Codex | `.agents/skills/mergeway-cli/` | `~/.agents/skills/mergeway-cli/` |
| Claude Code | `.claude/skills/mergeway-cli/` | `~/.claude/skills/mergeway-cli/` |

Project paths are relative to the repository root. See the [Codex skills documentation](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills) and [Claude Code skills documentation](https://code.claude.com/docs/en/skills#choose-where-skills-load) for additional supported locations.

## 3. Download the skill

From your repository root, run the following for a project-local Codex installation on macOS, Linux, or a Unix-compatible shell.

```sh
skill_dir=.agents/skills/mergeway-cli
mkdir -p "$skill_dir" && curl --fail --location \
  https://mergewayhq.github.io/skills/mergeway-cli/SKILL.md \
  --output "$skill_dir/SKILL.md"
```

For Claude Code or a personal installation, change `skill_dir` to the corresponding directory above. Use `$HOME` in a quoted shell path for a personal location, for example `skill_dir="$HOME/.claude/skills/mergeway-cli"`.

You can also [download `SKILL.md`](/skills/mergeway-cli/SKILL.md) in your browser and save it in the chosen folder. For another coding agent that supports [Agent Skills](https://agentskills.io/), use its documented skills directory and preserve the `mergeway-cli/SKILL.md` structure.

## 4. Use the skill

Open your Mergeway repository in your coding agent. Start a new session if necessary to discover the installed skill.

In Codex, mention `$mergeway-cli` in your prompt:

> Use $mergeway-cli to list the entities in this repository and validate the existing records.

In Claude Code, invoke the skill with `/mergeway-cli`:

> /mergeway-cli List the entities in this repository and validate the existing records.

Compare the results with the commands below, run from the repository root:

```sh
mergeway-cli entity list
mergeway-cli validate
```

Once the skill is available, ask your agent to add or update records, export data, or investigate validation errors. The agent can also select the skill automatically when working with Mergeway.

To update the skill, download the latest `SKILL.md` to the same location and start a new session if the changes are not picked up.

For CLI usage details, see the [record lifecycle guide](../manage-records/) and [command reference](/docs/reference/cli/).
