# NexGuard Moderation Command Audit

> Scope: source/test inventory against `main` at `b4c6ba96a47fa88d37130327e1862abdcc8c137f`, plus the regression tests proposed in DRAFT PR #70. This is a test-coverage map, not proof of live Telegram behavior. PR #70 is not merged; its CI results are recorded below separately.

## Command coverage inventory

| Command family | Commands / variants found | Existing regression coverage | Primary test sources |
|---|---|---|---|
| Ban | `/ban`, `/sban`, `/dban`, `/tban` | Reply and explicit target, reason, silent/delete behavior, duration, invalid/missing/bot/protected targets, anonymous channel branches, request errors, non-member target matrix | `alita/modules/bans_command_test.go`, `alita/modules/warns_extraction_matrix_test.go` |
| Kick | `/kick`, `/skick`, `/dkick` | Native removal, silent/delete behavior, absent/protected/invalid targets, anonymous-admin proof path, explicit target precedence | `alita/modules/bans_command_test.go` |
| Unban | `/unban` | Existing member/not-banned behavior, missing/bot targets, anonymous channel branches, PM/group restrictions | `alita/modules/bans_command_test.go`, `alita/modules/pm_group_bans_test.go` |
| Restrict | `/restrict` | Menu flow, callback actions, malformed callbacks, non-admin presser, target absent before action, Telegram refusal, request errors | `alita/modules/bans_command_test.go`, `alita/modules/nonmember_moderation_test.go` |
| Unrestrict | `/unrestrict` | Unban/unmute callbacks, banned targets, invalid targets, callback refusal/error handling | `alita/modules/bans_command_test.go`, `alita/modules/nonmember_moderation_test.go` |
| Mute | `/mute`, `/smute`, `/tmute`, `/dmute` | Reply/explicit targets, timed expiry, silent/delete behavior, invalid/self/protected/absent targets, non-member Telegram refusal | `alita/modules/mutes_command_test.go`, `alita/modules/nonmember_moderation_test.go` |
| Unmute | `/unmute` | Permission restoration, missing/self/absent target, request errors; callback path via unrestrict tests | `alita/modules/mutes_command_test.go`, `alita/modules/bans_command_test.go` |
| Warn | `/warn`, `/swarn`, `/dwarn` | Reply, numeric ID, username, reason persistence, delete behavior, non-member resolution matrix, anonymous channel refusal, timed warn-limit punishment | `alita/modules/warns_command_test.go`, `alita/modules/warns_extraction_matrix_test.go` |
| Warn administration | `/warns`, `/rmwarn`, `/resetwarns`, `/setwarnmode` and related settings | Listing, removal/reset, callbacks, permission checks, timed modes, PM behavior | `alita/modules/warns_command_test.go`, `alita/modules/pm_group_warns_test.go`, `alita/modules/pm_group_warns_status_test.go` |

## Cross-cutting scenarios

| Scenario | Source evidence | Audit result |
|---|---|---|
| Reply target resolution | `moderation_test.go`, ban/mute/warn command tests | Present |
| Numeric ID / username target | `warns_extraction_matrix_test.go`; ban target matrix | Present for inspected flows; do not infer every alias shares identical parsing without dispatcher-level assertions |
| Member / non-member | `nonmember_moderation_test.go`, ban/warn non-member matrices | Present |
| Anonymous admin invoking moderation | Existing `bans_command_test.go` and `bot_updates_test.go` coverage for `/ban`, `/kick`, `/dkick`; DRAFT PR #70 adds dispatcher proof/replay assertions for `/mute`, `/smute`, `/tmute`, `/dmute`, `/warn`, `/swarn`, and `/dwarn` | PR #70 covers all mute and warn aliases at dispatcher level, but does not establish dispatcher-level parity for every ban alias. Keep the remaining alias review explicit; do not infer parity from shared wrappers |
| Anonymous channel-post target | Ban/warn anonymous-channel tests | Present; this is distinct from an anonymous admin command sender |
| Bot / creator / protected-admin targets | Ban/mute/warn target validation tests | Present in multiple command paths |
| Timed variants | `/tban`, `/tmute`, timed warn mode tests | Present |
| Callback authorization and malformed payloads | Ban/restrict/unrestrict/warn callback tests | Present |
| PM commands and connected/named group context | PM group moderation, ban, mute and warn tests | Present in testtools-tagged suite |
| Forum topic / message-thread context | Extraction-level test `TestExtractUserAndTextInForumTopic`; DRAFT PR #70 adds dispatcher tests for topic-root implicit replies through `/ban`, `/mute`, `/warn`, and guards `/dban` from deleting the topic-creation message | Dispatcher regression tests are present in PR #70 but remain unmerged. They prove no moderation action is applied to the topic creator in these cases; live Telegram forum behavior remains unverified |
| Anonymous target / SenderChat reply | Warn channel-post refusal and ban anonymous-channel tests | Present in selected flows; verify every destructive alias before claiming universal parity |

## Test execution notes

- `alita/modules/pm_group_moderation_matrix_test.go` has the build constraint `//go:build testtools`.
- GitHub Actions CI run `46262507812` completed successfully on PR head `0bcd1ffbb716ec646fb7f91bcdb96fe3be8a291c`: all four test shards, Test Suite, PostgreSQL Integrity, Build Verification, Code Quality, Security Scanning, Formal Models, Docker Build Test, Docs & Translations, and CI Success passed. Docker image publishing was skipped.
- CI's four test shards call `scripts/test_shard.sh`; that script invokes `make test`. The Makefile's `test` target explicitly runs `go test -tags testtools -json -race ... ./...`. Therefore the PM moderation matrix is included in the CI test shards (subject to the shard completing successfully).
- PostgreSQL Integrity also uses `-tags testtools`, but its dedicated invocation filters to `TestRepositoryMigrationChain` in `./alita/db/migrations`; that step is not the module moderation matrix.
- This audit was produced by source inspection. No local test command was run in this environment.
- Baseline audit CI run `46262507812` was checked against its exact PR head commit `0bcd1ffbb716ec646fb7f91bcdb96fe3be8a291c`. The four shards use `make test` with `-tags testtools`, so the PM moderation matrix is included.
- DRAFT PR #70 head `39b01bbb5a1c4454c7afca132f3e21a00bbc8ced`: GitHub Actions CI run `46301091977` completed successfully, including Test Suite, shards 0–3, Code Quality, Build Verification, Docker Build Test, Docs & Translations, Formal Models, PostgreSQL Integrity, and Security Scanning. Documentation workflow `46301092040` also succeeded. Docker image publishing was skipped. These results apply to the PR head, not to live Telegram.
- No test should be weakened or removed to make CI green. Add only regression cases that demonstrate a missing behavior.

## Dispatcher registration cross-check

- `LoadBans` registers `/ban`, `/sban`, `/tban`, `/dban`, `/unban`, `/kick`, `/dkick`, `/skick`, `/restrict`, and `/unrestrict` through `helpers.WrapCommand` and `pipelineHandler`.
- `LoadMutes` registers `/mute`, `/smute`, `/tmute`, `/dmute`, and `/unmute` through the same wrapper.
- `LoadWarns` registers `/warn`, `/swarn`, `/dwarn`, `/warns`, warn-removal/reset commands, and warn settings through the same wrapper.
- The shared wrapper proves the same permission-check pipeline is installed, but it does not prove each command's anonymous-admin proof/replay target extraction or side effects; representative alias-level tests remain necessary.

## Remaining verification work

1. DRAFT PR #70 adds dispatcher-level anonymous-admin proof/replay tests for all mute and warn aliases, and topic-root regressions for `/ban`, `/mute`, `/warn`, and `/dban`. Merge is not authorized; the tests remain pending review/merge.
2. Review remaining ban/kick/unban/restrict aliases against their registered dispatcher handlers and add only demonstrated gaps, distinguishing anonymous command senders from SenderChat/channel targets.
3. Reconcile reply, username, numeric ID, member/non-member, bot/creator/protected-admin, timed variants, callbacks, and PM variants against the actual registered handlers; do not claim universal alias parity from helper-level tests alone.
4. Run the full applicable CI suite on the final PR head and record exact run IDs, jobs and conclusions.
5. Perform manual Telegram verification for real permissions, anonymous admin identity, channel posts, forum topics, PM group connection and callback behavior.

## Explicit limitations

This document does not certify runtime Telegram behavior, production deployment, or complete equivalence across all aliases. Existing test presence is not the same as CI execution, and CI execution is not the same as live Telegram verification.
