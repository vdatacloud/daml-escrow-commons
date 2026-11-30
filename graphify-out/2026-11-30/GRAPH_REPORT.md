# Graph Report - daml-escrow-commons  (2026-11-29)

## Corpus Check
- 153 files · ~71,967 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .ttf 5, (none) 4)

## Summary
- 1080 nodes · 2839 edges · 66 communities (56 shown, 10 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 282 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ead1aa6d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- shortid.go
- orgsetup.go
- widget.json
- authorize_test.go
- scrub.go
- context.Context
- Releasing
- metering.go
- CLAUDE.md
- /commons-contribution
- daml-escrow-commons
- Operation
- install-git-hooks.sh
- github.com/vdatacloud/daml-escrow-commons
- authority.go
- Refs
- apierror_test.go
- next-version.sh
- test-next-version.sh
- apierror.go
- field.go
- auditref_test.go
- canton.go
- approval_test.go
- authn_test.go
- go_pkg_net_http
- testing.T
- smtptest.go
- Git and CI
- cantonid.go
- time.Time
- pull_request_template.md
- smtptest_test.go
- render.go
- deliver.go
- go_pkg_strings
- Issuer
- agreementsig_test.go
- Repositories
- http_test.go
- legalorders/legalorders.go
- go_pkg_fmt
- encoding/json.RawMessage
- ClientPolicy
- MockServer
- bench_test.go
- field_test.go
- logging_test.go
- erasure.go
- go_pkg_errors
- audit.go
- fields.go
- go_pkg_testing
- logging.go
- LoadDirectory
- New
- signin.go
- go_pkg_context
- notify.go
- mock.go
- cancel.go
- go_pkg_time
- legalorders/legalorders_test.go
- Registry

## God Nodes (most connected - your core abstractions)
1. `Operation` - 47 edges
2. `Issuer` - 28 edges
3. `Refs` - 25 edges
4. `Store` - 21 edges
5. `Stream` - 21 edges
6. `Topic` - 17 edges
7. `New()` - 16 edges
8. `MockServer` - 16 edges
9. `Principal` - 15 edges
10. `New()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `Failed` --references--> `Error`  [EXTRACTED]
  operation/operation.go → apierror/apierror.go
- `Operation` --references--> `Error`  [EXTRACTED]
  operation/operation.go → apierror/apierror.go
- `Middleware()` --calls--> `New()`  [EXTRACTED]
  authn/middleware.go → apierror/apierror.go
- `TestErr()` --calls--> `New()`  [EXTRACTED]
  operation/operation_test.go → apierror/apierror.go
- `SigningDetails` --references--> `Fingerprint`  [EXTRACTED]
  apierror/canton/canton.go → cantonid/cantonid.go

## Import Cycles
- None detected.

## Communities (66 total, 10 thin omitted)

### Community 0 - "shortid.go"
Cohesion: 0.33
Nodes (7): TestShortID(), Field, decodeInto(), Error, ShortID(), ShortIDs(), shortValue()

### Community 1 - "orgsetup.go"
Cohesion: 0.60
Nodes (3): Check, Setup, Status

### Community 2 - "widget.json"
Cohesion: 0.17
Nodes (11): minLength, type, properties, name, quantity, minimum, type, required (+3 more)

### Community 3 - "authorize_test.go"
Cohesion: 0.10
Nodes (23): signer(), TestOIDCVerifierReadsClaims(), TestOIDCVerifierRefuses(), token(), claims, fakeVerifier, NewOIDCVerifier(), NewOIDCVerifierWithKeys() (+15 more)

### Community 4 - "scrub.go"
Cohesion: 0.09
Nodes (44): keyInfo, Rule, RuleFunc, TestServiceRules(), DefaultRules(), isRef(), keyOf(), KeyRedact() (+36 more)

### Community 5 - "context.Context"
Cohesion: 0.08
Nodes (42): Newf(), RequestIDFrom(), TestActorMiddleware(), TestMiddleware(), TestRequireScope(), ctxKey, ActorMiddleware(), devPrincipal() (+34 more)

### Community 6 - "Releasing"
Cohesion: 0.18
Nodes (10): 1. Prerequisites (one-time, per machine that will `go get` this module), 2. Decide the version bump, 3. Tag and push, 4. Publish the GitHub release, 5. Update consumers, Automated (default), Future automation, Major releases (+2 more)

### Community 7 - "metering.go"
Cohesion: 0.11
Nodes (22): ChargeBearer, CommandOutcome, LedgerCommandEvent, requireBaseUnits(), requireDecimal(), NetworkFeeEvent, NetworkFeePayer, Rail (+14 more)

### Community 8 - "CLAUDE.md"
Cohesion: 0.22
Nodes (7): Architecture, Commands, Conventions carried over from `daml-escrow` / `daml-escrow-cms`, Cross-repo context, graphify, Project Overview, Relationship to the other repos

### Community 9 - "/commons-contribution"
Cohesion: 0.33
Nodes (5): /commons-contribution, How to add something, Removing something, When NOT to add something, When to promote code into commons

### Community 10 - "daml-escrow-commons"
Cohesion: 0.33
Nodes (5): daml-escrow-commons, Status, Using this module, What's here, What's NOT here, and won't be

### Community 11 - "Operation"
Cohesion: 0.05
Nodes (46): Cancel(), Failed, Links, MemoryStore, Operation, CanTransition(), CommandID(), LinksFor() (+38 more)

### Community 14 - "authority.go"
Cohesion: 0.44
Nodes (7): Auth(), Handler(), Logging(), NewReport(), TestReport(), Report, StandIn

### Community 15 - "Refs"
Cohesion: 0.24
Nodes (4): Compute(), Kind, Refs, cacheKey

### Community 16 - "apierror_test.go"
Cohesion: 0.14
Nodes (21): New(), Parse(), golden(), init(), TestCanonical_Golden(), TestCanonical_Properties(), TestDetailsInto(), TestError_IsAGoError() (+13 more)

### Community 18 - "test-next-version.sh"
Cohesion: 0.70
Nodes (4): c(), expect(), test-next-version.sh script, tg()

### Community 19 - "apierror.go"
Cohesion: 0.16
Nodes (9): CodeForStatus(), encode(), Error, sortedJSON(), TestCodeForStatus(), ValidCode(), Detail, Upstream (+1 more)

### Community 20 - "field.go"
Cohesion: 0.24
Nodes (10): ErrUnknownField, child(), contains(), Registry, lookupRef(), mergeProperty(), resolveNode(), splitPointer() (+2 more)

### Community 21 - "auditref_test.go"
Cohesion: 0.36
Nodes (9): New(), Parse(), TestAllAndParse(), TestInstitution(), TestKeyed(), TestKeyedFailsClosed(), TestPlainInDevelopment(), TestRefsCache() (+1 more)

### Community 23 - "canton.go"
Cohesion: 0.15
Nodes (17): ExpectedHash(), ForParty(), FromError(), FromLedgerError(), GRPCCodeName(), ParseLedgerError(), Signing(), TestFromError() (+9 more)

### Community 24 - "approval_test.go"
Cohesion: 0.29
Nodes (11): Check(), Decisions(), cases(), generate(), TestCheckRefusals(), TestDecisions(), TestDecisionsGolden(), Decision (+3 more)

### Community 26 - "authn_test.go"
Cohesion: 0.15
Nodes (9): TestClientPolicyFilter(), TestParseClientPolicy(), personKind(), refLogger(), TestPersonKind(), TestRefScrubCore(), TestRefScrubCoreClear(), TestRefScrubCoreDevelopment() (+1 more)

### Community 27 - "go_pkg_net_http"
Cohesion: 0.06
Nodes (27): Getter, TestWait(), Wait(), WaitOptions, Get(), containsByte(), jsEncodeURIComponent(), TestGetKeepsInvalidEscaping() (+19 more)

### Community 28 - "testing.T"
Cohesion: 0.16
Nodes (16): TestErasureRequestWireNames(), TestLegalOrderWireNames(), TestSigninWireNames(), RetentionPeriod(), TestLedgerCommandEvent_Timing(), TestLedgerCommandEvent_Traffic(), TestLedgerCommandEvent_Validate(), TestNetworkFeeEvent_SpotPrice() (+8 more)

### Community 29 - "smtptest.go"
Cohesion: 0.19
Nodes (6): readPart(), WithMaxSize(), WithOnMessage(), Content, Message, Option

### Community 30 - "Git and CI"
Cohesion: 0.40
Nodes (4): Branch protection, Doing it, Git and CI, Policy

### Community 31 - "cantonid.go"
Cohesion: 0.13
Nodes (16): Classify(), FingerprintOf(), Fingerprint, PartyID, MustParsePartyID(), ParseFingerprint(), ParsePartyID(), Short() (+8 more)

### Community 32 - "time.Time"
Cohesion: 0.31
Nodes (7): LegalOrder, LegalOrderEvent, LegalOrderTarget, LiftLegalOrderResponse, ListLegalOrdersRequest, OrderContact, RecordedLegalOrder

### Community 33 - "pull_request_template.md"
Cohesion: 0.40
Nodes (4): Architecture impact, Security, Summary, Tests

### Community 34 - "smtptest_test.go"
Cohesion: 0.31
Nodes (8): NewMockServer(), start(), TestMockServer_FailWith(), TestMockServer_Protocol(), TestMockServer_RecordsWhatNetSMTPSends(), TestMockServer_SinglePart(), TestMockServer_TooBig(), TestNewMockServer_DevOnly()

### Community 35 - "render.go"
Cohesion: 0.15
Nodes (3): Fake, Renderer, Typst

### Community 36 - "deliver.go"
Cohesion: 0.32
Nodes (9): Artifact, checkName(), Deliver(), artifacts(), TestDeliver_ManyIsDeterministicZip(), TestDeliver_One(), TestDeliver_RefusesBadNames(), Zip() (+1 more)

### Community 37 - "go_pkg_strings"
Cohesion: 0.12
Nodes (10): requestIDKey, parseCase, TestWireNames(), TestCancellable(), TestErr(), TestNotCancellableGolden(), Ref(), TestRef() (+2 more)

### Community 38 - "Issuer"
Cohesion: 0.08
Nodes (11): Write(), Writer, authCode, Issuer, codeStore, Issuer, httpHandlerFunc(), writeJSON() (+3 more)

### Community 39 - "agreementsig_test.go"
Cohesion: 0.07
Nodes (47): AgreementCanonical(), AgreementHash(), AgreementMessage(), checkID(), invalid(), agreementCases(), agreementJSON(), flipS() (+39 more)

### Community 41 - "http_test.go"
Cohesion: 0.16
Nodes (19): NewHTTPSender(), staticToken(), TestHTTPSender_RefusesAnInvalidMessageWithoutCalling(), TestHTTPSender_SendsAndReadsTheReceipt(), TestHTTPSender_Status(), TestHTTPSender_StatusAnswersToTheRelay(), TestHTTPSender_TransportFailuresAreRetryable(), TestNewHTTPSender_Refusals() (+11 more)

### Community 42 - "legalorders/legalorders.go"
Cohesion: 0.17
Nodes (10): CaseRequest, EventRequest, ValidCase(), validNotifyAfter(), Lifted, LiftRequest, Recorded, RecordedEvent (+2 more)

### Community 43 - "go_pkg_fmt"
Cohesion: 0.21
Nodes (6): refusal(), WithHTTPClient(), HTTPOption, HTTPSender, Receipt, TokenFunc

### Community 44 - "encoding/json.RawMessage"
Cohesion: 0.43
Nodes (4): draftVector, Case, Detail, Event

### Community 45 - "ClientPolicy"
Cohesion: 0.33
Nodes (4): ClientPolicy, options, NewClientPolicy(), ParseClientPolicy()

### Community 46 - "MockServer"
Cohesion: 0.19
Nodes (3): path(), readData(), MockServer

### Community 47 - "bench_test.go"
Cohesion: 0.54
Nodes (6): benchCore(), benchLine(), BenchmarkRawZap(), BenchmarkShapingCore(), benchRefs(), TestShapingAllocs()

### Community 48 - "field_test.go"
Cohesion: 0.39
Nodes (6): loadFields(), TestField_Errors(), TestField_KeepsOwnDescriptionAndRefKeywords(), TestField_RefFailures(), TestField_Resolves(), TestField_Root()

### Community 49 - "logging_test.go"
Cohesion: 0.36
Nodes (8): fieldMap(), observed(), spanCtx(), TestAccessLogServerError(), TestFromContext(), TestScrubCore(), TestScrubCoreWith(), stringer

### Community 50 - "erasure.go"
Cohesion: 0.29
Nodes (6): ErasureRequest, ErasureRequestID, ListErasureRequests, RefuseErasureRequest, SubmitErasureRequest, VerifyErasureRequest

### Community 52 - "audit.go"
Cohesion: 0.27
Nodes (9): ActiveHolds, AuditIdentity, AuditRef, AuditRefsOf, LegalHold, Resolution, ResolveAuditRefs, ResolvedRef (+1 more)

### Community 53 - "fields.go"
Cohesion: 0.31
Nodes (7): accountNumber, Account(), Party(), Subject(), User(), personID, TestTypedFields()

### Community 54 - "go_pkg_testing"
Cohesion: 0.11
Nodes (16): TestAuth(), main(), splitOrigins(), TestSplitOrigins(), New(), TestDevOIDC_ClientCredentials(), TestDevOIDC_SigningSessionClaims(), TestDevOIDC_TokenRequiresSubAndEmail() (+8 more)

### Community 55 - "logging.go"
Cohesion: 0.36
Nodes (7): Config, build(), New(), TestNew(), TestNewIsNotSampled(), zapConfig(), TestNewWithRefs()

### Community 56 - "LoadDirectory"
Cohesion: 0.48
Nodes (6): LoadDirectory(), TestLoadDirectory_CompilesSchemas(), TestLoadDirectory_MissingDirectory(), TestValidate_InvalidPayloadReportsFailures(), TestValidate_UnknownType(), TestValidate_ValidPayload()

### Community 57 - "New"
Cohesion: 0.22
Nodes (12): New(), TestClient_CreatePendingInvitation(), TestClient_CreatePendingInvitation_ServerError(), TestClient_GetByEmail_ServerError(), TestClient_GetByOktaSub_Found(), TestClient_GetByToken_NotFound(), TestClient_ManagesIdentity(), TestClient_ManagesIdentity_ServerError() (+4 more)

### Community 58 - "signin.go"
Cohesion: 0.40
Nodes (5): SigninActionRequest, SigninActionResult, SigninFactor, SigninStatus, SigninStatusRequest

### Community 59 - "go_pkg_context"
Cohesion: 0.20
Nodes (11): CheckFonts(), NewTypst(), TestCheckFonts(), TestFakeIsDeterministic(), TestStr(), Content(), Lit(), Str() (+3 more)

### Community 60 - "notify.go"
Cohesion: 0.27
Nodes (5): Channel, Message, Recipient, Sender, Status

### Community 61 - "mock.go"
Cohesion: 0.36
Nodes (3): actorSlot, cloneMessage(), MockSender

### Community 64 - "legalorders/legalorders_test.go"
Cohesion: 0.50
Nodes (4): TestEventAndLiftValidate(), TestRecordRequestValidate(), TestWireNames(), valid()

## Knowledge Gaps
- **68 isolated node(s):** `signing`, `requestIDKey`, `Error`, `ctxKey`, `github.com/vdatacloud/daml-escrow-commons` (+63 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 188 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **10 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Operation` connect `Operation` to `shortid.go`, `time.Time`, `go_pkg_strings`, `legalorders/legalorders.go`, `go_pkg_fmt`, `encoding/json.RawMessage`, `apierror_test.go`, `apierror.go`, `go_pkg_errors`, `go_pkg_net_http`, `cancel.go`, `go_pkg_time`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **What connects `signing`, `requestIDKey`, `Error` to the rest of the system?**
  _68 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `authorize_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09682539682539683 - nodes in this community are weakly interconnected._
- **Why does `Refs` connect `Refs` to `scrub.go`, `context.Context`, `bench_test.go`, `go_pkg_errors`, `auditref_test.go`, `logging.go`, `authn_test.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `scrub.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08771929824561403 - nodes in this community are weakly interconnected._
- **Why does `statusRecorder` connect `Issuer` to `go_pkg_net_http`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.08166969147005444 - nodes in this community are weakly interconnected._