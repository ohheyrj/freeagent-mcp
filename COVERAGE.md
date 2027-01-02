# FreeAgent MCP coverage

The server exposes **93 read-only tools** by default. **3 payroll read tools** share one opt-in flag, and **75 write tools** are off until enabled by their [opt-in flags](README.md#environment-variables). See the [tool reference](README.md#tools) for inputs and examples.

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
| — | `list_account_locks` | Returns `account_locks` and, when available, the permitted `earliest_lock_date` and `latest_lock_date`. |
| — | `list_bank_feeds` | Returns `bank_feeds` and their connection status. |
| — | `get_bank_feed` | Returns one `bank_feed`. |
| — | `list_capital_assets` | Returns `capital_assets`. Filter by `all`, `disposed` or `disposable`. |
| — | `get_capital_asset` | Returns one `capital_asset`. |
| — | `list_capital_asset_types` | Returns system-defined and custom `capital_asset_types`. |
| — | `get_capital_asset_type` | Returns one `capital_asset_type`. |
| — | `get_cashflow` | Returns historical `cashflow`. Future periods are zero. |
| — | `list_cis_bands` | Returns the company’s Construction Industry Scheme deduction bands under `cis_bands`. |
| — | `get_cis_settings` | Returns contractor and subcontractor registrations under `cis_settings`. |
| — | `list_email_addresses` | Returns verified sender `email_addresses`. |
| — | `list_credit_notes` | Returns `credit_notes`. |
| — | `get_credit_note` | Returns one `credit_note`. |
| — | `get_credit_note_pdf` | Returns the PDF as an embedded `application/pdf` resource. |
| — | `list_credit_note_reconciliations` | Returns `credit_note_reconciliations`. |
| — | `get_credit_note_reconciliation` | Returns one `credit_note_reconciliation`. |
| — | `list_estimates` | Returns `estimates`, including quotes and proposals. |
| — | `get_estimate` | Returns one `estimate`. |
| — | `get_estimate_pdf` | Returns the PDF as an embedded `application/pdf` resource. |
| — | `get_estimate_default_additional_text` | Returns the company’s default estimate text. |
| — | `list_final_accounts_reports` | Returns `final_accounts_reports`. |
| — | `get_final_accounts_report` | Returns one `final_accounts_report` by period-end date. |
| — | `list_hire_purchases` | Returns `hire_purchases`. |
| — | `get_hire_purchase` | Returns one `hire_purchase`. |
| — | `list_notes` | Returns the contact’s or project’s `notes`. |
| — | `get_note` | Returns one `note`. |
| — | `list_price_list_items` | Returns `price_list_items`. |
| — | `get_price_list_item` | Returns one `price_list_item`. |
| — | `list_properties` | Returns an unincorporated landlord’s `properties`. |
| — | `get_property` | Returns one `property`. |
| — | `list_sales_tax_rates` | Returns EC VAT MOSS `sales_tax_rates` for a country, not the company’s own rates. |
| — | `list_sales_tax_periods` | Returns `sales_tax_periods`. US and Universal companies only. |
| — | `get_sales_tax_period` | Returns one `sales_tax_period`. |
| — | `list_stock_items` | Returns `stock_items`. |
| — | `get_stock_item` | Returns one `stock_item`. |
| — | `list_tracking_groups` | Returns `tracking_groups` and their labels. |
| — | `get_tracking_group` | Returns one `tracking_group`, including hidden labels. |
| — | `list_accounting_transactions` | Returns ledger entries under `accounting_transactions`, not bank transactions. Ranges are limited to 12 months or one accounting year. |
| — | `get_accounting_transaction` | Returns one `accounting_transaction`. |
| — | `list_income_tax_returns` | Lists the authenticated user’s income tax returns. |
| — | `list_mtd_income_tax_returns` | Lists the authenticated user’s Making Tax Digital income tax returns. |
| — | `get_mtd_income_tax_return` | Returns one `mtd_income_tax_return` for the authenticated user. |
| — | `list_payroll_profiles` | Returns `payroll_profiles`, including dates of birth and home addresses. Requires `FA_PAYROLL_READ=true`. |
| — | `create_project` | Creates a project. Requires `FA_PROJECTS_CREATE=true`. |
| — | `update_project` | Updates only the supplied fields. Requires `FA_PROJECTS_UPDATE=true`. |
| — | `create_task` | Creates a task. Requires `FA_TASKS_CREATE=true`. |
| — | `update_task` | Updates only the supplied fields. Cannot move a task to another project. Requires `FA_TASKS_UPDATE=true`. |
| — | `create_contact` | Creates a contact. Requires `FA_CONTACTS_CREATE=true`. |
| — | `update_contact` | Updates only the supplied fields. Requires `FA_CONTACTS_UPDATE=true`. |
| — | `create_category` | Creates an accounting category. Requires `FA_CATEGORIES_CREATE=true`. |
| — | `update_category` | Updates a category that has no items. Use `new_nominal_code` to change its code. Requires `FA_CATEGORIES_UPDATE=true`. |
| — | `start_timeslip_timer` | Starts the timer on an existing time entry. Requires `FA_TIMESLIPS_TIMER=true`. |
| — | `stop_timeslip_timer` | Stops the timer on a time entry. Requires `FA_TIMESLIPS_TIMER=true`. |
| — | `update_expense` | Updates only the supplied fields. Cannot stop a recurrence. Requires `FA_EXPENSES_UPDATE=true`. |
| — | `upload_bank_statement` | Imports statement rows. Send all rows for a day together, then check `list_bank_transactions`. Requires `FA_BANK_STATEMENTS_UPLOAD=true`. |
| — | `update_invoice` | Updates fields or individual lines. Leaves existing email settings as they are. Requires `FA_INVOICES_UPDATE=true`. |
| — | `duplicate_invoice` | Copies an invoice to a new draft dated today. Requires `FA_INVOICES_DUPLICATE=true`. |
| — | `set_invoice_status` | Marks an invoice as sent, draft or cancelled. See [invoice status and email](README.md#invoice-status-and-email). Requires `FA_INVOICES_SET_STATUS=true`. |
| — | `convert_invoice_to_credit_note` | Converts a draft invoice with a negative total. Requires `FA_INVOICES_CONVERT_TO_CREDIT_NOTE=true`. |
| — | `create_credit_note` | Creates a draft. Use negative prices to credit the customer. Requires `FA_CREDIT_NOTES_CREATE=true`. |
| — | `update_credit_note` | Updates fields or individual lines. Requires `FA_CREDIT_NOTES_UPDATE=true`. |
| — | `set_credit_note_status` | Marks a credit note as sent or draft without emailing it. Requires `FA_CREDIT_NOTES_SET_STATUS=true`. |
| — | `delete_credit_note` | Deletes a credit note. Requires `FA_CREDIT_NOTES_DELETE=true`. |
| — | `create_credit_note_reconciliation` | Sets a credit note against an invoice. Neither can be a draft. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_CREATE=true`. |
| — | `update_credit_note_reconciliation` | Updates only the supplied fields. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_UPDATE=true`. |
| — | `delete_credit_note_reconciliation` | Deletes a reconciliation. Requires `FA_CREDIT_NOTE_RECONCILIATIONS_DELETE=true`. |
| — | `create_estimate` | Creates a draft estimate, quote or proposal. Requires `FA_ESTIMATES_CREATE=true`. |
| — | `update_estimate` | Updates the estimate’s fields. Lines have their own tools. Requires `FA_ESTIMATES_UPDATE=true`. |
| — | `duplicate_estimate` | Copies an estimate. Requires `FA_ESTIMATES_DUPLICATE=true`. |
| — | `set_estimate_status` | Marks an estimate as draft, sent, approved or rejected without emailing it. Requires `FA_ESTIMATES_SET_STATUS=true`. |
| — | `convert_estimate_to_invoice` | Creates an invoice from an estimate. See [invoice status and email](README.md#invoice-status-and-email). Requires `FA_ESTIMATES_CONVERT_TO_INVOICE=true`. |
| — | `delete_estimate` | Deletes an estimate. Requires `FA_ESTIMATES_DELETE=true`. |
| — | `create_estimate_item` | Adds a line. Requires `FA_ESTIMATE_ITEMS_CREATE=true`. |
| — | `update_estimate_item` | Updates a line. Requires `FA_ESTIMATE_ITEMS_UPDATE=true`. |
| — | `delete_estimate_item` | Deletes a line. Requires `FA_ESTIMATE_ITEMS_DELETE=true`. |
| — | `create_price_list_item` | Creates a price list item. Requires `FA_PRICE_LIST_ITEMS_CREATE=true`. |
| — | `update_price_list_item` | Updates only the supplied fields. Requires `FA_PRICE_LIST_ITEMS_UPDATE=true`. |
| — | `delete_price_list_item` | Deletes a price list item. Requires `FA_PRICE_LIST_ITEMS_DELETE=true`. |
| — | `create_capital_asset_type` | Creates a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_CREATE=true`. |
| — | `update_capital_asset_type` | Renames a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_UPDATE=true`. |
| — | `delete_capital_asset_type` | Deletes a custom capital asset type. Requires `FA_CAPITAL_ASSET_TYPES_DELETE=true`. |
| — | `create_note` | Adds a note to a contact or project. Requires `FA_NOTES_CREATE=true`. |
| — | `update_note` | Replaces a note’s text. Requires `FA_NOTES_UPDATE=true`. |
| — | `delete_note` | Deletes a note. Requires `FA_NOTES_DELETE=true`. |
| — | `create_property` | Creates a property. Requires `FA_PROPERTIES_CREATE=true`. |
| — | `update_property` | Updates only the supplied address fields. Requires `FA_PROPERTIES_UPDATE=true`. |
| — | `delete_property` | Deletes a property. Requires `FA_PROPERTIES_DELETE=true`. |
| — | `set_vat_return_payment_status` | Marks a VAT payment as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_VAT_RETURNS_SET_PAYMENT_STATUS=true`. |
| — | `set_corporation_tax_payment_status` | Marks a Corporation Tax return as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_CORPORATION_TAX_SET_PAYMENT_STATUS=true`. |
| — | `set_self_assessment_payment_status` | Marks the authenticated user’s payment as paid or unpaid in FreeAgent. Does not pay HMRC. Requires `FA_SELF_ASSESSMENT_SET_PAYMENT_STATUS=true`. |
| — | `set_mtd_income_tax_payment_status` | As above, for a Making Tax Digital return. Requires `FA_MTD_INCOME_TAX_SET_PAYMENT_STATUS=true`. |
| `freeagent auth login` | — | Not an MCP tool. Run `freeagent-mcp login`, or reuse tokens the CLI cached. |

## SDK coverage

The server uses [SDK v1.0.0](https://github.com/ohheyrj/go-freeagent/blob/v1.0.0/COVERAGE.md). Every read operation in the SDK has an MCP tool. OAuth is used internally for authentication and has no tool. Coverage includes opt-in tools. Some SDK filters and fields are not exposed.

### Excluded operations

These SDK writes are intentionally unavailable, whatever flags are set. Use FreeAgent directly.

| Operation | Reason |
| --- | --- |
| Email invoices, estimates or credit notes | Contacts customers and cannot be undone. |
| Schedule an invoice | Can trigger automatic emails. |
| Collect an invoice by Direct Debit | Takes money from a customer. |
| Create, update or delete users | Changes who can access the account. |
| Set or remove the account lock | Protects closed accounting periods. |
| Change the filing status of VAT, Corporation Tax, Self Assessment, MTD quarterly updates or final accounts | Records a statutory filing. |
| Change CIS settings or sales tax periods | Changes company-wide tax configuration. |
| Set or delete default invoice and estimate text | Changes every new document. |

The SDK itself does not support creating, updating or deleting bank accounts. `upload_bank_statement` takes structured rows, not OFX, QIF or CSV files.

Single-file and bulk explanation attachment removal require separate permissions. Expense tools support new receipt uploads but not linking an existing file. `create_expense` does not support mileage claims or stock purchases.
