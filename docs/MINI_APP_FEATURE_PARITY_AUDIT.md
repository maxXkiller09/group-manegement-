# NexGuard Mini App Feature-Parity Audit

**Baseline:** `main` at `b4c6ba96a47fa88d37130327e1862abdcc8c137f` (29 Nov 2026 audit baseline).  
**Method:** Static source inventory of `alita/panel/web/`. This is not a Telegram live test, API authorization audit, or deployment verification.

## User-facing navigation inventory

| Area | Source evidence | Current code-level capability | Verification / gap |
|---|---|---|---|
| Home | `screens/home.js` | Welcome screen links to My Groups and Protection Setup; account and activity modes load session data. | Home currently exposes only these two primary tiles. Confirm the desired final destinations before adding shortcuts. |
| Groups | `screens/chats.js` | Lists connected groups, supports add-group link, refresh/reload flow, and opens group sections. | Live add/remove/re-add lifecycle and group discovery behavior are not verified here. |
| Group Overview | `screens/overview.js` | Loads overview metrics, activity trend, recent moderation, and group-management links. | Confirm every link resolves to a rendered section; verify API failure/empty states in Telegram. |
| Security Center | `screens/settings.js` | Loads settings, displays protection status, and submits settings updates. | Exact server-side rights enforcement and every field's writable/read-only behavior require backend review and live admin/non-admin tests. |
| Protection Setup | `screens/protection-setup.js`, `preset-state.mjs` | Basic, Balanced, High, and Custom ("Apni security banao", user-defined switches); captcha is OFF in all three standard levels; standard levels turn Night Mode OFF while Custom leaves it unchanged; custom presets are private to their creator in each group (maximum 3 per creator per group); review/apply flow, rights declarations, and state helpers exist. | Standard levels disable Night Mode; Custom leaves it unchanged (PR #71 is merged). Strict URL+Forward lock application, full rights-aware apply, and live diff/Undo behavior remain unverified. |
| Moderation | `screens/warnings.js` | Warning issue/list/remove flows; top-member lookup used for target selection. | Full warn/ban/mute/kick/restrict command matrix and non-member targets are not proven by this screen inventory. |
| Commands Guide | `screens/commands.js`, `screens/commands-data.js` | Command catalog, beginner help, examples/copy, direct action form, and route hints. | Integrated catalog is proposed in draft PR #75, not merged. Direct actions need server-side target resolution and live rights verification. |
| Content Tools | `screens/lists.js` | Filters, blacklists, and notes list/manage flows. | Confirm all CRUD, import/export, pagination, and permission edge cases against the live API. |
| Activity & Analytics | `screens/activity.js` | Message heatmap and member-growth views. | Data availability, timezone handling, and empty-state behavior need live group checks. |
| Moderation History | `screens/timeline.js` | Loads moderation timeline with query parameters. | Filter coverage and pagination need dedicated verification; existing draft PR #44 is protected and must not be changed. |
| Top Members | `screens/members.js` | Loads top-member ranking for selected time range. | Confirm retention window, sorting, and empty groups in live Telegram. |
| Referrals | `screens/referrals.js` | Loads tracked referrals and renders safe invite links. | Attribution is limited to tracked bot-created invite links; arbitrary pre-existing invite links are not necessarily attributable. |

## Cross-cutting safeguards to verify

- [ ] All group-scoped screens handle missing chat, stale group access, API errors, and empty data without exposing stale controls.
- [ ] Every mutating endpoint rechecks caller and bot rights server-side; client role labels are not an authorization boundary.
- [ ] Unknown Telegram rights remain unknown rather than being treated as `false`.
- [ ] Destructive actions require a clear confirmation and report server errors without false success messages.
- [ ] BackButton navigation returns to the correct prior screen and does not retain stale group state.
- [ ] All visible links/buttons lead to implemented destinations; no placeholder or fake actions.
- [ ] Verify add/remove/re-add, anonymous admin, forum topic, and non-member target behavior in Telegram.

## Known out-of-scope / blocked items

- Group-to-supergroup migration remains blocked in draft PR #65 after the agreed three CI attempts; do not retry without a revised approach.
- PR #49, #44, #31, #20, and #21 are protected; do not modify them.
- Backend, auth, permissions, `api.js`, and `panel.go` changes require explicit user authorization.
- No merge, deployment, or Telegram behavior is implied by this static audit.

## Resume order

1. Finish and verify integrated Commands Guide PR #75 CI.
2. Resolve the user's explicit authorization boundary for backend/auth/permissions work before PR B / PR C / typed lock endpoint.
3. Complete frontend-only Home destination audit and UI gaps that do not require protected files.
4. Perform live Telegram verification with the user; record results separately from CI.
