# git ai

[![asciicast](https://asciinema.org/a/uHPdXi9wsZ23xQ42.svg)](https://asciinema.org/a/uHPdXi9wsZ23xQ42)

Generates conventional commit messages from your staged changes using Claude or Codex.
Use the generated message with `git commit` (e.g. via the `git-ai` script) and optionally edit it in your editor before committing.

## Requirements

- **Go** — to build the binary
- **Claude** or **Codex** — installed and on your `PATH`

## Install

macOS/Linux:

```bash
make install
```

This installs the Go binary and [scripts/git-ai](scripts/git-ai) into `$(BINDIR)` (default `~/.local/bin`). Ensure that directory is on your `PATH`.

Windows (PowerShell):

```powershell
./scripts/install-windows.ps1
```

This installs the Go binary plus `git-ai.cmd`/`git-ai.ps1` into `$HOME\.local\bin` by default. Ensure that directory is on your `PATH`.

Configure a Git alias on Windows so `git ai` works:

```powershell
git config --global alias.ai "!git-ai"
```

Verify:

```powershell
git config --global --get alias.ai
```

Expected output:

```text
!git-ai
```

## Backends

The backend is auto-detected from your `PATH` (Claude preferred, then Codex). Override with `GIT_AI_BACKEND`:

| Value    | Provider             |
| -------- | -------------------- |
| `claude` | Anthropic Claude CLI |
| `codex`  | OpenAI Codex CLI     |

```bash
# Auto-detect (claude preferred, then codex)
git ai

# Force a specific backend
GIT_AI_BACKEND=codex git ai

# Print the exact backend command without executing it
git ai --dry-run
```

PowerShell backend override:

```powershell
$env:GIT_AI_BACKEND='codex'; git ai
```

The `Assisted-by` trailer is enabled by default. Set `GIT_AI_ASSISTED_BY=false`
to omit it, or `true` to include it. The tool also reads this setting from
`.agentrc` in the worktree root, falling back to the main repository root.
A nonempty environment value takes precedence.

```bash
# In .agentrc
export GIT_AI_ASSISTED_BY=false
```

Set `GIT_AI_WRAP_SUMMARY=true` to keep the subject line visible and fold the
generated message and `Assisted-by` trailer into a collapsible `<details>`
"AI Summary" block. It is off by default.

Set `GIT_AI_PREFIX` to prepend a ticket prefix to the subject line. The ticket
number comes from the current branch name; the template is used unchanged when
the branch has no matching ticket. Also read from `.agentrc`.

```bash
# In .agentrc — branch ZT-36333-patch-1 gives "[ZT-36333] feat: ..."
export GIT_AI_PREFIX='[ZT-0]'
```

## Get started

1. Stage your changes: `git add ...`
2. Run: `git ai` (or `git-ai` if not using a git alias)
3. The backend drafts a conventional commit message and opens your editor so you can confirm or edit, then commit.
