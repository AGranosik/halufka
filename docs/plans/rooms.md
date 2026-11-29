# Plan - rooms with invitation links (DRAFT, awaiting Checkpoint 2)

Spec: docs/spec/rooms.md (approved at Checkpoint 1; status DRAFT_WITH_OPEN_QUESTIONS, only OQ-R1 open and undecided by the user).
Branch: feature/rooms. The auth plan in .orchestrator/plan.md is archived and stale; this file is the rooms plan.

Owners: database-designer (migrations 0008-0010), golang-developer (all Go code, store, smoke), react-developer (frontend),
ui-ux-designer (docs/design/rooms/). No mobile-designer agent is available (see decision Q-U5).

## Ownership resolutions (proposed, not yet approved)
- O1 The PostgreSQL store for rooms (B12) and its concurrency proofs (D4) belong to golang-developer: they are Go code.
     database-designer owns the SQL only (D1-D3).
- O2 The rate-limit storage for R10 (B11) waits for decision Q-B1 (see below). Owner: golang-developer, with database-designer if a table is added.
- O3 Frontend steps touch auth-owned files (src/api/client.ts, src/session/session.ts, RequireSession.tsx, src/auth/useSignIn.ts,
     src/components/AppHeader.tsx, src/admin/DeleteDialog.tsx). react-developer owns these edits. The auth frontend work is not finished
     (.orchestrator/state-auth.md), so these edits need the auth style and run-check status settled first (decision Q-F7 / Q-U1).
- O4 Phone-specific UI patterns: no mobile-designer exists. Proposed: ui-ux-designer covers them in U3 (as the auth design did). Decision Q-U5.

## Phase 0 - decisions needed before any development (numbered in the Checkpoint 2 message)
See the question list in the final message to the user. Blocking items: Q-U1 (auth style), Q-B1 (rate limit storage for R10),
Q-B4 (error code names), Q-F1 (join page path), Q-F2 (frontend paths and landing), Q-F3 (error codes, same as Q-B4).

## Phase U - UI design (ui-ux-designer; user approval at each gate; no screen built before U1 approval)
- U1 Flows and screen inventory (text only). Gate: user approves inventory. Needs Q-U1 and Q-U2. Files: docs/design/rooms/handoff.md.
- U2 Tokens (reuse or new), components, all screens, copy (spec 7.3). Gate: user approves look and copy.
     Needs U1 approved. Files: docs/design/rooms/tokens.css, components.html, screens/01-07, index.html.
- U3 Unhappy states, 360 px and 1280 px review, approval record. Gate: "Status: approved-style" only on user's explicit approval.
     Needs U2. Files: docs/design/rooms/*.

## Phase D - database (database-designer; gates: G-unit, G-cover for integration)
- D1 rooms table (0008_create_rooms_table.sql). Deps: none. Integration: yes (real PostgreSQL). e2e: no.
     Covers REQ-R001, R020-R022, R024, R037, R038, R042, R068, R070, R075 (in part).
- D2 room_memberships (0009). Deps: D1. Integration: yes. Covers R004, R005, R031 (data), R068-R070, R077.
- D3 room_invitations (0010; SHA-256 digest only, one unrevoked link per room). Deps: D1. Integration: yes.
     Covers R011, R013-R015, R049, R050 (schema part), R068, R070.
- D4 Caps and join concurrency proofs: moved to golang-developer step B12 (O1).

## Phase B - backend logic (golang-developer; gates: G-vet, G-lint, G-unit; G-cover for integration steps)
Can run in parallel with D1-D3 (disjoint files) and with the frontend logic steps F1, F4.
- B1 Room name rules (pure function). Deps: none. Unit only. Covers R020-R023, R075. Needs Q-B2 for DB/app split.
- B2 Invitation token rules (generate, hash, classify). Deps: none. Unit only. Covers R049, R011, R076. Needs Q-B6.
- B3 Origin and session guards for room routes. Deps: none. Unit. Covers R033, R048. Needs Q-B3, Q-B4.
- B4 Room lifecycle service: create (20-room cap), list, room page, rename, soft delete. Deps: B1. Unit (fake store, fake clock).
- B5 Membership service: leave, remove member. Deps: B4. Unit.
- B6 Invitation management: create or replace, revoke. Deps: B2, B4. Unit.
- B7 Join service: check, join. Deps: B2, B4, B5, B6. Unit.
- B8 Structured logs for the seven actions (never the token). Deps: B4-B7. Unit.
- B9 HTTP handlers R1-R9. Deps: B3, B4-B6, texts from U2. Unit (fake service). Needs Q-B2, Q-B4.
- B10 HTTP handlers R10-R11 with the R10 failure count. Deps: B3, B7, B9. Unit (fake limiter). Needs Q-B1.

## Phase D2 - Go store and rate limit (golang-developer; gate G-cover)
- B11 Rate-limit storage for R10. Deps: D1, decision Q-B1. Integration: yes.
- B12 PostgreSQL store for B4-B7, including D4: one transaction per multi-step action; user row then room row locks;
     caps and seat under lock; ended_at and end_reason; rejoin inserts a new row; concurrency tests (run with -race if available).
     Deps: D1-D3, B4-B7. Integration: yes. Needs Q-B5 (sort collation), Q-B7 (20-room cap serialisation).
- B13 App wiring and HTTP integration (full flows through router and real DB). Deps: B9-B12. Integration: yes.

## Phase E - frontend logic (react-developer; gates: G-fe-check, G-fe-build)
- F1 API layer for R1-R11 (typed functions, decoders; HttpMethod gains PATCH and PUT). Deps: contract only. Unit. Runs now.
- F4 Shared modal (Dialog.tsx) from DeleteDialog behaviour; admin tests stay green. Deps: none. Unit. Runs now (look waits U1 only for new screens).
- F2 Session end on room routes. BLOCKED by Q-F3.
- F3 Routes and return after login (join page path, fragment kept). BLOCKED by Q-F1 and Q-F2.

## Phase F - frontend screens (react-developer; each waits for U2 approval; gates G-fe-check, G-fe-build)
- F5 Rooms list. Needs F1, F2, U2. Unit.
- F6 Create-room form. Needs F1, U2, Q-F4. Unit.
- F7 Room page, read. Needs F1, U2. Unit.
- F8 Creator rename and delete. Needs F4, F7. Unit.
- F9 Remove member and leave. Needs F4, F7. Unit.
- F10 Invitation links: create and revoke. Needs F4, F7. Unit.
- F11 Invitation link dialog (REQ-R055). Needs F4, F10, Q-F5 (copy fallback). Unit.
- F12 Join page and link-not-valid page. Needs F1, F3, U2. Unit. Needs Q-F6 for R3 shape where relevant.
- F13 Header rooms entry. Needs U2, F3. Unit.
- F14 Journey tests (six journeys AC-R001, R002, R004, R006, R008, R012 with the API stubbed). Needs F5-F13. Unit (flow).

## Phase G - verification
- B14 Rooms smoke check over HTTPS (AC-R027 six cases, unique names per run). Deps: B13, D1-D3. Gate: G-smoke. e2e: yes (against started stack).
- G1 Review (once), then at most one feedback loop (orchestrator, Stage 5).
- G2 Run check (orchestrator, Stage 6): docker compose up, smoke of acceptance criteria, down -v.

## Gates (exact commands, from README; the orchestrator runs them)
- G-vet:   go -C backend vet ./...
- G-lint:  go -C backend tool golangci-lint run
- G-unit:  go -C backend test ./...
- G-cover: docker compose up -d --wait db, then go -C backend run ./tools/gatecheck   (run in sequence with G-smoke, never in parallel)
- G-fe-check: docker build --target check ./frontend
- G-fe-build: docker build --target runtime ./frontend
- G-smoke: docker compose build; docker compose up -d --wait; go -C backend test -tags=smoke -count=1 ./smoke/...; docker compose down -v

## Parallel groups
- Group 1 (now, after decisions on Q-U1, Q-F3, Q-B2, Q-B4 only where a step needs them): D1 -> D2, D3; B1, B2, B3; F1, F4; U1.
- Group 2: B4-B8; B9-B10 after texts from U2.
- Group 3: B11-B13; F5-F14 after U2 approval.
- Group 4: B14, review, run check.

## Estimated agent calls (corrected after planning)
Planning calls used: 11 (spec-writer 7, planning batch 4). Remaining estimate: design 5-7 (including user rounds), database 2-3,
backend 8-10, frontend 6-8, review 2, fix attempts 4-6, run-check 1-2, resumes for user answers 3-4. Total about 31-43 more,
so roughly 42-54 of the run. The default ceiling of 25 cannot cover this. Proposed new ceiling: 60 (same as the auth run).
