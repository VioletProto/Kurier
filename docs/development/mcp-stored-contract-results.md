# Stored OpenAPI results through MCP

Bridge v1.1.0 adds `get_execution_contract_result` to the installed Codex
catalog. The [accepted interface](../architecture/read-only-mcp-contract.md#accepted-stored-openapi-result-tool--november-28-2026)
defines the output. The [setup guide](read-only-mcp.md#read-stored-openapi-validation-results)
gives a prompt for a completed execution.

## Implementation and local verification

The API reads the published evidence under the existing ownership, scope,
credential, recovery, audit and retention checks. The shared reader verifies
the stored object checksum and the frozen evidence association. The API and
bridge validate the result independently, including each diagnostic code. The
bridge additionally matches the returned project and execution to the request.

Full repository verification and the race-enabled API integration suite passed.
Tests used DynamoDB Local, controlled execution responses and test evidence
storage. They exercised all five states, a fail-closed stored failure, sensitive
response suppression, a capture larger than the complete-view budget, corrupt
evidence, scope and credential changes, deletion, expiry and audit failure.
The installed Linux Codex 0.172.0 retrieved a stored violation using a TLS
fixture. Linux and native Windows CI also exercised the bridge with Codex
0.170.0. [Platform CI](https://github.com/VioletProto/Kurier/actions/runs/46190485169)

## Hosted release

The API release used source `2ab0720` in `dev-api`, account `747336059622`,
region `us-east-2`. The scoped SST preview and deployment replaced the API code
object and updated the existing Lambda. AWS reported the same SHA-256 as the
reviewed package, `UWlRYMAZMb9OPiBQYLiAETrIsYYVkKvu3T0m0YPP19c=`. The
stage remained active at version 21 with MCP schema 2 and SST bootstrap 5.

The [v1.1.0 release](https://github.com/VioletProto/Kurier/releases/tag/mcp-v1.1.0)
published Linux and native Windows x64 executables. The guided frontend release
`645720daf2aafc21a1e11ae1f6bd29d2799bbc45b0eb7691b321e79185f06d91`
updated the asset files, lookup keys and cache invalidation. Readback from the
public site verified the manifest, all five file hashes and the release link.

Installed Linux Codex used the published Linux executable, SHA-256
`739534827df1146f18d5b0d80c19ea06ab90f344c51a2d08ab664e573bb510ae`,
and a disposable selected-project credential against the hosted API. Three
cloud executions produced a passing contract, a failed body check
(`missing_required_property`), and an ordinary request without a contract.
The tool returned `passed`, `failed` and `not_run` respectively. Its checks
agreed with owner evidence. The private property name was absent, and all
three captures had identical hashes before and after the reads.

The live check also verified denial for a same-owner excluded project, a
foreign project, a deleted project and a revoked credential. Hosted Windows
sign-in and real elapsed retention expiry were outside this run. The
[W8 ticket](https://trello.com/c/jQR3w1Zt) tracks the final cleanup readback
for the disposable projects and Cognito identities.
