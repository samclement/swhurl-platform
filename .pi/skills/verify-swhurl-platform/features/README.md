# swhurl-platform verification map

Read this index before driving the platform. [The skill](../SKILL.md) owns launch, doctor, evidence and cleanup; the linked product documentation owns behaviour. This directory owns verification recipes, not another product manual.

## Baseline preconditions

- Start at the repository root in Pi; load `/skill:verify-swhurl-platform`.
- Use one Bash process for the skill's Launch, Doctor, feature commands and Cleanup.
- Default: build working source, seed disposable files from committed HEAD, and deny the CLI network access with `unshare -Urn`.
- Every feature starts from a fresh copy. Required demo records must exist; missing or changed seed preconditions block that journey.
- The console needs the existing live platform and explicit approval. Neither a new port nor `--dev` isolates it; do not double-drive a shared instance.
- No deployment, PR, repository creation, credential access or destructive cleanup is authorised by loading this skill.

## Driving and proof conventions

Use the `drive` function for terminal commands; capture commands, stdout, stderr, exit status and independently read persisted effects. Prefer browser accessible names and stable routes over coordinates. A browser tool is not bundled: report it unavailable rather than pretend curl exercised a button. GET-only route checks do not prove interaction or authentication.

Every entry below lists its user entry points. Report each separately as proved, failed, blocked or not run, naming the evidence path. Proving a CLI path does not verify the corresponding form; do not report complete feature coverage while listed entry points remain unexercised. A blocked precondition stays in that feature's Gotchas until resolved. Preserve evidence after cleanup; never retain Secret values.

## Features

| Feature | Entry points | Initial coverage |
| --- | --- | --- |
| [Platform health](platform-health.md) | Console Overview, Platform and unit pages; `make verify-platform` | Live preconditions; not part of the offline proof |
| [Deployments](deployments.md) | Console Deployments list/map and app pages; `make app-status` | Live preconditions; not part of the offline proof |
| [Instance configuration](instance-configuration.md) | Console Scale; `swhurl-v2 app scale`; `make v2-render` | Executable offline scale + repeat-refusal recipe; console remains separate |
| [Connections](connections.md) | App Connect/Remove; Catalogue Add an app; `swhurl-v2 app connect`; render | Executable offline removal of the seeded demo call; live enforcement remains separate |
| [Promotion](promotion.md) | Review promotion from list/app; Promote to production; `swhurl-v2 promote` | Conditional offline record promotion; live review/PR/rollout remains separate |

These are the initial five journeys, not an exhaustive catalogue. New app creation, teams/channels, flags, recovery, notifications and Activity need their own recipes before claiming coverage. Product entry points: [console](../../../../docs/console.md#use-it), [apps](../../../../docs/apps.md), [commands](../../../../docs/commands.md).
