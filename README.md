# FreeAgent MCP

A local, read-only [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [FreeAgent](https://www.freeagent.com/). It lets an MCP client list projects, tasks, users, time entries, bank accounts, and bank transactions. It runs over `stdio` and uses the [FreeAgent Go SDK](https://github.com/ohheyrj/freeagent) directly.

## Setup

You’ll need Go 1.27.4 or later, the FreeAgent CLI for the initial login, and an MCP client that supports `stdio`.

1. Follow the [FreeAgent CLI setup instructions](https://github.com/ohheyrj/freeagent#one-time-setup) to register an OAuth app and export `FREEAGENT_CLIENT_ID` and `FREEAGENT_CLIENT_SECRET`. If you use the sandbox, also export `FREEAGENT_BASE_URL=https://api.sandbox.freeagent.com/v2`.
2. Run `freeagent auth login` to authorize the app in your browser.
3. From this repository, build the server:

   ```sh
   go build -o freeagent-mcp .
   ```

Configure your MCP client to launch the binary by its absolute path and pass it the same environment variables you used for the CLI. The server reuses the CLI’s local token cache, so run it as the same OS user and against the same FreeAgent environment. The SDK handles token refresh; the server doesn’t open a browser or invoke the CLI.

## Tools

All inputs below are optional except `account_id` for `list_bank_transactions`. Pass project IDs as strings, such as `"42"`; the numeric ID is the last part of the project URL returned by `list_projects`.

| Tool | Inputs | Behavior |
| --- | --- | --- |
| `list_projects` | `view`: `active`, `completed`, `cancelled`, or `hidden` | Uses FreeAgent’s default view if omitted. |
| `list_tasks` | `project_id` | Lists tasks across projects if no project is specified. |
| `list_users` | None | Lists FreeAgent users. |
| `list_timeslips` | `project_id`, `from_date`, `to_date` | Filters time entries by project and date. |
| `list_bank_accounts` | None | Lists account summaries using FreeAgent’s default view. |
| `list_bank_transactions` | `account_id` (required), `from_date`, `to_date`, `view` | Lists transactions for one account. Uses FreeAgent’s default view if omitted. |

Both date-filtered tools accept dates in `YYYY-MM-DD` format. You can supply either date on its own. When both are supplied, `from_date` must be on or before `to_date`.

For example, call `list_timeslips` with:

```json
{"project_id":"42","from_date":"2026-12-01","to_date":"2026-12-05"}
```

Start with a short date range: an unfiltered timeslip query can return a lot of entries.

### List transactions for a bank account

1. Call `list_bank_accounts` with no arguments and find the account by name. Each summary includes `id`, `name`, and `currency`, plus `bank_name`, `current_balance`, `type`, and `status` when available. The balance is a decimal string. The summary does not include account numbers, sort codes, or IBANs.
2. Pass the returned `id` as `account_id` to `list_bank_transactions`. This is a FreeAgent resource ID, not a bank account number. For example, to find unexplained transactions over a short date range:

   ```json
   {"account_id":"42","from_date":"2026-12-01","to_date":"2026-12-05","view":"unexplained"}
   ```

   Supported views are `all`, `unexplained`, `explained`, `manual`, `imported`, and `marked_for_review`. To request the full history for an account, use `view: "all"` and omit both dates. The SDK fetches all matching pages, so a full history can produce a large response.

These tools are read-only, but the results can contain private financial data. Use them only with MCP clients you trust with that data.

## Try it with MCP Inspector

With Node.js and `npx` installed, run this from the repository root in a terminal where the FreeAgent credentials are exported:

```sh
npx @modelcontextprotocol/inspector \
  -e "FREEAGENT_CLIENT_ID=$FREEAGENT_CLIENT_ID" \
  -e "FREEAGENT_CLIENT_SECRET=$FREEAGENT_CLIENT_SECRET" \
  go run .
```

If you use the sandbox, add `-e "FREEAGENT_BASE_URL=$FREEAGENT_BASE_URL"` before `go run .`. Open the Inspector URL, connect, then list the tools and call `list_projects` with no arguments.

Inspector’s `-e` flags explicitly forward variables to the server. The expanded secret can be visible in process arguments, so use this command only for local testing on a trusted machine. Don’t commit credentials or tokens.

If `go run .` waits quietly when run directly, that’s expected: the server is waiting for MCP messages on stdin.

## Tests

```sh
go test ./...
```

The shared date-validation tests run without FreeAgent credentials or network access.
