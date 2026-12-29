# pninefive agent

Read [the agent reference](ai/README.md) before editing. Follow its enrollment, update, packaging and probe safeguards. Use [README testing](README.md#testing) from the repo root. Keep related regression tests together. Prefer native Go commands. Document the purpose, invocation and output of any reusable helper. Leave debugging scripts and generated files outside the repo.

Use lowercase **pninefive** in customer copy. Keep existing commands, package IDs, service names, signed release paths and sign-in origins compatible. Follow [the rename plan](https://github.com/shady-labs/downbad-interface/issues/116) before changing compatibility paths. Use `https://pninefive.xyz` for new customer links. Preserve signed source identifiers, operational settings and changelog history.

## Team updates

Start read-only. Check [Sprint epics](https://github.com/orgs/shady-labs/projects/1/views/1) and [All issues](https://github.com/orgs/shady-labs/projects/1/views/2), including In Progress, blockers and standalone P1 items. With `gh project item-list 1 --owner shady-labs --limit 500 --format json`, compare the count to `totalCount` and fetch remaining pages. If unavailable or incomplete, say so and date the fallback.

Check issues, dependencies, comments and open PRs across downbad-interface, downbad-infra, downbad-agent and downbad-skills. Compare the [handoff](HANDOFF.md) with the [roadmap](https://github.com/shady-labs/downbad-interface/blob/master/ai/roadmap.md) and [regional monitoring](https://github.com/shady-labs/downbad-infra/issues/125). Verify master and rollout evidence. Brief by outcome, linking each epic once. Flag conflicting records, pending decisions and skipped checks. Leave Later unscheduled. Give task lists on request.

## Keep parallel work visible

- Before starting, check the board, linked issue, current master and PR handoffs for overlap. Coordinate shared contracts first. Use separate short-lived branches or worktrees and preserve teammates’ edits.
- Before every push, update [README](README.md), the dated [handoff](HANDOFF.md) and [Unreleased](CHANGELOG.md#unreleased) with relevant changes. Include scope, checks, release state, decisions, owner and next step. Inspect the [advisory check](.github/workflows/docs.yml) and review content manually.
- Open a draft on the first authorized push if unfinished. Update one [Parallel work section](.github/pull_request_template.md) in place on every push. Preserve other authors’ text. Include the issue, companion PRs, scope, evidence, blockers, merge order and next owner. Keep secrets, customer details and private board content out.
- Before merging, reconcile master and sibling changes. Coordinate one shared roadmap update for changes to priorities, scope or delivery. Wait for authorization and current PR checks. Verify master and any authorized release after merge. Record results on the PR or issue and reconcile the board within authorization.

## Sprint delivery

Filter both board views by sprint. Read each epic, native children, dependencies, criteria and current PRs. Match milestones by title and flag missing cards. Keep single issues scoped. Track owners, blockers, merge order and rollback. Move active cards to In Progress within authorization. Parallelize independent work only when authorized. Agree on contracts before editing shared files.

Prefer one PR per repo unless review, release or rollback needs differ. Reference every issue by repo with evidence and skipped checks. Keep items needing live verification open. Test a shared synthetic scenario and ship compatible API changes first. Stop dependent releases on regressions. Record each verified outcome, check Done and close the epic only after every child and integrated outcome are verified. Report revisions and remaining owners.

## Checks and release authority

Protect master from direct pushes, deletion and force pushes. Use read-only CI, actions pinned by commit and disposable data. Never use production credentials or real monitoring during testing. Run vet, race tests, cross-builds and the [CI rehearsals](README.md#continuous-integration). Verify named passes and record missing native coverage.

**Signing boundary** — Keep agent-release limited to master with required reviewer approval. Store the release seed and matching public verification variable only in this environment. Check the branch policy and reviewer before every version bump. Distribute the public key independently.

A sprint or merge never authorizes publication by itself. Keep `VERSION` unchanged and use only dry runs unless explicitly authorized. Never publish a test release. Preserve immutable assets and legacy downloads. Check all six binaries, installer, signature and checksums before downstream pin updates. The probe has a separate protected release.
