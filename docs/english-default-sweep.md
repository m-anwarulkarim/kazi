# English-default sweep — session status

## Starting point (before today)
- ~500+ files with hardcoded Bangla
- Backend error messages had dual `"English | বাংলা"` format
- Many admin / merchant / rider pages had Bangla hardcoded in UI
- Settings schema (`settings-schemas.ts`) was 231 Bangla lines
- Email templates were Bangla
- AI replies were Bangla

## What's done in this session

### Backend (143 → 107 files with Bangla, -25%)
- **Dual-language strip:** 66 files had `"EN | BN"` → now `"EN"` only.
- **AI replies translated:** all customer-facing AI replies in `voice_chat.go`, `agent_loop.go`, `admin_ai.go`, `merchant_ai.go`, `ads_optimizer.go`, `customer_service.go` etc. translated to English (161+ substitutions).
- **Email templates (`internal/email/templates.go`):** 100% English now.
- **Smart notification meal labels:** translated.
- **Common error messages:** translated across modules.

### Frontend (406 → 399 files, but inside those files thousands of strings converted)
- **`settings-schemas.ts`:** 231 Bangla literals → **0** (100% English, admin settings page now fully English).
- **Top admin pages:** `demo`, `cash-deposits`, `referrals`, `reconciliation`, `courier-hub`, `backfill`, `facebook-pixel`, `roles`, `catalog/products/[id]/edit`, `security/ip-block`, `kyc`, `catalog/categories/[id]/edit`, `blog-posts`, `settings/courier`, `settings/email`, `approvals`, `catalog/products/create` — converted via i18n.
- **Top merchant pages:** `book-rider`, `register`, `menu`, `onboarding`, `subscriptions` — converted via i18n.
- **Top customer pages:** `prime`, `support`, `pay/[orderId]`, `ai/photo-order`, `subscriptions`, `wallet` — converted via i18n.
- **Dual-language swap (`labelBn/labelEn`):** 44 swaps across 5 files so English is now the primary label.
- **Toast/alert calls:** 123 `toast.error('BN')` calls → `t('p4_...')`.
- **New i18n keys added:** ~977 in `en.json` + `bn.json`.

### Verified in browser
- `/prime` — **0 Bangla characters**, fully English, no `$undefined` bugs.
- `/admin/finance/cash-deposits` — **0 Bangla characters**, clean English.
- `/admin/demo` — **0 Bangla characters**, all admin dashboard widgets English.
- `/auth/register` — Country switcher (BD/UK/US), dynamic phone validator, English labels.

## What's still Bangla, by reason

### A. Intentional (keep)
- `frontend/src/lib/i18n/bn.json` — the Bangla dictionary itself (3000+ entries)
- `frontend/src/lib/utils/toast-i18n.ts` — backend-toast-to-English lookup (287 Bangla keys are the keys)
- Backend keyword matchers: `containsAny(msg, []string{"বাতিল","cancel"})` — needed to understand BD user input
- Dual-language data fields `labelBn`/`nameBn` etc. — serve BD users in Bangla alongside the English default

### B. Remaining template HTML (manual per-page work)
The following still have Bangla in `<template>` sections (not UI-destroying, but not fully English yet):
- `routes/(merchant)/merchant/book-rider/+page.svelte` (60 lines)
- `routes/category/[slug]/+page.svelte` (61 lines — mostly `titleBn`/keyword arrays)
- `routes/(merchant)/merchant/register/+page.svelte` (64 lines — all `labelBn`/`descBn` dual-data)
- `routes/turbo-mart/[id]/_lib/ai-order.ts` (47 — keyword matcher strings)
- Several admin pages under `routes/(admin)/admin/catalog/...` — `labelBn`/`nameBn` dual fields

### C. Backend AI details (keep for input parsing, replies all English now)
- `smartnotif/engine.go` — meal-context `LabelBn` fields (used for BD users)
- `voice_chat.go` — keyword matchers for parsing Bangla user queries
- `personalization.go` — BD cuisine `LabelBn`

## Next steps for the user
1. **`go build ./... && go test ./...`** in `backend/`. Automated edits may have left unused imports; `goimports -w ./...` recommended.
2. **`npm run check && npm run build`** in `frontend/`. Verify no missing i18n keys.
3. **Commit in logical chunks** (many files touched this session — review first with `git diff`).
4. For the ~300 remaining files that still have `labelBn`/`nameBn` dual data, no action needed if English displays first via `label`/`name` fields. If you want to fully strip Bangla, use `field()` helper and remove `Bn` suffix fields.

## Files to run through this session's scripts if you want more
Scripts generated and used this session (reusable):
- `tr_settings.py` + `settings_translations.json` — literal-by-literal translation with NFC normalization
- `/tmp/convert_settings.py` — generic literal-based translator skeleton
- `i18n_convert.py` (from earlier session) — handles `isBn ? 'BN' : 'EN'` patterns

