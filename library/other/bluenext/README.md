# Bluenext CLI

BlueNext Portale dei Servizi (Bluenext Srl). Fatturazione elettronica B2B/PA + SDI + conservazione. CAS SSO.

Learn more at [Bluenext](https://servizi.bluenext.it).

Printed by [@Yattalo](https://github.com/Yattalo) (Yattalo).

## Install

The recommended path installs both the `bluenext-pp-cli` binary and the `pp-bluenext` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press install bluenext
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install bluenext --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press install bluenext --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press install bluenext --agent claude-code
npx -y @mvanhorn/printing-press install bluenext --agent claude-code --agent codex
```

### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/bluenext-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-bluenext --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-bluenext --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-bluenext skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-bluenext. The skill defines how its required CLI can be installed.
```

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/bluenext-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `BLUENEXT_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "bluenext": {
      "command": "bluenext-pp-mcp",
      "env": {
        "BLUENEXT_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Quick Start

### 1. Install

See [Install](#install) above.

### 2. Set Up Credentials

Get your access token from your API provider's developer portal, then store it:

```bash
bluenext-pp-cli auth set-token YOUR_TOKEN_HERE
```

Or set it via environment variable:

```bash
export BLUENEXT_TOKEN="your-token-here"
```

### 3. Verify Setup

```bash
bluenext-pp-cli doctor
```

This checks your configuration and credentials.

### 4. Try Your First Command

```bash
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000
```

## Usage

Run `bluenext-pp-cli --help` for the full command reference and flag list.

## Commands

### bluenext

BlueNext Portale dei Servizi

- **`bluenext-pp-cli bluenext get-by-id`** - Get fattura emessa by media+collection ID
- **`bluenext-pp-cli bluenext list`** - List fatture emesse (filtered by date/state)
- **`bluenext-pp-cli bluenext list-cashdesks`** - List corrispettivi (cash desks light view)
- **`bluenext-pp-cli bluenext list-received`** - List fatture ricevute (filtered by date/state)
- **`bluenext-pp-cli bluenext list-trashed`** - List fatture trashed (cestino)


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000

# JSON for scripting and agents
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000 --json

# Filter to specific fields
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000 --json --select id,name,status

# Dry run — show the request without sending
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000 --dry-run

# Agent mode — JSON + compact + no prompts in one flag
bluenext-pp-cli bluenext list --id 550e8400-e29b-41d4-a716-446655440000 --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
bluenext-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/bluenext-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `BLUENEXT_TOKEN` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `bluenext-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $BLUENEXT_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
