---
name: pp-incentnow
description: "Printing Press CLI for Incentnow. Discovered API spec for incentnow"
author: "Yattalo"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - incentnow-pp-cli
---

# Incentnow — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `incentnow-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install incentnow --cli-only
   ```
2. Verify: `incentnow-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Discovered API spec for incentnow

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

## Discovery Signals

This CLI was generated with browser-observed traffic context.
- Capture coverage: 11 API entries from 11 total network entries
- Protocols: rest_json (75% confidence)
- Auth signals: bearer_token — headers: authorization
- Generation hints: browser_http_transport, requires_protected_client
- Candidate command ideas: create_filtered_incentives — Derived from observed POST /incentivemanager/api/public/filtered-incentives traffic.; get_id — Derived from observed GET /incentivemanager/api/company/id/{id} traffic.; list_all_ateco_codes — Derived from observed GET /incentivemanager/api/public/all-ateco-codes traffic.; list_ateco_family — Derived from observed GET /incentivemanager/api/public/ateco-family traffic.; list_customer_component_config — Derived from observed GET /incentivemanager/api/customer-component-config traffic.; list_customer_inner_text — Derived from observed GET /incentivemanager/api/public/customer-inner-text traffic.; list_filtering_params — Derived from observed GET /incentivemanager/api/public/incentive/filtering-params traffic.; list_get_notification_number — Derived from observed GET /incentivemanager/api/public/notification/get-notification-number traffic.
- Caveats: empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.; empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.; empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.; empty_payload: API-looking request returned an empty or null payload; schema confidence is weak.

## Command Reference

**incentivemanager** — Operations on filtered-incentives

- `incentnow-pp-cli incentivemanager create-filtered-incentives` — POST /incentivemanager/api/public/filtered-incentives
- `incentnow-pp-cli incentivemanager get-id` — GET /incentivemanager/api/company/id/{id}
- `incentnow-pp-cli incentivemanager list-all-ateco-codes` — GET /incentivemanager/api/public/all-ateco-codes
- `incentnow-pp-cli incentivemanager list-ateco-family` — GET /incentivemanager/api/public/ateco-family
- `incentnow-pp-cli incentivemanager list-customer-component-config` — GET /incentivemanager/api/customer-component-config
- `incentnow-pp-cli incentivemanager list-customer-inner-text` — GET /incentivemanager/api/public/customer-inner-text
- `incentnow-pp-cli incentivemanager list-filtering-params` — GET /incentivemanager/api/public/incentive/filtering-params
- `incentnow-pp-cli incentivemanager list-get-notification-number` — GET /incentivemanager/api/public/notification/get-notification-number
- `incentnow-pp-cli incentivemanager list-regions` — GET /incentivemanager/api/public/regions


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
incentnow-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Auth Setup

Run `incentnow-pp-cli auth setup` for the URL and steps to obtain a token (add `--launch` to open the URL). Then store it:

```bash
incentnow-pp-cli auth set-token YOUR_TOKEN_HERE
```

Or set `INCENTNOW_TOKEN` as an environment variable.

Run `incentnow-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  incentnow-pp-cli incentivemanager create-filtered-incentives --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success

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
incentnow-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
incentnow-pp-cli feedback --stdin < notes.txt
incentnow-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.incentnow-pp-cli/feedback.jsonl`. They are never POSTed unless `INCENTNOW_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `INCENTNOW_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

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
incentnow-pp-cli profile save briefing --json
incentnow-pp-cli --profile briefing incentivemanager create-filtered-incentives
incentnow-pp-cli profile list --json
incentnow-pp-cli profile show briefing
incentnow-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `incentnow-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add incentnow-pp-mcp -- incentnow-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which incentnow-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   incentnow-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `incentnow-pp-cli <command> --help`.
