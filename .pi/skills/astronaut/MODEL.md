# Astronaut v2 · one system, many journeys

A question such as “Can we remove the human merge?” needs two different kinds of information. The system contains a `main → Flux` handoff; two distinct journeys use it. A person merging a PR and a bot committing a staging release are **not** interchangeable just because the downstream dependencies match.

## Contract

[system.json](system.json) is a worked example; `compile` in [render.mjs](render.mjs) validates the contract and resolves evidence. All fields below are required unless marked `?`. Lists are arrays, other leaves are nonempty strings. Unsupported fields fail. IDs match `[a-z][a-z0-9-]*` and are unique within their collection. Never derive identity from position, labels, file lines or layout.

| Record | Fields | Meaning |
|---|---|---|
| System | `apiVersion: astronaut/v2`, `id`, `title`, `revision`, `scope`, `components[]`, `relationships[]`, `journeys[]` | One Git snapshot (8–40 hex digits, resolved to a commit). Scope states omissions; this is not a live trace. |
| Component | `id`, `name`, `boundary`, `kind?`, `parent?`, `evidence[]?` | A stable participant, from actor to function. Boundary names responsibility; optional parent component gives containment, never execution order. No containment cycles. |
| Relationship | `id`, `from`, `to`, `label`, `contract?`, `evidence[]` | Directed interaction between component IDs. Cycles and parallel edges are legal. Label the action, not merely “uses”. |
| Contract | `transfer?`, `requires?`, `failure?` | At least one nonempty text field: information or action crossing the boundary, conditions for acceptance, and behaviour if unmet. Use the relationship’s evidence, not the enclosing stage’s caveat. |
| Journey | `id`, `title`, `intent`, `steps[]` | A use case with an ordered primary path and a stated outcome. |
| Step | `id`, `stage`, `component`, `action`, `detail`, `stop`, `question`, `links[]`, `evidence[]`, `retry?` | One occurrence of a component in a journey. Links name relationships used here, not every dependency. Repeated calls get distinct step IDs. `stop` explains a limit or failure; `question` invites discussion. |
| Retry | `to`, `label` | Explicit return to a step ID in this journey. Not a general workflow engine. |
| Evidence | `kind`, `path`, `anchor` | `source`, `test` or `docs`; repository-relative file and literal matching exactly one line. Evidence lists must be nonempty when supplied. |

Use at least one component, journey and step. A local computation needs no edge: `relationships: []` and `links: []` suffice. A human decision or waiting period can be a step without a fictitious function. For executable behaviour, follow at least one real entry point into code; distinguish source from test intent and runtime observation. Keep candidate dependency graphs separate: neither imports nor reachability establish step order.

## Scaling the same model

Start small: a single function can own the entire journey. As scope grows, add implementation children without renaming their parent. Keep the overview readable by modelling a bounded set of top-level responsibilities, not every file as a root. Containment is independent of language, folder depth and where code runs. The map starts at roots. Expand a group in place with + or follow `↳` or `↑` in the inspector. Edges still connect whole groups, not individual functions inside them. Expanding a group shows containment, not evidence that every child ran. Journey mode lists actual endpoints and ordered interactions. Grey means outside the chosen path, **not** unreachable. Separate system scope from any one journey.

The optional [overview.json](overview.json) is presentation only: rows of root IDs with `null` for gaps. Every root must appear once. Without it, roots flow in document order. The map draws between roots; same-root links remain in the inspector. Parallel lines may overlap. The offline renderer loads the selected model in memory, not an unbounded repository index. A deep hierarchy test checks model traversal, not usability or rendering throughput. This version covers one repository revision, one primary responsibility label per component and one optional retry per step.

## Lanes projection

The labelled axes are derived, not stored coordinates. Each ordered step gets a numbered stage heading, even if stage labels repeat. The other axis groups components by their exact boundary label in first component declaration order, omitting unused boundaries. Each intersection contains the step's lead component and/or participants from its linked relationships, once per component per occurrence. An empty cell means no documented participation in that step, not proof of isolation. A selected implementation child may be represented by its participating root. Transposing does not change the graph, journey, step or shared focus.

Connected lanes are the default light view. Arrows join only the endpoints of each step's `links`, never two steps merely because they are consecutive. The stage headings give order. Bold nodes lead a stage, blue marks the selection. **Swap axes** reroutes the same links. **Hide arrows** keeps the table and selection. A handoff selection adds `relationship` to the step context; the inspector labels the surrounding stage and cites only that relationship's evidence. The text list under the grid also exposes coincident or self-links and supports keyboard selection. Lines can overlap in dense cells.

## Participant symbols

Optional component `kind` describes what a participant is, not where it runs or whether it leads this step. The viewer gives `person`, `reviewer`, `interface`, `automation`, `code`, `change`, `branch`, `workload` and `service` distinct monochrome symbols. A missing or unfamiliar kind keeps the name without a symbol. The same component keeps its kind when it recurs or the axes change. Names stay visible and the selection shows the symbol's meaning. No icon URLs or markup belong in the model.

## Reading a handoff

An omitted contract field means **not established in this snapshot**, never “no check” or “cannot fail”. A failure can be a pending state rather than an error: `consent` describes the resolver waiting for a matching grant; `request` describes the callee rejecting a bad presented token. The inspector separates these claims from stage context. Agent questions include the selected relationship ID, its direction, label, contract (null if absent) and references. Treat them as a snapshot to verify, not live credentials or runtime observations.
