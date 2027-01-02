# FreeAgent MCP

[![CI](https://img.shields.io/github/actions/workflow/status/ohheyrj/freeagent-mcp/ci.yaml?branch=main&label=CI&logo=githubactions&style=for-the-badge)](https://github.com/ohheyrj/freeagent-mcp/actions/workflows/ci.yaml)
[![Coverage](https://img.shields.io/codecov/c/github/ohheyrj/freeagent-mcp/main?logo=codecov&style=for-the-badge)](https://app.codecov.io/gh/ohheyrj/freeagent-mcp)
[![Latest release](https://img.shields.io/github/v/release/ohheyrj/freeagent-mcp?logo=go&style=for-the-badge)](https://github.com/ohheyrj/freeagent-mcp/releases/latest)
[![License: MIT](https://img.shields.io/github/license/ohheyrj/freeagent-mcp?style=for-the-badge)](LICENSE)

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [FreeAgent](https://www.freeagent.com/). It provides access to company and contact details, projects, tasks, notes, users, time entries, supplier bills, expenses, banking, attachments, invoices, estimates and credit notes with their PDFs, price lists, stock, capital assets, categories, journal sets, accounting reports, tax information and opt-in UK payroll. It is **read-only by default**, with payroll reads and payment status changes disabled. Each write operation has its own [opt-in permission](#environment-variables). It supports `stdio` and Streamable HTTP and uses the [FreeAgent Go SDK](https://github.com/ohheyrj/go-freeagent) directly.

## Setup

You’ll need Go 1.27.5 or later and an MCP client that supports `stdio`.

1. Register an OAuth app in the [FreeAgent Developer Dashboard](https://dev.freeagent.com) with the redirect URI `http://localhost:8080/callback`, then export `FREEAGENT_CLIENT_ID` and `FREEAGENT_CLIENT_SECRET`. If you use the sandbox, also export `FREEAGENT_BASE_URL=https://api.sandbox.freeagent.com/v2`. If you registered the app for the FreeAgent CLI with its default port, it already has this redirect URI.
2. From this repository, build the server:

   ```sh
   go build -o freeagent-mcp .
   ```

Configure your MCP client to launch the binary by its absolute path and pass it the same environment variables you used for the CLI. The server reuses the CLI’s local token cache, so run it as the same OS user and against the same FreeAgent environment. The SDK refreshes expired tokens and the server writes the new ones back to the cache. Each write goes to a temporary file that’s renamed into place, so several server instances can share one cache without reading a partial file, and a failed write leaves the existing login intact. The server doesn’t open a browser or invoke the CLI.

### Log in

`freeagent-mcp login` runs FreeAgent’s OAuth flow and saves the tokens to the same cache the server reads at startup, which is also the cache the FreeAgent CLI uses. It prints the approval URL and, where the system has a browser opener, opens it. After you approve access, FreeAgent redirects your browser to the redirect URI. The command checks the response, exchanges the code for tokens, saves them and exits. It gives up after five minutes. Run it again only if the refresh token stops working or you want to change account or API environment.

| Flag | Purpose | Default |
| --- | --- | --- |
| `--redirect-uri` | Redirect URI registered for your OAuth app. Also read from `FREEAGENT_REDIRECT_URI`. | `http://localhost:8080/callback` |
| `--listen` | Address for the temporary callback listener. | `127.0.0.1` on the redirect URI’s port |
| `--paste` | Don’t listen. Instead, paste the address your browser was redirected to, even if it shows an error page. | Off |
| `--no-browser` | Only print the approval URL. | Off |

With Docker Compose, use paste mode. It needs no published port, and the token cache is bind-mounted from your machine:

```sh
docker compose run --rm freeagent-mcp login --paste
```

To use the callback listener in a container instead, listen on all of the container’s interfaces and publish the port only on the host’s loopback address:

```sh
docker compose run --rm -p 127.0.0.1:8080:8080 freeagent-mcp login --listen 0.0.0.0:8080
```

On a remote machine, use `--paste`, or forward the callback port with `ssh -L 8080:localhost:8080` before logging in.

## Environment variables

Set these in the **server process’s environment**. With Helm, put credentials in the Secret referenced by `freeagent.existingSecret` and non-secret overrides such as tool permission flags under `extraEnv` (use quoted values, e.g. `"true"`). Restart the server after changing its environment.

| Variable | Purpose | Default or requirement |
| --- | --- | --- |
| `FREEAGENT_CLIENT_ID` | FreeAgent OAuth application ID. | Required. |
| `FREEAGENT_CLIENT_SECRET` | FreeAgent OAuth application secret. | Required. |
| `FREEAGENT_ACCESS_TOKEN` | OAuth access token. | Required only if there’s no access token in the CLI cache. |
| `FREEAGENT_REFRESH_TOKEN` | OAuth refresh token. | Required only if there’s no refresh token in the CLI cache. |
| `FREEAGENT_REDIRECT_URI` | OAuth redirect URI used by `freeagent-mcp login`. | `http://localhost:8080/callback` |
| `FREEAGENT_BASE_URL` | FreeAgent API base URL. Set to `https://api.sandbox.freeagent.com/v2` for the sandbox. | `https://api.freeagent.com/v2` |
| `MCP_HTTP_ADDR` | Listen address for Streamable HTTP at `/mcp`, e.g. `:8080`. | Unset or empty uses `stdio`; the Docker image sets `:8080`. |
| `XDG_CACHE_HOME` | On Linux, overrides the cache directory used by the SDK. The token cache lives in its `freeagent` subdirectory and must be writable for refreshes. | Linux defaults to `$HOME/.cache`; the Docker image sets `/cache`. On macOS the SDK uses `$HOME/Library/Caches` instead. |
| `FA_PAYROLL_READ` | Enables `list_payroll`, `get_payroll` and `list_payroll_profiles`, including payslips, dates of birth, home addresses and previous employment pay. | Off by default. |
| `FA_PAYROLL_SET_PAYMENT_STATUS` | Enables `set_payroll_payment_status` without granting payroll reads. | Off by default. |
| `FA_JOURNAL_SETS_CREATE` | Enables `create_journal_set`. | Off by default. |
| `FA_JOURNAL_SETS_UPDATE` | Enables `update_journal_set`, including removal of individual entries. | Off by default. |
| `FA_JOURNAL_SETS_DELETE` | Enables `delete_journal_set` for entire sets. | Off by default. |
| `FA_BILLS_CREATE` | Enables `create_bill`. | Off by default. |
| `FA_BILLS_UPDATE` | Enables `update_bill`, including removal of individual lines. | Off by default. |
| `FA_BILLS_DELETE` | Enables `delete_bill` for whole bills. | Off by default. |
| `FA_EXPENSES_CREATE` | Enables `create_expense`, including recurring expenses. | Off by default. |
| `FA_TIMESLIPS_CREATE` | Enables `create_timeslip`. | Off by default. |
| `FA_TIMESLIPS_UPDATE` | Enables `update_timeslip`. | Off by default. |
| `FA_TIMESLIPS_DELETE` | Enables `delete_timeslip`. | Off by default. |
| `FA_ATTACHMENTS_DELETE` | Enables `delete_attachment`. | Off by default. |
| `FA_BANK_TRANSACTIONS_DELETE` | Enables `delete_bank_transaction`. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATIONS_DELETE` | Enables `delete_bank_transaction_explanation`. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE` | Enables `delete_bank_transaction_explanation_attachment`. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL` | Enables `delete_all_bank_transaction_explanation_attachments`. | Off by default. |
| `FA_CATEGORIES_DELETE` | Enables `delete_category`. | Off by default. |
| `FA_CONTACTS_DELETE` | Enables `delete_contact`. | Off by default. |
| `FA_EXPENSES_DELETE` | Enables `delete_expense`. | Off by default. |
| `FA_INVOICES_DELETE` | Enables `delete_invoice`. | Off by default. |
| `FA_PROJECTS_DELETE` | Enables `delete_project`. | Off by default. |
| `FA_TASKS_DELETE` | Enables `delete_task`. | Off by default. |
| `FA_INVOICES_CREATE` | Enables `create_invoice` for drafts only. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE` | Enables `create_bank_transaction_explanation_attachment` independently of explanation creation and editing. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATIONS_CREATE` | Enables `create_bank_transaction_explanation`. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE` | Enables `approve_bank_transaction_explanation`. | Off by default. |
| `FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE` | Enables `update_bank_transaction_explanation`. | Off by default. |
| `FA_PROJECTS_CREATE` | Enables `create_project`. | Off by default. |
| `FA_PROJECTS_UPDATE` | Enables `update_project`. | Off by default. |
| `FA_TASKS_CREATE` | Enables `create_task`. | Off by default. |
| `FA_TASKS_UPDATE` | Enables `update_task`. | Off by default. |
| `FA_CONTACTS_CREATE` | Enables `create_contact`. | Off by default. |
| `FA_CONTACTS_UPDATE` | Enables `update_contact`. | Off by default. |
| `FA_CATEGORIES_CREATE` | Enables `create_category`. | Off by default. |
| `FA_CATEGORIES_UPDATE` | Enables `update_category`. | Off by default. |
| `FA_TIMESLIPS_TIMER` | Enables `start_timeslip_timer` and `stop_timeslip_timer`. | Off by default. |
| `FA_EXPENSES_UPDATE` | Enables `update_expense`. | Off by default. |
| `FA_BANK_STATEMENTS_UPLOAD` | Enables `upload_bank_statement`. | Off by default. |
| `FA_INVOICES_UPDATE` | Enables `update_invoice`. | Off by default. |
| `FA_INVOICES_DUPLICATE` | Enables `duplicate_invoice`. | Off by default. |
| `FA_INVOICES_SET_STATUS` | Enables `set_invoice_status`. | Off by default. |
| `FA_INVOICES_CONVERT_TO_CREDIT_NOTE` | Enables `convert_invoice_to_credit_note`. | Off by default. |
| `FA_CREDIT_NOTES_CREATE` | Enables `create_credit_note`. | Off by default. |
| `FA_CREDIT_NOTES_UPDATE` | Enables `update_credit_note`. | Off by default. |
| `FA_CREDIT_NOTES_SET_STATUS` | Enables `set_credit_note_status`. | Off by default. |
| `FA_CREDIT_NOTES_DELETE` | Enables `delete_credit_note`. | Off by default. |
| `FA_CREDIT_NOTE_RECONCILIATIONS_CREATE` | Enables `create_credit_note_reconciliation`. | Off by default. |
| `FA_CREDIT_NOTE_RECONCILIATIONS_UPDATE` | Enables `update_credit_note_reconciliation`. | Off by default. |
| `FA_CREDIT_NOTE_RECONCILIATIONS_DELETE` | Enables `delete_credit_note_reconciliation`. | Off by default. |
| `FA_ESTIMATES_CREATE` | Enables `create_estimate`. | Off by default. |
| `FA_ESTIMATES_UPDATE` | Enables `update_estimate`. | Off by default. |
| `FA_ESTIMATES_DUPLICATE` | Enables `duplicate_estimate`. | Off by default. |
| `FA_ESTIMATES_SET_STATUS` | Enables `set_estimate_status`. | Off by default. |
| `FA_ESTIMATES_CONVERT_TO_INVOICE` | Enables `convert_estimate_to_invoice`. | Off by default. |
| `FA_ESTIMATES_DELETE` | Enables `delete_estimate`. | Off by default. |
| `FA_ESTIMATE_ITEMS_CREATE` | Enables `create_estimate_item`. | Off by default. |
| `FA_ESTIMATE_ITEMS_UPDATE` | Enables `update_estimate_item`. | Off by default. |
| `FA_ESTIMATE_ITEMS_DELETE` | Enables `delete_estimate_item`. | Off by default. |
| `FA_PRICE_LIST_ITEMS_CREATE` | Enables `create_price_list_item`. | Off by default. |
| `FA_PRICE_LIST_ITEMS_UPDATE` | Enables `update_price_list_item`. | Off by default. |
| `FA_PRICE_LIST_ITEMS_DELETE` | Enables `delete_price_list_item`. | Off by default. |
| `FA_CAPITAL_ASSET_TYPES_CREATE` | Enables `create_capital_asset_type`. | Off by default. |
| `FA_CAPITAL_ASSET_TYPES_UPDATE` | Enables `update_capital_asset_type`. | Off by default. |
| `FA_CAPITAL_ASSET_TYPES_DELETE` | Enables `delete_capital_asset_type`. | Off by default. |
| `FA_NOTES_CREATE` | Enables `create_note`. | Off by default. |
| `FA_NOTES_UPDATE` | Enables `update_note`. | Off by default. |
| `FA_NOTES_DELETE` | Enables `delete_note`. | Off by default. |
| `FA_PROPERTIES_CREATE` | Enables `create_property`. | Off by default. |
| `FA_PROPERTIES_UPDATE` | Enables `update_property`. | Off by default. |
| `FA_PROPERTIES_DELETE` | Enables `delete_property`. | Off by default. |
| `FA_VAT_RETURNS_SET_PAYMENT_STATUS` | Enables `set_vat_return_payment_status`. | Off by default. |
| `FA_CORPORATION_TAX_SET_PAYMENT_STATUS` | Enables `set_corporation_tax_payment_status`. | Off by default. |
| `FA_SELF_ASSESSMENT_SET_PAYMENT_STATUS` | Enables `set_self_assessment_payment_status`. | Off by default. |
| `FA_MTD_INCOME_TAX_SET_PAYMENT_STATUS` | Enables `set_mtd_income_tax_payment_status`. | Off by default. |

Each permission flag works independently. Only the exact string `true` grants the permission. Unset, empty, or `false` disables it; any other value stops startup. The SDK prefers cached tokens over the corresponding environment variables.

The bundled `compose.yaml` also uses these host variables; they aren’t MCP server settings:

| Variable | Purpose |
| --- | --- |
| `FREEAGENT_UID` | User ID to run the Compose container as. |
| `FREEAGENT_GID` | Group ID to run the Compose container as. |
| `HOME` | Locates the host’s macOS token cache at `$HOME/Library/Caches/freeagent` for the Compose bind mount. |

## Tools

The server registers 93 read-only tools by default. Three additional payroll reads share one opt-in flag. The 75 write tools are off until you set their [permission flag](#environment-variables). Each has its own flag, except that one flag covers starting and stopping timers. Inputs are optional unless marked as required. Pass project IDs as strings, such as `"42"`; the numeric ID is the last part of the project URL returned by `list_projects`.

| Tool | Inputs | Behavior |
| --- | --- | --- |
| `get_company_information` | None | Returns company details and annual accounting periods under `company`. |
| `list_business_categories` | None | Lists company classifications under `business_categories`. Use `list_categories` for accounting categories. |
| `get_tax_timeline` | None | Returns upcoming filing and payment deadlines under `timeline_items`, including amounts due when available. |
| `list_projects` | `view`: `active`, `completed`, `cancelled`, or `hidden` | Uses FreeAgent’s default view if omitted. |
| `get_project` | `project_id` (required) | Returns one project under `project`, including its name. |
| `list_tasks` | `project_id` | Lists tasks across projects if no project is specified. |
| `get_task` | `task_id` (required) | Returns one task under `task`. |
| `list_users` | None | Lists FreeAgent users. |
| `get_user` | `user_id` (required) | Returns one user under `user`. |
| `get_current_user` | None | Returns the authenticated user’s name and resource URL under `user`. |
| `list_timeslips` | `project_id`, `from_date`, `to_date` | Filters time entries by project and date. |
| `get_timeslip` | `timeslip_id` (required) | Returns one time entry under `timeslip`. |
| `list_bank_accounts` | None | Lists account summaries using FreeAgent’s default view. |
| `get_bank_account` | `account_id` (required) | Returns a summary under `bank_account` using the ID from `list_bank_accounts`. Omits account numbers, sort codes and IBANs. |
| `list_bank_transactions` | `account_id` (required), `from_date`, `to_date`, `view` | Lists transactions for one account. Uses FreeAgent’s default view if omitted. |
| `get_bank_transaction` | `transaction_id` (required) | Returns one `bank_transaction` by transaction ID, not explanation ID. |
| `list_bank_transaction_explanations` | `account_id` (required) | Lists explanations for one account under `explanations`, with links to the associated transactions and categories. |
| `get_bank_transaction_explanation` | `explanation_id` (required) | Returns one explanation under `bank_transaction_explanation`. |
| `list_bank_transaction_explanation_attachments` | `explanation_id` (required) | Lists file metadata under `attachments`. Does not download files. |
| `get_attachment` | `attachment_id` (required) | Returns metadata and temporary download URLs under `attachment`. |
| `get_attachment_content` | `attachment_id` (required) | Downloads the original file (up to 20 MiB) as an embedded MCP resource. |
| `list_journal_sets` | `from_date`, `to_date`, `updated_since`, `tag` | Lists matching [journal sets](#journal-sets) under `journal_sets`. |
| `get_journal_set` | `journal_set_id` (required) | Returns a `journal_set` with its entries. |
| `get_journal_set_opening_balances` | None | Returns the opening `journal_set`, including bank and stock balances when available. |
| `list_bills` | `view`, `from_date`, `to_date`, `updated_since`, `contact_id`, `project_id`, `nested_bill_items` | Lists supplier bills under `bills`. Set `nested_bill_items` to `true` to include lines. |
| `get_bill` | `bill_id` (required) | Returns one supplier bill under `bill`. Use the numeric ID, not the supplier reference. |
| `list_expenses` | `view`, `from_date`, `to_date`, `updated_since`, `project_id` | Returns all matching pages under `expenses`. |
| `get_expense` | `expense_id` (required) | Returns one expense under `expense`, including attachment metadata when available. |
| `get_mileage_settings` | None | Returns mileage rates and engine options under `mileage_settings`. |
| `list_invoices` | `view` (optional) | Returns matching invoices under `invoices`. Defaults to `all`. |
| `get_invoice` | `invoice_id` (required) | Returns one invoice under `invoice`, including line items when available. |
| `get_invoice_pdf` | `invoice_id` (required) | Returns the invoice PDF as an embedded `application/pdf` resource. |
| `get_invoice_timeline` | None | Returns invoice events, dates and amounts under `timeline_items`. |
| `get_invoice_default_additional_text` | None | Returns the company’s default invoice text under `default_additional_text`. |
| `list_recurring_invoices` | `view`, `contact_id` | Returns `recurring_invoices`. Filter by `draft`, `active` or `inactive` and/or a numeric contact ID. |
| `get_recurring_invoice` | `recurring_invoice_id` (required) | Returns `recurring_invoice`. Use the ID from `list_recurring_invoices`, not a generated invoice ID. |
| `list_contacts` | `view` | Returns all matching pages under `contacts`. Defaults to `active`. |
| `get_contact` | `contact_id` (required) | Returns one contact under `contact`, including its organisation and person names where available. |
| `list_categories` | `include_sub_accounts` (optional boolean) | Returns admin expense, cost of sales, income, and general category groups under `categories`. |
| `get_category` | `nominal_code` (required) | Returns one `category`. Pass the nominal code as a string, e.g. `"001"` or `"285-1"`. |
| `get_balance_sheet` | `as_at_date` | Returns `balance_sheet` for the specified date or FreeAgent’s default date. |
| `get_balance_sheet_opening_balances` | None | Returns opening balances under `balance_sheet`. |
| `get_profit_and_loss` | None | Returns the current accounting year to date under `profit_and_loss_summary`. |
| `get_trial_balance_summary` | `to_date`, `from_date` (requires `to_date`) | Returns account totals under `trial_balance_summary`. Omit both dates for FreeAgent’s defaults. |
| `get_trial_balance_opening_balances` | None | Returns opening account totals under `trial_balance_summary`. |
| `list_vat_returns` | None | Lists company VAT returns under `vat_returns`, including filing status and payment or refund details. |
| `get_vat_return` | `period_ends_on` (required) | Returns one VAT return under `vat_return`, including its VAT box breakdown when available. |
| `list_corporation_tax_returns` | None | Lists company Corporation Tax returns under `corporation_tax_returns`, including filing and payment details. |
| `get_corporation_tax_return` | `period_ends_on` (required) | Returns one Corporation Tax return under `corporation_tax_return`. |
| `list_self_assessment_returns` | None | Lists the authenticated FreeAgent user’s Self Assessment returns under `self_assessment_returns`. |
| `get_self_assessment_return` | `period_ends_on` (required) | Returns one Self Assessment return for the authenticated FreeAgent user under `self_assessment_return`. |
| `list_payroll` | `year` (required) | Lists UK payroll periods and payments under `payroll`. Requires `FA_PAYROLL_READ=true`. |
| `get_payroll` | `year`, `period` (required) | Returns a single `period` including payslips. Requires `FA_PAYROLL_READ=true`. |
| `set_payroll_payment_status` | `year`, `payment_date`, `status` (required) | [Marks a payroll payment as paid or unpaid](#uk-payroll). Requires `FA_PAYROLL_SET_PAYMENT_STATUS=true`. |
| `create_journal_set` | `dated_on`, `description`, `journal_entries` (required); `tag` | Creates a balanced set. Requires `FA_JOURNAL_SETS_CREATE=true`. |
| `update_journal_set` | `journal_set_id` and at least one change | Edits fields or individual entries. Requires `FA_JOURNAL_SETS_UPDATE=true`. |
| `delete_journal_set` | `journal_set_id` (required) | Deletes a set and all its entries. Requires `FA_JOURNAL_SETS_DELETE=true`. |
| `create_bill` | `contact_id`, `reference`, `dated_on`, `due_on`, `bill_items` (required) | Creates a [supplier bill](#supplier-bills). Requires `FA_BILLS_CREATE=true`. |
| `update_bill` | `bill_id` and at least one field or item change | Updates only the supplied fields. Requires `FA_BILLS_UPDATE=true`. |
| `delete_bill` | `bill_id` (required) | Deletes the whole bill without confirmation. Requires `FA_BILLS_DELETE=true`. |
| `create_expense` | `user_id`, `category_code`, `dated_on`, `description`, `gross_value` (all required); [optional fields](#create-an-expense-opt-in) | Creates an expense and returns it under `expense`. Requires `FA_EXPENSES_CREATE=true`. |
| `create_timeslip` | `user_id`, `project_id`, `task_id`, `dated_on`, `hours` (all required); `comment` (optional) | Creates one time entry and returns it as `timeslip`. Available only when `FA_TIMESLIPS_CREATE=true`. |
| `update_timeslip` | `timeslip_id` (required); at least one of `user_id`, `project_id`, `task_id`, `dated_on`, `hours`, or `comment` | Updates only the supplied fields and returns the saved `timeslip`. Available only when `FA_TIMESLIPS_UPDATE=true`. |
| `delete_timeslip` | `timeslip_id` (required) | Deletes one time entry and returns confirmation. Available only when `FA_TIMESLIPS_DELETE=true`. |
| `create_invoice` | `contact_id`, `dated_on`, `payment_terms_in_days` and custom lines or project billing | [Creates a draft](#create-a-draft-invoice) under `invoice`. Requires `FA_INVOICES_CREATE=true`. |
| `create_bank_transaction_explanation_attachment` | `explanation_id`, `file_name`, `content_type`, `data` (required); `description` | [Uploads one file](#upload-an-explanation-attachment) and returns all attachment metadata. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE=true`. |
| `create_bank_transaction_explanation` | `transaction_id`, `category_code`, `description` (all required) | Categorizes a fully unexplained outgoing payment and returns `explanation`. Available only when `FA_BANK_TRANSACTION_EXPLANATIONS_CREATE=true`. |
| `update_bank_transaction_explanation` | `explanation_id` (required); at least one of `category_code` or `description` | Updates only the supplied fields. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE=true`. |
| `approve_bank_transaction_explanation` | `explanation_id` (required) | Approves an existing explanation by clearing its review flag. Available only when `FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE=true`. |
| `delete_attachment` | `attachment_id` (required) | Deletes an attachment by its own ID, not the parent record ID. Requires `FA_ATTACHMENTS_DELETE=true`. |
| `delete_bank_transaction` | `transaction_id` (required) | Deletes a fully unexplained bank transaction. Requires `FA_BANK_TRANSACTIONS_DELETE=true`. |
| `delete_bank_transaction_explanation` | `explanation_id` (required) | Removes the explanation, keeping the underlying transaction. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_DELETE=true`. |
| `delete_bank_transaction_explanation_attachment` | `explanation_id`, `attachment_id` (required) | Removes one named attachment, keeping the others. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE=true`. |
| `delete_all_bank_transaction_explanation_attachments` | `explanation_id` (required) | Removes every attachment from one explanation, keeping the explanation. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL=true`. |
| `delete_category` | `nominal_code` (required) | Deletes an empty, user-created category. Preserve leading zeros and subaccount suffixes. Requires `FA_CATEGORIES_DELETE=true`. |
| `delete_contact` | `contact_id` (required) | Deletes a contact. Requires `FA_CONTACTS_DELETE=true`. |
| `delete_expense` | `expense_id` (required) | Deletes an expense. Requires `FA_EXPENSES_DELETE=true`. |
| `delete_invoice` | `invoice_id` (required) | Deletes an invoice by numeric ID, not its reference. Requires `FA_INVOICES_DELETE=true`. |
| `delete_project` | `project_id` (required) | Deletes a project. Requires `FA_PROJECTS_DELETE=true`. |
| `delete_task` | `task_id` (required) | Deletes a task. Requires `FA_TASKS_DELETE=true`. |
| `list_account_locks` | None | Returns `account_locks` and, when available, the permitted `earliest_lock_date` and `latest_lock_date`. |
| `list_bank_feeds` | None | Returns `bank_feeds` and their connection status. |
| `get_bank_feed` | `bank_feed_id` (required) | Returns one `bank_feed`. |
| `list_capital_assets` | `view`, `include_history` | Returns `capital_assets`. Filter by `all`, `disposed` or `disposable`. |
| `get_capital_asset` | `capital_asset_id` (required), `include_history` | Returns one `capital_asset`. |
| `list_capital_asset_types` | None | Returns system-defined and custom `capital_asset_types`. |
| `get_capital_asset_type` | `capital_asset_type_id` (required) | Returns one `capital_asset_type`. |
| `get_cashflow` | `from_date`, `to_date` (required) | Returns historical `cashflow`. Future periods are zero. |
| `list_cis_bands` | None | Returns the company’s Construction Industry Scheme deduction bands under `cis_bands`. |
| `get_cis_settings` | None | Returns contractor and subcontractor registrations under `cis_settings`. |
| `list_email_addresses` | None | Returns verified sender `email_addresses`. |
| `list_credit_notes` | `view`, `updated_since`, `sort` | Returns `credit_notes`. |
| `get_credit_note` | `credit_note_id` (required) | Returns one `credit_note`. |
| `get_credit_note_pdf` | `credit_note_id` (required) | Returns the PDF as an embedded `application/pdf` resource. |
| `list_credit_note_reconciliations` | `from_date`, `to_date`, `updated_since` | Returns `credit_note_reconciliations`. |
| `get_credit_note_reconciliation` | `credit_note_reconciliation_id` (required) | Returns one `credit_note_reconciliation`. |
| `list_estimates` | `view`, `from_date`, `to_date`, `updated_since`, `nested_estimate_items`, `contact_id`, `project_id`, `invoice_id` | Returns `estimates`, including quotes and proposals. |
| `get_estimate` | `estimate_id` (required) | Returns one `estimate`. |
| `get_estimate_pdf` | `estimate_id` (required) | Returns the PDF as an embedded `application/pdf` resource. |
| `get_estimate_default_additional_text` | None | Returns the company’s default estimate text. |
| `list_final_accounts_reports` | None | Returns `final_accounts_reports`. |
| `get_final_accounts_report` | `period_ends_on` (required) | Returns one `final_accounts_report` by period-end date. |
| `list_hire_purchases` | None | Returns `hire_purchases`. |
| `get_hire_purchase` | `hire_purchase_id` (required) | Returns one `hire_purchase`. |
| `list_notes` | Exactly one of `contact_id` or `project_id` | Returns the contact’s or project’s `notes`. |
| `get_note` | `note_id` (required) | Returns one `note`. |
| `list_price_list_items` | `sort` | Returns `price_list_items`. |
| `get_price_list_item` | `price_list_item_id` (required) | Returns one `price_list_item`. |
| `list_properties` | None | Returns an unincorporated landlord’s `properties`. |
| `get_property` | `property_id` (required) | Returns one `property`. |
| `list_sales_tax_rates` | `country`, `date` (required) | Returns EC VAT MOSS `sales_tax_rates` for a country, not the company’s own rates. |
| `list_sales_tax_periods` | None | Returns `sales_tax_periods`. US and Universal companies only. |
| `get_sales_tax_period` | `sales_tax_period_id` (required) | Returns one `sales_tax_period`. |
| `list_stock_items` | `sort` | Returns `stock_items`. |
| `get_stock_item` | `stock_item_id` (required) | Returns one `stock_item`. |
| `list_tracking_groups` | `include_hidden`, `order_by`, `reverse` | Returns `tracking_groups` and their labels. |
| `get_tracking_group` | `tracking_group_id` (required) | Returns one `tracking_group`, including hidden labels. |
| `list_accounting_transactions` | `from_date`, `to_date`, `nominal_code` | Returns ledger entries under `accounting_transactions`, not bank transactions. Ranges are limited to 12 months or one accounting year. |
| `get_accounting_transaction` | `accounting_transaction_id` (required) | Returns one `accounting_transaction`. |
| `list_income_tax_returns` | None | Lists the authenticated user’s income tax returns. |
| `list_mtd_income_tax_returns` | None | Lists the authenticated user’s Making Tax Digital income tax returns. |
| `get_mtd_income_tax_return` | `period_ends_on` (required) | Returns one `mtd_income_tax_return` for the authenticated user. |
| `list_payroll_profiles` | `year` (required), `user_id` | Returns `payroll_profiles`, including dates of birth and home addresses. Requires `FA_PAYROLL_READ=true`. |
| `create_project` | `name`, `contact_id`, `status`, `currency`, `budget_units` (required) | Creates a project. Requires `FA_PROJECTS_CREATE=true`. |
| `update_project` | `project_id` and at least one change | Updates only the supplied fields. Requires `FA_PROJECTS_UPDATE=true`. |
| `create_task` | `project_id`, `name` (required); `status`, `is_billable`, `billing_rate`, `billing_period` | Creates a task. Requires `FA_TASKS_CREATE=true`. |
| `update_task` | `task_id` and at least one change | Updates only the supplied fields. Cannot move a task to another project. Requires `FA_TASKS_UPDATE=true`. |
| `create_contact` | `organisation_name`, or both `first_name` and `last_name` | Creates a contact. Requires `FA_CONTACTS_CREATE=true`. |
| `update_contact` | `contact_id` and at least one change | Updates only the supplied fields. Requires `FA_CONTACTS_UPDATE=true`. |
| `create_category` | `description`, `nominal_code`, `category_group` (required) | Creates an accounting category. Requires `FA_CATEGORIES_CREATE=true`. |
| `update_category` | `nominal_code` and at least one change | Updates a category that has no items. Use `new_nominal_code` to change its code. Requires `FA_CATEGORIES_UPDATE=true`. |
| `start_timeslip_timer` | `timeslip_id` (required) | Starts the timer on an existing time entry. Requires `FA_TIMESLIPS_TIMER=true`. |
| `stop_timeslip_timer` | `timeslip_id` (required) | Stops the timer on a time entry. Requires `FA_TIMESLIPS_TIMER=true`. |
| `update_expense` | `expense_id` and at least one change | Updates only the supplied fields. Cannot stop a recurrence. Requires `FA_EXPENSES_UPDATE=true`. |
| `upload_bank_statement` | `account_id`, `transactions` (required) | Imports statement rows. Send all rows for a day together, then check `list_bank_transactions`. Requires `FA_BANK_STATEMENTS_UPLOAD=true`. |
| `update_invoice` | `invoice_id` and at least one change | Updates fields or individual lines. Leaves existing email settings as they are. Requires `FA_INVOICES_UPDATE=true`. |
| `duplicate_invoice` | `invoice_id` (required) | Copies an invoice to a new draft dated today. Requires `FA_INVOICES_DUPLICATE=true`. |
| `set_invoice_status` | `invoice_id`, `status` (required) | Marks an invoice as sent, draft or cancelled. See [invoice status and email](#invoice-status-and-email). Requires `FA_INVOICES_SET_STATUS=true`. |
| `convert_invoice_to_credit_note` | `invoice_id` (required) | Converts a draft invoice with a negative total. Requires `FA_INVOICES_CONVERT_TO_CREDIT_NOTE=true`. |
| `create_credit_note` | `contact_id`, `dated_on`, `payment_terms_in_days` (required); `credit_note_items` | Creates a draft. Use negative prices to credit the customer. Requires `FA_CREDIT_NOTES_CREATE=true`. |
| `update_credit_note` | `credit_note_id` and at least one change | Updates fields or individual lines. Requires `FA_CREDIT_NOTES_UPDATE=true`. |
| `set_credit_note_status` | `credit_note_id`, `status` (required) | Marks a credit note as sent or draft without emailing it. Requires `FA_CREDIT_NOTES_SET_STATUS=true`. |
| `delete_credit_note` | `credit_note_id` (required) | Deletes a credit note. Requires `FA_CREDIT_NOTES_DELETE=true`. |
| `create_credit_note_reconciliation` | `invoice_id`, `credit_note_id`, `gross_value` (required) | Sets a credit note against an invoice. Neither can be a draft. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_CREATE=true`. |
| `update_credit_note_reconciliation` | `credit_note_reconciliation_id` and at least one change | Updates only the supplied fields. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_UPDATE=true`. |
| `delete_credit_note_reconciliation` | `credit_note_reconciliation_id` (required) | Deletes a reconciliation. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_DELETE=true`. |
| `create_estimate` | `contact_id`, `estimate_type`, `reference`, `dated_on`, `currency` (required); `estimate_items` | Creates a draft estimate, quote or proposal. Requires `FA_ESTIMATES_CREATE=true`. |
| `update_estimate` | `estimate_id` and at least one change | Updates the estimate’s fields. Lines have their own tools. Requires `FA_ESTIMATES_UPDATE=true`. |
| `duplicate_estimate` | `estimate_id` (required) | Copies an estimate. Requires `FA_ESTIMATES_DUPLICATE=true`. |
| `set_estimate_status` | `estimate_id`, `status` (required) | Marks an estimate as draft, sent, approved or rejected without emailing it. Requires `FA_ESTIMATES_SET_STATUS=true`. |
| `convert_estimate_to_invoice` | `estimate_id` (required) | Creates an invoice from an estimate. See [invoice status and email](#invoice-status-and-email). Requires `FA_ESTIMATES_CONVERT_TO_INVOICE=true`. |
| `delete_estimate` | `estimate_id` (required) | Deletes an estimate. Requires `FA_ESTIMATES_DELETE=true`. |
| `create_estimate_item` | `estimate_id`, `item_type`, `description`, `price` (required) | Adds a line. Requires `FA_ESTIMATE_ITEMS_CREATE=true`. |
| `update_estimate_item` | `estimate_item_id` and at least one change | Updates a line. Requires `FA_ESTIMATE_ITEMS_UPDATE=true`. |
| `delete_estimate_item` | `estimate_item_id` (required) | Deletes a line. Requires `FA_ESTIMATE_ITEMS_DELETE=true`. |
| `create_price_list_item` | `code`, `quantity`, `item_type`, `description`, `price` (required) | Creates a price list item. Requires `FA_PRICE_LIST_ITEMS_CREATE=true`. |
| `update_price_list_item` | `price_list_item_id` and at least one change | Updates only the supplied fields. Requires `FA_PRICE_LIST_ITEMS_UPDATE=true`. |
| `delete_price_list_item` | `price_list_item_id` (required) | Deletes a price list item. Requires `FA_PRICE_LIST_ITEMS_DELETE=true`. |
| `create_capital_asset_type` | `name` (required) | Creates a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_CREATE=true`. |
| `update_capital_asset_type` | `capital_asset_type_id`, `name` (required) | Renames a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_UPDATE=true`. |
| `delete_capital_asset_type` | `capital_asset_type_id` (required) | Deletes a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_DELETE=true`. |
| `create_note` | `note` and exactly one of `contact_id` or `project_id` (required) | Adds a note to a contact or project. Requires `FA_NOTES_CREATE=true`. |
| `update_note` | `note_id`, `note` (required) | Replaces a note’s text. Requires `FA_NOTES_UPDATE=true`. |
| `delete_note` | `note_id` (required) | Deletes a note. Requires `FA_NOTES_DELETE=true`. |
| `create_property` | `address1` (required); other address fields | Creates a property. Requires `FA_PROPERTIES_CREATE=true`. |
| `update_property` | `property_id` and at least one change | Updates only the supplied address fields. Requires `FA_PROPERTIES_UPDATE=true`. |
| `delete_property` | `property_id` (required) | Deletes a property. Requires `FA_PROPERTIES_DELETE=true`. |
| `set_vat_return_payment_status` | `period_ends_on`, `payment_date`, `status` (required) | Marks a VAT payment as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_VAT_RETURNS_SET_PAYMENT_STATUS=true`. |
| `set_corporation_tax_payment_status` | `period_ends_on`, `status` (required) | Marks a Corporation Tax return as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_CORPORATION_TAX_SET_PAYMENT_STATUS=true`. |
| `set_self_assessment_payment_status` | `period_ends_on`, `payment_date`, `status` (required) | Marks the authenticated user’s payment as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_SELF_ASSESSMENT_SET_PAYMENT_STATUS=true`. |
| `set_mtd_income_tax_payment_status` | `period_ends_on`, `payment_date`, `status` (required) | As above, for a Making Tax Digital return. Requires `FA_MTD_INCOME_TAX_SET_PAYMENT_STATUS=true`. |

Use `YYYY-MM-DD` for all dates. For `list_timeslips` and `list_bank_transactions`, you can supply either date on its own. When both are supplied, `from_date` must be on or before `to_date`.

For example, call `list_timeslips` with:

```json
{"project_id":"42","from_date":"2026-12-01","to_date":"2026-12-05"}
```

Start with a short date range: an unfiltered timeslip query can return a lot of entries.

### Read accounting reports

Use `get_company_information` to find the company’s accounting periods. For a balance sheet at the end of March, call `get_balance_sheet` with `{"as_at_date":"2026-03-31"}`.

For a trial balance covering January through March, call `get_trial_balance_summary` with:

```json
{"from_date":"2026-01-01","to_date":"2026-03-31"}
```

You can supply `to_date` alone. If you supply `from_date`, you must also supply `to_date`. The profit and loss summary takes no date filters.

### List transactions for a bank account

1. Call `list_bank_accounts` with no arguments and find the account by name. Each summary includes `id`, `name`, and `currency`, plus `bank_name`, `current_balance`, `type`, and `status` when available. The balance is a decimal string. The summary does not include account numbers, sort codes, or IBANs.
2. Pass the returned `id` as `account_id` to `list_bank_transactions`. Pass the positive numeric FreeAgent resource ID as a string, not a bank account number or a URL. For example, to find unexplained transactions over a short date range:

   ```json
   {"account_id":"42","from_date":"2026-12-01","to_date":"2026-12-05","view":"unexplained"}
   ```

   Supported views are `all`, `unexplained`, `explained`, `manual`, `imported`, and `marked_for_review`. To request the full history for an account, use `view: "all"` and omit both dates. The SDK fetches all matching pages, so a full history can produce a large response.

### Read bank transaction explanations and attachments

1. Use the `id` from `list_bank_accounts`, not the actual bank account number. Call `list_bank_transaction_explanations` with `{"account_id":"42"}`. The tool fetches all matching pages for that account and does not take date or view filters.
2. Take the numeric ID from the end of the explanation’s own `url`, not its `bank_transaction` URL. For example, for `/bank_transaction_explanations/73`, call `get_bank_transaction_explanation` with `{"explanation_id":"73"}`.
3. Call `list_bank_transaction_explanation_attachments` with `{"explanation_id":"73"}` to see metadata such as file names, content types, and sizes. The tool does not return file contents.

These banking list tools are read-only, but the results can contain private financial data. Use them only with MCP clients you trust with that data.

### Upload an explanation attachment

Enable `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE=true` and restart the server. This does not enable creating or editing explanations. Use the numeric ID of an **existing explanation**, not the bank transaction ID. Call `create_bank_transaction_explanation_attachment` with one file per request:

```json
{"explanation_id":"73","file_name":"receipt.txt","content_type":"text/plain","data":"UmVjZWlwdA==","description":"Purchase receipt"}
```

Supply the actual file contents as standard base64 without line breaks or a data URI prefix. The MCP limit is 5,000,000 decoded bytes. The server does not read local files. The `attachments` result contains metadata for all files on the explanation, not just the new one. FreeAgent accepts up to 50 attachments per explanation. If the result is uncertain, check `list_bank_transaction_explanation_attachments` before retrying to avoid duplicates.

### Download attachments and invoice PDFs

These tools are available by default. Only give trusted clients access: both the files and temporary download URLs can expose sensitive information.

- **Attachments:** Take the numeric ID from the attachment’s own `url`, not the explanation or transaction ID. For `/attachments/42`, call `get_attachment` with `{"attachment_id":"42"}` to check the filename, size in bytes, content type and URL expiry. To download the original, call `get_attachment_content` with the same input. Files larger than 20 MiB return an error rather than a partial file.
- **Invoice PDFs:** For `/invoices/73`, call `get_invoice_pdf` with `{"invoice_id":"73"}`. Use the invoice ID from `list_invoices`, not an invoice reference or attachment ID.

Both download tools return one embedded MCP resource in `content`, not a file in `structuredContent`. The resource’s `blob` contains the file bytes (base64 on the wire). The server detects the MIME type for attachments and uses `application/pdf` for invoice PDFs. The URIs `freeagent://attachments/42` and `freeagent://invoices/73/pdf` identify the embedded files; they are not separate `resources/read` endpoints. Your client needs embedded resource support to display or save the files.

### UK payroll

All three tools are disabled by default. FreeAgent requires **Tax and Limited Accounting** access. The flags apply to the whole server, not individual callers. Enable `FA_PAYROLL_READ=true` only for clients trusted with employee pay, deductions and tax codes.

Use the tax year’s **ending year** as an integer. For 2025/26, call `list_payroll` with `{"year":2026}`. Call `get_payroll` with `{"year":2026,"period":0}` for the first period and its payslips. Periods run from `0` to `11`.

`FA_PAYROLL_SET_PAYMENT_STATUS=true` allows payment status changes independently of read access. Use the payment’s `due_on` date, not the payslip date. For example, `set_payroll_payment_status` accepts:

```json
{"year":2026,"payment_date":"2025-05-22","status":"mark_as_paid"}
```

Both `mark_as_paid` and `mark_as_unpaid` change the FreeAgent record immediately without confirmation. The tool returns only `updated`, `year`, `payment_date` and `action`, not the updated payroll records.

### Journal sets

Journal sets require FreeAgent’s Tax, Accounting and Users access. Call `list_journal_sets` with `{}` for all sets or filter by `tag`, `from_date` or `to_date` (YYYY-MM-DD), or `updated_since` (RFC 3339). For `/journal_sets/7`, call `get_journal_set` with `{"journal_set_id":"7"}`. Use `get_journal_set_opening_balances` with no arguments for opening entries and balances.

Writes take effect immediately without a confirmation prompt. For example, `create_journal_set` accepts:

```json
{
  "dated_on": "2026-01-01",
  "description": "Reallocation",
  "journal_entries": [
    {"category_code": "001", "debit_value": "25.00"},
    {"category_code": "901", "debit_value": "-25.00"}
  ]
}
```

Use nominal codes from `list_categories` and signed decimal strings: positive for debits, negative for credits. The entries must sum to zero. The returned `journal_set` may contain only its URL. **Setting a tag prevents editing the set in the FreeAgent web app.** To clear it, call `update_journal_set` with `{"journal_set_id":"7","tag":""}`.

Updates leave omitted fields and entries unchanged. Within `journal_entries`, omit `journal_entry_id` to add an entry or supply the numeric ID from the entry URL to edit it. FreeAgent checks the final balance, including unchanged entries. **Update permission allows removing individual entries** with `{"journal_entry_id":"3","delete":true}` even when whole-set deletion is disabled.

### Supplier bills

Call `list_bills` with `{}` for all bills or `{"view":"overdue","nested_bill_items":true}` to see overdue bills with their lines. Other views are `all`, `open`, `open_or_overdue`, `open_or_overdue_payments`, `open_or_overdue_refunds`, `paid`, `recurring`, `hire_purchase` and `cis`. Use YYYY-MM-DD for dates and an RFC 3339 timestamp for `updated_since`. For a URL ending in `/bills/42`, call `get_bill` with `{"bill_id":"42"}`.

Bill writes are independent opt-ins and take effect immediately. For example, with `FA_BILLS_CREATE=true`, call `create_bill` with:

```json
{
  "contact_id": "7",
  "reference": "SUP-123",
  "dated_on": "2026-01-01",
  "due_on": "2026-01-31",
  "bill_items": [{"category_code":"001", "description":"Parts", "total_value":"42.00"}]
}
```

Use a supplier ID from `list_contacts` and nominal codes from the default `list_categories` result. Supply 1–40 lines with `total_value` or `total_value_ex_tax` as decimal strings. Optional fields include `project_id`, `currency`, `recurring`, `recurring_end_date` and `attachment` (base64 `data`, `file_name`, `content_type`, optional `description`; maximum 5,000,000 decoded bytes; use `application/x-pdf` for PDFs). The returned `bill` may contain only a URL.

With `FA_BILLS_UPDATE=true`, `update_bill` accepts up to 40 line changes, not a replacement list. Omitted fields stay unchanged. Add a line without an ID, or edit one with `{"bill_id":"42","bill_items":[{"bill_item_id":"3","description":"Parts and supplies"}]}`. Use the ID from the line’s URL. **Update permission allows line removal** with `{"bill_item_id":"3","delete":true}` even when `FA_BILLS_DELETE` is off. Only `delete_bill` removes the whole bill.

### Find expenses

Call `list_expenses` with `{}` for FreeAgent’s default view. The only explicit views are `recent` and `recurring`. For example:

```json
{"view":"recurring","project_id":"7","from_date":"2026-12-01","to_date":"2026-12-31"}
```

Either date can be used alone. To filter by last modification, pass an RFC 3339 timestamp such as `"updated_since":"2026-12-01T09:00:00Z"`. For an expense URL ending in `/expenses/42`, call `get_expense` with `{"expense_id":"42"}`. If the result includes an attachment, use its own ID to download it.

### Create a draft invoice

Enable `FA_INVOICES_CREATE=true` and restart the server. `create_invoice` immediately saves a draft; it does not send it, and disables new invoice, reminder and thank-you emails for that draft. There is no dry run. Review the draft in FreeAgent before sending it.

```json
{
  "contact_id": "42",
  "dated_on": "2026-01-01",
  "payment_terms_in_days": 30,
  "invoice_items": [
    {"item_type":"Services", "description":"Design", "quantity":"2", "price":"125.00", "sales_tax_rate":"20"}
  ]
}
```

Use a numeric ID from `list_contacts`. Set `payment_terms_in_days` to `0` for payment on receipt. Supply decimal amounts as strings. Non-comment lines default to quantity `1`. A line needs a description and a price unless it is a comment or uses a time-based rate. Stock lines require `stock_item_id`. Optional `category_code` values come from the default `list_categories` results.

For project billing, supply `project_id` and one or more grouping options instead of or alongside custom lines. For example, `"include_timeslips":"billed_grouped_by_timeslip_task"` groups time by task. `include_expenses` can include billable expenses, bills and bank entries; `include_estimates` includes open or approved estimates. See the tool input schema for grouping values, tax, discount, payment and display options.

The returned `invoice` may contain only a URL. If the outcome is unclear, check `list_invoices` with `{"view":"draft"}` before retrying.

### Invoice status and email

No tool sends an email directly, but FreeAgent can send automatic emails for invoices that have them enabled:

- `set_invoice_status` accepts `mark_as_sent`, `mark_as_draft` and `mark_as_cancelled`. It refuses `mark_as_sent` if new-invoice, reminder or thank-you emails are enabled on the invoice. Turn them off in FreeAgent first. Scheduling is not supported. Cancelling writes off a sent, overdue invoice.
- `update_invoice` never changes email settings. If automatic emails are already enabled, they stay enabled and may use the new details, such as a changed due date.
- `convert_estimate_to_invoice` and `duplicate_invoice` cannot control the new invoice’s email settings. Check them in FreeAgent before issuing the invoice.

Some creations return only the new record’s `url`. If a create, duplicate or conversion call fails, check FreeAgent before retrying, because the record may already exist.

### List invoices

`list_invoices` is read-only and available by default. To find overdue invoices, call it with:

```json
{"view":"overdue"}
```

Other views include `open`, `draft`, `paid`, and `last_3_months`. Omit `view` to list all invoices. The SDK fetches all matching pages, so use a narrower view if your invoice history is large.

### Get invoice details

`get_invoice` is read-only and available by default. Find the invoice with `list_invoices`, then pass the numeric ID from the end of its `url` as a string. For example, if the URL ends in `/invoices/42`, pass `"42"`, not the invoice reference:

```json
{"invoice_id":"42"}
```

If `invoice_items` is `null` in the list response, that doesn’t mean the invoice has no line items. Use `get_invoice` to retrieve them when available. Monetary values such as `total_value` and line-item `price` are decimal strings.

### Find a contact

Call `list_contacts` with `{"view":"clients"}` to list clients or `{"view":"all"}` to include hidden contacts. Other views are `active` (the default), `suppliers`, `active_projects`, `completed_projects`, `open_clients`, `open_suppliers`, and `hidden`. For a contact whose `url` ends in `/contacts/42`, call `get_contact` with `{"contact_id":"42"}`.

### Resolve an invoice’s customer and project

`get_invoice` returns `contact` and `project` as FreeAgent resource URLs, not display names. Both lookup tools are read-only and available by default. Pass the numeric ID from the end of each URL as a string, not the full URL:

| Field in `invoice` | Example URL ending | Tool and arguments | Where to find the name |
| --- | --- | --- | --- |
| `contact` | `/contacts/42` | `get_contact` with `{"contact_id":"42"}` | `contact.organisation_name`, or `contact.first_name` and `contact.last_name` when there’s no organisation name. |
| `project` | `/projects/73` | `get_project` with `{"project_id":"73"}` | `project.name`. |

If the invoice has no project URL, skip the project lookup.

### List accounting categories

`list_categories` is read-only and available by default. Omit `include_sub_accounts` or set it to `false` to use FreeAgent’s default list. To replace parent accounts with their subaccounts where available, pass:

```json
{"include_sub_accounts":true}
```

### Read tax returns

All six tax return tools are read-only and available by default. Call the corresponding `list_*_returns` tool first, then pass a returned `period_ends_on` value to the matching `get_*_return` tool in `YYYY-MM-DD` format:

```json
{"period_ends_on": "2024-04-05"}
```

VAT and Corporation Tax apply to the connected company. Self Assessment applies to the user authenticated by the server’s FreeAgent credentials, not the MCP caller. These tools can expose sensitive financial data; only share the server with clients and callers you trust with that data.

### Create an expense (opt-in)

Set `FA_EXPENSES_CREATE=true` and restart the server. `create_expense` writes immediately, without a preview or confirmation prompt. Use the claimant’s numeric ID from `list_users` and a `nominal_code` from the default `list_categories` result. Keep both as strings to preserve leading zeros.

```json
{
  "user_id": "42",
  "category_code": "001",
  "dated_on": "2026-12-01",
  "description": "Train ticket",
  "gross_value": "-25.00"
}
```

Use a **negative** decimal string for a payment to the claimant and a **positive** one for a refund from the claimant. Optional fields include `currency`, `project_id` and `receipt_reference`.

- **Recurring expenses:** Omit `recurring` for a one-off expense. Otherwise use `Weekly`, `Two Weekly`, `Four Weekly`, `Two Monthly`, `Quarterly`, `Biannually`, `Annually` or `2-Yearly`. You can also set `next_recurs_on` and `recurring_end_date` in `YYYY-MM-DD` format. The next occurrence cannot be after the end date.
- **Receipts:** Supply an `attachment` object with `file_name`, `content_type`, base64-encoded `data` and an optional `description`. The decoded file must be at most 5,000,000 bytes. The SDK accepts `image/png`, `image/x-png`, `image/jpeg`, `image/jpg`, `image/gif` and `application/x-pdf`.

### Create a timeslip (opt-in)

Set `FA_TIMESLIPS_CREATE=true` in the **server process’s environment** and restart it to register `create_timeslip`. Unset, empty, or `false` keeps the tool unavailable. Any other value stops startup with a configuration error. Leave all write flags unset or `false` to keep the deployment read-only. These flags control which tools the server exposes; they do not authenticate callers or change the permissions of the FreeAgent token.

Use `list_users`, `list_projects`, and `list_tasks` to find the IDs. Pass each ID as a positive numeric string, supply an explicit `dated_on` in `YYYY-MM-DD` format, and pass `hours` as a positive decimal string such as `"1.5"`.

For a first smoke test, use the FreeAgent sandbox and replace the example IDs with real sandbox resource IDs:

```json
{
  "user_id": "1",
  "project_id": "2",
  "task_id": "3",
  "dated_on": "2026-02-28",
  "hours": "1.5",
  "comment": "Sandbox smoke test"
}
```

The call saves a real entry in whichever FreeAgent environment the server is configured to use. Verify the sandbox entry with `list_timeslips` using the same project ID and date.

### Update a timeslip (opt-in)

Set `FA_TIMESLIPS_UPDATE=true` in the server process’s environment and restart it to register `update_timeslip`. It uses the same flag rules as creation, but can be enabled independently. With Helm, put `FA_TIMESLIPS_UPDATE: "true"` under `extraEnv` only in deployments where you want edits enabled.

Find the entry with `list_timeslips` and pass the numeric ID from the end of its `url` as a string. For example, to change only the hours on a sandbox entry:

```json
{"timeslip_id":"42","hours":"2.5"}
```

Omitted fields stay unchanged. If supplied, `dated_on` must be in `YYYY-MM-DD` format and `hours` must be a positive decimal string. To clear an existing comment, explicitly pass `"comment": ""`. This tool edits a real entry in the configured FreeAgent environment; use the sandbox for a smoke test.

### Delete records (opt-in)

**Deletion is immediate.** The server does not ask for confirmation. Enable only the specific flags you need, restart the server, and verify the target with the corresponding read tool. Pass IDs as positive numeric strings. For `delete_category`, use a nominal code such as `"001-2"` instead. Successful calls return `deleted: true` and the supplied identifiers. FreeAgent can reject deletion based on access or record state.

For bank records, choose the narrowest operation:

- `delete_bank_transaction` removes the transaction itself and requires a fully unexplained transaction. `delete_bank_transaction_explanation` removes only an explanation.
- To remove one file, check `list_bank_transaction_explanation_attachments`, then call `delete_bank_transaction_explanation_attachment` with both IDs, e.g. `{"explanation_id":"42","attachment_id":"73"}`. Omitting the attachment ID is an error.
- `delete_all_bank_transaction_explanation_attachments` deletes **every file** on that explanation. It requires its own `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL=true` flag. Enabling the single-file tool does not enable bulk removal.
- `delete_attachment` targets an attachment directly, without specifying its parent. Treat this as a separate, broader permission.

User and bank account deletion are intentionally unavailable. There is no global delete flag. See [excluded operations](COVERAGE.md#excluded-operations).

### Delete a timeslip (opt-in)

Set `FA_TIMESLIPS_DELETE=true` in the server process’s environment and restart it to register `delete_timeslip`. With Helm, set `FA_TIMESLIPS_DELETE: "true"` under `extraEnv` only in deployments where you want deletion enabled. This flag is independent of the create and update flags.

Find the entry with `list_timeslips` and pass the numeric ID from the end of its `url` as a string:

```json
{"timeslip_id":"42"}
```

The server does not ask for confirmation before deleting the entry in the configured FreeAgent environment. Double-check the ID before calling the tool and use a disposable sandbox entry for testing. After FreeAgent accepts the deletion, the tool returns `{"deleted":true,"timeslip_id":"42"}`.

### Categorize a bank transaction (opt-in)

Set `FA_BANK_TRANSACTION_EXPLANATIONS_CREATE=true` in the server process’s environment and restart it. Unset, empty, or `false` keeps the tool unavailable; any other value stops startup. With Helm, set `FA_BANK_TRANSACTION_EXPLANATIONS_CREATE: "true"` under `extraEnv` only where you want this write enabled.

Take `transaction_id` from the end of a transaction’s `url` in `list_bank_transactions`, not from an explanation URL. Use a category’s `nominal_code` from the default `list_categories` result. Pass the code as a string to preserve leading zeros and supply a nonblank description:

```json
{"transaction_id":"99","category_code":"001","description":"Office supplies"}
```

The server looks up the date and signed amount in FreeAgent and rejects payments that are not outgoing and fully unexplained. The tool writes immediately: it does not prompt for confirmation or offer a dry run. Use the sandbox for a smoke test.

### Update a bank transaction explanation (opt-in)

Set `FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE=true` and restart the server. Creation and approval can stay disabled. Check the existing explanation with `get_bank_transaction_explanation`, then call `update_bank_transaction_explanation` with the same explanation ID and the fields to change:

```json
{"explanation_id":"73","category_code":"001","description":"Office supplies"}
```

Use a `nominal_code` from `list_categories` as a string, including any leading zeros. Omit a field to leave it unchanged. To clear just the description, send `{"explanation_id":"73","description":""}`. The tool writes immediately and returns `{"updated":true,"explanation_id":"73"}` on success. It does not request approval or change the transaction amount.

### Approve a guessed bank transaction explanation (opt-in)

Set `FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE=true` and restart the server. You don’t need to enable explanation creation.

1. Find the transaction with `list_bank_transactions` using `view: "marked_for_review"` for its account. Check the guessed explanation’s category and amount before approving. Use the explanations included on the transaction when available, or call `list_bank_transaction_explanations` for the same account and match the explanation’s `bank_transaction` URL to the transaction’s `url`.
2. Take the numeric ID from the end of the explanation’s **own** `url`, not the bank transaction ID. For example, if the explanation URL ends in `/bank_transaction_explanations/73`, call `approve_bank_transaction_explanation` with:

   ```json
   {"explanation_id":"73"}
   ```

The tool clears `marked_for_review` on that explanation without sending changes to its category or amount. It writes immediately, with no confirmation prompt or dry run. A successful call returns `{"approved":true,"explanation_id":"73"}`. If the guess is wrong, correct it with `update_bank_transaction_explanation` or in FreeAgent before approving it.

## CLI coverage

See [COVERAGE.md](COVERAGE.md) for the command-by-command comparison, including MCP-only tools and differences in filters and write operations.

## Try it with MCP Inspector

With Node.js and `npx` installed, run this from the repository root in a terminal where the FreeAgent credentials are exported:

```sh
npx @modelcontextprotocol/inspector \
  -e "FREEAGENT_CLIENT_ID=$FREEAGENT_CLIENT_ID" \
  -e "FREEAGENT_CLIENT_SECRET=$FREEAGENT_CLIENT_SECRET" \
  go run .
```

If you use the sandbox, add `-e "FREEAGENT_BASE_URL=$FREEAGENT_BASE_URL"` before `go run .`. To test writes, forward only the [write flags](#environment-variables) you want to enable, for example `-e FA_TIMESLIPS_CREATE=true`. Open the Inspector URL, connect, then list the tools and call `list_projects` with no arguments to check the connection.

Inspector’s `-e` flags explicitly forward variables to the server. The expanded secret can be visible in process arguments, so use this command only for local testing on a trusted machine. Don’t commit credentials or tokens.

If `go run .` waits quietly when run directly, that’s expected: the server is waiting for MCP messages on stdin.

## Development checks

With [mise](https://mise.jdx.dev/) and the Go version from `go.mod` installed, run:

```sh
mise install
mise exec -- hk install
mise exec -- hk check
```

`hk install` enables the local Git hooks. They format staged Go files, lint workflow files, and check conventional commit messages. Before a push, the hooks check module tidiness, run `go vet`, and run Staticcheck.

CI keeps the HTML coverage artifact and uploads coverage and JUnit test results to Codecov. Set `CODECOV_TOKEN` as an Actions repository secret for authenticated uploads. Never put the token in the workflow file.

## Tests

```sh
go test ./...
```

`internal/tools/server_test.go` checks tool discovery and opt-in permissions. The tax return tests exercise all six tools through the MCP server, including period-end validation and Self Assessment’s authenticated-user lookup. The timeslip tests verify validation and the requests sent by create, update, and delete. These tests use a fake FreeAgent backend and do not need credentials.

To measure coverage across packages, including tool handlers exercised through the server, run `go test -coverpkg=./... -coverprofile=coverage.out ./...` followed by `go tool cover -func=coverage.out`.
