# NexGuard master checklist

GitHub Issues are disabled for this repository (GitHub API 410). This file is the persistent checklist; continue from the first pending item.

## Recent verified follow-ups

- [x] PR #70 — anonymous-admin mute/warn dispatcher replay and forum-topic regression tests; merged, CI run `46301091977` passed. Live Telegram behavior not verified.
- [x] PR #71 — Night Mode OFF in every Protection Setup preset; merged.
- [x] PR #75 — complete Commands Guide catalog integration; merged.
- [x] PR #76 — Mini App feature-parity audit documentation; merged.
- [ ] PR #78 — anonymous-admin ban/kick alias dispatcher matrix plus restrict/unrestrict proof and selected-callback tests; DRAFT. Latest head `3cd1424bd3cf209b47322eb8a5ebf111518e65f6`: CI `46736446648` and Documentation `46736446433` passed. Review/merge and live Telegram verification remain pending.
- [!] PR #77 — typed Mini App locks API remains DRAFT after three CI attempts due gofmt/lint blocker; do not retry without explicit authorization.


## Historical decisions and product goals (reconciled 2026-12-02)

The primary product goals are **more active users, more connected groups, and better member retention**. Monetization is not a v1.0 priority. Referral acquisition must not be reported as retention.

### Verified merged work

- [x] Branding PR #23 and later locale/help updates: NexGuard identity and legacy @DivideProjects/Go branding cleanup were merged. PR #57 removed the external Help Us Translate button; CI #44366603376 and Docs #44366603303 passed.
- [x] PR #55 — lazy group chooser and rights-aware Low/Balanced/Strict preset application; CI #44278401149 and Docs #44278400810 passed. This is **not** the separate saved custom-preset feature below.
- [x] PR #56 — owner-only /setloggc, preview/confirm /broadcast, active-group target list, rate limits and delivery summary; CI #44353902133 and Docs #44353902154 passed.
- [x] PR #58 — mirror existing group action logs to the global log group without replacing per-group log settings; CI #44369541181 and Docs #44369541191 passed.
- [x] PR #60 — asynchronous, idempotent bot add/remove/re-add persistence, adder tracking, async admin refresh and immediate Mini App group discovery; CI #46052067759 and Docs #46052067816 passed. Real Telegram add/remove/re-add and adder-discovery checks remain manual.
- [x] PR #63 — message-free lifecycle notices to configured MESSAGE_DUMP; CI #46170073254 and Docs #46170073234 passed. No message content is sent.
- [x] PR #64, #66, #67 — non-member moderation targets/responses and shared Mini App target resolution with fresh rights checks; each merged with CI recorded in its PR.
- [x] PR #70/#71/#75/#76 — dispatcher moderation regressions, Night Mode preset default, complete Commands Guide catalog, and static Mini App parity audit. These merges do not certify live Telegram behavior.

### Remaining v1.0 product gates

- [!] Group-to-supergroup migration: PR #65 reached the three-attempt stop rule (complexity 36 > 20). Keep that PR DRAFT; do not retry it. A revised migration design must preserve all FK and non-FK chat references, retain source data on ambiguous collisions, and be separately authorized.
- [ ] R2 performance measurement: PR #80 adds update-processing latency histogram and startup-duration gauge. CI run `46727081840` and Documentation run `46727081966` both passed on head `ec9cc2512340e5b9f3d3d695c0513d55ed0b3008`. PR remains DRAFT and unmerged; live metrics scraping and p50/p95 baseline are not verified. No performance improvement is claimed. Metrics remain protected by the existing METRICS_AUTH_TOKEN.
- [x] R3 saved custom security presets: PR #83 adds creator-private list/create/preview/apply/guarded-undo/delete API and Mini App UI, max 3 per creator/group, additive schema, declaration validation, current-rights recheck and externally-changed-field protection on Undo. Latest head `935afade04c42e449bdc834a48edc56f18781964`: CI run `46817443235` and Documentation run `46817442970` passed. PR remains DRAFT and unmerged; real Telegram WebView/device QA is pending. PR #55 built-in presets do not satisfy this separate saved-preset gate.
- [ ] R5 owner log/broadcast: core implementation is merged through PRs #56/#58/#63. PR #82 adds the exact owner-only `/loggc setup` alias and owner-only `/broadcast_cancel` for pending previews; CI run `46735776328` and Documentation run `46735776180` passed. PR #84 adds a preview-time active-group snapshot, rechecks activity before delivery, retries only explicit Telegram 429 responses while respecting retry-after, progress every 10 targets, and delivered/failed/skipped/attempted/previewed totals; CI run `46815565052` and Documentation run `46815565040` passed. PM targets remain excluded until an explicit opt-in eligibility field exists. Real Telegram owner/non-owner checks plus setup of the intended `NexGurd` log group remain unverified. Cancellation does not interrupt an already-running broadcast.
- [ ] R6 Mini App parity: PR #76 is an inventory only. Complete the remaining Home/Groups/Overview/Security/Moderation/Content Tools/Activity/Commands/Account flows, stale-access/error/empty/loading states, safe BackButton behavior and real-device QA.
- [ ] Retention: add aggregate D1/D7 returning-member measurements. Current `chat_daily_stats` stores only chat-level join/leave totals and `chat_member_daily_stats` stores per-user message counts by day; neither links a member's first join date to later activity. D1/D7 cohorts cannot be computed reliably from current data. Design a minimal, documented join-cohort record with retention/deletion rules before implementation. Referral counts and join totals are acquisition metrics, not retention.
- [ ] Welcome text editor: PR #86 adds a multiline Security Center editor, panel-only declaration validation, 1,024-character cap and preservation of existing media metadata. Latest head `1725ec2fad7f9220e1fb4ce91ae8e1105dd88d7f`: Code Quality, Build Verification, Security Scanning, Formal Models, PostgreSQL Integrity, Docker Build Test, Documentation and test shard 2 passed; shards 0, 1 and 3 are still running in CI `46819308672`. Typed lock API PR #77 remains DRAFT after its three-attempt gofmt/lint stop rule; do not retry that PR.
- [ ] PR #81 — Goodbye defaults OFF for new groups; migration backfills legacy groups that had no greeting row to the former ON behavior and preserves explicit existing values. CI run `46735936051` and Documentation run `46735936102` passed; PR remains DRAFT, unmerged and undeployed. Duplicate follow-up PR #85 was closed without merge because it overlapped this implementation.
- [ ] Complete the full moderation command matrix. PR #78 latest head `3cd1424bd3cf209b47322eb8a5ebf111518e65f6` passed CI `46736446648` and Documentation `46736446433`; it verifies anonymous-admin proof/replay for ban/kick aliases, restrict/unrestrict menu presentation, and selected restrict/unrestrict callback execution after proof. Existing tests also cover anonymous-admin mute (`mute`, `smute`, `tmute`, `dmute`) and warn (`warn`, `swarn`, `dwarn`) variants. Remaining work is a final cross-product audit of reply, username, numeric ID, anonymous/channel targets, forum topics, and PM/connection behavior across every command.
- [ ] Live Telegram verification: add/remove/re-add discovery, referral attribution, anonymous admin, SenderChat/channel-post target rejection, forum topics, moderation callbacks, owner log/broadcast, and member/non-member Mini App permissions.
- [ ] Real-device Mini App QA at 320/360/390/412px, light/dark, landscape, keyboard/safe-area, long names, empty/error/loading and slow network. Static CI is not Telegram WebView verification.


## Ordered implementation

- [x] PR A — non-member ban/warn targets: PR #64, commit `27efcae519cc9331fbd0e44c164fa2e426b8e7c6`; CI #405 green; Render deploy `dep-dc5hgo0473hc73aom940` LIVE. Telegram behavior not verified.
- [!] Group → supergroup migration: PR #65 DRAFT, unmerged, undeployed after 3 CI attempts. Latest run #417 failed complexity guard in `MigrateChatID` (36 > 20). No test weakened; refactor blocker recorded in PR #65.
- [x] PR B — non-member mute/unmute/restrict responses: PR #66, commit `bff63ef51e70f8812c19c398709ad8c319080ae4`; CI #434 green; Render deploy `dep-dc5i3lmtlv9c739e54pg` LIVE. Telegram behavior not verified.
- [x] PR C — Mini App direct actions use shared username/numeric resolver and live rights checks: PR #67 merged at `11f348ca58591b94fb7b708b40e610fb98a1769c`; includes NexGuard DB-first username lookup, private-user-only Telegram fallback, numeric IDs, bot/creator protection, and live caller/bot permission tests. CI passed. Telegram behavior not verified.
- [ ] Full moderation command test matrix and command audit table; PR #70 is merged and PR #78 CI is green; review/merge remains pending. Reconcile remaining `/kick`, `/dkick` alias-level proof/replay and selected `/restrict`/`/unrestrict` callback behavior for reply, username, numeric ID, member/non-member, anonymous admin, bot/channel/creator protection, timed variants, callbacks and PM variants. Add only demonstrated missing regression cases; reduce unnecessary Telegram calls only when tests prove a redundant lookup.
- [ ] Protection Setup presets, lazy group chooser, rights-aware apply, diff/Undo and BackButton.
- [ ] Custom security levels: PR #83 backend draft; preview/diff, guarded Undo and Mini App integration still pending.
- [ ] Home screen: implemented destinations only.
- [ ] Welcome text editor and typed lock endpoint with exact rights checks; consider media only if file_id-only design adds no server storage/memory.

- [ ] Remaining Commands Guide modules in batches using locale extend_msg; do not invent commands.
- [ ] Mini App feature-parity gap table.

## Safeguards

- Each feature PR starts as DRAFT from current main; separate PRs in requested order.
- Merge only latest commit after every required check is green and diff respects restrictions.
- Render AutoDeploy only; no manual deploy. Verify LIVE and startup logs. Telegram behavior is never marked verified; user tests it.
- Never change env vars/secrets, Render settings, render.yaml, or protected PRs #49, #44, #31, #20, #21. Never force-push or weaken auth/permissions.
- No destructive migrations or data deletion. On ambiguous migration collision, fail closed.
- After three failed CI attempts, leave that PR DRAFT, record blocker, and continue.
- Never send message content or private information to the log group.


## Current DRAFT PR verification (2026-12-02)

- PR #78, head `3cd1424bd3cf209b47322eb8a5ebf111518e65f6`: CI `46736446648` and Documentation `46736446433` passed. Adds anonymous-admin ban/kick replay and restrict/unrestrict callback-after-proof coverage.
- PR #80, head `ec9cc2512340e5b9f3d3d695c0513d55ed0b3008`: CI `46727081840` and Documentation `46727081966` passed. Adds update latency and startup duration metrics; live scraping and p50/p95 baseline remain unverified.
- PR #81, head `77f51a736c33c131887208f81a82ce00325517d0`: CI `46735936051` and Documentation `46735936102` passed. Adds the new-group Goodbye OFF default while preserving legacy behavior.
- PR #82, head `401a561d340180c3361e8ea55929029aeb2e52ae`: CI `46735776328` and Documentation `46735776180` passed. Adds owner-only `/loggc setup` and `/broadcast_cancel`; it does not yet add PM broadcast eligibility, retries or progress updates.
- PR #83, head `a1cbea02234099a0eb9551a42e174cd673432c08`: custom security preset backend draft; CI `46813627074` and Documentation `46813626961` pending at checklist update. Preview/diff, guarded Undo and Mini App UI remain open.
- These PRs remain DRAFT and unmerged. Green CI is not evidence of live Telegram behavior or a Render deployment.

- PR #84, head `42b71dc9cd425b2b02300c18e4f62238c325dd82`: broadcast 429 retry policy, active-target recheck, progress and final delivery accounting; CI `46815565052` and Documentation `46815565040` passed. DRAFT and unmerged.
- PR #85: duplicate Goodbye-default implementation, closed without merge as superseded by PR #81.

- PR #86, latest head `6164d8649a9c1c3d6476ad327e08b42524443d64`: Mini App Welcome message editor; CI `46818542890` pending and Documentation `46818542846` in progress. DRAFT, unmerged.

- PR #87, head `f371fe9d5f0185682fba0026e78190943b6a7aaf`: removes clickable group invite URLs from the Mini App Referrals screen while keeping referral attribution; CI `46819513555` running and Documentation passed. DRAFT, unmerged.
