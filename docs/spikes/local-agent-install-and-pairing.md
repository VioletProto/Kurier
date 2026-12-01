# Guided local-agent installation and pairing

Research completed December 1, 2026. The design below is proposed for review.
[Trello #39](https://trello.com/c/kqa7Vggt) tracks this spike, and
[Trello #35](https://trello.com/c/j5di83sr) tracks delivery.

## Recommendation and supported scope

Start with a standalone, signed, per-user Windows 11 x64 MSIX. The user opens
the download in Windows App Installer and starts Kurier Agent from Start.
A small native launcher around the existing Go executor opens the system
browser for approval. All API communication uses outbound HTTPS. Ship with
manual startup and visible running status. Release gates include a trusted
signing identity, an ordinary Windows user install and real runtime validation.

| Platform                                                  | First release scope                                                                                                                                                                        | Evidence today                                                                                                     |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| Windows 11 x64 with App Installer                         | Guided setup. Validate Edge and Chrome without test flags. Use platform hints to suggest the asset and offer explicit selection if hints are missing. App Installer enforces architecture. | Agent cross-build recorded. Windows 11 served as a separate LAN target while the agent ran on Linux.               |
| Linux x64                                                 | Documented manual CLI. Graphical packaging can follow.                                                                                                                                     | Real Linux process against a separate LAN device and controlled crash/restart with fixture TLS and DynamoDB Local. |
| macOS, Windows Arm64, WSL, other Linux targets and mobile | Guided setup unavailable. Retain existing development workflows.                                                                                                                           | macOS Arm64 cross-build recorded. Installed native runtime and credential behavior remain unverified.              |

The [runtime record](../development/local-agent-execution.md) details what was
tested. The [platform follow-up](https://trello.com/c/YOmvRS2J) owns runtime
support confirmation. Future macOS delivery would need a packaging, signing,
Keychain and private-network validation decision.

| Option                                | Finding                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Signed installer and native launcher  | Recommended. The browser can download a package, and the OS handles the user's install and launch actions. The launcher opens a fixed HTTPS verification page. [MSIX signing](https://learn.microsoft.com/windows/msix/package/signing-package-overview)                                                                                                                                                                                                                                                       |
| Browser launch of an installed helper | A custom scheme could ask the OS to launch a handler after a user gesture. Handler selection, browser prompts and absent or blocked registration complicate detection and recovery. Loopback adds a listening service, rebinding checks and browser local-network permission. An app-initiated browser handoff avoids these dependencies. [Native app redirects](https://www.rfc-editor.org/rfc/rfc8252.html#section-7), [Chrome Local Network Access](https://developer.chrome.com/blog/local-network-access) |
| Bundle with a desktop app             | A wrapper could expose install discovery and private IPC, at the cost of tying agent releases to UI, webview and desktop authentication. An installed web app still runs under browser rules. A future wrapper can surface the same launcher and pair against the same account slot. [Desktop feasibility spike](https://trello.com/c/atEniUxB)                                                                                                                                                                |

## Consent and setup

1. In account Settings, **Set up Kurier Agent** explains the per-user install
   and the agent's ability to contact approved local services. Offer **Download
   for Windows** and **Open Kurier Agent from Start**. Browser status describes
   pairing and presence. The installed launcher detects local enrollment,
   version and process state. Windows App Installer shows the expected publisher
   and obtains install consent. The user opens the installed Start entry.
2. In the launcher, **Connect this device** opens hosted Settings and displays a
   short comparison code. The browser asks the user to confirm the same code on
   the app they just opened. The user compares visually with no typing or
   copying. Both surfaces offer **Cancel**.
3. In the browser, show the signed-in account, device label, **All current and
   future projects you own** and the 1–16 exact destinations and address classes.
   Reuse the existing destination editor. Explain that authorized runs may
   deliver protected inputs, the scope is immutable, pairing lasts 30 days,
   and revocation cannot recall a sent request. **Approve pairing** freezes the
   scope. Existing per-run Local and HTTP-secret consent still applies.
4. In the launcher, show the approved account hint and full scope. **Pair and
   start** consents to storing the device credential in the current Windows
   profile and to running the agent now. Show **Connected** after session
   validation and secure storage. The browser shows **Approved. Finish in Kurier
   Agent**, then **Paired. Waiting for agent** until the existing poll presence
   check succeeds. Presence can lag and conveys no execution authority.

## Package and device lifecycle

- Build the x64 package from a pinned Go toolchain and commit in release CI.
  Publish a versioned GitHub Release asset, SHA-256 and provenance attestation
  for the signed bytes. Verify the digest and expected repository/workflow
  before publishing its Settings link. Windows validates the signature and
  the user checks the expected publisher shown in Settings. Validate timestamp,
  trusted certificate chain, package identity and tamper rejection on a clean
  standard-user system. A colocated checksum alone cannot establish publisher
  trust. Keep guided setup unavailable where App Installer or a trusted
  signer is unavailable or policy blocks sideloading. Require ordinary OS
  trust checks without certificate import or warning bypass. [Microsoft package
  signing](https://learn.microsoft.com/windows/msix/package/signing-package-overview),
  [GitHub attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations).
- Persist only a user-scoped DPAPI blob in package LocalState. Use an ACL limited
  to the current user and necessary system access, reject redirected/reparse
  paths, and atomically replace and read back the file. Encrypt the versioned
  token record, API origin and credential ID together. Fail closed on write,
  decrypt or ACL failure. Code running as the same user is inside the device
  trust boundary. [DPAPI](https://learn.microsoft.com/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata),
  [MSIX app data](https://learn.microsoft.com/windows/msix/msix-troubleshooting-guide).
- One launcher/agent per user and package identity. Provide visible **Start**,
  **Stop** and **Disconnect**. On later launches, validate the stored credential
  and require **Start**. Stop ceases new grants and allows in-flight work to
  settle within existing deadlines. Forced exit and OS shutdown use normal
  settlement. Browser close or sign-out leaves the independent agent active.
  Use the current user only. Omit services, firewall exceptions and login startup.
- Ship opt-in, same-publisher signed upgrades from Settings. Stop before
  install, retain compatible LocalState and revalidate before Start. Roll back
  with a signed higher-version package containing known-good compatible code.
  Revoke and re-pair if rollback cannot safely read state. Leave automatic
  updates and downgrade policies outside this release. [MSIX update options](https://learn.microsoft.com/windows/msix/app-installer/update-settings).
- Disconnect stops work, attempts authenticated self-revoke and removes local
  state. If offline, remove local state and instruct the owner to revoke in
  Settings. Document **Revoke agent**, then Windows **Installed apps →
  Uninstall**. Ordinary OS uninstall removes the package and LocalState.
  Server revocation needs a separate connection. Verify storage removal and a
  clean reinstall on Windows. [MSIX uninstall](https://learn.microsoft.com/windows/msix/desktop/managing-your-msix-deployment-enterprise).

## Proposed API amendment

Keep the [Settings contract](../architecture/connection-settings-contract.md)
and the [execution contract](../architecture/local-agent-execution-contract.md).
Add version 1 of guided enrollment and reuse the existing agent credential row,
one-active-agent slot, 30-day expiry and scope rules. Use the existing
`all_owned_projects` mode with empty `scopes` and normalized `destinations`.
Manual pair/run/status/unpair and existing fixed-project credentials keep their
wire behavior. The launcher stores only guided-issued credentials. To switch
from a manual credential explicitly revoke and pair again.

All paths below are under `/api/v1`. Require strict uncompressed JSON for DTOs,
an empty body for ID-only operations, no query arguments, and
`Cache-Control: no-store`. Use existing data and fixed-error envelopes.

| Route                                                | Authority and inputs                                                                                                     | Result                                                                                                                                                                                                             |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST /local-agent-enrollments`                      | Native start. `{protocolVersion:1, proofSha256}` uses the base64url digest of a launcher-generated 256-bit random proof. | `201 {attemptId, comparisonCode, expiresAt, pollAfterSeconds:5}`. Generate an independent 128-bit public ID and eight-character comparison code.                                                                   |
| `POST /local-agents/enrollments/{attemptId}/status`  | Owner access JWT and allowed web Origin.                                                                                 | Pending `{state, expiresAt, comparisonCode}`. After approval, bound owner and origin only. Include the safe `localAgentId` once consumed.                                                                          |
| `POST /local-agents/enrollments/{attemptId}/approve` | Same browser guards. Existing account pairing DTO plus `confirmedComparison:true`.                                       | `200 {state:"approved", expiresAt}`. Freeze canonical scope and bind owner, exact web origin and recovery generation.                                                                                              |
| `POST /local-agents/enrollments/{attemptId}/cancel`  | Bound owner JWT and approving origin. Before approval, closing the page ends review and the launcher can cancel.         | `204` if approval is unconsumed.                                                                                                                                                                                   |
| `POST /local-agent-enrollments/{attemptId}/status`   | Native attempt proof.                                                                                                    | `200 {state, expiresAt, pollAfterSeconds}`. While approved, include `{accountHint, webOrigin, name, projectScope, scopes, destinations, approvalVersion}`. After consumption, only safe status and `localAgentId`. |
| `POST /local-agent-enrollments/{attemptId}/claim`    | Native attempt proof and `{approvalVersion}` after local consent.                                                        | `201 {agent, token}` once. Repeated claim yields `409 enrollment_consumed` without the token.                                                                                                                      |
| `POST /local-agent-enrollments/{attemptId}/cancel`   | Native attempt proof.                                                                                                    | `204` after canceling a pending or approved attempt.                                                                                                                                                               |

Use a distinct Authorization scheme such as `Enrollment` with one canonical
base64url proof. Compare its digest in constant time. The launcher uses the
packaged exact HTTPS API origin, TLS verification and no redirects. Launch
only the packaged HTTPS web origin at `/#agent-enrollment=<public-id>`.
Package the exact web/API origin pair for each stage. The recorded development
pair is `https://d2kpq905qyh9zg.cloudfront.net` for browser approval and
`https://8dnymkcoa0.execute-api.us-east-2.amazonaws.com` for API calls.
Resolve both from reviewed stage outputs before building a release.
The public ID only locates the request. It confers no claim or approval authority. No proof,
comparison code, bearer, account or scope goes in a URL. Validate and strip
the fragment before initializing the approval app, keep the ID in memory
through same-page sign-in and set `Referrer-Policy: no-referrer`. Use the
existing frontend entry point and take the user to the approval view after
sign-in. On reload, reopen the page from the launcher. The handoff borrows
from device authorization and human device matching. It requires no callback listener.
[RFC 8628 device flow](https://datatracker.ietf.org/doc/html/rfc8628#section-3.3),
[RFC 8628 remote phishing](https://datatracker.ietf.org/doc/html/rfc8628#section-5.4).

Use POST for browser status so it carries Origin even on a same-origin deployment.
Require the owner access bearer and a single literal allowed web Origin at
the handler and CORS layers. Reject missing, duplicate, opaque and foreign
origins. Approval requires JSON. Browser cookies alone carry no approval
authority. Apply CSP `frame-ancestors 'none'` and omit third-party scripts
on approval. Native routes receive no CORS grants and reject browser Origin
or fetch metadata. The proof governs native authority regardless of headers.
A leaked locator can expose the comparison code to a signed-in user and allow
an approval race. The local review of account and complete scope is required
before claim, so the user can cancel an unexpected approval. This design
assumes trusted software in the local user account and a user comparing the
code from the device they opened.

### Transactions, limits and recovery

- A Control-table attempt row starts pending and expires after ten minutes.
  Require active stage and the recorded recovery generation throughout.
  Enforce expiry in the handler and conditioned transitions independently of
  DynamoDB TTL. Restore invalidates attempts from older generations.
  Approval checks the active owner and empty slot, freezes the canonical scope
  and binds the row to that owner and exact web origin. An identical retry
  returns status. A different owner, origin or scope cannot overwrite approval.
  Browser sign-out clears UI state. A committed approval survives until its
  cancellation, claim or expiry.
- Bound native bodies to 1 KiB, approval to the existing 32 KiB and stored
  scope to 16 KiB. Initially permit five starts per source IP per minute and
  60 per stage per minute using trusted edge source metadata, conditioned
  counters and gateway throttling. Charge each approval once to the existing
  five-per-account-per-hour issuance limit shared with manual pairing. Permit
  one native status request per attempt per five seconds and one in flight per
  launcher. Bound browser status separately to one read per owner and attempt
  per five seconds. Return fixed 429 with Retry-After and validate limits
  under shared IPs.
- In one transaction, consume the approved attempt and reuse the existing
  issuance guards to create the normal credential and claim the account slot.
  Condition on the proof digest, approval version, immutable scope, active
  owner, deadline and stage/generation. Cancel contends on the same version.
  Return fixed 404 for unknown or inaccessible attempts, 410 for verified
  expired attempts, and 409 for stale approval, cancellation or occupied slot.
  Release the bearer only on acknowledged claim and store only the credential
  verifier. Keep safe status and the credential ID until attempt TTL.
- After ambiguous commit or response loss, read the attempt and refresh
  authenticated current-agent status. If a slot was committed without a usable
  bearer, explicitly revoke it in Settings and start again. Never reissue
  the bearer or blindly replace the slot. Cancellation that loses to claim
  uses the same revoke path. A restart loses the proof and recovers through
  Settings status. Prior to claim, offline or interrupted setup can retry
  status with bounded backoff or start a fresh attempt after expiry.
- Before polling, validate the existing agent session against the approved
  scope and securely persist the credential. On validation or storage failure,
  erase partial state and attempt self-revoke. Direct the user to Settings if
  revocation is uncertain. Keep proof and raw bearer out of logs, crash reports,
  environment, argv, clipboard, MCP, evidence and browser storage. Record
  only route templates, safe request IDs and fixed outcomes. Attempt proof
  stays in native memory. The protected device store is the only durable raw
  bearer location.
- Preserve exact destination and address-class checks, project ownership,
  per-run consent, runtime auth, poll and capability routes, lease/fence,
  result publication and retained ACK behavior. Install, upgrade, restart and
  re-pair cannot restore executable bytes following committed dispatch intent.
  An ambiguous send settles as `execution_outcome_unknown`. A rerun requires
  a deliberate new user submission. Pre-intent queue expiry stays distinct.
- Gate enrollment API, storage configuration and Settings release by stage.
  Include optional `enrollmentVersion:1` in the existing authenticated
  `GET /local-agents/current` data when enabled. Settings also needs a pinned
  approved release asset. Missing or unknown versions retain the manual flow.
  Disable new attempts and access to existing attempts when
  the feature is off. TTL drains remaining rows. Keep already-issued agents on
  the current compatible runtime routes. Review recovery and deployment
  changes before activation. Amend the native API Contracts upon acceptance.

## Verification required for delivery

| Layer                         | Pass criteria                                                                                                                                                                                                                                                                                                                                                                                                       |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Protocol and storage fixtures | One winner for concurrent approval/claim/cancel and manual/guided last-slot races, at most one token response under replay, strict expiry with retained rows, stage close/restore, credential separation, wrong proof/origin/account, malformed payload, scope substitution, rate limits, lost response and storage failure.                                                                                        |
| Browser and launcher fixtures | Existing-install instructions and platform selection. Same-page sign-in, reload/reopen, framing denial, keyboard and screen-reader consent, matching codes, account/scope changes, denied consent, offline, interruption and restart. Inspect URL, browser storage, provider/proxy/app logs, and MCP output with disposable secret markers.                                                                         |
| Real Windows 11 x64           | Clean standard-user install, existing install, rejected install and consent, trusted signer and tamper refusal, Start entry and default browser, user-only DPAPI and ACL across users, pause/restart, signed upgrade and rollback, offline disconnect, ordinary uninstall and clean reinstall. Inspect for leftover credentials, elevation or background startup.                                                   |
| Hosted end to end             | With authorized disposable owner/device, verify real sign-in and exact hosted origins, localhost and separate-device LAN with independent send counts, foreign project and destination denial, credential expiry/revoke, MCP separation and evidence redaction. Kill the agent after the target receives one request. Confirm unknown outcome and one total send after restart/re-pair. Revoke and remove fixtures. |
| Compatibility and release     | Verify old manual CLI, legacy fixed scopes and current account pairing, gate-off behavior, package provenance and version compatibility, route/storage preview, and format, lint, build and tests.                                                                                                                                                                                                                  |

Estimate **32–48 active hours** with a production signer and a Windows device
available. Budget 8–12 for package/release, 12–18 for API and browser,
8–12 for launcher/storage, and 4–6 for fixtures, docs and review. Signing
enrollment, device access and hosted validation can extend elapsed time.
Delivery owns implementation and rollout. The platform follow-up owns runtime
support confirmation. The desktop spike can compare bundling against this
standalone baseline.

The spike defines the design and verification plan from the repository and
primary platform documentation. Windows install, signing, browser handoff,
enrollment API, and hosted/runtime checks are delivery work.
