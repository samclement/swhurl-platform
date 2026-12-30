# Architectural decisions

These are accepted constraints on Swhurl, not proposals or a record of rollout progress. Use [domain.md](domain.md) for meanings, [architecture](docs/architecture.md) for the running design and [workstreams](docs/workstreams.md) for unfinished work.

Keep the identifiers stable. If the operator replaces a decision, add a new entry, mark the old one superseded and link both ways. Preserve the old reasoning. A new package name, implementation milestone or incident on its own does not need a decision.

| When changing… | Read |
| --- | --- |
| How changes reach the cluster | [D001](#d001-git-is-the-deployment-path), [D002](#d002-reconcile-instances-independently) |
| Who controls an app or connection | [D003](#d003-separate-declarations-from-grants), [D011](#d011-enforce-connectivity) |
| Releases, settings or generated resources | [D004](#d004-promote-the-release), [D005](#d005-render-from-authoritative-inputs) |
| Where logic belongs | [D006](#d006-keep-decisions-pure), [D007](#d007-organise-by-capability), [D008](#d008-use-go-for-operator-logic), [D009](#d009-share-behaviour-across-interfaces) |
| Storage or operating assumptions | [D010](#d010-separate-removal-from-destruction), [D012](#d012-design-for-one-node) |

## D001 Git is the deployment path

The operator, console, image workflows and dependency bots all propose changes to the same platform. If each could also edit running resources, a successful change could disappear at the next reconciliation.

**Decision.** For declarative resources, the reviewed or automated commit to `main` expresses intent. Flux reconciles it. A console pull request is a proposal; merging it changes intent, not the running workload. Bootstrap and direct operational actions are limited to the [documented exceptions](docs/architecture.md#how-changes-reach-the-cluster).

**Cost.** A user may wait between requesting a change and seeing it land. Show both stages. Do not patch a Deployment to close that gap: a successful write would tell us nothing about whether Git can reproduce it.

## D002 Reconcile instances independently

A broken staging install should not prevent another app from receiving a fix. A reconciliation boundary also determines which objects may be pruned together.

**Decision.** Give each instance its own Flux unit. Split platform capabilities into units with explicit dependencies on what they use. Give each resource one owner, including where Helm or k3s manages the final object.

**Cost.** More units mean more dependency edges and more care when transferring ownership. A directory move can look like deletion to the previous owner. Use the [Flux unit ownership rules](docs/architecture.md#flux-units) before a cutover. Separate units limit reconciliation failures; they cannot isolate a shared node outage.

## D003 Separate declarations from grants

A developer changing a port should be able to ship the code and its requirement together. That same push must not be able to make an internal app public.

**Decision.** Keep identity, needs and offers with the app. Keep grants under platform control. Reject grant fields in the [app declaration](docs/apps.md#swhurlyaml) rather than accepting or silently ignoring them. Apply platform policy to declared needs too.

**Cost.** A feature can require coordinated changes in two repositories. When adding a field, ask whether the author of a new image should have the authority to set it. An app can publish an API description without deciding who may use it.

## D004 Promote the release

Rebuilding in production would test one artifact and run another. Copying all of staging instead would also copy staging's access and operational choices.

**Decision.** Select the tested release, including its published documents, for production. First promotion inherits staging access, including calls, subscriptions and egress. Review those grants before merging. Use the [first-promotion rules](docs/apps.md#promote-to-production) to establish a new instance; preserve existing production settings on subsequent promotions.

**Cost.** A valid staging release may still be unsuitable for the destination. Validate the combination rather than silently broadening production access. For a new field, test promotion with deliberately different source and destination values. Decide which value should survive before writing the copy logic.

## D005 Render from authoritative inputs

One allowed call can affect the caller's environment, projected token, network policy and callee's authentication configuration. Editing those independently makes half-connected apps possible.

**Decision.** Compile records and platform profile inputs into consistent resources. Keep generated outputs in Git for review and reconciliation. Recompute them during [validation](docs/contributing.md#validation) and reject drift. Honour the ownership of inputs: published offer documents come from the release workflow, not hand edits.

**Cost.** A small intent change can create a large diff, including shared files. Review effects beyond the target instance. If a generated rule is wrong, correct its input or compiler and regenerate; a local patch to the output would be lost.

## D006 Keep decisions pure

A cluster read can fail, report absence or return an unhealthy object. Treating all three as the same result makes actions hard to predict and failures hard to test.

**Decision.** Adapters report facts and failures. Pure rules take explicit inputs and own verdicts. Workflows sequence effects and invoke those rules. Commands wire dependencies and translate results. Give each verdict one implementation. Do not invent provenance, defaults or authority to fill gaps in a partial observation.

**Cost.** The boundaries require translation and separate integration tests. In return, a policy test can exercise failure cases without a cluster. Test the adapter's interpretation of the wire format separately from what the rule decides. See the [design principles](docs/iteration-2-plan.md#design-principles).

## D007 Organise by capability

An operator reports “promotion says my release failed”, not “the observation layer is wrong”. Technical layers alone do not tell a maintainer where to start.

**Decision.** Find code by the outcome it owns; constrain dependencies by the kind of work it does. Delivery owns whether a deployment landed. Apps uses that verdict to determine instance state. Notifications decides whether to tell someone. Neither consumer reinterprets deployment health.

**Cost.** A change can cross several capabilities. Pass the facts each needs rather than moving their meanings into a universal shared type. The [capability map](docs/iteration-2-plan.md#capability-map) records ownership even where code has not yet moved. A directory layout is not a reason to weaken a dependency check.

## D008 Use Go for operator logic

Structured edits, safety checks and cleanup after failure need behaviour that can be exercised outside a shell session and reused by the console. Maintaining another operator runtime would duplicate packaging and testing obligations.

**Decision.** Put operator logic in `swhurl-v2`. Make describes the operator interface and Bash handles short linear glue. Use the Kubernetes API from Go. Keep the backup image's Go dependencies in its own module. The read-only Python code graph is development tooling, not an operator dependency.

**Cost.** Even a small new refusal may require a Go change and tests. Keep simple command sequences simple, but move a decision out of Bash rather than growing another command implementation. See [operator tooling](docs/contributing.md#operator-tooling).

## D009 Share behaviour across interfaces

A person should not be able to bypass a promotion refusal by switching from the browser to the terminal. Conversely, an operation that prepares a local edit need not publish a pull request.

**Decision.** Share capability operations and verdicts. Let the CLI handle arguments and output, and the console handle forms, presentation and review flows. Keep the publication mechanism explicit. See the [API](docs/api.md) and [console review process](docs/console.md#review-and-merge).

**Cost.** A new action needs an interface-independent contract as well as presentation work. Test agreement on the decision and separately test what each entry point actually changes. Hiding a button is not enforcement.

## D010 Separate removal from destruction

A deleted workload can be rendered again. Its database cannot be reconstructed from the manifests. An available backup is not proof of a successful restore.

**Decision.** Retain persistent data when removing an app. Destruction requires a separate, explicit operator action with its own safeguards. Treat recovery as a workflow with evidence about the restored data, not just the completion of a Job.

**Cost.** Retained storage consumes space and needs deliberate management. Do not turn namespace cleanup, a failed installation or a test reset into an implicit data purge. See [lifecycle](docs/operations.md#lifecycle) and [recovery](docs/operations.md#backups-and-recovery).

## D011 Enforce connectivity

A client can ignore a proxy variable. A reachable service name does not establish who sent a request. Configuration that only helps cooperative clients is insufficient for an access boundary.

**Decision.** Resolve calls from both the caller's intent and the callee's allowance. Render the required network paths and audience-bound identity. Enforce outside access through the proxy and workload network policy. Use broker permissions for events. See [calls](docs/apps.md#calling-another-app), [egress](docs/apps.md#reaching-outside-the-cluster) and [events](docs/apps.md#events).

**Cost.** A legitimate client may need protocol-specific permissions. Exercise a real client and test denial as well as success. A proxy refusal and a blocked direct connection prove different things; neither test substitutes for the other.

## D012 Design for one node

Swhurl serves an operator-managed homelab. Its useful promise is a repeatable path from a supported app template to a running, observable application with recoverable data.

**Decision.** Target one k3s node, retained local storage and shared services. Teams express ownership, not tenant isolation. Supported templates constrain what the platform must understand. See [limits](docs/apps.md#limits) and [bootstrap](docs/bootstrap.md).

**Cost.** A node failure can interrupt every instance. Backups and recovery procedures address data loss, not uninterrupted availability. Revisit this decision before promising independent failure domains, hostile-tenant isolation or arbitrary workload support. Adding replicas on the same node does not provide those guarantees.
