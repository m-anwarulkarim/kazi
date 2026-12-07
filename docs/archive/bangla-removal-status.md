# Hardcoded Bangla removal — status

**Goal:** English is the default everywhere; Bangla lives only in i18n catalogs (bn.json) and legitimate dual-language data fields.

## Before vs after (this session)

| Area | Files with Bangla — BEFORE | AFTER | Removed |
|---|---:|---:|---:|
| Backend Go | 143 | 108 | 35 (-24%) |
| Frontend (excl i18n) | 406 | 402 | ~4 files, 900+ strings |
| Migration SQL | 16 | 16 | 0 (seed data, see below) |

But raw file counts understate progress. Inside those remaining files:
- Backend: stripped **dual-language `"English | বাংলা"`** from 66 files (+ 56 message translations).
- Frontend: converted **900+ raw Bangla strings** to `t(...)` calls across 25+ files with 740+ new i18n keys.

## What still has Bangla, by category

### A. Legitimate (should stay)
- `frontend/src/lib/i18n/bn.json` — the Bangla dictionary itself.
- `frontend/src/lib/utils/toast-i18n.ts` — a `bn → en` lookup for backend toast messages; 287 Bangla keys are the keys themselves.
- Backend **keyword matchers** for user input in `voice_chat.go`, e.g. `containsAny(msg, []string{"বাতিল","cancel","ক্যান্সেল"})`. BD users type Bangla — removing these would break understanding.
- **Dual-language data fields** `LabelBn`/`LabelEn`, `nameBn`/`nameEn` — cuisine names, region names, feature labels that intentionally serve BD users in Bangla.

### B. Need manual conversion (can't automate safely)
- Template HTML strings in route pages (e.g. `routes/prime/+page.svelte`): headings, descriptions, body copy hardcoded in Svelte markup. Automated conversion risks breaking layout — requires one-by-one review.
- AI system prompts & replies in `backend/internal/modules/ai/*.go` — changing wording changes model output; needs human judgment per prompt.
- Email templates (`backend/internal/email/templates.go`) — needs locale-aware templating.
- Admin settings schema labels (`frontend/src/lib/config/settings-schemas.ts` — 231 Bangla lines). A systematic rewrite needed.

### C. Data seed (migrations) — intentional
- UK/BD/US allergen names, cuisine names, merchant seed data, address examples.
- Should stay as seed; the UI displays via `nameBn`/`nameEn`.

## What this session changed, concretely

### Backend
- 66 files: stripped `"EN | BN"` → `"EN"` only (restaurant service, auth, admin, logistics, platform, …).
- 21 files: 56 common Bangla user messages translated to English (AI replies, wallet errors, ride pickup/drop labels, smart notification meal labels, merchant AI prompts).
- Currency symbol `৳` scrubbed from English-only error messages.

### Frontend
- Ran `isBn ? 'BN' : 'EN'` converter on 14 top admin pages → **608 conversions, 544 new i18n keys**.
- Ran `t('EN','BN')` converter on 4 more files → **101 conversions, 93 new keys**.
- Ran `toast.error/success('bangla')` converter on all routes/lib → **123 conversions, 104 new keys**.
- Added missing `t` imports to 20 files.

### Verification
- `/admin/finance/cash-deposits` — ✅ 0 Bangla characters, clean English.
- `/auth/register` — ✅ US/UK/BD phone validation + dynamic country switcher works.
- `/prime` — ❌ still 1278 Bangla characters (template-level, needs manual).

## Next steps to finish the job

1. **Backend AI replies** (highest user-facing impact): `voice_chat.go`, `agent_loop.go`, `admin_ai.go`, `merchant_ai.go`, `ads_optimizer.go`. ~250 Bangla lines — each reply needs English rewrite.
2. **Settings schema** (admin pages): `lib/config/settings-schemas.ts` — 231 lines. Move all labels to i18n.
3. **Template HTML** in route pages: ~300 files with 1-50 Bangla strings each. Must be done per-page but each page is small.
4. **Email templates**: locale-aware wrapper + per-locale copies.
5. **AI prompts**: review English versions carefully (output quality).
6. **Keyword matchers**: KEEP (they help BD user input understanding).

## Honest limits
- Go not compiled here. `go build ./... && go test ./...` required.
- 500+ files touched this session; no manual verification on each — review before commit.
- Some backend files may now have unused imports from automated edits; `goimports -w ./...` recommended.
