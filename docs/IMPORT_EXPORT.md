# Import / Export menu

One menu for admins (`/admin/import-export`) and merchants (`/merchant/import-export`). Backend:
`backend/internal/modules/importexport/`. Frontend: `frontend/src/lib/components/import-export/` and
`frontend/src/lib/import-export/api.ts`. Migration: `000056_import_export_jobs`.

## API

Same shape under `/api/v1/admin/...` (role admin/super_admin) and `/api/v1/merchant/...` (role merchant).

| Method | Path | Purpose |
|---|---|---|
| GET | `/export/datasets` | datasets this role may export/import (+ column docs) |
| GET | `/export/{dataset}/count` | row estimate (stops counting at the cap) |
| GET | `/export/{dataset}` | stream CSV (UTF-8 BOM) or XLSX |
| GET | `/import/{dataset}/template` | header + example rows |
| POST | `/import/{dataset}/preview` | multipart `file` (+ `merchant_id` for admins): dry run, stores a job |
| POST | `/import/{dataset}/commit` | `{job_id, skip_invalid}`; idempotent |
| GET | `/import/jobs`, `/import/jobs/{id}`, `/import/jobs/{id}/errors` | history, progress, error CSV |
| GET | `/admin/import/merchants?q=` | store picker for admin imports |

Query for exports: `format=csv|xlsx`, `from`, `to` (YYYY-MM-DD, Dhaka, default last 30 days, max 2 years),
`status`, and admin only: `merchant_id`, `include_archived=1`.

## Datasets

- Export, admin: orders, customers, products, categories, payouts, merchants, riders, coupons, wallet, rides, parcels.
- Export, merchant (own data only): orders, customers (name + order count), products, categories, payouts.
- Import, admin: products, categories (into a chosen store), coupons. Import, merchant: own products, categories.

Products and categories use the same column names in export and import, so an exported file can be edited and
imported back. Money is taka in files, paisa in the database. Coupon `value` is a percent or taka.
Upsert keys: products `(merchant_id, sku)`, categories `(merchant_id, lower(name))`, coupons `code`.

## Rules the code enforces

- A merchant's store comes from the signed-in user (`merchants.user_id`), never from the request.
  `merchant_id` / `include_archived` are ignored for merchants. Archived rows are hidden from merchants.
- Exports never include password hashes, tokens, OTPs, NID or documents. Merchant order exports have no customer phone.
- Cells starting with `= + - @ TAB CR` are prefixed with `'` on export and rejected on import (text columns).
- Import limits: 5 MB, 10,000 rows, `.csv`/`.xlsx` only, type checked by content, XLSX with formulas rejected,
  image URLs must be under `STORAGE_PUBLIC_URL`. Exports are capped at 200,000 rows (CSV) / 50,000 (XLSX).
- Rate limits per user: 10 exports/min, 5 import previews/min (Redis; a Redis outage does not block users).
- Commit claims the job with one UPDATE (`previewed` -> running), so a second commit returns `already_processed`.
  Batches of 500 rows per transaction; a failed batch is retried row by row. Jobs with more than 2,000 valid
  rows run in a background goroutine and the UI polls `/import/jobs/{id}`. Previews expire after 2 hours.
- After a products import the menu cache is cleared and the products are re-indexed in Meilisearch.
- Imports and exports are written to `activity_logs` (badges IMPORT / EXPORT).

## Known limits

- Rows exported from legacy data whose `image_url` is not on our storage fail that column when imported back
  (clear the cell or re-upload the image).
- Async commits run in-process, so a backend restart during a very large import leaves the job in `running`.
