# Points stats: appearances and win ratio columns
Status: READY (no open question; OQ-PS1 to OQ-PS10 closed in round 1 by the user, 2026-12-10, "go wit recommendations"; OQ-PS11, raised in the round 1 check, closed in round 2 by the user, 2026-12-10, "yes"; the round 2 check raised none; see sections 12 and 13)
Approved 2026-12-10 (Checkpoint 1). Source: user, 2026-12-10, verbatim "yes", the reply to the orchestrator's three Checkpoint 1 items, whose item 2 was "Do you approve the spec once question 1 is applied?" (read by the orchestrator as the user's approval of this spec with OQ-PS11 (a) applied) [R2]. The screens and the PROPOSAL texts are still approved in the design step of REQ-PS040 before the build (spec writer's derivation: REQ-PS040 is part of the approved spec).
Sources: points stats round 0 (user goal, verbatim, relayed by the orchestrator, 2026-12-10); points stats round 1 questions (OQ-PS1 to OQ-PS10, raised by the spec writer, 2026-12-10; not user answers); points stats round 1 answer (user, 2026-12-10, verbatim: "go wit recommendations", relayed by the orchestrator, which had shown the user each question with its options and the marked recommendation; the orchestrator reads the answer as acceptance of every recommendation as written: OQ-PS1 (1)(a) (2)(a), OQ-PS2 (a), OQ-PS3 (1)(a) (2)(a), OQ-PS4 (1)(a) (2)(a), OQ-PS5 (1)(a) (2)(a), OQ-PS6 (1)(a) (2)(a), OQ-PS7 (1)(a) (2)(a), OQ-PS8 (1)(a) (2)(a), OQ-PS9 (a), OQ-PS10 (a); the same reading convention as docs/spec/match-results.md round 1; applied as recorded in section 13); points stats round 1 check (spec writer, 2026-12-10; not a user answer; raised OQ-PS11); points stats round 2 answer (user, 2026-12-10, Checkpoint 1, verbatim: "yes", relayed by the orchestrator, which reports that it had shown the user three items: 1. OQ-PS11 (a screen reader reads each bare number with its column name) with options (a), marked as the recommendation, (b) and (c); 2. "Do you approve the spec once question 1 is applied?"; 3. "Branch name (optional): I'd use feature/points-stats when you ask me to commit."; the orchestrator reads the answer as: OQ-PS11 (a), the recommendation; the spec approved with OQ-PS11 (a) applied; the branch name feature/points-stats; applied as recorded in section 13); points stats round 2 check (spec writer, 2026-12-10; not a user answer; raised no question); orchestrator brief of 2026-12-10 (marked as such where used).
Repo files consulted while drafting the round 1 questions on 2026-12-10 (read, not changed): docs/spec/match-results.md (read in full); docs/spec/event-types.md (REQ-T010 to REQ-T032, section 5, by search); docs/spec/events.md (REQ-E020, REQ-E024 to REQ-E030, section 3, by search); docs/spec/rooms.md (REQ-R044, REQ-R061, REQ-R062, section 7.2 route table R1 to R11, section 7.4, by search); docs/design/match-results/handoff.md (head, DM-9, DM-10, UM1 to UM4, UM15, sections 6, 9 and 10, by search); docs/design/rooms/handoff.md (screen names RM-01, RM-03, RM-04, by search); README.md (run commands, quality gates); backend/internal/httpapi/results.go (PT1 handler, pointsRowJSON); backend/internal/events/postgres_result.go (pointsSQL); backend/internal/events/result.go (Service.Points); backend/internal/events/store.go (MemberPoints); backend/internal/db/migrations/ (file list 0001 to 0017; 0016 read in full); backend/smoke/events_smoke_test.go (AC-T019 steps 4 to 12, AC-M020 steps 13 to 22, requireRoomPoints, eventSmokeLead; no smoke step deletes an event); frontend/src/app/paths.ts and routes.tsx; frontend/src/rooms/RoomsListPage.tsx; frontend/src/events/PointsSection.tsx, api.ts (PointsRow, decodePointsRow), copy.ts (points), events.css (.points-row); git (current branch main; HEAD af80ee0).
Repo files consulted in round 1 and its check on 2026-12-10 (read, not changed unless named below): this file (read in full); docs/spec/match-results.md (read in full; one line added, see below); docs/spec/event-types.md (end of section 2, the form of its pointer line; REQ-T022, REQ-T024); docs/spec/events.md (pointer lines of section 2; REQ-E043 to REQ-E045, REQ-E050 to REQ-E052, REQ-E058 to REQ-E060, REQ-E062); docs/spec/rooms.md (REQ-R063; section 8 accessibility line); docs/design/match-results/handoff.md (section headings; DM-9, DM-10, UM1 to UM4, UM15, copy rows P16, P17, N2, N3, section 9, section 10.2 PT1 states, section 10.3 Points classes, by search); README.md (quality gates 1 to 7 and their notes); frontend/Dockerfile (target check runs `npm run test:ci`); frontend/src/events/PointsSection.tsx (the rows are an ordered list; each value carries its word, '{n} points'), copy.ts (points.value), events.css (.points-row: two grid columns); backend/internal/db/migrations/0016 (event_team_draw_members: UNIQUE (draw_id, user_id)); backend/smoke/events_smoke_test.go (requireRoomPoints and its calls in steps (19), (21) and (22)); git (branches feature/auth, feature/rooms and main; current branch main; HEAD af80ee0); a node check of JavaScript rounding (section 4.3, [R1 check]).
Changed in round 1: this file; docs/spec/match-results.md (one pointer line at the end of section 2) [R1 OQ-PS10 (a)]. No other spec, design or code file.
Repo files consulted in round 2 and its check on 2026-12-10 (read, not changed): this file (read in full); docs/spec/match-results.md (Status and Approved lines, section 0 item 7, section 11 branch line, sections 12.1 and 12.3, the round 2 entries of section 13, for the form of an approval and of a round 2 record); docs/design/match-results/handoff.md (aria and screen-reader lines, by search: section 9 "Not run: screen reader, keyboard-only and touch tests", section 10.4); frontend/src test files (role and name queries, by search); git (branches feature/auth, feature/rooms and main, no branch feature/points-stats; current branch main; HEAD af80ee0).
Changed in round 2: this file only.

## How to read this file
- Rule: a statement is included only if it has a source: the user goal (round 0), a user answer (round and date), a repo file, the orchestrator brief or an orchestrator's reading (marked as such), or a spec writer's derivation (marked as such). Nothing else is a requirement.
- Source tag "[R1 OQ-PS n (x)]" means: user, 2026-12-10, "go wit recommendations" (the answer to the round 1 questions; acceptance of the spec writer's recommendation (x) of OQ-PS n, as the orchestrator reads it, see Sources). Every item that the round 1 draft marked "PENDING OQ-PS n (x)" (n from 1 to 10) is decided by that tag. Its round 1 wording is kept unless section 13 (round 1 check) lists a change.
- Source tag "[R1 check]" marks a spec writer's derivation made in the round 1 check, after the answer. It follows from a decided requirement, an accepted rule of another spec, a repo fact or arithmetic, adds no new choice, and is listed in section 13 so that the user can check it.
- "PENDING OQ-PS11 (x)" (history only): the round 1 check marked with it text worded as it would read if the user accepted option (x) of OQ-PS11, the spec writer's recommendation; it was not decided then. Every such mark was decided in round 2 by [R2 OQ-PS11 (a)] and removed; the phrase now appears only in the history of sections 12 and 13.
- Source tag "[R2 OQ-PS11 (a)]" means: user, 2026-12-10, round 2 (Checkpoint 1), verbatim: "yes"; the orchestrator had shown OQ-PS11 as item 1 of three, with option (a) marked as the recommendation, and reads "yes" as acceptance of (a) (the reading convention of round 1, see Sources). Every item that the round 1 check marked "PENDING OQ-PS11 (a)" is decided by that tag. Its round 1 check wording is kept unless section 13 (round 2 entry or round 2 check) lists a change.
- Source tag "[R2]" means: the same reply, which the orchestrator reads, for its item 2 ("Do you approve the spec once question 1 is applied?"), as the user's approval of this spec with OQ-PS11 (a) applied (Checkpoint 1, 2026-12-10).
- Source tag "[R2 branch]" means: the same reply, which the orchestrator reads, for its item 3 ("Branch name (optional): I'd use feature/points-stats when you ask me to commit."), as the branch name feature/points-stats.
- Source tag "[R2 check]" marks a spec writer's derivation made in the round 2 check, after the answer. It follows from a decided requirement, the words of the accepted option, an accepted rule of another spec or a repo fact, adds no new choice, and is listed in section 13 so that the user can check it.
- "Spec writer's derivation": follows from a user statement, an accepted rule of another spec, or a repo fact, without a new choice. Where one was stated with a question and its recommendation was accepted, it is marked "accepted with it".
- PROPOSAL: a text marked PROPOSAL is a draft until the user approves it in the design step of REQ-PS040 [R1 OQ-PS8 (1)(a)]. That approval is a decided step of the work, not an open question (match-results "How to read this file" pattern).
- ID prefixes: REQ-PS, AC-PS, OQ-PS (this file). Match results IDs (REQ-M, AC-M, OQ-M, PT1, EV10) refer to docs/spec/match-results.md; event types IDs (REQ-T, AC-T) to docs/spec/event-types.md; events IDs (REQ-E, EV) to docs/spec/events.md; rooms IDs (REQ-R, R1 to R11) to docs/spec/rooms.md. DM-n, UM n and copy rows P n and N n refer to docs/design/match-results/handoff.md.

## 0. Summary for planning
1. User-facing screens: YES [R1 OQ-PS2 (a), OQ-PS6 (1)(a) (2)(a), OQ-PS8 (1)(a) (2)(a); R2 OQ-PS11 (a)].
   - Changed: the room page (/rooms/{id}), section 'Points' (match-results REQ-M064; directly below Events, DM-9). The list gains a heading row 'Points', 'Appearances', 'Win ratio' (PROPOSAL). Each row shows the name and surname, 'You' on the viewer's row, the login, and three bare numbers: points ('3'), appearances ('5') and win ratio ('60%'; with 0 appearances a dash '–' that a screen reader reads as 'No appearances' (PROPOSAL)). The approved row value '{n} points' / '1 point' becomes the bare number under 'Points'. The order, the listed people, the 'You' badge and the loading and error states do not change (REQ-PS030 to REQ-PS034).
   - Unchanged: the rooms list (/rooms), the section 'Members', the event page, every dialog [R1 OQ-PS2 (a)].
   - A design step in docs/design/points-stats/ comes before the build; the user approves it; at 360 px wide nothing is clipped and the page does not scroll sideways (REQ-PS040, REQ-PS041).
   - A screen reader reads each number with its column name; no visible text is added; the design step chooses how and the user approves it (REQ-PS035) [R2 OQ-PS11 (a)].
2. Stores data: NO [R1 OQ-PS7 (2)(a)]. Appearances are computed when read, like points (match-results REQ-M044). No table, no column, no migration; nothing is migrated.
3. External boundaries:
   - HTTP API [R1 OQ-PS7 (1)(a)]: PT1 GET /api/v1/rooms/{id}/points: each row gains appearances (integer, 0 or more). No new route, no new error code, no change to who may call it or to the order. The win ratio is not in the API; the browser computes and formats it.
   - Database: PostgreSQL 17 (repo fact: compose.yaml). No schema change [R1 OQ-PS7 (2)(a)]; the PT1 query reads the existing tables event_match_results, event_team_draw_members, events, room_memberships and users.
   - Third-party services, notifications, files: none [R1 OQ-PS10 (a)].
4. How the app is run (repo fact: README.md): `docker compose up --build`. No change to compose.yaml, the settings or .env.example [R1 OQ-PS10 (a)]. The app runs only on the user's local machine and its local state may be cleared, so `docker compose down -v` may run in the smoke gate and the run check [R1 OQ-PS10 (a)].
   - Smoke check against the running stack (repo fact: README.md gate 7): `docker compose build`, `docker compose up -d --wait`, `go -C backend test -tags=smoke -count=1 ./smoke/...`, `docker compose down -v`. No new step and no extra wait [R1 OQ-PS9 (a)]: the PT1 checks of match-results AC-M020 steps (19), (21) and (22) (backend/smoke/events_smoke_test.go, requireRoomPoints) also require appearances: step (19) joiner 1, creator 1, outsider 0; step (21) the same; step (22) all 0 (AC-PS010). The win ratio is checked by the frontend unit tests [R1 OQ-PS9 (a)], which run in gate 5, `docker build --target check ./frontend` (repo facts: README.md; frontend/Dockerfile, target check, `npm run test:ci`).
5. Rules of other specs that change: section 9.3 (recorded here only). Other specs edited: one pointer line at the end of section 2 of docs/spec/match-results.md [R1 OQ-PS10 (a)].
6. Acceptance criteria: section 10, AC-PS001 to AC-PS011. Sign-off: the user [R1 OQ-PS10 (a)].
7. Open: none. OQ-PS1 to OQ-PS10 were closed in round 1 (section 12.2); OQ-PS11, raised in the round 1 check, was closed in round 2 [R2 OQ-PS11 (a)] (section 12.3). The spec was approved by the user at Checkpoint 1 on 2026-12-10 [R2]; the screens and the PROPOSAL texts are approved in the design step (REQ-PS040). Branch: feature/points-stats [R2 branch] (section 9.1).

## 1. Purpose and context
- Goal (round 0, user, 2026-12-10, verbatim): "In rooms view I want you to add columns: appearances, win ratio (wins/appearances)."
- Purpose [R1 OQ-PS1 (1)(a)]: "Friends see, for each player in a room, how many matches the player appeared in and what share of them the player won. Success measure: none set." Why now, and what happens if nothing is built: not stated (OQ-PS1 (1)(a) says so); no text is written for them (match-results OQ-M1 (a) pattern).
  - [R1 check] "Matches the player appeared in" counts only football matches with a declared winner (REQ-PS010 [R1 OQ-PS3 (1)(a)]): a tie, which gets no result (match-results REQ-M020), and a match whose winner is not declared yet are not counted. This consequence was stated with OQ-PS3 (1)(a) and accepted with it.
- The goal's words, the repo facts they meet, and how round 1 settled them:
  - "rooms view": the app has two room screens: the rooms list at /rooms, titled 'Your rooms' (rooms REQ-R061; frontend/src/rooms/RoomsListPage.tsx; ROOMS_COPY.list.title), one row per room with name, role and member count; and the room page at /rooms/{id} (rooms REQ-R044; frontend/src/app/paths.ts). Settled: the section 'Points' of the room page [R1 OQ-PS2 (a)].
  - The section 'Points' (repo facts): directly below Events (match-results REQ-M064; handoff DM-9); it lists every active member of the room (REQ-M051), sorted by points, then name, surname and user ID (REQ-M052). Each row shows name and surname, 'You' on the viewer's row, the login, and '{n} points' or '1 point' on the right (DM-10; frontend/src/events/PointsSection.tsx). There is no heading row (DM-10: "two columns: who, value").
  - "wins": points are 1 per football match of the room, not deleted, whose current result names a winning team the person is stored in (REQ-M042); they are computed when read, not stored (REQ-M044; backend/internal/events/postgres_result.go pointsSQL). Settled: wins are these points [R1 OQ-PS4 (1)(a)].
  - "appearances": not defined in any spec or in the code (search of docs/, backend/internal/ and frontend/src/ for appearance and win ratio, 2026-12-10: no match). Settled: REQ-PS010 [R1 OQ-PS3 (1)(a)].
  - A football match has no tie result and no 'not played' result; a match with no winner has no result (REQ-M020). A result may be changed or cleared (REQ-M030, REQ-M031). A result always names the latest draw, and no new draw is possible while a result exists (REQ-M021, REQ-M022).
  - PT1 reads no clock (repo fact: backend/internal/events/postgres_result.go pointsSQL has no time condition). Under REQ-PS010 appearances need no clock either (spec writer's derivation [R1 check]: REQ-PS010 has no time condition).
- The app runs only on the user's local machine and its local state may be cleared (user remark of 2026-12-05, recorded in match-results section 1). This holds for this feature [R1 OQ-PS10 (a)].

## 2. Scope
In scope:
- a column 'appearances' and a column 'win ratio', computed as wins / appearances (round 0), in the section 'Points' of the room page [R1 OQ-PS2 (a)];
- an appearance as defined in REQ-PS010 [R1 OQ-PS3 (1)(a), (2)(a)]; wins are the points of match-results REQ-M042 [R1 OQ-PS4 (1)(a)];
- the PT1 field appearances [R1 OQ-PS7 (1)(a)];
- a design step for the changed section [R1 OQ-PS8 (1)(a)];
- the check of appearances in the existing smoke steps [R1 OQ-PS9 (a)].

Out of scope [R1 OQ-PS1 (2)(a); its parts that named other questions are read under their answers OQ-PS2 (a), OQ-PS4 (2)(a) and OQ-PS6 (1)(a)]: a separate 'Wins' or 'Losses' column; a per-match history of a player; numbers across rooms; seasons, resets or a date filter (all time, as points, REQ-M045); the numbers anywhere other than the section 'Points' of the room page (for example the rooms list, the section 'Members' or the event page); sorting by clicking a column; events with no type; export.

Later phases: none named [R1 OQ-PS1 (2)(a)].

## 3. Users and roles
[R1 OQ-PS10 (a)]
- Reader: every active member of the room reads the points list (match-results REQ-M050); the new columns are shown to the same readers. No new role.
- Non-member, or a missing or deleted room: HTTP 404 not_found on PT1; no session: 401 unauthenticated (match-results REQ-M076). Unchanged.
- Listed persons: every active member of the room (REQ-M051). Unchanged.
- Volumes: no target (match-results section 3).

## 4. Functional requirements
### 4.1 Goal (round 0)
- REQ-PS001 "The rooms view shall have a column that shows appearances." [round 0, user goal, 2026-12-10] The rooms view is the section 'Points' of the room page [R1 OQ-PS2 (a)] (REQ-PS030). An appearance: REQ-PS010.
- REQ-PS002 "The rooms view shall have a column that shows the win ratio, computed as wins divided by appearances." [round 0: "win ratio (wins/appearances)"] Wins: REQ-PS020. How it is shown: REQ-PS022, REQ-PS023.

### 4.2 Appearances
[R1 OQ-PS3 (1)(a), (2)(a), except where another source is named]
- REQ-PS010 "The appearances of a person in room R shall be the number of football matches of R that are not deleted and whose current result (match-results REQ-M030) names a winning team, where the person is stored in Team A or Team B of the draw that the result names (table event_team_draw_members)."
- REQ-PS011 "A football match with no current result (never declared, or cleared, REQ-M031) shall give no appearance to anyone. A deleted football match shall give no appearance (REQ-M043 pattern). An event with no type gives no appearance."
- REQ-PS012 "A person stored in a team of that draw who later left the event, was removed from it, or left the room shall keep the appearance (REQ-M040 pattern: a draw is a record of its moment, event-types REQ-T030)."
- REQ-PS013 "A participant who is in no team of that draw shall get no appearance from that match."
- REQ-PS014 "Appearances shall add up per room and be counted over all time (REQ-M042, REQ-M045 pattern)."
- REQ-PS015 "Appearances shall not be stored. They shall be computed when read, from the same current results and draw members as points, so that a declaration, a change, a clear or an event delete changes them at once (REQ-M044 pattern)." [R1 OQ-PS7 (2)(a); "from the same current results and draw members as points": R1 OQ-PS3 (2)(a)]
  - [R1 check] The points and the appearances of one PT1 answer shall be computed from one view of the database (for example one SQL statement), so that a declaration, change or clear that commits while PT1 is being read cannot give a row more points than appearances (AC-PS011). Reason: REQ-PS015 says "from the same current results and draw members as points", and the derivation of section 4.3 (wins never above appearances) holds only if both counts see the same results.
- Spec writer's derivation (stated with the round 1 draft; it follows from REQ-PS010): a change of the result to the other team does not change anyone's appearances (both teams are in the same draw); a clear removes the appearance of every player of that draw.
- [R1 check] Repo fact: a person is stored at most once in a draw (migration 0016, constraint event_team_draw_members_draw_id_user_id_key, UNIQUE (draw_id, user_id); event-types REQ-T024), so one match gives a person at most 1 appearance.

### 4.3 Wins and win ratio
- REQ-PS020 "Wins shall be the points of match-results REQ-M042." [R1 OQ-PS4 (1)(a)]
- REQ-PS021 "The win ratio of a person in a room shall be their wins divided by their appearances in that room." [round 0: "wins/appearances"; "in that room": R1 OQ-PS3 (2)(a)]
- Spec writer's derivation (stated with the OQ-PS3 recommendation and accepted with it): every match that gives a win also gives an appearance, so wins are never above appearances and the ratio is from 0% to 100%.
- REQ-PS022 "The win ratio shall be shown as a whole percent, rounded to the nearest whole number, with .5 rounded up: 2 of 3 is '67%', 1 of 8 is '13%', 1 of 2 is '50%', 0 of 2 is '0%', 3 of 3 is '100%'." [R1 OQ-PS5 (1)(a)] Consequence stated with the option and accepted with it: from 200 appearances, 199 of 200 shows '100%'.
  - [R1 check] The rounding applies to the exact value of 100 × wins / appearances, so a value exactly half way always rounds up: 23 of 40 (57.5) is '58%', 29 of 200 (14.5) is '15%', 199 of 200 (99.5) is '100%'. Reason: this is the accepted rule; a check with node on 2026-12-10 showed that the JavaScript expression Math.round(wins / appearances * 100) gives 57 for 23 of 40, because 23 / 40 * 100 is not exactly 57.5 in floating point; for appearances from 1 to 200 there are 8 such cases (23 of 40, 46 of 80, 69 of 120, 92 of 160, 29 of 200, 57 of 200, 113 of 200, 115 of 200). No choice is added; how the code gets the exact value is not fixed here.
  - [R1 check] The same rule also gives '0%' to a person with at least one win when the exact value is below 0.5: 1 of 201 (0.497...) is '0%'. This is arithmetic of the accepted rule, the mirror of the accepted '100%' consequence.
- REQ-PS023 "With 0 appearances the win ratio shall be shown as a dash '–', which a screen reader reads as 'No appearances' (PROPOSAL)." [R1 OQ-PS5 (2)(a)]

### 4.4 The list
- REQ-PS030 "Each row of the section 'Points' on the room page (match-results REQ-M064) shall show, besides the name, surname, login and points, the person's appearances and win ratio." [R1 OQ-PS2 (a)]
- REQ-PS031 "The points column shall stay; it is the wins count. There shall be no separate 'Wins' column. The section title stays 'Points'." [R1 OQ-PS4 (2)(a)]
- REQ-PS032 "The order of the list shall not change: points, highest first, then name, surname and user ID (match-results REQ-M052)." [R1 OQ-PS6 (1)(a)]
- REQ-PS033 "The list shall have a heading row with 'Points', 'Appearances' and 'Win ratio' (PROPOSAL) over the numbers. The cells shall show the numbers only: points as '3', appearances as '5', the win ratio as in REQ-PS022 and REQ-PS023. The approved value '{n} points' / '1 point' (match-results REQ-M064; handoff section 6, P16 and P17) is replaced by the bare number under 'Points'." [R1 OQ-PS6 (2)(a)]
  - [R1 check] The heading row is part of the list: it is shown with the rows, and not while the section loads or after it failed. Reason: the section body shows exactly one of the error, the loading line and the rows (handoff section 10.2, PT1), and those states do not change (REQ-PS034).
- REQ-PS034 "Who is listed (REQ-M051), who may read the list (REQ-M050), the 'You' badge (handoff UM2), and the loading and error states of the section (handoff UM4) shall not change." [R1 OQ-PS10 (a)]
- REQ-PS035 "A screen reader shall read each number of a row together with its column name (for example 'Points 3', 'Appearances 5', 'Win ratio 60%'; with 0 appearances 'Win ratio' and 'No appearances'). How this is done (for example a table with column headings, or text for screen readers only) is chosen in the design step (REQ-PS040) and shown to the user for approval. No visible text is added." [R2 OQ-PS11 (a); the words "(for example a table with column headings, or text for screen readers only)" and "shown to the user for approval" are taken from the text of option (a) [R2 check]]
  - [R2 check] The column names are the heading texts of REQ-PS033 ('Points', 'Appearances', 'Win ratio'), which are PROPOSAL until the design step approves them (REQ-PS040); the screen reader reads the heading texts that are approved. Reason: REQ-PS035 says "its column name", and the names in its example are those of REQ-PS033.
  - [R2 check] The text 'No appearances' is the one of REQ-PS023 (PROPOSAL); REQ-PS035 adds the column name 'Win ratio' to it and no other text.

### 4.5 Screens
[R1 OQ-PS8 (1)(a), (2)(a)]
- REQ-PS040 "The changed section 'Points' shall go through a design step in docs/design/points-stats/, inheriting the approved Points look (docs/design/match-results/handoff.md DM-10), and shall be approved by the user before it is built. Every text marked PROPOSAL is a draft until that approval."
- REQ-PS041 "At a screen width of 360 px, no text of the section shall be clipped and the page shall not scroll sideways. The layout on narrow screens is chosen in the design step. There is no separate mobile-designer pass." (360 px: the width the match-results screens were checked at, handoff section 9, repo fact.)

### 4.6 API
[R1 OQ-PS7 (1)(a)]
- REQ-PS050 "Each row of the PT1 response (GET /api/v1/rooms/{id}/points, match-results REQ-M076) shall carry appearances, an integer of 0 or more: { userId, login, name, surname, points, appearances }."
- REQ-PS051 "PT1 shall keep its route, its order, its access rules (401 unauthenticated; 404 not_found for a non-member or a missing or deleted room) and its other fields. No new route and no new error code."
- REQ-PS052 "The win ratio shall not be in the API. The browser shall compute it from points and appearances and format it (REQ-PS022, REQ-PS023)."

### 4.7 Rules of other specs kept
[R1 OQ-PS10 (a)]
- The rules that match-results section 4.9 applies to its new parts also apply here: events REQ-E043 (API conventions), REQ-E045 (session), REQ-E050 (English), REQ-E051 (browsers), REQ-E052 (labels and keyboard), REQ-E058 (no third-party service), REQ-E059 (no feature flag), REQ-E060 (rollback by revert), REQ-E062 (no change to the stack, the settings or the compose file); events section 8 "no target" for response time, availability and volumes.
- [R1 check] The other rules of match-results section 4.9 (Origin check, REQ-E044, for data-changing routes; pending buttons, REQ-E073; one transaction, REQ-E074; no purge; no hard delete) have nothing to act on: this feature adds no data-changing route, no button and no stored data. They are not changed.

## 5. Edge cases and error behaviour
- 0 appearances: the win ratio is shown as '–', read as 'No appearances' (REQ-PS023) [R1 OQ-PS5 (2)(a)].
- A member who never played a match with a result (for example a new member): points 0, appearances 0, '–' (REQ-PS010, REQ-PS023) [R1 OQ-PS3 (1)(a), OQ-PS5 (2)(a)].
- Match with a draw and no result yet, or a tie (no result, REQ-M020): no appearance, no win [R1 OQ-PS3 (1)(a)].
- Result changed to the other team: appearances unchanged; points move (REQ-M030) [R1 OQ-PS3 (1)(a)].
- Result cleared: the appearances and points of that match go away for every player of its draw (REQ-M031) [R1 OQ-PS3 (1)(a)].
- Match with a result deleted: its appearances and points no longer count (REQ-M043) [R1 OQ-PS3 (2)(a)].
- Player left the event, was removed from it, or left the room after the draw: keeps the appearance; listed again after a rejoin (REQ-M040, REQ-M051) [R1 OQ-PS3 (2)(a)].
- Participant in no team: no appearance [R1 OQ-PS3 (2)(a)].
- A percent exactly half way (for example 23 of 40): rounds up, '58%' (REQ-PS022) [R1 OQ-PS5 (1)(a); R1 check].
- PT1 read while a result is declared, changed or cleared: both counts come from one view, so no row has more points than appearances (REQ-PS015) [R1 check].
- Soft-deleted account: not listed (REQ-M051) [R1 OQ-PS10 (a)].
- PT1 refused (401, 404), or fails to load: as today (REQ-M076; handoff UM4, section 10.2); no heading row is shown then (REQ-PS033) [R1 OQ-PS10 (a); R1 check].

## 6. Data model
[R1 OQ-PS7 (2)(a)]
- No new table, column or migration. Appearances are computed when read from event_match_results (current result: the row with the highest id per event, winning_team not null), event_team_draw_members (draw_id, user_id, team; UNIQUE (draw_id, user_id)), events (room_id, type = 'football_match', deleted_at is null) (repo facts: migrations 0011, 0013, 0015 to 0017; backend/internal/events/postgres_result.go pointsSQL).
- Existing data: nothing is migrated (spec writer's derivation). Results declared before this feature give appearances as soon as it is built, because appearances are computed when read (spec writer's derivation [R1 check], from REQ-PS015).
- Not chosen (OQ-PS7 (2)): (b) a stored counter.

## 7. Interfaces
### 7.1 Screens and flows
[R1 OQ-PS2 (a), OQ-PS6 (1)(a) (2)(a), OQ-PS8 (1)(a); R2 OQ-PS11 (a)]
- Room page /rooms/{id}, section 'Points': a heading row and two new columns; the points value becomes a bare number (REQ-PS030 to REQ-PS034). A screen reader reads each number with its column name (REQ-PS035) [R2 OQ-PS11 (a)].
- Flow F-M3 of match-results, extended: room page -> section 'Points' -> each member with points, appearances and win ratio.
- Unchanged: the rooms list, the section 'Members', the event page, every dialog.
- Design: docs/design/points-stats/, approved by the user before the build (REQ-PS040).

### 7.2 HTTP API
[R1 OQ-PS7 (1)(a)] Conventions: events REQ-E043.

| # | Method and path | Change | Request | Success | Errors |
|---|---|---|---|---|---|
| PT1 | GET /api/v1/rooms/{id}/points | changed | none | 200 with { points: [ { userId, login, name, surname, points, appearances } ] }, order REQ-M052; appearances an integer of 0 or more | unchanged: 401 unauthenticated; 404 not_found |

Every other route: unchanged.

### 7.3 Texts (all PROPOSAL until the design step approves them; REQ-PS040)
[R1 OQ-PS5 (2)(a), OQ-PS6 (2)(a), OQ-PS8 (1)(a)]
- Heading row: 'Points', 'Appearances', 'Win ratio'.
- Cells: points '{n}'; appearances '{n}'; win ratio '{p}%', or '–' with the screen-reader text 'No appearances'.
- No longer shown in the rows: P16 '{n} points' and P17 '1 point' (REQ-PS033).
- Unchanged (approved, match-results design): the section title 'Points', 'You', N2 'Loading points...', N3 'The points could not be loaded.'.
- No visible text is added for REQ-PS035 [R2 OQ-PS11 (a)]. How a screen reader gets the column names is chosen in the design step and approved by the user with it (REQ-PS035, REQ-PS040).

### 7.4 Other interfaces
Third-party services, notifications, files: none [R1 OQ-PS10 (a)] (events REQ-E058).

## 8. Non-functional requirements
[R1 OQ-PS10 (a), except where another source is named]
- Response time, availability, volumes: no target (match-results section 8).
- Consistency: REQ-PS015 [R1 OQ-PS7 (2)(a)] and its [R1 check] derivation (one view per PT1 answer).
- Security and privacy: unchanged; the numbers are shown only to active members of the room (REQ-M050); PT1 gains no field other than appearances.
- Accessibility, English, browsers: events REQ-E050 to REQ-E052 (form fields have labels, and every action can be used with the keyboard; no formal standard, rooms REQ-R063 and section 8). The dash for 0 appearances has a text for screen readers (REQ-PS023) [R1 OQ-PS5 (2)(a)]. A screen reader reads each number of a row with its column name, and no visible text is added for it (REQ-PS035) [R2 OQ-PS11 (a)].
- Layout: REQ-PS041 [R1 OQ-PS8 (2)(a)].
- Smoke run time: unchanged; no extra wait (match-results section 8) [R1 OQ-PS9 (a)].

## 9. Constraints and dependencies
### 9.1 Constraints
[R1 OQ-PS10 (a), except where another source is named]
- Stack (repo fact): Go backend, React + TypeScript frontend, PostgreSQL 17, Docker Compose (README.md; compose.yaml). No change to it.
- Hosting: only the user's local machine; local state may be cleared (user remark of 2026-12-05).
- Branch: feature/points-stats [R2 branch], a new branch from main [R1 OQ-PS10 (a)] (repo facts, 2026-12-10: main is the current branch, with match results at af80ee0; no branch feature/points-stats exists yet). The round 1 answer gave no branch name; round 2 gave it.
- Team, deadline, budget: the user only; none; none.

### 9.2 Dependencies
- docs/spec/match-results.md: points (REQ-M042 to REQ-M045), the points list (REQ-M050 to REQ-M052, REQ-M064), PT1 (REQ-M076), the smoke steps (AC-M020).
- docs/design/match-results/: the Points look (DM-9, DM-10, UM2, UM4; section 10.2).
- docs/spec/event-types.md: draws and draw members (REQ-T024, REQ-T029, REQ-T030; section 6).

### 9.3 Rules of other specs that this feature changes (recorded here only)
The other specs are not edited, except one pointer line at the end of section 2 of docs/spec/match-results.md [R1 OQ-PS10 (a)].
- match-results REQ-M052 ("Each row shows the person's login, name, surname and points") and REQ-M064 ('{n} points' or '1 point' per row): rows gain appearances and win ratio; the points value becomes a bare number under a heading row (REQ-PS030, REQ-PS033) [R1 OQ-PS2 (a), OQ-PS6 (2)(a)].
- match-results REQ-M076 and section 7.2 PT1: rows gain appearances (REQ-PS050) [R1 OQ-PS7 (1)(a)].
- match-results section 7.3 (room page row value '{n} points', '1 point'): replaced by the texts of section 7.3 here [R1 OQ-PS6 (2)(a)].
- match-results AC-M020 steps (19), (21), (22): also check appearances (AC-PS010) [R1 OQ-PS9 (a)].
- docs/design/match-results/handoff.md DM-10 ("two columns: who, value"; no heading row) and copy rows P16, P17: replaced by the design step of REQ-PS040 [R1 OQ-PS6 (2)(a), OQ-PS8 (1)(a)]. That file is not edited by this spec.

## 10. Acceptance criteria
Sign-off: the user [R1 OQ-PS10 (a)]. Each criterion is decided by the sources of the requirements it names; changes made in the round 1 check are marked [R1 check], and those of the round 2 check [R2 check]. In a criterion with several "When" parts, each "When" starts from the "Given" state unless it says "then". Names: R is a room; C the event creator, in no team of any draw named here; P1 to P5 members of R.
- AC-PS001 (REQ-PS010, REQ-PS011, REQ-PS013, REQ-PS050): Given football match E1 of R with a draw (P1, P2 in A; P3, P4 in B) and result 'A'; football match E2 of R with a draw (P1, P3 in A; P2, P4 in B) and no result; P5 a participant of E1 in no team; When any active member reads PT1, Then P1 to P4 have appearances 1, and P5 and C have 0; P1 and P2 have points 1, and P3, P4, P5 and C have 0 [R1 check: C added; C is in no team].
- AC-PS002 (REQ-PS011, REQ-PS015): Given E1 as in AC-PS001, When C changes the result to 'B', Then P1 to P4 still have appearances 1 and the points move to P3 and P4. When C clears it, Then P1 to P4 have appearances 0. When a result is declared again and E1 is then deleted, Then E1 counts for no one.
- AC-PS003 (REQ-PS012): Given E1 with result 'A', When P2 leaves R and rejoins, Then PT1 lists P2 with appearances 1 and points 1. Given P2 left E1 after the draw, Then P2 keeps appearances 1.
- AC-PS004 (REQ-PS014): Given P1 in a drawn team of two football matches with a result in R and of one in room S, Then PT1 for R shows appearances 2 and for S shows 1.
- AC-PS005 (REQ-PS020, REQ-PS021, REQ-PS022, REQ-PS023): Given rows with (points, appearances) (2, 3), (1, 8), (1, 2), (0, 2), (3, 3), (0, 0), Then the win ratio cells read '67%', '13%', '50%', '0%', '100%', '–' (with the screen-reader text 'No appearances'). [R1 check] Given (23, 40), (29, 200), (199, 200) and (1, 201), Then they read '58%', '15%', '100%' and '0%'. Checked by the frontend unit tests (gate 5) [R1 OQ-PS9 (a)].
- AC-PS006 (REQ-PS032, REQ-PS034): Given the list of match-results AC-M014, Then the order, the listed people, 'You', the loading line and the error state are as before.
- AC-PS007 (REQ-PS051, REQ-PS052): Given a non-member, When PT1 is read, Then 404 not_found. Given any PT1 answer, Then it has no win ratio field and no new route exists.
- AC-PS008 (REQ-PS015; section 6): Given the migrations, Then no table or column stores appearances or a win ratio, and no migration was added (code and schema review, as match-results AC-M013).
- AC-PS009 (REQ-PS001, REQ-PS002, REQ-PS030, REQ-PS031, REQ-PS033, REQ-PS035, REQ-PS040, REQ-PS041) [R1 check: REQ-PS001, REQ-PS002 and REQ-PS035 added to the list; R2 OQ-PS11 (a): REQ-PS035 decided]: Given the room page, Then the section 'Points' has the heading row 'Points', 'Appearances', 'Win ratio' and the numbers in each row; at 360 px wide nothing is clipped and the page does not scroll sideways; docs/design/points-stats/ holds the approved design. [R1 check] While the section loads, or after it failed, Then no heading row is shown. [R2 OQ-PS11 (a)] (REQ-PS035): a screen reader reads each number of a row with its column name (with 0 appearances: 'Win ratio' and 'No appearances'), and no visible text is added for it [R2 check: the example for 0 appearances and "no visible text" taken from REQ-PS035].
- AC-PS010 (smoke) [R1 OQ-PS9 (a); the exact values are spec writer's derivations under REQ-PS010, stated with OQ-PS9 (a) and accepted with it]: in the smoke run of match-results AC-M020 (README.md gate 7, commands unchanged; room beta; accounts creator, joiner and outsider; match M drawn with the creator in team L and the joiner in team W), every PT1 row carries the field appearances, and the existing PT1 checks also require:
  - step (19), result W (the joiner's team): joiner points 1, appearances 1 (first row); creator points 0, appearances 1; outsider points 0, appearances 0.
  - step (21), result changed to L (the creator's team): creator points 1, appearances 1 (first row); joiner points 0, appearances 1; outsider points 0, appearances 0.
  - step (22), result cleared: all three points 0, appearances 0.
  - No new step, no extra wait. [R1 check] The football match of event-types AC-T019 in the same room has a latest draw with the creator and the joiner and never a result, so it gives no appearance (REQ-PS011); no smoke step deletes an event (repo fact: backend/smoke/events_smoke_test.go).
- AC-PS011 (section 4.3 derivation; REQ-PS015 [R1 check]): Given any PT1 answer, also one read while a result is declared, changed or cleared, Then points is not above appearances in any row (the one-view rule: code review).

## 11. Rollout and migration
[R1 OQ-PS7 (2)(a), OQ-PS10 (a)]
- Migration: none; nothing is migrated (section 6).
- Existing results count at once (section 6, [R1 check]).
- Feature flag: none (events REQ-E059).
- Rollback: revert the commit (events REQ-E060); there is no data to undo, because nothing is stored.
- The app runs only on the user's local machine and its local state may be cleared, so `docker compose down -v` may run in the smoke gate and the run check.
- Branch: feature/points-stats, a new branch from main (section 9.1) [R1 OQ-PS10 (a); R2 branch].
- Telling users: by hand.

## 12. Open questions
### 12.1 Open
None.

### 12.2 Closed in round 1 (user, 2026-12-10, verbatim: "go wit recommendations"; read by the orchestrator as acceptance of every recommendation as written; each question is kept below as it was asked on 2026-12-10, with its answer and the options not chosen; see section 13)
Each question: asked 2026-12-10 (round 1), owner: the user.

- OQ-PS1 Purpose and scope. Why it matters: it fixes what the columns are for and stops the feature from growing.
  - (1) Purpose: (a) "Friends see, for each player in a room, how many matches the player appeared in and what share of them the player won. Success measure: none set." Why now and what happens if nothing is built: not stated. (b) Something else (give the purpose and, if any, a success measure).
  - (2) Out of scope: (a) a separate 'Wins' or 'Losses' column (unless OQ-PS4 says otherwise); a per-match history of a player; numbers across rooms; seasons, resets or a date filter (all time, as points, REQ-M045); the numbers anywhere not chosen in OQ-PS2; sorting by clicking a column (unless OQ-PS6 says otherwise); events with no type; export. Later phases: none named. (b) Something else.
  - Recommendation: (1)(a), (2)(a).
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (2)(b). Applied: sections 1 and 2.

- OQ-PS2 Which screen is the "rooms view"? Why it matters: the app has two room screens, and the columns mean different things on each.
  - (a) The room page (/rooms/{id}), section 'Points': it already lists every active member with their points; each row gains the two columns.
  - (b) The rooms list (/rooms, 'Your rooms'): each room row gains your own appearances and win ratio in that room. This changes rooms route R2; more questions would follow.
  - (c) Both (a) and (b).
  - (d) The section 'Members' of the room page, instead of 'Points'.
  - (e) Something else.
  - Recommendation: (a). It is the only screen that lists people with their wins (points), and the ratio is per person.
  - Closed: (a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (b), (c), (d), (e). Applied: REQ-PS001, REQ-PS030; sections 0, 1, 2, 7.1, 9.3.

- OQ-PS3 What counts as one appearance? Why it matters: "appearances" is defined nowhere; each option gives different numbers and a different meaning to the ratio.
  - (1) Definition:
    - (a) Played in a match with a declared winner: the person is stored in Team A or Team B of the draw that the current result names, for a football match of the room that is not deleted. A match with no result (never declared, or cleared) gives no appearance. Consequence: a tie (which gets no result, REQ-M020) is not an appearance; the ratio counts only matches with a winner.
    - (b) Played in a finished match: the person is in Team A or Team B of the latest draw of a football match of the room that is not deleted and whose start time has passed (the "finished" rule of REQ-M012), with or without a result. Consequence: a match whose winner is not declared yet, or a tie, counts as an appearance with no win, so the ratio goes down until a winner is declared; the list then depends on the clock.
    - (c) As (b), but also before the start time (any latest draw). Consequence: a match drawn in advance counts before it is played.
    - (d) Joined the match: the person is a current participant of a football match of the room whose start time has passed, drawn into a team or not. Conflict: a player drawn into the winning team who then left the event before the start keeps the point (REQ-M040) but has no appearance, so wins can be above appearances (a ratio above 100%).
    - (e) Something else.
  - (2) Rules that go with (a) to (c), the same as for points: counted per room (REQ-M042); a deleted match gives no appearance (REQ-M043); a player who later left the event, was removed from it, or left the room keeps the appearance (REQ-M040); a participant in no team gets none; counted over all time (REQ-M045). (a) Yes. (b) Something else.
  - Recommendation: (1)(a), (2)(a). With (a) every win is also an appearance, so the ratio is always 0% to 100%, and a change or clear of a result moves wins and appearances together.
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (1)(c), (1)(d), (1)(e), (2)(b). Applied: REQ-PS010 to REQ-PS015, REQ-PS021; sections 1, 2, 4.3, 5; AC-PS001 to AC-PS004, AC-PS010.

- OQ-PS4 What are "wins", and what happens to the points column? Why it matters: the room page already counts wins, as points (1 point per won match, REQ-M042).
  - (1) (a) Wins are the points of REQ-M042; win ratio = points / appearances. (b) Something else.
  - (2) (a) Keep the points column as it is (it is the wins count); no extra 'Wins' column; the section title stays 'Points'. (b) Rename the column (and the section?) to 'Wins'. (c) Keep 'Points' and add a separate 'Wins' column. (d) Something else.
  - Recommendation: (1)(a), (2)(a).
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (2)(b), (2)(c), (2)(d). Applied: REQ-PS020, REQ-PS031; sections 1, 2.

- OQ-PS5 How is the win ratio shown? Why it matters: the goal gives the formula but no format or rounding.
  - (1) (a) A whole percent, rounded to the nearest, .5 up: 2 of 3 = '67%', 1 of 8 = '13%'. Consequence: from 200 appearances, 199 of 200 shows '100%'. (b) A whole percent, rounded down: 2 of 3 = '66%'; '100%' only when every appearance was a win; 1 of 200 shows '0%'. (c) A percent with one decimal, .5 up: '66.7%'. (d) A decimal with two places: '0.67'. (e) The two counts: '2/3'. (f) Something else.
  - (2) With 0 appearances (no ratio can be computed): (a) a dash '–' that a screen reader reads as 'No appearances' (PROPOSAL). (b) '0%'. (c) An empty cell. (d) Something else.
  - Recommendation: (1)(a), (2)(a). '0%' would read as "lost every match".
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b) to (1)(f), (2)(b), (2)(c), (2)(d). Applied: REQ-PS022, REQ-PS023; sections 5, 7.3, 8; AC-PS005. The round 1 check added the exact-value note and the extra examples of REQ-PS022 (section 13).

- OQ-PS6 Order and look of the columns. Why it matters: the approved Points rows have no heading row and show '{n} points' as text (handoff DM-10).
  - (1) Order: (a) unchanged (REQ-M052): most points first, then name, surname, user ID. (b) Highest win ratio first, then most points, then name, surname, user ID; 0 appearances last. (c) The viewer can sort by clicking a column heading; first shown as (a). (d) Something else.
  - (2) Headings and values: (a) a heading row 'Points', 'Appearances', 'Win ratio' (PROPOSAL) over the numbers; the cells show bare numbers ('3', '5', '60%'), so '{n} points' / '1 point' becomes the bare number. (b) No heading row; each value carries its words: '{n} points', '{n} appearances' ('1 appearance'), '{p}% won' (PROPOSAL). (c) Something else.
  - Recommendation: (1)(a), (2)(a). (2)(a) is what makes them columns; the texts are approved in the design step (OQ-PS8).
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (1)(c), (1)(d), (2)(b), (2)(c). Applied: REQ-PS032, REQ-PS033; sections 0, 2, 7.1, 7.3, 9.3; AC-PS006, AC-PS009. Not settled by it: what a screen reader says for the bare numbers (OQ-PS11, round 1 check; closed in round 2, section 12.3).

- OQ-PS7 API and stored data. Why it matters: it is the contract between backend, frontend and the smoke test, and decides whether a migration is needed.
  - (1) (a) PT1 (GET /api/v1/rooms/{id}/points) rows gain appearances (integer, 0 or more); the browser computes and formats the ratio; no new route, no new error code, PT1 access rules unchanged (REQ-M076). (b) PT1 rows gain appearances and winRatio (a number from 0 to 1, or null with 0 appearances), computed by the server. (c) A new route (for example GET /api/v1/rooms/{id}/stats); PT1 unchanged. (d) Something else.
  - (2) (a) Nothing stored: appearances are computed when read, like points (REQ-M044); no migration. (b) Something else (for example a stored counter).
  - Recommendation: (1)(a), (2)(a). The API keeps whole numbers only, and the rounding happens in one place.
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (1)(c), (1)(d), (2)(b). Applied: REQ-PS015, REQ-PS050 to REQ-PS052; sections 0, 6, 7.2, 8, 9.3, 11; AC-PS007, AC-PS008.

- OQ-PS8 Design step and narrow screens. Why it matters: a third and fourth column must fit next to names on a phone.
  - (1) (a) A design step in docs/design/points-stats/, inheriting the approved Points look (handoff DM-10), approved by you before the build; every new text is PROPOSAL until then. (b) No design step; build straight from this spec. (c) Something else.
  - (2) (a) The design step chooses the narrow layout, with the rule: at 360 px wide (the width the match-results screens were checked at) no text is clipped and the page does not scroll sideways; no separate mobile-designer pass. (b) As (a), plus a mobile-designer pass before the build. (c) A fixed rule now: below a width you give, the three numbers move under the name as labelled text. (d) Something else.
  - Recommendation: (1)(a), (2)(a), as for match results (UM15 (a)).
  - Closed: (1)(a), (2)(a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (1)(b), (1)(c), (2)(b), (2)(c), (2)(d). Applied: REQ-PS040, REQ-PS041; sections 0, 7.1, 7.3, 8, 9.3; AC-PS009.

- OQ-PS9 Smoke check against the running stack. Why it matters: it proves the change end to end.
  - (a) No new step and no extra wait: the PT1 checks of match-results AC-M020 steps (19), (21) and (22) (backend/smoke/events_smoke_test.go) also check appearances. Under OQ-PS3 (1)(a): step (19) creator 1, joiner 1, outsider 0; step (21) the same; step (22) all 0. The ratio (computed in the browser under OQ-PS7 (1)(a)) is checked by the frontend unit tests. Gate 7 commands unchanged.
  - (b) As (a), plus a second football match with the other team winning, so a ratio of 50% shows on the running stack; adds a second wait of about 1 to 2 minutes (the start-time wait of AC-M020 step (18)).
  - (c) Something else.
  - Note: under OQ-PS3 (1)(b), step (22) would expect creator 1, joiner 1 (the match keeps its draw and its time has passed); under (1)(c), the creator and the joiner get 1 more everywhere, from the football match of event-types AC-T019 (latest draw holds both; starts one day ahead; never deleted).
  - Recommendation: (a).
  - Closed: (a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (b), (c). OQ-PS3 is (1)(a), so the note's other cases do not apply. Applied: sections 0, 8; AC-PS005 (frontend unit tests), AC-PS010.

- OQ-PS10 Carry-over, operations and other specs. Why it matters: it fixes the non-functional rules and the run without new choices.
  - (a) The rules that match-results section 4.9 applies to its new parts also apply here (API conventions, session, English, browsers, labels and keyboard, no third-party service, no feature flag, rollback by revert, no change to the stack, the settings or compose.yaml; no target for response time, availability or volumes). Who is listed (REQ-M051), who may read (REQ-M050, REQ-M076), the 'You' badge and the loading and error states of the Points section are unchanged. The app is still only on your local machine and its state may be cleared, so `docker compose down -v` may run in the smoke gate and the run check. Team: you only; no deadline; no budget; sign-off by you; users told by hand. Branch: a new branch from main (main is the current branch). docs/spec/match-results.md gets one pointer line to this file at the end of its section 2; the rules it changes are recorded in section 9.3 here only; no other spec is edited.
  - (b) Something else.
  - Recommendation: (a).
  - Closed: (a). Answer (user, 2026-12-10): "go wit recommendations". Not chosen: (b). Applied: REQ-PS034; sections 0, 1, 3, 4.7, 5, 7.4, 8, 9.1, 9.3, 10 (sign-off), 11; the pointer line in docs/spec/match-results.md (section 13). The option named no branch; the branch name feature/points-stats was given in round 2 [R2 branch] (sections 9.1 and 11).

### 12.3 Closed in round 2 (user, 2026-12-10, Checkpoint 1, verbatim: "yes"; the orchestrator relayed OQ-PS11 as item 1 of three, with (a) marked as the recommendation, and reads "yes" as option (a); items 2 and 3 answer orchestrator questions, not spec questions; see section 13)
- OQ-PS11 What does a screen reader say for the numbers in a row? Asked 2026-12-10 (round 1 check), owner: the user. Why it matters: today each row value carries its word ('3 points', handoff DM-10; frontend/src/events/PointsSection.tsx), so a screen reader reads it with its meaning. Under the accepted OQ-PS6 (2)(a) the cells show bare numbers ('3', '5', '60%') under a heading row, and only the dash has a screen-reader text (REQ-PS023). The app's accessibility rule is "form fields have labels, and every action can be used with the keyboard; no formal standard" (rooms REQ-R063 and section 8; events REQ-E052), which does not cover this. Without an answer, a screen reader may read a row as "3, 5, 60%" with no column names. It blocks REQ-PS035 and one sentence of AC-PS009; nothing else depends on it.
  - (a) A screen reader reads each number with its column name (for example "Points 3, Appearances 5, Win ratio 60%"). The design step (REQ-PS040) chooses how (for example a table with column headings, or text for screen readers only) and shows it to you for approval. No visible text is added.
  - (b) No rule beyond the existing ones: a screen reader reads what the design gives; only the dash has its text (REQ-PS023).
  - (c) Something else.
  - Recommendation: (a). It keeps for screen-reader users what each row says today ('3 points'), and adds nothing visible.
  - Closed: (a). Answer (user, 2026-12-10, Checkpoint 1, verbatim): "yes" (the one reply to the orchestrator's items 1 to 3; read by the orchestrator as option (a) for item 1). Not chosen: (b), (c). Applied: REQ-PS035; sections 0 items 1 and 7, 7.1, 7.3, 8; AC-PS009.

## 13. Decision log
- 2026-12-10, round 0 (user goal, verbatim, relayed by the orchestrator): "In rooms view I want you to add columns: appearances, win ratio (wins/appearances)." Recorded as REQ-PS001 and REQ-PS002.
- 2026-12-10, orchestrator brief (recorded as the orchestrator's, not the user's words): build on docs/spec/match-results.md (Points section REQ-M064, points list REQ-M042, REQ-M051, REQ-M052, PT1 REQ-M076, AC-M020 steps (13) to (22), section 6) and docs/design/match-results/; "appearances" is not defined anywhere and must be asked; only pointer lines may be added to existing specs.
- 2026-12-10, round 1 questions (spec writer; not a user decision): draft written with OQ-PS1 to OQ-PS10. Every requirement beyond REQ-PS001 and REQ-PS002 was PENDING its question, worded under the recommendation; nothing was decided. Repo facts that raised questions: two room screens exist (/rooms and /rooms/{id}), so "rooms view" was ambiguous (OQ-PS2); no definition of appearance existed, and a result can be absent, changed or cleared (OQ-PS3); points already count wins (OQ-PS4); the approved Points rows have no heading row (OQ-PS6); the smoke room holds a second drawn football match from AC-T019 that some definitions would count (OQ-PS9).
- 2026-12-10, round 1 answer (user, verbatim, relayed by the orchestrator): "go wit recommendations". Decided by the user; applied by the spec writer.
  - Orchestrator's reading (recorded as the orchestrator's, not the user's words): the user saw each question with its options and the marked recommendation; the answer accepts every recommendation as written: OQ-PS1 (1)(a) (2)(a); OQ-PS2 (a), the room page /rooms/{id}, section 'Points'; OQ-PS3 (1)(a) (2)(a), an appearance is being in Team A or Team B of the draw named by the current result of a non-deleted football match of the room, no result means no appearance, the same rules as points; OQ-PS4 (1)(a) (2)(a), wins are the existing points, the points column and the section title are kept, no Wins column; OQ-PS5 (1)(a) (2)(a), whole percent, nearest, .5 up, 0 appearances a dash read as 'No appearances'; OQ-PS6 (1)(a) (2)(a), order unchanged, heading row 'Points', 'Appearances', 'Win ratio', bare numbers; OQ-PS7 (1)(a) (2)(a), PT1 rows gain appearances (integer, 0 or more), the browser computes the ratio, nothing stored, no migration; OQ-PS8 (1)(a) (2)(a), a design step in docs/design/points-stats/ approved by the user, the 360 px rule; OQ-PS9 (a), no new smoke step, steps (19), (21) and (22) of AC-M020 also check appearances; OQ-PS10 (a), carry-over, including that `docker compose down -v` may run, a new branch from main, and one pointer line at the end of section 2 of docs/spec/match-results.md.
  - Every "PENDING OQ-PS1" to "PENDING OQ-PS10" marker removed; each item carries its [R1 OQ-PS n (x)] tag; the round 1 wording is kept except where the round 1 check below lists a change. OQ-PS1 to OQ-PS10 moved to section 12.2 with the answer and the options not chosen. "How to read this file" updated (tags [R1 OQ-PS n (x)], [R1 check], PENDING OQ-PS11).
  - OQ-PS10 (a): one line added to docs/spec/match-results.md, at the end of section 2 (after "Later phases: none named [R1 OQ-M14 (a)]." and a blank line, before "## 3. Users and roles"), in the form of the existing pointer lines of event-types.md and events.md: "Points stats (appearances and win ratio columns in the section 'Points' of the room page): see docs/spec/points-stats.md; the rules of this file that it changes are listed in its section 9.3. [user, 2026-12-10, points stats OQ-PS10 (a)]". No other edit to that file (its Status, approval and decision log are not touched).
  - Sections 4.7 (rules kept) and 9.1 (hosting; team, deadline, budget) were written from the words of OQ-PS10 (a); section 3 lost its PENDING markers.
- 2026-12-10, round 1 check (spec writer; not a user decision; each item follows from the accepted answers, an accepted rule of another spec, a repo fact or arithmetic, and is marked [R1 check] in the text):
  1. Section 1: the accepted purpose says "how many matches the player appeared in"; under the accepted REQ-PS010 that counts only matches with a declared winner. A note says so; the purpose text is unchanged.
  2. REQ-PS015: points and appearances of one PT1 answer come from one view of the database, so a result change that commits during a read cannot give a row more points than appearances. It follows from "from the same current results and draw members as points" and the accepted derivation of section 4.3. Section 5 line, section 8 consistency line and AC-PS011 extended (code review).
  3. Section 4.2: repo fact added that a person is stored at most once in a draw (migration 0016, UNIQUE (draw_id, user_id)), so one match gives at most 1 appearance.
  4. REQ-PS022: the rounding applies to the exact value of 100 × wins / appearances. A node check on 2026-12-10 showed that Math.round(23 / 40 * 100) gives 57 in JavaScript, where the accepted rule gives 58; for appearances from 1 to 200 there are 8 such cases. Examples (23, 40) '58%', (29, 200) '15%', (199, 200) '100%' (the accepted consequence) and (1, 201) '0%' (the mirror case, arithmetic) added to REQ-PS022, section 5 and AC-PS005. No choice added; how the code gets the exact value is not fixed.
  5. REQ-PS033: the heading row is part of the list, so it is shown with the rows and not in the loading or error state, because the section body shows exactly one of the error, the loading line and the rows (handoff section 10.2) and those states do not change (REQ-PS034). Section 5 and AC-PS009 extended.
  6. Section 4.7: the match-results section 4.9 rules that OQ-PS10 (a) does not list in its parentheses (Origin check for data-changing routes, pending buttons, one transaction, no purge, no hard delete) have nothing to act on, because this feature adds no data-changing route, no button and no stored data.
  7. Section 6 and section 11: results declared before this feature give appearances as soon as it is built (from REQ-PS015: computed when read).
  8. AC-PS001: C (the event creator, in no team) added with appearances 0 and points 0, since PT1 lists every active member (REQ-M051). AC-PS005: verification by the frontend unit tests (gate 5), from the words of OQ-PS9 (a) and the repo facts README.md and frontend/Dockerfile. AC-PS008: "code and schema review", as match-results AC-M013. AC-PS010: written out per step with points and appearances for each account and the first row, as the existing checks of AC-M020 already require the points and the first row; "every PT1 row carries the field appearances" added (REQ-PS050); the AC-T019 match gives no appearance (REQ-PS011) and no smoke step deletes an event (repo fact).
  9. Section 7.3: the approved texts that stay ('Points', 'You', N2, N3) and the two that are no longer shown in the rows (P16, P17) are named. Section 9.3: match-results section 7.3 (row value texts) added to the list of changed places, from REQ-PS033; the handoff is not edited by this spec.
  10. Section 9.1: the answer says "a new branch from main" and gives no branch name; recorded as such, with no name chosen.
  11. Raised OQ-PS11 (section 12.1): the accepted OQ-PS6 (2)(a) replaces the self-describing value '{n} points' with bare numbers under a heading row, and only the dash has a screen-reader text (REQ-PS023); the app's accessibility rule (labels and keyboard, no formal standard) does not say what a screen reader reads for the other numbers. Marked PENDING at REQ-PS035, sections 0, 7.1, 7.3 and 8, and AC-PS009. Not decided.
  - Coverage: REQ-PS001, REQ-PS002 and REQ-PS035 (PENDING) added to the requirement list of AC-PS009, and REQ-PS020 to that of AC-PS005, which already test them; every REQ-PS is now named by at least one acceptance criterion.
  - Checked, no change: PT1 keeps its route, codes and order; the smoke values of AC-PS010 match the draw of AC-M020 step (15) (team size 2: the creator in L, the joiner in W) and the accounts the existing requireRoomPoints checks; no migration number is used.
  - Not changed: docs/spec/event-types.md, docs/spec/events.md, docs/spec/rooms.md, docs/spec/auth.md, docs/design/, code. docs/spec/match-results.md: the one pointer line of OQ-PS10 (a) only.
- 2026-12-10, round 2 (user answer at Checkpoint 1, verbatim, relayed by the orchestrator): "yes". Decided by the user; applied by the spec writer.
  - What the orchestrator reports it showed the user (recorded as the orchestrator's report): 1. OQ-PS11 (a screen reader reads each bare number with its column name) with options (a), marked as the recommendation, (b) and (c); 2. "Do you approve the spec once question 1 is applied?"; 3. "Branch name (optional): I'd use feature/points-stats when you ask me to commit."
  - Orchestrator's reading (recorded as the orchestrator's, not the user's words): the one "yes" answers all three items: item 1, OQ-PS11 (a), the recommendation; item 2, the spec is approved with OQ-PS11 (a) applied; item 3, the branch name is feature/points-stats.
  - OQ-PS11 (a): REQ-PS035 (the PENDING requirement decided); section 0 items 1 and 7; section 7.1; section 7.3; section 8 accessibility line; AC-PS009 (its requirement list and the PENDING sentence decided). OQ-PS11 moved to section 12.3 with the answer and the options not chosen; the section 12.2 OQ-PS6 entry points to it. Every "PENDING OQ-PS11" marker removed; "How to read this file" updated (the PENDING line kept as history; tags [R2 OQ-PS11 (a)], [R2], [R2 branch] and [R2 check] added).
  - Item 2: recorded as the "Approved" line under the Status line [R2], in Sources and in section 0 item 7. It approves the spec; the screens and the PROPOSAL texts are still approved in the design step of REQ-PS040 before the build, because REQ-PS040 is part of the approved spec (spec writer's derivation).
  - Item 3: the branch name feature/points-stats recorded in sections 0 item 7, 9.1 and 11 [R2 branch], with the round 1 rule "a new branch from main" [R1 OQ-PS10 (a)] kept; the section 12.2 OQ-PS10 entry points to it. The words "when you ask me to commit" are the orchestrator's and are kept verbatim in Sources and above; this spec sets no time for a commit. Round 1 check item 10 ("no name chosen") stays as the round 1 record.
  - Section 12.1 is empty ("None."); Status set to READY.
- 2026-12-10, round 2 check (spec writer; not a user decision; each item follows from the accepted answer, the words of the accepted option, an accepted rule of another spec or a repo fact; no new open question):
  1. REQ-PS035 with OQ-PS11 (a) checked against REQ-PS023 (the dash and its text 'No appearances'), REQ-PS033 (heading row and bare numbers; no heading row while loading or after a failure), REQ-PS034 (unchanged states), REQ-PS040, REQ-PS041, section 7.3 and AC-PS009: no contradiction. While the section loads or after it failed there are no rows, so REQ-PS035 has nothing to read then.
  2. REQ-PS035, wording [R2 check]: the words "(for example a table with column headings, or text for screen readers only)" and "shown to the user for approval" added from the text of option (a) ("The design step (REQ-PS040) chooses how (for example a table with column headings, or text for screen readers only) and shows it to you for approval."). No choice added; how it is done is still chosen in the design step.
  3. REQ-PS035, notes [R2 check]: the column names are the heading texts of REQ-PS033, PROPOSAL until the design step, so the screen reader reads the approved heading texts; the text 'No appearances' is that of REQ-PS023, and REQ-PS035 adds only the column name 'Win ratio' to it.
  4. AC-PS009 [R2 check]: the decided sentence is worded from REQ-PS035 (the example for 0 appearances; no visible text added). It is checked as the rest of AC-PS009, with the sign-off of section 10 (the user); no test method is added. Repo fact seen while checking: the match-results design did not run a screen-reader test and left its aria to the frontend journey tests (docs/design/match-results/handoff.md section 9); this spec does not adopt that by itself.
  5. Section 9.3: unchanged. REQ-PS035 changes no rule of another spec beyond the DM-10 row look already listed there; the app's accessibility rule (rooms REQ-R063 and section 8; events REQ-E052) is kept, and REQ-PS035 adds to it for the section 'Points' only.
  6. Branch [R2 branch]: git on 2026-12-10 shows branches feature/auth, feature/rooms and main, current branch main, HEAD af80ee0; no branch feature/points-stats exists yet. No name clash.
  7. Coverage: every REQ-PS is named by at least one acceptance criterion (REQ-PS035 by AC-PS009). No "PENDING" mark is left except the history lines in "How to read this file" and sections 12 and 13. No item decided in round 1 was reopened.
  - Not changed: docs/spec/match-results.md (its round 1 pointer line stays as it is), docs/spec/event-types.md, docs/spec/events.md, docs/spec/rooms.md, docs/spec/auth.md, docs/design/, code.
