# Partner onboarding — becoming a merchant or a rider

> **Rule: roles are granted only by approval.** Nobody can pick `merchant`, `driver` or any admin role
> when registering or editing a profile. `POST /auth/register` always creates a `customer`.
> A user becomes a merchant or driver only when an admin approves an onboarding application.

## 1. The journey

```
register (customer) ──▶ apply ──▶ upload documents ──▶ SUBMIT FOR REVIEW ──▶ under review ──▶ approved ──▶ log in again ──▶ portal
                                                                                  └──▶ rejected (reason shown) ──▶ re-apply
```

Uploading documents never submits the application. The applicant looks at the uploaded photos (thumbnails, click for a
full-size viewer) and then presses **Submit for review**.

| Step | Merchant | Rider |
|---|---|---|
| Entry page | `/merchant/onboarding` | `/rider/onboarding` |
| Apply | `POST /restaurants/onboarding` | `POST /logistics/onboarding/apply` |
| Upload a document | `POST /restaurants/onboarding/docs` | `POST /logistics/onboarding/upload-doc` |
| Submit for review | `POST /restaurants/onboarding/submit` | `POST /logistics/onboarding/submit` |
| Status | `GET /restaurants/onboarding/status` | `GET /logistics/onboarding/status` |
| Admin review | `POST /restaurants/onboarding/review` (also `POST /admin/merchant-applications/{id}/review`) | `POST /logistics/onboarding/review` |
| Admin pages | `/admin/merchant-applications` | `/admin/rider-applications` |
| Portal after approval | `/merchant` | `/rider` |

The status endpoints return `status`, `rejection_reason`, `missing` (documents still needed) and `reviewed_at`.
The onboarding pages poll the status every 30 s while the tab is visible, show a step tracker, the rejection
reason with a **Re-apply** button, and after approval a **Go to portal** button that refreshes the profile so the new role is active.

## 2. Statuses

- Merchant and rider: `pending` → `documents_uploaded` → `under_review` → `approved` | `rejected`
  - `documents_uploaded` is set by the first uploaded document; it does **not** mean the application was submitted.
  - `under_review` is set only by **Submit for review** (or by an admin starting a review). Submit is refused with
    `409 documents_missing` (and the list in `error.missing`) until every mandatory document is present — merchant:
    `trade_license`, `nid_front`, `nid_back`; rider: all five. It is idempotent.
  - Replacing a document after submission keeps the application in `under_review`.

A second application while one is open is refused (`application_exists`); once approved, `application_approved` / `already_driver`.
After a rejection the user may apply again.

## 3. What is validated

**Merchant application** — business name and type, store phone (Bangladeshi mobile `01XXXXXXXXX`), full address, and store
coordinates inside Bangladesh (lat 20.5–26.7, lng 88.0–92.8) chosen on the map (never defaulted). On approval the phone, address and
`location` are copied to the new store; old applications without a location are approved but flagged `needs_location`
and the merchant sees a banner in Settings.

**Rider application**
- `vehicle_type`: `bicycle`, `motorcycle`, `car`, `van`, `truck`, `ev_bike`, `ev_car` (mirrors the DB check constraint).
- `vehicle_number`: required for every motorised vehicle (trimmed, upper-cased, inner spaces collapsed). A bicycle needs none.
- `nid_number`: digits only (Bengali digits accepted), 10, 13 or 17 long.
- `license_expiry`: `YYYY-MM-DD`, today (Asia/Dhaka) or later.
- `city_id`: must be an active city.
- The account phone must be a valid Bangladeshi mobile.
- Documents: only `nid_front`, `nid_back`, `license`, `vehicle_photo`, `selfie`; `file_url` must be under `STORAGE_PUBLIC_URL`
  (the app uploads through `POST /upload?folder=onboarding` first). A document can be replaced until approval.
  The same host rule applies to merchant documents (`trade_license`, `tin_cert`, `nid_front`, `nid_back`, `bank_cheque`, `store_photo`).
- Images only: JPEG, PNG or WebP up to 5 MB (PDF is not accepted by the upload endpoint).

## 4. Approval rules (admin)

- **Mandatory documents** — merchant: `trade_license`, `nid_front`, `nid_back` (`store_photo` optional);
  rider: `nid_front`, `nid_back`, `license`, `vehicle_photo`, `selfie`. Missing documents → `409 documents_missing` with the list in `error.missing`.
- **Force approval** needs `force=true`, a non-empty `reason` **and** the `super_admin` role; it is written to the audit log (`activity_logs`).
- **Reject** always needs a `reason` (`400 reason_required`); reviewer and time are stored.
- Rider `nid_verified` becomes true only if the admin sends `nid_verified: true`.
- Approval is atomic and idempotent (row lock). The role changes `customer → merchant|driver` only; admins are never downgraded.
- Duplicate protection: an NID already used by an approved merchant/driver of another user → `409 nid_in_use`;
  a vehicle number already used by another verified driver → `409 vehicle_in_use`.
- The applicant gets an in-app notification on `under_review`, `approved` and `rejected` (types `merchant_application_update`
  / `rider_application_update`, data `{application_id, status}`). A notification failure never fails the review.

## 5. Error codes

Every message is bilingual (`English | বাংলা`); the UI reacts to `error.code`.

| Code | Meaning |
|---|---|
| `phone_taken`, `email_taken` | registration conflict (409) |
| `application_exists`, `application_approved`, `already_driver` | duplicate application (409) |
| `documents_missing` | approval blocked, `missing` lists what is needed (409) |
| `reason_required` | reject / force without a reason (400) |
| `nid_in_use`, `vehicle_in_use` | duplicate identity or vehicle (409) |
| `invalid_phone`, `address_required`, `invalid_coordinates` | merchant application / account phone |
| `invalid_vehicle_type`, `invalid_vehicle_number`, `invalid_nid`, `invalid_license_expiry`, `license_expired`, `invalid_city` | rider application fields (400) |
| `doc_type_invalid`, `invalid_file_url`, `file_url_required`, `no_application` | document upload (400/404) |

## 6. Verification

- Go: `cd backend && go build ./... && go vet ./... && go test ./...`. Integration tests read `DISPATCH_TEST_DSN` and skip when it is unset.
- Frontend: `cd frontend && npx svelte-check --threshold error` (0 errors).
- End-to-end API script: `scripts/partner_onboarding_e2e.cjs` (register → apply → documents → admin approve → portal API → nearby,
  for a merchant and a rider, plus the negative cases above). **Run it only against a throwaway stack**: restore a dump into a scratch
  Postgres, start the API on another port with its own Redis, then

  ```
  KAZI_API_BASE=http://localhost:18000/api/v1 KAZI_STORAGE_BASE=<that stack's STORAGE_PUBLIC_URL> \
  KAZI_ADMIN_EMAIL=<admin of that stack> KAZI_ADMIN_PASSWORD=<its password> node scripts/partner_onboarding_e2e.cjs
  ```

  Do not build the scratch database with `cmd/migrate` from empty: migration `000033` currently fails on an empty database.

## 7. Security note — rotate the old master credentials

Earlier versions contained a hard-coded master login for a developer account and an "Auto Fill / Master Access" button on the
admin and merchant login pages. Both are removed, but **the old password remains in git history**. Change the password of that
account on every environment where it exists (dev, staging, production), and treat the old value as compromised.
Seed/test credentials must come from environment variables (`KAZI_ADMIN_EMAIL` / `KAZI_ADMIN_PASSWORD`), never from source.
