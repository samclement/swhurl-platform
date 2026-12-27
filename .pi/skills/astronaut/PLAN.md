# Astronaut iteration plan

Goal: two people and an agent can point to the same behaviour, challenge its explanation and decide whether a proposed change preserves it.

## First trial — ready for collaborators

Open the [promotion example](promotion.json) using [the skill](SKILL.md). Read down the solid arrows for the journey, across dashed arrows for interactions, and follow the amber return when a review goes stale. Select either endpoint to inspect that step. One person shares **Approve** while another explores **Submit**. Confirm that the second person can keep reading, then jump to the shared step. Ask the agent whether moving validation to merge would preserve the current guarantee. Independently name what was checked, when, and what a successful proposal job proves. Compare answers against the cited sources.

**Pass:** the agent receives the right revision and step, both people distinguish proposed, merged and applied, and the group can state one trade-off and a test for it. Capture any misunderstanding and the first interaction that got in the way. Two-person use and a real agent round trip still need this trial.

## Next experiments, one at a time

1. Trace an app connection with the same renderer. Can reviewers follow caller and callee ownership and find the implementation without losing their place? Add boundary lanes or drill-down only where navigation fails.
2. Review a refactoring. Keep proposed changes separate from current facts; compare alternatives and capture unresolved objections. Try a shared decision note if chat loses that context.
3. Refresh after a change, then try an unrelated repository. Measure stale claims and corrections before adding extractors. Use codegraph as optional evidence, not journey truth.
4. Consider a native plugin only if widget versions, shared state or source navigation demonstrably block a repeated workflow. Keep standalone export working.
