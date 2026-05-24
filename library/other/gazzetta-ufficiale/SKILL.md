---
name: pp-gazzetta-ufficiale
description: "Printing Press CLI for Gazzetta Ufficiale. Fetch public Gazzetta Ufficiale feeds/pages for Italian regulatory monitoring and downstream Alterego..."
author: "Yattalo"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - gazzetta-ufficiale-pp-cli
    install:
      - kind: go
        bins: [gazzetta-ufficiale-pp-cli]
        module: github.com/mvanhorn/printing-press-library/library/regulatory-intelligence/gazzetta-ufficiale/cmd/gazzetta-ufficiale-pp-cli
---

# Gazzetta Ufficiale — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `gazzetta-ufficiale-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install gazzetta-ufficiale --cli-only
   ```
2. Verify: `gazzetta-ufficiale-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails (no Node, offline, etc.), fall back to a direct Go install (requires Go 1.26.3 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/regulatory-intelligence/gazzetta-ufficiale/cmd/gazzetta-ufficiale-pp-cli@latest
```

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Fetch public Gazzetta Ufficiale feeds/pages for Italian regulatory monitoring and downstream Alterego regulatory-watch workflows.

## When Not to Use This CLI

Do not activate this CLI for requests that require creating, updating, deleting, publishing, commenting, upvoting, inviting, ordering, sending messages, booking, purchasing, or changing remote state. This printed CLI exposes read-only commands for inspection, export, sync, and analysis.

## Unique Capabilities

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

## Command Reference

**home** — Gazzetta Ufficiale public HTML pages

- `gazzetta-ufficiale-pp-cli home` — Fetch the public home page for reachability and scrape-based discovery

**rss** — Public RSS feeds linked from the official Gazzetta Ufficiale home page

- `gazzetta-ufficiale-pp-cli rss concorsi` — Fetch Concorsi ed Esami RSS feed
- `gazzetta-ufficiale-pp-cli rss contratti-pubblici` — Fetch Contratti Pubblici RSS feed
- `gazzetta-ufficiale-pp-cli rss corte-costituzionale` — Fetch Corte Costituzionale RSS feed
- `gazzetta-ufficiale-pp-cli rss parte-seconda` — Fetch Parte II - Foglio delle inserzioni RSS feed
- `gazzetta-ufficiale-pp-cli rss regioni` — Fetch Regioni RSS feed
- `gazzetta-ufficiale-pp-cli rss serie-generale` — Fetch Serie Generale RSS feed
- `gazzetta-ufficiale-pp-cli rss unione-europea` — Fetch Unione Europea RSS feed


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
gazzetta-ufficiale-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Hand-written Extensions

These commands are declared by the spec author and require separate hand-written wiring; the generator does not emit Cobra registration for them. They are listed here for discoverability and are intentionally outside `## Command Reference` so the verify-skill unknown-command check does not treat them as generator-owned paths.

- `gazzetta-ufficiale-pp-cli today` — Summarize today/recent Gazzetta items from the synced feed
- `gazzetta-ufficiale-pp-cli search <query>` — Search locally synced Gazzetta feed/page snapshots
- `gazzetta-ufficiale-pp-cli sync` — Sync public Gazzetta feeds/pages into the local store

## Auth Setup

No authentication required.

Run `gazzetta-ufficiale-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  gazzetta-ufficiale-pp-cli home --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Read-only** — do not use this CLI for create, update, delete, publish, comment, upvote, invite, order, send, or other mutating requests

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
gazzetta-ufficiale-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
gazzetta-ufficiale-pp-cli feedback --stdin < notes.txt
gazzetta-ufficiale-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.gazzetta-ufficiale-pp-cli/feedback.jsonl`. They are never POSTed unless `GAZZETTA_UFFICIALE_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `GAZZETTA_UFFICIALE_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
gazzetta-ufficiale-pp-cli profile save briefing --json
gazzetta-ufficiale-pp-cli --profile briefing home
gazzetta-ufficiale-pp-cli profile list --json
gazzetta-ufficiale-pp-cli profile show briefing
gazzetta-ufficiale-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `gazzetta-ufficiale-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

1. Install the MCP server:
   ```bash
   go install github.com/mvanhorn/printing-press-library/library/regulatory-intelligence/gazzetta-ufficiale/cmd/gazzetta-ufficiale-pp-mcp@latest
   ```
2. Register with Claude Code:
   ```bash
   claude mcp add gazzetta-ufficiale-pp-mcp -- gazzetta-ufficiale-pp-mcp
   ```
3. Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which gazzetta-ufficiale-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   gazzetta-ufficiale-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `gazzetta-ufficiale-pp-cli <command> --help`.
