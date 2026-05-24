# Gazzetta Ufficiale CLI

Fetch public Gazzetta Ufficiale feeds/pages for Italian regulatory monitoring and downstream Alterego regulatory-watch workflows.

Learn more at [Gazzetta Ufficiale](https://www.gazzettaufficiale.it).

Printed by [@Yattalo](https://github.com/Yattalo) (Yattalo).

## Install

The recommended path installs both the `gazzetta-ufficiale-pp-cli` binary and the `pp-gazzetta-ufficiale` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press install gazzetta-ufficiale
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install gazzetta-ufficiale --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press install gazzetta-ufficiale --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press install gazzetta-ufficiale --agent claude-code
npx -y @mvanhorn/printing-press install gazzetta-ufficiale --agent claude-code --agent codex
```

### Without Node (Go fallback)

If `npx` isn't available (no Node, offline), install the CLI directly via Go (requires Go 1.26.3 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/regulatory-intelligence/gazzetta-ufficiale/cmd/gazzetta-ufficiale-pp-cli@latest
```

This installs the CLI only — no skill.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/gazzetta-ufficiale-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-gazzetta-ufficiale --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-gazzetta-ufficiale --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-gazzetta-ufficiale skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-gazzetta-ufficiale. The skill defines how its required CLI can be installed.
```

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/gazzetta-ufficiale-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


```bash
go install github.com/mvanhorn/printing-press-library/library/regulatory-intelligence/gazzetta-ufficiale/cmd/gazzetta-ufficiale-pp-mcp@latest
```

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "gazzetta-ufficiale": {
      "command": "gazzetta-ufficiale-pp-mcp"
    }
  }
}
```

</details>

## Quick Start

### 1. Install

See [Install](#install) above.

### 2. Verify Setup

```bash
gazzetta-ufficiale-pp-cli doctor
```

This checks your configuration.

### 3. Try Your First Command

```bash
gazzetta-ufficiale-pp-cli home
```

## Unique Features

These capabilities aren't available in any other tool for this API.

### Official RSS feeds
- **`rss serie-generale`** — Fetch the official Serie Generale RSS feed from the live Gazzetta Ufficiale site.

  _Use this when Alterego needs the primary daily national regulatory feed with traceable command evidence._

  ```bash
  gazzetta-ufficiale-pp-cli rss serie-generale --agent --no-cache --timeout 15s
  ```
- **`rss corte-costituzionale`** — Fetch the official Corte Costituzionale RSS feed.

  _Use this when legal monitoring needs constitutional-court publications as a separate source._

  ```bash
  gazzetta-ufficiale-pp-cli rss corte-costituzionale --agent --no-cache --timeout 15s
  ```
- **`rss unione-europea`** — Fetch the official Unione Europea RSS feed.

  _Use this when monitoring EU acts and notices published through the Italian Gazzetta surface._

  ```bash
  gazzetta-ufficiale-pp-cli rss unione-europea --agent --no-cache --timeout 15s
  ```
- **`rss regioni`** — Fetch the official Regioni RSS feed.

  _Use this when an agent needs region-specific regulatory publications with a narrow source._

  ```bash
  gazzetta-ufficiale-pp-cli rss regioni --agent --no-cache --timeout 15s
  ```
- **`rss concorsi`** — Fetch the official Concorsi ed Esami RSS feed.

  _Use this when tracking public competitions or examination notices._

  ```bash
  gazzetta-ufficiale-pp-cli rss concorsi --agent --no-cache --timeout 15s
  ```
- **`rss contratti-pubblici`** — Fetch the official Contratti Pubblici RSS feed.

  _Use this when procurement or tender monitoring needs the official Gazzetta feed._

  ```bash
  gazzetta-ufficiale-pp-cli rss contratti-pubblici --agent --no-cache --timeout 15s
  ```
- **`rss parte-seconda`** — Fetch the official Parte II - Foglio delle inserzioni RSS feed.

  _Use this when agents need the Parte II publication stream without opening the Gazzetta web UI._

  ```bash
  gazzetta-ufficiale-pp-cli rss parte-seconda --agent --no-cache --timeout 15s
  ```

## Usage

Run `gazzetta-ufficiale-pp-cli --help` for the full command reference and flag list.

## Commands

### home

Gazzetta Ufficiale public HTML pages

- **`gazzetta-ufficiale-pp-cli home`** - Fetch the public home page for reachability and scrape-based discovery

### rss

Public RSS feeds linked from the official Gazzetta Ufficiale home page

- **`gazzetta-ufficiale-pp-cli rss concorsi`** - Fetch Concorsi ed Esami RSS feed
- **`gazzetta-ufficiale-pp-cli rss contratti-pubblici`** - Fetch Contratti Pubblici RSS feed
- **`gazzetta-ufficiale-pp-cli rss corte-costituzionale`** - Fetch Corte Costituzionale RSS feed
- **`gazzetta-ufficiale-pp-cli rss parte-seconda`** - Fetch Parte II - Foglio delle inserzioni RSS feed
- **`gazzetta-ufficiale-pp-cli rss regioni`** - Fetch Regioni RSS feed
- **`gazzetta-ufficiale-pp-cli rss serie-generale`** - Fetch Serie Generale RSS feed
- **`gazzetta-ufficiale-pp-cli rss unione-europea`** - Fetch Unione Europea RSS feed


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
gazzetta-ufficiale-pp-cli home

# JSON for scripting and agents
gazzetta-ufficiale-pp-cli home --json

# Filter to specific fields
gazzetta-ufficiale-pp-cli home --json --select id,name,status

# Dry run — show the request without sending
gazzetta-ufficiale-pp-cli home --dry-run

# Agent mode — JSON + compact + no prompts in one flag
gazzetta-ufficiale-pp-cli home --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Read-only by default** - this CLI does not create, update, delete, publish, send, or mutate remote resources
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
gazzetta-ufficiale-pp-cli doctor
```

Verifies configuration and connectivity to the API.

## Configuration

Config file: `~/.config/gazzetta-ufficiale-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

## Troubleshooting
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
