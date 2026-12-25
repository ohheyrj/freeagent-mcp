# FreeAgent MCP coverage

The server exposes **51 read-only tools** by default. **2 payroll read tools** share one opt-in flag, and **27 write tools** have independent [opt-in flags](README.md#environment-variables). See the [tool reference](README.md#tools) for inputs and examples.

## CLI comparison

This table compares the [FreeAgent CLI at `v0.11.0`](https://github.com/ohheyrj/go-freeagent/tree/v0.11.0) with the tools exposed by this MCP server. A match indicates the same operation. Flags and output fields can differ. A dash indicates there is no standalone equivalent.

| CLI command | MCP tool | Coverage |
| --- | --- | --- |
| — | `get_company_information` | Returns company details and annual accounting periods under `company`. |
| — | `list_business_categories` | Lists company classifications under `business_categories`. Use `list_categories` for accounting categories. |
| — | `get_tax_timeline` | Returns upcoming filing and payment deadlines under `timeline_items`, including amounts due when available. |
| `freeagent projects list` | `list_projects` | Lists projects with the optional status view. |
| — | `get_project` | Fetches a project by numeric ID. No equivalent CLI command. |
| `freeagent tasks list` | `list_tasks` | Lists tasks with an optional project filter. |
| — | `get_task` | Returns one task under `task`. |
| `freeagent users list` | `list_users` | Lists users. |
| — | `get_user` | Returns one user under `user`. |
| — | `get_current_user` | Returns the authenticated user’s name and resource URL under `user`. |
| `freeagent timeslips list` | `list_timeslips` | Supports project and date filters, but not the CLI’s user, task, or view filters. |
| — | `get_timeslip` | Returns one time entry under `timeslip`. |
| `freeagent timeslips add` | `create_timeslip` | Requires `FA_TIMESLIPS_CREATE=true` and an explicit date; unlike the CLI, it does not default to today. |
| `freeagent timeslips update` | `update_timeslip` | Requires `FA_TIMESLIPS_UPDATE=true`. Changes only the supplied fields. |
| `freeagent timeslips delete` | `delete_timeslip` | Requires `FA_TIMESLIPS_DELETE=true`. Unlike the CLI, the MCP server does not prompt for confirmation. |
| `freeagent bank-accounts list` | `list_bank_accounts` | Returns account summaries using FreeAgent’s default view; no CLI-style `--view` or `--all` option. |
| — | `get_bank_account` | Returns a summary under `bank_account` using the ID from `list_bank_accounts`. Omits account numbers, sort codes and IBANs. |
| `freeagent bank-accounts transactions` | `list_bank_transactions` | Supports account, date, and view filters; does not perform the CLI’s separate attachment lookup. |
| — | `get_bank_transaction` | Returns one `bank_transaction` by transaction ID, not explanation ID. |
| `freeagent bank-accounts explanations` | `list_bank_transaction_explanations` | Lists explanations for one bank account. |
| — | `get_bank_transaction_explanation` | Fetches one explanation by its numeric explanation ID, not the bank transaction ID. |
| `freeagent bank-accounts explanation-attachments` | `list_bank_transaction_explanation_attachments` | Lists attachment metadata for one explanation without downloading files. |
| — | `create_bank_transaction_explanation_attachment` | Uploads one file and returns all attachment metadata. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE=true`. |
| — | `get_attachment` | Fetches metadata and temporary download URLs by attachment ID. |
| — | `get_attachment_content` | Downloads the original file (up to 20 MiB) as an embedded MCP resource with a detected MIME type. |
| `freeagent bank-accounts explain` | `create_bank_transaction_explanation` | Categorizes a fully unexplained outgoing payment. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_CREATE=true`; no dry run. |
| — | `update_bank_transaction_explanation` | Changes the category, description, or both. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE=true`. |
| — | `approve_bank_transaction_explanation` | Clears the review flag on an existing explanation. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE=true`. |
| `freeagent categories list` | `list_categories` | Supports including subaccounts. Returns all four groups without the CLI’s group filter. |
| — | `get_category` | Returns one `category`. Pass the nominal code as a string, e.g. `"001"` or `"285-1"`. |
| — | `list_payroll` | Lists UK tax-year periods and payments. Requires `FA_PAYROLL_READ=true`. |
| — | `get_payroll` | Retrieves one period and its payslips. Requires `FA_PAYROLL_READ=true`. |
| — | `set_payroll_payment_status` | Marks a payment paid or unpaid and returns confirmation only. Requires `FA_PAYROLL_SET_PAYMENT_STATUS=true`. |
| — | `list_journal_sets` | Lists journal sets by date range, update timestamp or tag. |
| — | `get_journal_set` | Retrieves a journal set and its entries by numeric ID. |
| — | `get_journal_set_opening_balances` | Retrieves opening entries, bank balances and stock balances. |
| — | `create_journal_set` | Creates a balanced journal set. Requires `FA_JOURNAL_SETS_CREATE=true`. |
| — | `update_journal_set` | Changes fields or adds, edits and removes entries. Requires `FA_JOURNAL_SETS_UPDATE=true`. |
| — | `delete_journal_set` | Deletes the set and its entries. Requires `FA_JOURNAL_SETS_DELETE=true`. |
| — | `list_bills` | Lists supplier bills with optional filters and nested items. |
| — | `get_bill` | Looks up a bill by numeric ID. |
| — | `create_bill` | Creates a bill with 1–40 lines. Requires `FA_BILLS_CREATE=true`. |
| — | `update_bill` | Changes bill fields or adds, edits and removes lines. Requires `FA_BILLS_UPDATE=true`. |
| — | `delete_bill` | Deletes a whole bill. Requires `FA_BILLS_DELETE=true`. |
| — | `list_expenses` | Lists expenses by view, date range, update timestamp and project. |
| — | `get_expense` | Retrieves an expense by numeric ID, including available attachment metadata. |
| — | `get_mileage_settings` | Returns mileage rates and engine options under `mileage_settings`. |
| — | `create_expense` | Creates a one-off or recurring expense with an optional receipt. Requires `FA_EXPENSES_CREATE=true`. |
| `freeagent invoices list` | `list_invoices` | Supports the same optional `view` filter. |
| — | `get_invoice` | Fetches invoice details by numeric ID. No equivalent CLI command. |
| — | `get_invoice_pdf` | Returns an embedded `application/pdf` resource by invoice ID. |
| — | `get_invoice_timeline` | Returns invoice events, dates and amounts under `timeline_items`. |
| — | `get_invoice_default_additional_text` | Returns the company’s default invoice text under `default_additional_text`. |
| — | `list_recurring_invoices` | Returns `recurring_invoices`. Filter by `draft`, `active` or `inactive` and/or a numeric contact ID. |
| — | `get_recurring_invoice` | Returns `recurring_invoice`. Use the ID from `list_recurring_invoices`, not a generated invoice ID. |
| — | `list_contacts` | Returns all matching pages under `contacts`. Defaults to `active`. |
| — | `get_contact` | Fetches a contact by numeric ID. No equivalent CLI command. |
| `freeagent invoices create` (alias `invoices add`) | `create_invoice` | Creates a draft without sending emails. No dry run. Requires `FA_INVOICES_CREATE=true`. |
| — | `get_balance_sheet` | Returns `balance_sheet` for the specified date or FreeAgent’s default date. |
| — | `get_balance_sheet_opening_balances` | Returns opening balances under `balance_sheet`. |
| — | `get_profit_and_loss` | Returns the current accounting year to date under `profit_and_loss_summary`. |
| — | `get_trial_balance_summary` | Returns account totals under `trial_balance_summary`. Omit both dates for FreeAgent’s defaults. |
| — | `get_trial_balance_opening_balances` | Returns opening account totals under `trial_balance_summary`. |
| `freeagent vat-returns list` | `list_vat_returns` | Lists company VAT returns. |
| `freeagent vat-returns get` | `get_vat_return` | Fetches a return by period-end date, including the VAT box breakdown when available. |
| `freeagent corporation-tax-returns list` | `list_corporation_tax_returns` | Lists company Corporation Tax returns. |
| `freeagent corporation-tax-returns get` | `get_corporation_tax_return` | Fetches a return by period-end date. |
| `freeagent self-assessment-returns list` | `list_self_assessment_returns` | Lists returns for the authenticated FreeAgent user. |
| `freeagent self-assessment-returns get` | `get_self_assessment_return` | Fetches a return for the authenticated FreeAgent user by period-end date. |
| — | `delete_attachment` | Deletes an attachment by its own ID, not the parent record ID. Requires `FA_ATTACHMENTS_DELETE=true`. |
| — | `delete_bank_transaction` | Deletes a fully unexplained bank transaction. Requires `FA_BANK_TRANSACTIONS_DELETE=true`. |
| — | `delete_bank_transaction_explanation` | Removes the explanation, keeping the underlying transaction. Requires `FA_BANK_TRANSACTION_EXPLANATIONS_DELETE=true`. |
| — | `delete_bank_transaction_explanation_attachment` | Removes one named attachment, keeping the others. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE=true`. |
| — | `delete_all_bank_transaction_explanation_attachments` | Removes every attachment from one explanation, keeping the explanation. Requires `FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL=true`. |
| — | `delete_category` | Deletes an empty, user-created category. Preserve leading zeros and subaccount suffixes. Requires `FA_CATEGORIES_DELETE=true`. |
| — | `delete_contact` | Deletes a contact. Requires `FA_CONTACTS_DELETE=true`. |
| — | `delete_expense` | Deletes an expense. Requires `FA_EXPENSES_DELETE=true`. |
| — | `delete_invoice` | Deletes an invoice by numeric ID, not its reference. Requires `FA_INVOICES_DELETE=true`. |
| — | `delete_project` | Deletes a project. Requires `FA_PROJECTS_DELETE=true`. |
| — | `delete_task` | Deletes a task. Requires `FA_TASKS_DELETE=true`. |
| `freeagent auth login` | — | Not an MCP tool. Run `freeagent-mcp login`, or reuse tokens the CLI cached. |

## SDK coverage

MCP tools expose at least one operation in **24 of 49 FreeAgent API areas (49.0%)**, or **24 of the 25 areas supported by [SDK v0.13.0](https://github.com/ohheyrj/go-freeagent/blob/v0.13.0/COVERAGE.md) (96%)**. These figures measure API areas, not individual endpoints. The SDK counts Self Assessment Returns under Income Tax Returns and excludes two reference pages: Currencies and Depreciation Profiles.

OAuth is the only SDK-supported area without a standalone MCP tool. The server uses it internally for authentication. Coverage includes opt-in tools.

The server intentionally excludes `delete_user` and `delete_bank_account`. Manage users and bank accounts directly in FreeAgent. Single-file and bulk explanation attachment removal require separate permissions. Expense creation supports new receipt uploads but not linking an existing file, mileage claims, or stock purchases.
