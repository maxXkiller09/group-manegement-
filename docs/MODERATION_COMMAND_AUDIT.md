# NexGuard Moderation Command Audit

> Scope: source/test inventory against `main` at `11f348ca58591b94fb7b708b40e610fb98a1769c`. This is a test-coverage map, not proof of live Telegram behavior. Test names below were inspected in source; this document does not claim the suite was executed in this run.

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
| Anonymous admin invoking moderation | `bans_command_test.go`: proof-keyboard for `/ban`; proof replay for `/kick` and `/dkick`; `bot_updates_test.go`: end-to-end `/ban` confirmation, wrong-chat rejection, and confirming-admin attribution | Shared command permission wrapper is used across handlers, but dispatcher-level proof/replay coverage is not established for every ban/mute/warn alias. Add targeted coverage before claiming full alias parity |
| Anonymous channel-post target | Ban/warn anonymous-channel tests | Present; this is distinct from an anonymous admin command sender |
| Bot / creator / protected-admin targets | Ban/mute/warn target validation tests | Present in multiple command paths |
| Timed variants | `/tban`, `/tmute`, timed warn mode tests | Present |
| Callback authorization and malformed payloads | Ban/restrict/unrestrict/warn callback tests | Present |
| PM commands and connected/named group context | PM group moderation, ban, mute and warn tests | Present in testtools-tagged suite |
| Forum topic / message-thread context | `alita/utils/extraction/extraction_test.go` `TestExtractUserAndTextInForumTopic` verifies implicit topic-root replies are not treated as user targets and ordinary topic replies are; `moderation.go` builds its `Reply` through `extraction.UserReply` | Extraction-level behavior is covered. A direct moderation-dispatcher test for `/ban`/`/mute`/`/warn` in a topic is not present in the inspected moderation tests; add targeted integration coverage if forum-specific command behavior changes |
| Anonymous target / SenderChat reply | Warn channel-post refusal and ban anonymous-channel tests | Present in selected flows; verify every destructive alias before claiming universal parity |

## Test execution notes

- `alita/modules/pm_group_moderation_matrix_test.go` has the build constraint `//go:build testtools`.
- GitHub Actions CI run `46262507812` completed successfully on PR head `0bcd1ffbb716ec646fb7f91bcdb96fe3be8a291c`: all four test shards, Test Suite, PostgreSQL Integrity, Build Verification, Code Quality, Security Scanning, Formal Models, Docker Build Test, Docs & Translations, and CI Success passed. Docker image publishing was skipped.
- CI's four test shards call `scripts/test_shard.sh`; that script invokes `make test`. The Makefile's `test` target explicitly runs `go test -tags testtools -json -race ... ./...`. Therefore the PM moderation matrix is included in the CI test shards (subject to the shard completing successfully).
- PostgreSQL Integrity also uses `-tags testtools`, but its dedicated invocation filters to `TestRepositoryMigrationChain` in `./alita/db/migrations`; that step is not the module moderation matrix.
- This audit was produced by source inspection. No local test command was run in this environment.
- GitHub Actions results were checked against the exact PR head commit `0bcd1ffbb716ec646fb7f91bcdb96fe3be8a291c`. The four shards use `make test` with `-tags testtools`, so the PM moderation matrix is included.
- No test should be weakened or removed to make CI green. Add only regression cases that demonstrate a missing behavior.

## Dispatcher registration cross-check

- `LoadBans` registers `/ban`, `/sban`, `/tban`, `/dban`, `/unban`, `/kick`, `/dkick`, `/skick`, `/restrict`, and `/unrestrict` through `helpers.WrapCommand` and `pipelineHandler`.
- `LoadMutes` registers `/mute`, `/smute`, `/tmute`, `/dmute`, and `/unmute` through the same wrapper.
- `LoadWarns` registers `/warn`, `/swarn`, `/dwarn`, `/warns`, warn-removal/reset commands, and warn settings through the same wrapper.
- The shared wrapper proves the same permission-check pipeline is installed, but it does not prove each command's anonymous-admin proof/replay target extraction or side effects; representative alias-level tests remain necessary.

## Remaining verification work

1. Add dispatcher-level anonymous-admin proof/replay coverage for representative ban, mute and warn commands; distinguish the anonymous command sender from a SenderChat/channel target.
2. Add at least one moderation-dispatcher regression test for topic-root implicit replies, confirming they do not become a moderation target; extraction-level coverage already exists.
3. Review each command alias against its registered dispatcher handler, not just helper-level tests.
4. Run the full applicable CI suite and record exact run IDs, jobs and conclusions.
5. Perform manual Telegram verification for real permissions, anonymous admin identity, channel posts, forum topics, PM group connection and callback behavior.

## Explicit limitations

This document does not certify runtime Telegram behavior, production deployment, or complete equivalence across all aliases. Existing test presence is not the same as CI execution, and CI execution is not the same as live Telegram verification.
