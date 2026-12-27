# Astronaut iteration plan

Goal: two people and an agent can point to the same behaviour, challenge its explanation and decide whether a proposed change preserves it.

## First trial — ready for collaborators

Open the [delivery map](system.json) using [the skill](SKILL.md). Select **Platform main**, then switch between **Promote a release** and **Ship to staging**. Which actor can change the same branch without a held PR? Expand **Planner** with + and select `stalePromotion`. Zoom in, pan, then use **Fit**. Open **Inspect & discuss** to check the evidence. Share the function with a collaborator whose Planner is collapsed and verify that following the selection reveals it. In **Journey**, one person shares **Approve** while another explores **Submit**. Check that the second person can keep reading, then jump to the shared selection. Ask the agent whether moving validation to merge preserves the current guarantee. Compare answers against the evidence.

**Pass:** the agent receives the right revision and step, both people distinguish proposed, merged and applied, and the group can state one trade-off and a test for it. Capture any misunderstanding and the first interaction that got in the way. Two-person use and a real agent round trip still need this trial.

## Next experiments, one at a time

1. **Ready for review:** in **Connect two apps**, compare **Agree → Allow a caller** with **Call → Send an authenticated request**. Find `consents()` under **Call rules** in System. Can reviewers distinguish missing consent, an invalid token and an unverified failure mode on **Apply**? This is the documented staging example, not live traffic.
2. Review a refactoring. Keep proposed changes separate from current facts; compare alternatives and capture unresolved objections. Try a shared decision note if chat loses that context.
3. Refresh after a change, then try an unrelated repository. Measure stale claims and corrections before adding extractors. Use codegraph as optional evidence, not journey truth.
4. Consider a native plugin only if widget versions, shared state or source navigation demonstrably block a repeated workflow. Keep standalone export working.

## Visual context iteration

Start on **System**: check whether the technology frames, captions and boundary colours make it clear who owns a capability and which technology executes it. At desktop width the journey trail and inspector flank the map; at narrow widths details are on demand. Compare with **Lanes**: boundary headings now carry colour, a symbol and a text label. Does a newcomer identify groups and distinguish participants faster than with the bare graph?

## Semantic zoom trial

On **System**, press − once: **Overview** replaces grouped components with counts; blue-bordered groups and “on this journey” counts show where the selected journey sits. Select a summary to reopen it in Structure. Press **Fit**, then + once: **Detail** shows numbered tags only on the selected step’s handoffs, with names below the map. Use the left trail to change the selected step and check that tags follow. Expand Planner first and confirm its children survive going out and back. Try the same on Connect two apps (fewer participants) and look for whether the thresholds help or distract.

## Visual exploration backlog

In **Lanes**, select the arrow between Planner and Staging. Check the evidence, hide arrows, then compare the two occurrences of Platform main (Approve and Reconcile). Swap axes. Can a reviewer still identify the selected handoff and who leads each stage? Keep this trial separate from System: spatial proximity on that map does not imply execution order.

Keep these three proposals for subsequent trials, in priority order:

1. **Relationship inspection — implemented.** Lanes separates link contracts from stage context and labels missing evidence. Test the app connection above before extending coverage.
2. **Semantic zoom — implemented for review.** From Fit, zoom out for group summaries with active-journey counts, or in for numbered handoff tags and a key for the selected step. Manual expansion stays intact. A one-function model and the dense delivery map are checked; the remaining question is whether these thresholds help in real use.
3. **Architectural proposals.** Overlay additions, removals and modifications on the same reviewed baseline. Two collaborators should be able to challenge a proposed handoff and agree on a test without modifying the current model or source.
