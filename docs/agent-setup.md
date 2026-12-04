# Setting up agents

memoryctl only helps if agents use it at the right moments: load context before working, record decisions with their
reasons, close what is done, and leave one checkpoint. They do that when the instructions they always read tell them
to. This page gives you those instructions.

There are three pieces. Use the ones your tools support.

1. **A workflow file** in your repository: the rules for reading and writing memory.
   Start from [`MEMORY_WORKFLOW.md`](MEMORY_WORKFLOW.md).
2. **A short pointer** in the file your agent always loads (`CLAUDE.md`, `AGENTS.md`), so the rules apply without
   filling every session's context with them.
3. **Optionally, a Claude Code skill** that carries the commands, loaded only when memory is relevant.

## 1. Pick a project key and an environment

Choose one project key per repository (for example `acme-api`) and use it everywhere. Several repositories can share
one database; the key keeps them apart.

Every agent process needs `MEMORY_DATABASE_URL`. Set it in your shell profile or in your agent's environment settings,
not in a committed file if it contains a password.

## 2. Add the workflow file

Copy [`MEMORY_WORKFLOW.md`](MEMORY_WORKFLOW.md) to your repository root, replace `<project-key>`, and adjust the areas.
Keep it short: agents read it when they are about to write memory.

## 3. Point your agent at it

### Claude Code (`CLAUDE.md`)

```markdown
## Project memory

Before meaningful work, load context for the task:
`memoryctl context --project acme-api --query "<topic>"`.
Record durable decisions (with the reason), blockers and follow-up tasks with memoryctl, using `--created-by claude`,
and leave one checkpoint when a session produced durable progress. Follow `MEMORY_WORKFLOW.md` for what to record;
read it before writing memory, not at every session start.
```

### Codex and other agents that read `AGENTS.md`

```markdown
## Project memory

Before meaningful work, load context for the task:
`memoryctl context --project acme-api --query "<topic>"`.
Record durable decisions (with the reason), blockers and follow-up tasks with memoryctl, using `--created-by codex`,
and leave one checkpoint when a session produced durable progress. Follow `MEMORY_WORKFLOW.md` for what to record;
read it before writing memory, not at every session start.
```

Make sure the sandbox lets the agent reach the database: memoryctl needs a network connection to PostgreSQL, even on
`localhost`.

## 4. Optional: the Claude Code skill

[`integrations/claude-code/memoryctl/SKILL.md`](../integrations/claude-code/memoryctl/SKILL.md) holds the same rules
with the exact commands. Copy the `memoryctl` folder to `.claude/skills/` in your repository (or `~/.claude/skills/` for
all projects) and replace `<project-key>`. With the skill installed, the `CLAUDE.md` pointer can shrink to one line
("Use the memoryctl skill for project memory; project key `acme-api`.").

## What good memory looks like

- **Decisions carry their reason.** "Token bucket per API key" is half a record; "because fixed windows let clients
  burst at window edges, and customers share NAT egress" is what stops the next agent from reverting it.
- **Changes supersede.** A new decision points at the old one (`--supersedes`), and the old one is marked
  `superseded`, so `context` shows only the current one.
- **Blockers get closed.** A resolved blocker that stays `blocked` misleads every later session.
- **One checkpoint per productive session**, written for the next reader: what is verified, what is blocked, what is
  next, with item ids.
- **No journals.** If `git log` or the diff already says it, it does not belong in memory.

See [example-session.md](example-session.md) for two sessions that follow these rules.

## Known failure modes

Agents follow these instructions imperfectly, especially in long sessions:

- they over-record (progress notes, test results, one item per small step);
- they skip recording, most often the closing checkpoint and resolving blockers;
- they create a new decision instead of superseding the old one.

Short instructions in the always-loaded file help more than long ones. Reviewing `memoryctl list --project <key>` now
and then, and resolving or archiving stale items, keeps `context` useful.
