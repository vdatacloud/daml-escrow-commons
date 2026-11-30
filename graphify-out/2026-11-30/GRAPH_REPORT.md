# Graph Report - daml-escrow-commons  (2026-11-30)

## Corpus Check
- 162 files · ~75,075 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: .ttf 5, (none) 4)

## Summary
- 1132 nodes · 3015 edges · 60 communities (52 shown, 8 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 292 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `bcd619ee`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- shortid.go
- scrub.go
- widget.json
- .Verify
- redact.go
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
- auditref.go
- apierror_test.go
- next-version.sh
- test-next-version.sh
- Error
- field.go
- auditref_test.go
- canton_test.go
- approval_test.go
- go_pkg_testing
- telemetry_test.go
- testing.T
- smtptest.go
- Git and CI
- cantonid.go
- discovery_test.go
- pull_request_template.md
- oidc.go
- Principal
- time.Time
- go_pkg_strings
- Issuer
- agreementsig_test.go
- Repositories
- notify_test.go
- legalorders/legalorders.go
- identityclient.go
- go.uber.org/zap/zapcore.Field
- policy.go
- Claims
- bench_test.go
- field_test.go
- Start
- http_test.go
- wait.go
- apierror/http.go
- orgsetup_test.go
- authorize_test.go
- Errors
- LoadDirectory
- New
- go_pkg_crypto_sha256
- legalorders/legalorders_test.go

## God Nodes (most connected - your core abstractions)
1. `Operation` - 47 edges
2. `Issuer` - 28 edges
3. `Refs` - 25 edges
4. `Store` - 21 edges
5. `Stream` - 21 edges
6. `Principal` - 18 edges
7. `Topic` - 17 edges
8. `New()` - 16 edges
9. `Claims` - 16 edges
10. `New()` - 16 edges

## Surprising Connections (you probably didn't know these)
- `Operation` --references--> `Error`  [EXTRACTED]
  operation/operation.go → apierror/apierror.go
- `Middleware()` --calls--> `New()`  [EXTRACTED]
  authn/middleware.go → apierror/apierror.go
- `TestAccessLog()` --calls--> `RequestID()`  [EXTRACTED]
  logging/logging_test.go → apierror/http.go
- `keyInfo` --references--> `Kind`  [EXTRACTED]
  logging/scrub.go → auditref/auditref.go
- `personID` --references--> `Kind`  [EXTRACTED]
  logging/fields.go → auditref/auditref.go

## Import Cycles
- None detected.

## Communities (60 total, 8 thin omitted)

### Community 0 - "shortid.go"
Cohesion: 0.21
Nodes (10): encode(), sortedJSON(), TestShortID(), Field, decodeInto(), Error, ShortID(), ShortIDs() (+2 more)

### Community 1 - "scrub.go"
Cohesion: 0.34
Nodes (16): keyInfo, Rule, RuleFunc, TestServiceRules(), DefaultRules(), isRef(), keyOf(), KeyRedact() (+8 more)

### Community 2 - "widget.json"
Cohesion: 0.17
Nodes (11): minLength, type, properties, name, quantity, minimum, type, required (+3 more)

### Community 3 - ".Verify"
Cohesion: 0.21
Nodes (11): signer(), TestOIDCVerifierReadsClaims(), TestOIDCVerifierRefuses(), token(), TestServiceClient_DiscoversTheTokenEndpoint(), TestServiceClient_UnreachableIssuer(), Sign(), TestSignAndVerify_RoundTrip() (+3 more)

### Community 4 - "redact.go"
Cohesion: 0.13
Nodes (27): personID, redactAs(), shapeNumber(), ForKey(), Kind, normalize(), Value(), Account() (+19 more)

### Community 5 - "context.Context"
Cohesion: 0.06
Nodes (59): Newf(), RequestIDFrom(), TestActorMiddleware(), TestMiddleware(), TestRequireScope(), ActorMiddleware(), devPrincipal(), looksLikeJWT() (+51 more)

### Community 6 - "Releasing"
Cohesion: 0.18
Nodes (10): 1. Prerequisites (one-time, per machine that will `go get` this module), 2. Decide the version bump, 3. Tag and push, 4. Publish the GitHub release, 5. Update consumers, Automated (default), Future automation, Major releases (+2 more)

### Community 7 - "metering.go"
Cohesion: 0.13
Nodes (21): ChargeBearer, CommandOutcome, LedgerCommandEvent, requireBaseUnits(), requireDecimal(), NetworkFeeEvent, NetworkFeePayer, Rail (+13 more)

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
Cohesion: 0.18
Nodes (12): Links, MemoryStore, Operation, CommandID(), LinksFor(), NewID(), TestIDsAndCommandIDs(), TestWireGolden() (+4 more)

### Community 14 - "authority.go"
Cohesion: 0.25
Nodes (8): Auth(), Handler(), Logging(), NewReport(), TestAuth(), TestReport(), Report, StandIn

### Community 15 - "auditref.go"
Cohesion: 0.17
Nodes (7): Compute(), Kind, Refs, cacheKey, Config, personKind(), TestPersonKind()

### Community 16 - "apierror_test.go"
Cohesion: 0.15
Nodes (21): CodeForStatus(), New(), Parse(), golden(), init(), TestCanonical_Golden(), TestCodeForStatus(), TestDetailsInto() (+13 more)

### Community 18 - "test-next-version.sh"
Cohesion: 0.70
Nodes (4): c(), expect(), test-next-version.sh script, tg()

### Community 19 - "Error"
Cohesion: 0.09
Nodes (8): Error, Detail, Upstream, Failed, NotCancellable, CanTransition(), TestStates(), State

### Community 20 - "field.go"
Cohesion: 0.24
Nodes (10): ErrUnknownField, child(), contains(), Registry, lookupRef(), mergeProperty(), resolveNode(), splitPointer() (+2 more)

### Community 21 - "auditref_test.go"
Cohesion: 0.31
Nodes (10): New(), Parse(), TestAllAndParse(), TestInstitution(), TestKeyed(), TestKeyedFailsClosed(), TestPlainInDevelopment(), TestRefsCache() (+2 more)

### Community 23 - "canton_test.go"
Cohesion: 0.11
Nodes (12): FromError(), GRPCCodeName(), ParseLedgerError(), TestFromError(), TestFromLedgerError_Golden(), TestFromLedgerError_Mapping(), TestLedgerError(), fixture (+4 more)

### Community 24 - "approval_test.go"
Cohesion: 0.29
Nodes (11): Check(), Decisions(), cases(), generate(), TestCheckRefusals(), TestDecisions(), TestDecisionsGolden(), Decision (+3 more)

### Community 26 - "go_pkg_testing"
Cohesion: 0.20
Nodes (4): New(), Shapes(), TestClaims_ProviderShapes(), Shape

### Community 27 - "telemetry_test.go"
Cohesion: 0.08
Nodes (18): Config, failing, Middleware(), Transport(), isURL(), metricOptions(), Propagator(), Setup() (+10 more)

### Community 28 - "testing.T"
Cohesion: 0.13
Nodes (20): TestCanonical_Properties(), TestLogFields_ShortFormsOnly(), TestWireNames(), TestErasureRequestWireNames(), TestLegalOrderWireNames(), TestSigninWireNames(), RetentionPeriod(), TestLedgerCommandEvent_Timing() (+12 more)

### Community 29 - "smtptest.go"
Cohesion: 0.05
Nodes (28): Channel, refusal(), HTTPSender, Message, cloneMessage(), MockSender, Receipt, Recipient (+20 more)

### Community 30 - "Git and CI"
Cohesion: 0.40
Nodes (4): Branch protection, Doing it, Git and CI, Policy

### Community 31 - "cantonid.go"
Cohesion: 0.10
Nodes (24): ExpectedHash(), ForParty(), FromLedgerError(), Signing(), TestSigningDetails(), SigningDetails, Classify(), FingerprintOf() (+16 more)

### Community 32 - "discovery_test.go"
Cohesion: 0.26
Nodes (7): Discover(), serve(), TestDiscover(), TestDiscover_Refuses(), wantErr(), Metadata, ServiceClient

### Community 33 - "pull_request_template.md"
Cohesion: 0.40
Nodes (4): Architecture impact, Security, Summary, Tests

### Community 34 - "oidc.go"
Cohesion: 0.27
Nodes (4): OIDCVerifier, NewOIDCVerifier(), NewOIDCVerifierWithKeys(), Issuer

### Community 35 - "Principal"
Cohesion: 0.24
Nodes (5): ctxKey, fakeVerifier, ClaimsFromToken(), Claims, Principal

### Community 36 - "time.Time"
Cohesion: 0.05
Nodes (45): Response, Status, ActiveHolds, AuditIdentity, AuditRef, AuditRefsOf, ErasureRequest, ErasureRequestID (+37 more)

### Community 37 - "go_pkg_strings"
Cohesion: 0.17
Nodes (6): LookupRequest, goldenCase, ParseLastEventID(), ParseTopic(), TestParseLastEventID(), TestParseTopic()

### Community 38 - "Issuer"
Cohesion: 0.05
Nodes (31): Write(), Writer, authCode, Issuer, codeStore, Issuer, httpHandlerFunc(), writeJSON() (+23 more)

### Community 39 - "agreementsig_test.go"
Cohesion: 0.06
Nodes (52): AgreementCanonical(), AgreementHash(), AgreementMessage(), checkID(), invalid(), agreementCases(), agreementJSON(), flipS() (+44 more)

### Community 41 - "notify_test.go"
Cohesion: 0.27
Nodes (11): NewMockSender(), IsDevelopment(), TestIsDevelopment(), TestMockSender_RecordsOncePerIdempotencyKey(), TestMockSender_SentIsACopy(), TestMockSender_ValidatesAndFails(), TestNewMockSender_RefusedOutsideDevelopment(), TestValidate_AcceptsAWellFormedMessage() (+3 more)

### Community 42 - "legalorders/legalorders.go"
Cohesion: 0.18
Nodes (10): CaseRequest, EventRequest, ValidCase(), validNotifyAfter(), Lifted, LiftRequest, Recorded, RecordedEvent (+2 more)

### Community 43 - "identityclient.go"
Cohesion: 0.17
Nodes (10): Identity, Client, WithTokenSource(), Client, LookupResponse, Option, PendingInvitation, TokenSource (+2 more)

### Community 45 - "policy.go"
Cohesion: 0.29
Nodes (6): TestClientPolicyFilter(), TestParseClientPolicy(), ClientPolicy, options, NewClientPolicy(), ParseClientPolicy()

### Community 46 - "Claims"
Cohesion: 0.28
Nodes (7): DecodeClaims(), Claims, organizationsOf(), TestClaims_Organizations(), TestClaims_Refuses(), uniqueScopes(), Organization

### Community 47 - "bench_test.go"
Cohesion: 0.47
Nodes (7): benchCore(), benchLine(), BenchmarkRawZap(), BenchmarkShapingCore(), benchRefs(), TestShapingAllocs(), NewRefScrubCore()

### Community 48 - "field_test.go"
Cohesion: 0.39
Nodes (6): loadFields(), TestField_Errors(), TestField_KeepsOwnDescriptionAndRefKeywords(), TestField_RefFailures(), TestField_Resolves(), TestField_Root()

### Community 49 - "Start"
Cohesion: 0.25
Nodes (5): Issuer, Start(), TestSeveralOrigins(), TestStartAndMintVerifyWithAuthn(), Token

### Community 50 - "http_test.go"
Cohesion: 0.36
Nodes (8): NewHTTPSender(), staticToken(), TestHTTPSender_RefusesAnInvalidMessageWithoutCalling(), TestHTTPSender_SendsAndReadsTheReceipt(), TestHTTPSender_Status(), TestHTTPSender_StatusAnswersToTheRelay(), TestHTTPSender_TransportFailuresAreRetryable(), TestNewHTTPSender_Refusals()

### Community 51 - "wait.go"
Cohesion: 0.47
Nodes (4): Getter, TestWait(), Wait(), WaitOptions

### Community 52 - "apierror/http.go"
Cohesion: 0.50
Nodes (3): newRequestID(), RequestID(), requestIDKey

### Community 53 - "orgsetup_test.go"
Cohesion: 0.50
Nodes (3): PathFor(), TestFinish(), TestPathFor()

### Community 54 - "authorize_test.go"
Cohesion: 0.08
Nodes (25): main(), splitOrigins(), TestSplitOrigins(), authorizeQuery(), browserIssuer(), challengeOf(), exchange(), signIn() (+17 more)

### Community 56 - "LoadDirectory"
Cohesion: 0.25
Nodes (7): Registry, LoadDirectory(), TestLoadDirectory_CompilesSchemas(), TestLoadDirectory_MissingDirectory(), TestValidate_InvalidPayloadReportsFailures(), TestValidate_UnknownType(), TestValidate_ValidPayload()

### Community 57 - "New"
Cohesion: 0.17
Nodes (15): New(), TestClient_CreatePendingInvitation(), TestClient_CreatePendingInvitation_ServerError(), TestClient_GetByEmail_ServerError(), TestClient_GetByOktaSub_Found(), TestClient_GetByToken_NotFound(), TestClient_ManagesIdentity(), TestClient_ManagesIdentity_ServerError() (+7 more)

### Community 59 - "go_pkg_crypto_sha256"
Cohesion: 0.09
Nodes (14): Fake, CheckFonts(), NewTypst(), TestCheckFonts(), TestStr(), Content(), Lit(), Str() (+6 more)

### Community 64 - "legalorders/legalorders_test.go"
Cohesion: 0.50
Nodes (4): TestEventAndLiftValidate(), TestRecordRequestValidate(), TestWireNames(), valid()

## Knowledge Gaps
- **70 isolated node(s):** `signing`, `requestIDKey`, `Error`, `ctxKey`, `github.com/vdatacloud/daml-escrow-commons` (+65 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 195 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Operation` connect `Operation` to `shortid.go`, `time.Time`, `go_pkg_strings`, `Issuer`, `agreementsig_test.go`, `apierror_test.go`, `Error`, `apierror/http.go`, `wait.go`, `go_pkg_testing`?**
  _High betweenness centrality (0.068) - this node is a cross-community bridge._
- **What connects `signing`, `requestIDKey`, `Error` to the rest of the system?**
  _70 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `redact.go` be split into smaller, more focused modules?**
  _Cohesion score 0.12688172043010754 - nodes in this community are weakly interconnected._
- **Why does `Refs` connect `auditref.go` to `scrub.go`, `context.Context`, `auditref_test.go`, `bench_test.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.06199285946121389 - nodes in this community are weakly interconnected._
- **Why does `Stream` connect `Issuer` to `go_pkg_testing`, `Operation`, `go_pkg_strings`, `authorize_test.go`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `metering.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13118279569892474 - nodes in this community are weakly interconnected._