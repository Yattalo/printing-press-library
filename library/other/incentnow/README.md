# Incentnow CLI

Discovered API spec for incentnow

Learn more at [Incentnow](https://incentnow.it).

Printed by [@Yattalo](https://github.com/Yattalo) (Yattalo).

## Install

The recommended path installs both the `incentnow-pp-cli` binary and the `pp-incentnow` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press install incentnow
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install incentnow --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press install incentnow --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press install incentnow --agent claude-code
npx -y @mvanhorn/printing-press install incentnow --agent claude-code --agent codex
```

### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/incentnow-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-incentnow --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-incentnow --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-incentnow skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-incentnow. The skill defines how its required CLI can be installed.
```

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/incentnow-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `INCENTNOW_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "incentnow": {
      "command": "incentnow-pp-mcp",
      "env": {
        "INCENTNOW_TOKEN": "<your-key>"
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
incentnow-pp-cli auth set-token YOUR_TOKEN_HERE
```

Or set it via environment variable:

```bash
export INCENTNOW_TOKEN="your-token-here"
```

### 3. Verify Setup

```bash
incentnow-pp-cli doctor
```

This checks your configuration and credentials.

### 4. Try Your First Command

```bash
incentnow-pp-cli incentivemanager create-filtered-incentives
```

## Usage

Run `incentnow-pp-cli --help` for the full command reference and flag list.

## Commands

### incentivemanager

Operations on filtered-incentives

- **`incentnow-pp-cli incentivemanager create-filtered-incentives`** - POST /incentivemanager/api/public/filtered-incentives
- **`incentnow-pp-cli incentivemanager get-id`** - GET /incentivemanager/api/company/id/{id}
- **`incentnow-pp-cli incentivemanager list-all-ateco-codes`** - GET /incentivemanager/api/public/all-ateco-codes
- **`incentnow-pp-cli incentivemanager list-ateco-family`** - GET /incentivemanager/api/public/ateco-family
- **`incentnow-pp-cli incentivemanager list-customer-component-config`** - GET /incentivemanager/api/customer-component-config
- **`incentnow-pp-cli incentivemanager list-customer-inner-text`** - GET /incentivemanager/api/public/customer-inner-text
- **`incentnow-pp-cli incentivemanager list-filtering-params`** - GET /incentivemanager/api/public/incentive/filtering-params
- **`incentnow-pp-cli incentivemanager list-get-notification-number`** - GET /incentivemanager/api/public/notification/get-notification-number
- **`incentnow-pp-cli incentivemanager list-regions`** - GET /incentivemanager/api/public/regions


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
incentnow-pp-cli incentivemanager create-filtered-incentives

# JSON for scripting and agents
incentnow-pp-cli incentivemanager create-filtered-incentives --json

# Filter to specific fields
incentnow-pp-cli incentivemanager create-filtered-incentives --json --select id,name,status

# Dry run — show the request without sending
incentnow-pp-cli incentivemanager create-filtered-incentives --dry-run

# Agent mode — JSON + compact + no prompts in one flag
incentnow-pp-cli incentivemanager create-filtered-incentives --agent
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
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
incentnow-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/incentnow-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `INCENTNOW_TOKEN` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `incentnow-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $INCENTNOW_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

## Discovery Signals

This CLI was generated with browser-captured traffic analysis.
- Target observed: https://incentnow.it/incentivemanager/api/public/filtered-incentives
- Capture coverage: 11 API entries from 11 total network entries
- Reachability: browser_http (78% confidence)
- Protocols: rest_json (75% confidence)
- Auth signals: bearer_token — headers: authorization
- Protection signals: akamai (75% confidence)
- Generation hints: browser_http_transport, requires_protected_client
- Candidate command ideas: create_filtered_incentives — Derived from observed POST /incentivemanager/api/public/filtered-incentives traffic.; get_id — Derived from observed GET /incentivemanager/api/company/id/{id} traffic.; list_all_ateco_codes — Derived from observed GET /incentivemanager/api/public/all-ateco-codes traffic.; list_ateco_family — Derived from observed GET /incentivemanager/api/public/ateco-family traffic.; list_customer_component_config — Derived from observed GET /incentivemanager/api/customer-component-config traffic.; list_customer_inner_text — Derived from observed GET /incentivemanager/api/public/customer-inner-text traffic.; list_filtering_params — Derived from observed GET /incentivemanager/api/public/incentive/filtering-params traffic.; list_get_notification_number — Derived from observed GET /incentivemanager/api/public/notification/get-notification-number traffic.

Warnings from discovery:
- empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.
- empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.
- empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.
- empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
