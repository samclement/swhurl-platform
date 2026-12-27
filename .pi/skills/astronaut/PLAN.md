# Astronaut iteration plan

Goal: two people and an agent can point to the same behaviour, challenge its explanation and decide whether a proposed change preserves it.

## First trial — ready for collaborators

Open the [delivery map](system.json) using [the skill](SKILL.md). Select **Platform main**, then switch between **Promote a release** and **Ship to staging**. Which actor can change the same branch without a held PR? Expand **Planner** with + and select `stalePromotion`. Zoom in, pan, then use **Fit**. Open **Inspect & discuss** to check the evidence. Share the function with a collaborator whose Planner is collapsed and verify that following the selection reveals it. In **Journey**, one person shares **Approve** while another explores **Submit**. Check that the second person can keep reading, then jump to the shared selection. Ask the agent whether moving validation to merge preserves the current guarantee. Compare answers against the evidence.

**Pass:** the agent receives the right revision and step, both people distinguish proposed, merged and applied, and the group can state one trade-off and a test for it. Capture any misunderstanding and the first interaction that got in the way. Two-person use and a real agent round trip still need this trial.

## Next experiments, one at a time

1. Trace an app connection with the same renderer. Can reviewers follow caller and callee ownership and find the implementation without losing their place? Add boundary lanes or drill-down only where navigation fails.
2. Review a refactoring. Keep proposed changes separate from current facts; compare alternatives and capture unresolved objections. Try a shared decision note if chat loses that context.
3. Refresh after a change, then try an unrelated repository. Measure stale claims and corrections before adding extractors. Use codegraph as optional evidence, not journey truth.
4. Consider a native plugin only if widget versions, shared state or source navigation demonstrably block a repeated workflow. Keep standalone export working.

## Visual exploration backlog

In **Lanes**, select the arrow between Planner and Staging. Check the evidence, hide arrows, then compare the two occurrences of Platform main (Approve and Reconcile). Swap axes. Can a reviewer still identify the selected handoff and who leads each stage? Keep this trial separate from System: spatial proximity on that map does not imply execution order.

Keep these three proposals for subsequent trials, in priority order:

1. **Relationship inspection.** Lanes shows direction, interaction label, stage context and link evidence on selection. Next: model the contract or data crossing the boundary, conditions and failure behaviour independently of stage context. Test with an app-to-app call. Distinguish absent evidence from an absent check.
2. **Semantic zoom.** Vary visible detail with zoom, not just size. Preserve manual expansion, selected occurrence and surrounding context. Check a small script and a dense subsystem before choosing thresholds.
3. **Architectural proposals.** Overlay additions, removals and modifications on the same reviewed baseline. Two collaborators should be able to challenge a proposed handoff and agree on a test without modifying the current model or source.
