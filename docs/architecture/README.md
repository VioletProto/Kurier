# Accepted architecture

The [account connection settings continuation](connection-settings-contract.md)
records Davian's 2026-11-16 request for global MCP/local-agent Settings and one
local-agent pairing for all current and future owned projects.

## Requested onboarding and desktop improvements

Davian requested reload-persistent sign-in, selectable MCP project exposure,
consent-based local-agent setup and desktop/GitHub Releases/AUR feasibility on
2026-11-11. The [planning continuation](../planning/onboarding-and-desktop.md)
links delivery cards and prerequisite spikes and identifies affected contracts.
The [session research](../spikes/browser-session-persistence.md) records Davian's
backend-session and one-day reopening selections. He authorized scoped broker
implementation after clarifying session admission, bootstrap retries and
CloudFront errors. The [focused contract](browser-session-contract.md) records
those corrections; [implementation status](../development/browser-session.md)
separates local verification from hosted deployment and live checks.
Davian subsequently approved the scoped `dev-api` deployment of `3695874`; the
[deployment record](../development/browser-session-deployment.md) records live
CloudFront error preservation, storage probes and cleanup while distinguishing
the remaining real-account/browser/Cognito checks.
MCP scope evolution and agent installation interfaces remain design decisions
to resolve in their spikes.
The [MCP connection/scope research](../spikes/mcp-connection-project-scopes.md)
now recommends a concrete design with exact interfaces and verification gates;
it remains proposed for acceptance before delivery implementation.
Davian subsequently authorized its implementation, deployment, tests and merge
on 2026-11-14. [Delivery status](../development/mcp-project-scopes.md) records the
accepted scope continuation and distinguishes local from hosted verification.

## Accepted project environments continuation

Current status (2026-11-04): Davian authorized completing the hosted deployment.
Environments are deployed and active on `dev-api` at stage version 17 with the
accepted environment capability tuple. The
[hosted rollout record](../development/project-environments-hosted-rollout.md)
records supported SST deployment, guarded activation, verification and remaining
live-validation limits. Earlier holds below are historical. The
[OpenAPI implementation contract](openapi-contract.md) records the subsequent
implementation direction, separate from the earlier library selection.

Davian accepted the [environment packet](drafts/project-environments-review.md)
and [compatibility amendment](drafts/project-environments-compatibility.md) at
`d8be596a2306f2e888ef34e81dfa836bc4b84447` on 2026-10-24.
Evidence 3, Work/Result 2, typed-secret rules and the corrected MCP complete-view
projection are accepted for scoped implementation and local/CI validation.
AWS inventory/preview, deployment, migration and activation remain held for
separate review. OpenAPI production import/validation remains unaccepted.
[Implementation and local verification](../development/project-environments.md).
[Release preparation review](../development/project-environments-deployment-review.md)
pins the merged source and proposes deployment/activation and bounded runtime
gates; all existing live-work holds remain in place.

## OpenAPI implementation continuation

Davian requested continuing with OpenAPI on 2026-11-04 after the
[milestone review](../development/openapi-next-milestone.md). Implementation uses
its recommended defaults: bounded JSON/YAML import/export, preparing candidates,
ready-only publication, frozen cloud response validation, conservative sensitive
suppression, explicit local noncoverage and evidence 4. The
[implementation contract](openapi-contract.md) defines the concrete interfaces
and capability tuple. Validation and deployment status are recorded in the
[development guide](../development/openapi.md). Earlier library-only restrictions
below describe the historical selection decision, not the current request.

### Historical library selection

Davian accepted kin-openapi v0.152.0, santhosh-tekuri/jsonschema/v6 v6.0.3 and
oasdiff/yaml3 v0.0.14 from revised research
`a759851a252db854c7f74ad98ec8114ba2a7b668` on 2026-10-22, authorizing scoped
acceptance recording and PR #14 merge after head/check verification.
The [research and scoped acceptance](../spikes/openapi-library-selection.md)
do **not** accept the proposed production import/validation contract or its
remaining dialect/features, request-generation/DTOs, example/secret policy,
translation, target coverage, sensitive-body suppression, evidence-schema or
operational decisions. Those remain unaccepted; no production implementation,
deployment or AWS changes are authorized by library selection or merge.

## Accepted workflow assertions continuation

Current status: Davian accepted scoped assertions functionality and cleanup from
the retained A–G/H–L evidence at `4ffdaaf4cfb569a349ebd16ca739d8deb15aa973`, including
the nine read-only OPTIONS stop-guard failures. Implementation and the authorized
pinned dev-api deployment/activation are complete. The [PR review record](../development/workflow-assertions-pr-review.md)
separates this acceptance from the subsequent
[tooling correction and hosted validation](../development/browser-meter-stop.md).
Earlier holds below are historical. No
additional live work is authorized by closeout.

The accepted contract and subsequent rollout chronology follow.

Davian accepted the [workflow assertions contract](workflow-assertions-contract.md)
at `31de3929aa1423c25b264d9e459aec48728e1c90`, including its lossless numeric DTO
and MCP legacy projection. Scoped cloud-workflow implementation, local tests and
verification, API-contract synchronization and Trello updates are authorized.
Numeric expectations use tagged decimal strings preserved through browser/API,
frozen storage, reopening, unrelated edits and whole-run reruns. The separately
authorized [deployment review](../development/workflow-assertions-deployment-review.md)
records read-only inventory and a guarded SST preview of implementation
`55cd061c0f6607037ebd61e200fe54ab296237c4`. Deployment, capability activation and
genuine runtime tests remain on hold for separate review.
Davian accepted that deployment approach, including closure and rollback
limitations. The [execution preparation package](../development/workflow-assertions-execution-package.md)
pins clean artifacts and a fresh equivalent preview, provides a guarded
read-only-default activator and bounds future runtime tests. Deployment, stage
writes, activation and target requests remain held. Davian accepted that execution
preparation at `c9f55d4980e24c1ec8d57e96a722fd06f7f0271f` and approved the
controlled-fixture extension. The [fixture-inclusive final review](../development/workflow-assertions-fixture-review.md)
records its local tests, refreshed clean release/preview and updated activator
pins. Deployment, stage closure, activation, identity creation and live target
requests remain held; the 28-step/two-identity/two-project/$1 campaign is unchanged.
Davian subsequently accepted final packet `7b5e847b6929e1b0006aede823fcb43b1926b9f8`
and authorized its scoped rollout and bounded runtime campaign. The
[rollout record](../development/workflow-assertions-rollout.md) reports the actual
attempt: genuine legacy A completed, but the exact reviewed activator rejected
settled `published` outboxes because it expects `sent`. Execution stopped before
closure/deployment/activation; normal disposable-fixture cleanup and its proof
are recorded separately. The guard was not bypassed or changed. Further rollout
requires review of that tooling incompatibility and revised fixture allowance;
the existing stop/no-reopen/no-replay and broader fault/PITR boundaries remain.
The [replacement execution review](../development/workflow-assertions-replacement-execution.md)
corrects the outbox proof against actual terminal jobs and immutable publication,
with an actual local-maintenance regression. It proposes one replacement pair
(four identities/projects cumulative), carries the prior two steps/sends into
the unchanged cumulative 28-step/28-send ceilings and retains unknown historical
AWS-read/billing totals. Application ZIPs/manifest are unchanged. Deployment,
closure, activation, identity/project creation and live requests are held for
review; this correction task performs local verification only.
Davian accepted that replacement and conditionally authorized execution after
complete operator attempt metering. The [metered replacement record](../development/workflow-assertions-replacement-rollout.md)
reports its stop on a legacy-A status GET 503 before closure/deployment/activation.
The run later proved completed without replay; both disposable pairs are now
cleaned, with four cumulative consumed steps/sends. Unknown historical reads and
billing remain unknown. The [local diagnosis and GET-only polling correction](../development/workflow-run-get-503-diagnostic.md)
reproduces stale transactional-read rejection and a successful fresh read,
without establishing the historical cause. Its bounded operator retry helper
changes no application release and authorizes no new live execution.
Davian accepted that reader correction and authorized one final attempt. The
[final rollout record](../development/workflow-assertions-final-rollout.md)
reports the unchanged pinned release deployed and active at version 15,
savedRequests8/assertions1, with preserved generation and verified IAM/platform
controls. Genuine A–G passed; a fail-closed browser transport denial stopped
execution before H admission. Both provider users and the second project are
proved cleaned; the first physical cascade and final post-cleanup accounting
remain unverified within the bounded window. All live calls stopped. No campaign
restart or further execution is authorized by unused admission capacity.
The later [focused cleanup verification](../development/workflow-assertions-cleanup-verification.md)
proves the first project's current physical cleanup and current accounting
consistency. It preserves the missing historical readbacks. Collector corrections
and the complete pinned-browser authentication flow passed local metered tests;
H–L remain held, with no redeployment or A–G replay.
Davian subsequently authorized the H–L-only continuation from `2c9c24b`, with one
additional disposable owner/project and the retained bounds. Its
[preflight record](../development/workflow-assertions-hl-rollout.md) reports a stop
before resource creation: stage monthly count22/version52/reserved3302 differs
from the retained count20/version48/reserved0. Attribution is unestablished;
H–L remain unperformed, with known campaign totals18steps/16sends unchanged.
The [instructor-cleanup continuation](../development/workflow-assertions-hl-continuation.md)
observed the existing deletion and reconciled monthly22/version54/storage0,
preserving both instructor dates. Full preflight passed, then browser authoring
stopped before H admission. The additional disposable owner/project was normally
cleaned; operator driver corrections passed local pinned-browser tests. H–L
remains unperformed, known steps/sends remain18/16, and seven cumulative disposable
identities/projects have been created and cleaned. The application pins are unchanged.
The authorized replacement subsequently completed H–L and normal cleanup against the unchanged deployed release: [runtime and cleanup packet](../development/workflow-assertions-hl-replacement.md). Cumulative campaign admissions/sends are 28/24; instructor charges are preserved separately. The frozen audit retains nine read-only OPTIONS transport failures as an explicit review gap; the browser teardown correction passed locally only. No remaining reserve submissions or inferred authorization for further live work.
The [implementation guide](../development/workflow-assertions.md) distinguishes
local fixtures from actual deployment/runtime evidence.

## Authorized development-data reset

Davian authorized clearing all development accounts and live application data on
2026-10-19 to repeat genuine signup with existing test emails. The
[reset record](../development/development-data-reset.md) distinguishes this
intentional data/accounting reset from the earlier deployment preservation
checks. Infrastructure, capability schemas, recovery generation, Free plan,
quotas and concurrency are preserved. The close/reopen maintenance fence
advances the durable stage version from 11 to 13 without schema activation.

## Accepted frontend hosting continuation

Davian accepted [frontend-hosting contract `6b026a7`](frontend-hosting-contract.md),
including the AWS-hostname TLS limitation, development-only Cognito default
sender exception, release retention and costs. Scoped static hosting/CORS/public
configuration implementation, local tests and documentation synchronization are
authorized, as are read-only AWS inventory and SST preview using the verified
existing bootstrap. Davian subsequently approved scoped development/demo
hosting deployment including `21c24be` and the refreshed preview, plus a harmless
public-marker A→B→A exercise. The host is
https://d2kpq905qyh9zg.cloudfront.net. No schema activation or general-public
signup launch is authorized. Bootstrap replacement, plan upgrades, quota and
concurrency changes remain prohibited. The
[deployment record](../development/frontend-hosting-validation.md) separates
actual AWS/hosted checks from Davian’s 2026-10-19 operator-reported auth, request/
redaction, deletion and MCP successes. The development/demo slice is accepted;
Davian subsequently reported successful local-agent execution against a local echo
endpoint, redacted response fields and revocation. Omitted cases were accepted
without individual verification. [Implementation details](../development/frontend-hosting.md)
retain the original preview and review boundaries.

## Accepted read-only MCP continuation

The [accepted stored OpenAPI result tool](read-only-mcp-contract.md#accepted-stored-openapi-result-tool--november-28-2026) adds execution-level contract checks to the MCP catalog.

Davian accepted [the read-only MCP contract](read-only-mcp-contract.md) at
`2d8d43c`, including initial evidence limits and local-storage tradeoffs.
Scoped foreground Go stdio, separate browser-managed scoped credentials,
seven tools, hosted authorization/audit and cleanup integration, API-contract
synchronization, tests and AWS preview/cost preparation are authorized.
Davian subsequently approved scoped development deployment and guarded
activation, including `916ea23`. Development is active at savedRequests7/MCP1,
version 11 at activation, with recovery generation/accounting/existing capabilities
preserved then. The later authorized data reset above advances version to 13.
The [deployment record](read-only-mcp-validation.md) separates genuine AWS results
from installed-Codex fixture tests and Davian's 2026-10-16 deployed-client
connection/read/redaction/revocation confirmation.

## Accepted sequential workflow continuation

The [cloud-only sequential workflow packet](sequential-workflows-contract.md)
was accepted by Davian at `25158b7`. Scoped cloud implementation, API-contract
synchronization, local validation and deployment/activation preview are authorized.
Davian subsequently approved scoped development deployment and guarded
activation, including correction 527dd09. Development is active at
savedRequests6/sequentialWorkflows1 with the existing recovery generation.
The [implementation/validation guide](../development/sequential-workflows.md)
records fixture results, approved AWS scope and genuine validation status.
Implementation and validation status remain separate from acceptance.

## Accepted cloud execution continuation

Davian accepted the [single saved-request cloud execution contract](cloud-execution-evidence-contract.md)
on 2026-10-08, including source-bound submission/rerun idempotency, evidence
encoding and prepublication API/Lambda size checks. Implementation, scoped
AWS deployment and validation are authorized; unperformed checks remain pending.
This acceptance does not claim execution is already implemented or verified.

## Accepted W1 baseline

The concrete [W1 system design](w1-system-design.md),
[DynamoDB model](w1-data-model.md), and
[decision sheet](w1-review-decisions.md) were accepted by Davian Hernandez at
commit `1fba942`, including their documented defaults. ADR 0002 is Accepted.
They distinguish repository foundations and completed spike evidence from
planned product behavior. Acceptance does not authorize deployment or
implementation. The [synchronization record](w1-acceptance-sync.md) records
external updates and genuinely new contract choices still proposed for review.

Kurier's architecture is a planning baseline. It should evolve when spikes,
security review, or vertical-slice delivery provide better evidence.

## Components

- A React and TypeScript web application presents request authoring, execution
  status, and sanitized evidence.
- A Go API handles authenticated application requests and persists durable
  metadata in DynamoDB through accepted Lambda handlers.
- A Go execution worker consumes queued jobs, performs remote API requests, and
  writes immutable, deliberately redacted evidence.
- A Go local agent will execute requests that require access to a developer's
  machine or private network. A future MCP interface will expose only
  deliberately sanitized evidence to coding agents.

The revised W1 topology uses CloudFront for web delivery, Go Lambda handlers
behind HTTP API Gateway, DynamoDB metadata/protected envelopes, SQS execution
wakeups, and private S3 sanitized evidence. It is recorded in
[accepted ADR 0002](../decisions/0002-serverless-persistence-topology.md), not
deployed or runtime-tested. SST 4 with TypeScript is the
selected infrastructure framework following the compute/frontend and database
viability spikes. GitHub Actions is the accepted CI/CD entry point.

## Trust and data boundaries

Request credentials are sensitive by default. Authorization headers, cookies,
credential headers, and user-designated secrets must be redacted before logs,
persistence, evidence artifacts, or MCP responses are produced. Evidence should
be immutable and traceable to an execution without retaining unneeded secrets.

The local agent is a separate trust boundary: it should bind locally by
default, require explicit authorization, and reveal the minimum information
needed by the hosted platform.

## Restore, limits and dispatch boundaries

Davian selected the MVP recovery exception: restoring an earlier point may
lose later changes and restore later-deleted projects/items. Show actual restore
timestamp(s) and this warning; deletion does not survive every restore. No
independently preserved anti-resurrection deletion journal. Normal access denial,
upload fencing, tombstones and orphan cleanup remain. Before reopening reconcile
Control, Protected and S3; missing evidence is unavailable, not fabricated.
Restored queued/running work and OUT must not automatically replay HTTP; require
deliberate new submissions/reruns under the accepted recovery gate.

Accepted size defaults are 64 KiB complete saved request configuration, 64 KiB
complete frozen execution configuration and independent 64 KiB resolved body;
2 MiB response wire-read and decompressed bounds, and 4 MiB complete encoded
evidence/API/local-upload caps. All configuration fields/serialization count.
No large request-body S3 subsystem in MVP. Accepted fast SQS notification after
durable commit improves cloud dispatch opportunity; durable OUT and scheduled
delivery recover failure/uncertainty without extra jobs or automatic HTTP replay.

## Current state

The separately authorized [users/projects local slice](users-projects-contract.md)
now implements seven routes, verified-identity ownership, conditional DynamoDB
Local writes and resumable empty-project cleanup. See [setup/tests](../development/local-ownership.md).
It is a local HTTP adapter, not a Lambda deployment or full cross-store cascade.
Actual Local integration tests do not establish Cognito/IAM/GSI propagation or
AWS recovery semantics. Other product components remain planned.

Local process foundations and isolated, removable infrastructure-spike
definitions remain; no deployment was performed by the ownership task. PostgreSQL is
available through Docker Compose, while an isolated Fargate spike proved
private RDS PostgreSQL connectivity, secure credential delivery, TLS, and a
versioned migration. Product services are not connected to PostgreSQL yet.
Queueing, evidence storage, public custom-email readiness and redaction remain
future work. Development Cognito authentication is covered below; fixture token
verification alone is not cloud authentication.

## Cognito browser/local projects continuation

The [development guide](../development/cognito-local-projects.md) records React
auth/project integration, local CORS and real browser-to-Go/DynamoDB tests using
a test-only Cognito fixture. The `dev-auth` SST stage contains authentication
only. Davian authorized Cognito default email for development; custom SES
public-signup readiness remains future work. Davian accepted Essentials with one-day rotating refresh after AWS's
Lite/rotation feature conflict was verified. See the guide
for current cloud/email validation gaps; fixture tests are not real Cognito.

## Saved requests continuation

Davian accepted the [saved-request contract](saved-requests-contract.md) on
2026-10-07, including partial PATCH clearing/whole-collection replacement.
The authorized public-only request slice implements five additional routes and
React authoring in the existing development API/Control resources. Credentials
and user-designated secrets fail closed until encrypted storage/reference
eligibility exists. Complete normalized saved configuration remains <=64 KiB.
Request revision CAS and project gate CAS protect writes/deletion.

The explicit savedRequestsSchemaVersion=1 stage capability replaces the legacy
empty-project-only marker without resetting recovery generation. Scheduled
cleanup drains recognized requests/tombstones in resumable bounded transactions,
preserves unknown children and retains the strong whole-partition completion
proof. Local and actual AWS integration passed; genuine browser status is
recorded separately in [the development guide](../development/saved-requests.md).
Execution, Protected, workflows and full cross-store cleanup remain planned.

## Protected saved-request continuation

The [protected saved-request contract](protected-request-secrets-contract.md)
is accepted, including project-owned lifecycle, explicit shared replacement and
revocation, stable binding identity, envelope encryption, limits and two-table
cleanup. Preserve cannot introduce a binding. Defined URL checks cover named
credential patterns and unsupported modes, not arbitrary embedded secrets.

The authorized development slice provisions Protected and the annual-rotation
stage KMS key and extends existing API/cleanup Lambdas. Request revisions,
project gates and recovery generation remain authoritative. See
[actual validation and remaining gaps](../development/protected-request-secrets.md).
Execution, outbound HTTP, evidence, workflows and local-agent delivery remain
outside this slice. Earlier public-only descriptions record their historical
baseline; this continuation supersedes those secret-storage limits.

## Evidence pinning continuation

Davian accepted the [evidence pinning contract](evidence-pinning-contract.md) at
`03a36c8` with UI wording “Protected from automatic expiry while pinned.” Scoped
standalone API/accounting/cleanup/React implementation and API contract
synchronization are authorized. Davian subsequently approved the scoped
development deployment and guarded activation at `e6b964f`; see the
[actual validation record](evidence-pinning-validation.md). Preserve the Free
plan, account quota and existing
concurrency settings. [Validation and deployment review](../development/evidence-pinning.md)
distinguishes local/fixture checks, completed AWS/runtime validation and remaining gaps.

## Accepted local-agent continuation

Davian accepted the [local-agent execution contract](local-agent-execution-contract.md)
at `585d5b3` on 2026-10-13. Scoped foreground Go agent, browser-authorized pairing,
local execution/result receipts, shared evidence/pinning/cleanup, React controls,
API-contract synchronization and local validation are authorized. AWS preview
and refreshed costs were reviewed; Davian subsequently approved scoped dev-api
deployment/activation including `14323d8`. See the
[actual deployment and validation record](../development/local-agent-execution.md)
for capability 5/local 1, preserved generation/accounting, real AWS checks and
prepared operator browser/private-LAN checks. Design acceptance and runtime
validation remain distinct.
