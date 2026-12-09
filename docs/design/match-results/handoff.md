# Handoff: match-results
Status: approved-style (2026-12-08)

Gate A approval, 2026-12-08. The user's answer, verbatim: "Gate A: approve all as recommended." The orchestrator put the 29 items of the Gate A list (section 8) to the user, each with the designer's recommendation, and relayed the answer to design call 2. The user approved every item as recommended; nothing was overridden. The approval covers:
1. the components (components.html);
2. the decisions DM-1 to DM-10 (section 1), including the two that change earlier approved decisions:
   - DM-4: "Draw again" is shown disabled with "Clear the result to draw again." while a result exists. This replaces event-types DT-6 ("The control is never disabled").
   - DM-9: the room page gains the section "Points", directly below Events. This changes the events D-E3 layout.
3. the answers to UM1 to UM15 (section 5), each as recommended: UM1 (a) below Events; UM2 yes, "You"; UM3 no rank numbers; UM4 approved; UM5 (a); UM6 approved; UM7 (a) badge and 2 px success border; UM8 (b) players listed on a second line; UM9 (a); UM10 (a) focus on Cancel; UM11 approved; UM12 (a) field error on Date and time; UM13 approved; UM14 (a); UM15 (a) no mobile-designer pass;
4. every text (section 6): the 17 PROPOSAL texts, word for word from spec 7.3; the 3 NEW texts N1 "The result was not saved. Try again." (as written, not the alternative), N2 "Loading points..." and N3 "The points could not be loaded."; the 17 REUSED texts, unchanged;
5. the screens 01 to 06 and the gallery (index.html).

Next step: plan step P6 (react-developer) builds the screens from section 10. There is no mobile pass (UM15 (a)).

Design call 1 of plan step P4 started 2026-12-07 and finished 2026-12-08 (it was cut off twice by a usage limit; the first part wrote tokens.css, components.html and screens 01 to 05, the second part this file, screens/06-messages.html and index.html, and ran the render checks, section 9.1). Design call 2 ran 2026-12-08 (plan step P4, D6 and D7):
- D6: no item was overridden, so the look did not change. No screen, tokens.css or components.html was changed and nothing was rendered again.
- D7: this file (the status, the approval record, every DM, UM and text marked approved, section 10 for the build) and index.html (the status badges). The record is section 11.

Sources (read, not changed): docs/spec/match-results.md (Status READY, approved by the user 2026-12-07; REQ-M010 to REQ-M076, sections 5, 7.1 and 7.3, AC-M015); .orchestrator/plan.md (step P4, step P6 and the backend/frontend contract); .orchestrator/planning-match-results.md (the designer's planning return); docs/design/event-types/ (handoff.md DT-1 to DT-10, U1 to U12, F10, F11, PSC-1, sections 6 and 10; tokens.css; components.html; screens 03 to 06; index.html); docs/design/events/handoff.md (D-E1, D-E3, D-E5, D-E10); the built frontend: frontend/src/events/copy.ts (EVENTS_COPY), frontend/src/rooms/copy.ts (ROOMS_COPY), frontend/src/auth/copy.ts (COPY.tryAgain), frontend/src/rooms/RoomPage.tsx (section order), frontend/src/events/EventsSection.tsx and frontend/src/rooms/FailureAlert.tsx (the loading line and the load error of a section). Read in call 2 for section 10: the P5 logic in frontend/src/events (matchResult.ts, useDeclareResult.ts, queries.ts usePoints and refreshPoints, failures.ts, failureMessages.ts, useDrawTeams.ts, useUpdateEvent.ts, api.ts types MatchResult, ResultRequest, PointsRow); the built screens TeamsSection.tsx, EventDetails.tsx, DrawTeamsDialog.tsx, EditEventDialog.tsx, FormField.tsx; frontend/src/components (Dialog.tsx, Alert.tsx, Notice.tsx); frontend/src/rooms (queries.ts ON_LOAD_ONLY and refreshRoom, useRemoveMember.ts, MembersSection.tsx); frontend/src/styles/tokens.css and events/events.css.

Files in this folder: tokens.css, components.html, index.html, handoff.md, screens/01-event-page-teams.html, 02-declare-winner-dialog.html, 03-room-page-points.html, 04-edit-event-dialog.html, 05-draw-teams-dialog.html, 06-messages.html. docs/design/event-types/, docs/design/events/, the spec and the code are not changed.

Stale labels in the approved files. Call 2 did not change them (the look and the screens stay as approved); this file is the record where they differ:
- components.html: the page title and the header still say "for Gate A" and "Nothing here is approved yet."
- screens/02-declare-winner-dialog.html state 11 and screens/06-messages.html group D show the "Alternative for Gate A" of N1 ("The change was not saved. Nothing changed. Try again."). It was not chosen: build N1 "The result was not saved. Try again.".
- screens/03-room-page-points.html states 7 and 8 (UM1 (b) and (c)) and screens/04-edit-event-dialog.html state 3 (UM12 (b)) are labelled "not recommended". They were not chosen: do not build them.
- screens/06-messages.html calls the keys "proposed". The final keys are section 10.1; they are the same keys.

Notation: M-nn = a screen (section 4). F-M n = a flow (section 2; F-M1 to F-M4 are the spec's flows of section 7.1). DM-n = a decision of this design (section 1). UM n = a screen question (section 5). P n, N n, R n = rows of the copy table (section 6). "st n" = state n of a screen. PROPOSAL = spec 7.3 text, kept word for word. NEW = written in this design. REUSED = an approved events, event-types, rooms or auth text. Rule A and rule B = events REQ-E068 (A: a control the user may never use is not shown; B: a control refused by the state is shown disabled with its reason as text).

## 1. Decisions (proposed 2026-12-07, recorded 2026-12-08; all approved by the user at Gate A, 2026-12-08, "Gate A: approve all as recommended.")
- DM-1 [approved 2026-12-08] Look and tokens: the approved event-types look is inherited (event-types DT-1, which inherits events D-E1 and the rooms look; spec REQ-M066), so there is no styles/ step and no Gate 1. tokens.css is a byte-identical copy of docs/design/event-types/tokens.css with one class block appended (section 4a). No custom property is added, removed or changed (check in section 9). Buttons, fields, alerts, notices, badges, the dialog, the radio option (DT-2), the team cards (DT-7), the reason text and the section head are the approved classes, unchanged.
- DM-2 [approved 2026-12-08] Teams section head (UM5): the title "Teams", then one group with the creator's controls: "Draw again" first, then the result control (the primary action last, as in the dialogs). The group wraps the draw control in every state, so the draw button stays the same element when the result control appears. The reasons of aria-disabled controls sit below the head, one per control, in the order of the controls; a notice, when there is one, comes first, then the reasons, then "Drawn {time}". On a narrow screen the group takes its own line and the two buttons stack and fill it. Screens: M-01 st1 to st5, st8 to st10; components section 3.
- DM-3 [approved 2026-12-08] Result control (REQ-M060, UM6): one button for the event creator only (rule A). It is hidden, not disabled, while the event has no draw (M-01 st9). With no current result it reads "Declare winner" and is primary: the one primary action of the section once the teams are drawn. With a result it reads "Change result" and is secondary. Before the match time (browser clock, cut to the minute, REQ-M012) it is aria-disabled with the reason "You can declare the winner after the match time has passed." (events D-E5: it keeps the focus, the reason is its description, a press opens nothing). It only opens the dialog and has no pending state. Screens: M-01 st1 to st5, st10; components section 1.
- DM-4 [approved 2026-12-08] 'Draw again' while a result exists (REQ-M022). This replaces event-types DT-6 ("The control is never disabled"), which the user approved on 2026-12-06; the user approved the replacement at Gate A. While the match has a result, "Draw again" is aria-disabled with the reason "Clear the result to draw again." It keeps the focus, its reason is read, and a press opens nothing (events D-E5). After the result is cleared it is the approved secondary "Draw again" again. "Draw teams" (before the first draw) cannot meet a result, because a result needs a draw. Screens: M-01 st3, st4, st8, st10; M-05 st2; components section 2.
- DM-5 [approved 2026-12-08] The winning team (REQ-M062, UM7 (a)): the text badge "Winner" sits in the card title, inside the heading, so the card and its list are named "Team B Winner". The badge uses the success colours, and the winning card gets a 2 px border in the success colour. The word carries the meaning; the colour only repeats it (REQ-T027). Team A and Team B keep their places and their order; the member rows keep their approved labels ("You", "Not in the event"). Every viewer sees it; who declared the result is not shown (REQ-M050). With no current result both cards are the approved plain cards. Screens: M-01 st3, st4, st6, st8, st10, st11; components section 4.
- DM-6 [approved 2026-12-08] Notices (REQ-M063): "Result saved." after a declaration or a change, "Result cleared." after a clear: the events success notice (role status) at the top of the Teams section, right under the head, the approved place of "Teams drawn." (event-types PSC-1). The focus returns to the result control, which sits right above it and now reads "Change result" or "Declare winner". A request that changes nothing (REQ-M032) closes the dialog with no notice. The page shows one notice at a time; opening any dialog clears it. Screens: M-01 st3, st5; components section 5.
- DM-7 [approved 2026-12-08] Declare winner dialog (REQ-M061): the built modal Dialog, titled "Declare winner" also when it is opened from "Change result" (spec 7.3). The choices are the approved radio option (DT-2) in a fieldset named by the dialog title (no new legend text): "Team A" and "Team B", each with a second line listing its players in the order of the team card (UM8 (b)), and "No result" only when the event has a result. The current result is chosen at open; with no result nothing is chosen. "Save result" (primary) and "Cancel" (secondary); no confirmation step. While nothing is chosen "Save result" is aria-disabled with no reason text (OQ-M16 (a), UM9 (a)). The focus starts on Cancel (UM10 (a)). While pending: "Saving..." on the disabled "Save result" with aria-busy, Cancel and the choices disabled, Escape does nothing. Refusals show as an alert at the top of the dialog, with the behaviour of UM11. Screens: M-02 st1 to st11; components sections 6 to 8.
- DM-8 [approved 2026-12-08] Edit dialog and draw dialog (REQ-M065): neither shows a result or checks one before the submit (UM14 (a)); each shows the server's 409 result_declared. Edit dialog: the text is the field error of Date and time (UM12 (a)), the way 409 max_below_participants shows on Maximum users; nothing changes and the event is read again; the error clears when the field changes. Draw dialog: an alert at the top, like the other draw refusals, and the refusal is final (UM13): the checkboxes and "Draw teams" get the disabled attribute, Cancel and Escape close the dialog, and the page then shows the result with "Draw again" disabled. Screens: M-04 st2; M-05 st1, st2; components section 10.
- DM-9 [approved 2026-12-08] Room page gains the section "Points" (REQ-M064, UM1 (a)). This changes the room page layout of events D-E3 ("the events section sits directly under the room header, above Members, Invitation link and Room settings"); the user approved the change at Gate A. Place: directly below Events, for every member. Member page: Events, Points, Members, Membership. Creator page: Events, Points, Invitation link, Members, Room settings. "Create event" stays the primary action at the top of the page (D-E3, D-E10). The alternatives drawn for UM1 (below Members, M-03 st7; above Events, M-03 st8) were not chosen. Screens: M-03 st1, st2.
- DM-10 [approved 2026-12-08] Points rows (REQ-M051, REQ-M052, REQ-M064): an ordered list named "Points", ruled rows like the events rows (no boxes, so it reads as a table of numbers and not as a second member list). Each row: the name and surname (bold), "You" after the viewer's own name (UM2), the login (muted) below, and the points on the right, "{n} points" or "1 point", in tabular figures so they line up. The order is the server's (most points first, then name, surname, user ID). No rank numbers (UM3). The rows are not links or buttons. Every active member is listed, also with 0 points, so the list is never empty and there is no empty state (REQ-M051). Only this section waits or fails; the rest of the room page stays usable (UM4): the built progress line with "Loading points...", and the built section error with "The points could not be loaded.", the failure text and "Try again", which reloads the points only. A failed list shows no stale rows. Screens: M-03 st1 to st6; components section 9.

## 2. Flows
F-M1 Creator declares the winner (spec 7.1):
  event page (M-01 st1, creator, teams drawn, before the match time: "Declare winner" aria-disabled with its reason) -> the match time passes (M-01 st2: "Declare winner" enabled, primary) -> "Declare winner" -> dialog (M-02 st1: nothing chosen, "Save result" aria-disabled, focus on Cancel) -> choose "Team B" (M-02 st2) -> "Save result" ("Saving...", M-02 st5) -> event page (M-01 st3): "Result saved." at the top of Teams, "Winner" on Team B, the control now reads "Change result" (secondary) and has the focus, "Draw again" aria-disabled with "Clear the result to draw again.".
F-M2 Creator changes or clears the result (spec 7.1):
  event page with a result (M-01 st4) -> "Change result" -> dialog with the current team chosen and "No result" offered (M-02 st3) ->
  - the other team -> "Save result" -> "Result saved." and "Winner" on the other team (as M-01 st3);
  - "No result" (M-02 st4) -> "Save result" -> "Result cleared." (M-01 st5): no "Winner", "Declare winner" (primary) has the focus, "Draw again" enabled again;
  - the current team again -> "Save result" -> the dialog closes with no notice (REQ-M032; the page looks like M-01 st4).
F-M3 Member sees the points (spec 7.1):
  room page (M-03 st1) -> section "Points", directly below Events -> every active member with their points, "You" on the viewer's own row. Room creator: M-03 st2. No result declared yet: everyone has 0 points (M-03 st3).
F-M4 Creator tries to move a match with a result (spec 7.1):
  event page (creator, result exists) -> "Edit event" -> edit dialog (M-04 st1) -> change "Date and time" -> "Save event" ("Saving...") -> the field error "A winner has been declared. Clear the result to change the time." on Date and time; nothing changes (M-04 st2). To move the match: F-M2 with "No result" first, then edit. A save that keeps the time and changes the name, the maximum or the team size succeeds as today, with "Event saved.", and the result stays (REQ-M023).
Viewer paths (no new flow): a member opens the event page of a football match with a result and sees "Winner" on the winning card, with no result control and no draw control (M-01 st6). With no result there is no badge and no text (M-01 st7).

## 3. Unhappy paths
- Event page (M-01):
  - No draw yet: no result control; "Draw teams" works after the time, as approved (st9).
  - Before the match time: "Declare winner" aria-disabled with its reason (st1).
  - Browser clock behind the server clock while a result exists (it was declared from another device): both controls aria-disabled, each with its reason, in the order of the controls (st10).
  - Browser clock ahead of the server clock: "Declare winner" is offered too early and the server answers 409 event_not_finished (M-02 st6).
  - A tie, or a result not declared yet: no badge and no text; the two look the same (REQ-M020, accepted with OQ-M4 (a)) (st7).
  - A winner who left the event after the draw: still a player of the team, "Not in the event" as approved, and keeps the point (REQ-M040) (st8).
  - Every player of the winning team has a deleted account: "No players to show." with the badge "Winner"; their points count but are shown nowhere (REQ-M051) (st11).
  - Event creator no longer an active member: nobody sees a result control or a draw control; the result stays shown and keeps counting (REQ-M010) (looks like st6 for every viewer).
  - Loading, errors and the not-available page: unchanged (events screen 03). An event with no type: no Teams section, no result (event-types 03 st9, unchanged).
- Declare winner dialog (M-02), in the server's order (plan, "Contract"); the build table is section 10.2:
  - Nothing chosen: "Save result" aria-disabled, no reason text (st1).
  - 403 origin_forbidden: the REUSED origin text as the alert; not final (as st10).
  - 401: the login page with the auth notice (session guard, unchanged). Not a dialog state.
  - 404 (event deleted, or the caller left the room): the dialog closes and the page is read again; if the read is 404, "This event is not available." with "Back to your rooms" (events F-E7). Not a dialog state.
  - 403 not_creator: the REUSED text; final (st8).
  - 409 not_football_match: not reachable from the UI (the control exists only on a football match, and the type cannot change); N1, not final (st11).
  - 400 validation_failed: not reachable from the UI (the dialog always sends a valid body); N1, not final (st11).
  - 409 event_not_finished: the PROPOSAL text; not final, the choice is kept, "Save result" stays enabled, the event is read again (st6).
  - 409 no_draw: not reachable from the UI (the control needs a draw, and a draw is never deleted); the PROPOSAL text; final (st9).
  - 409 draw_not_latest: the PROPOSAL text; not final; the event is read again, the second lines show the new teams, and the choice is reset to the current result (st7).
  - No connection: the REUSED network text; not final, the choice is kept (st10).
  - 5xx or any other answer: N1 "The result was not saved. Try again."; not final, the choice is kept (st11).
  - Double submit: "Save result" is disabled while pending (st5).
  - A request that changes nothing (the current team again): 200, the dialog closes, no notice (M-01 st4).
- Edit dialog (M-04):
  - 409 result_declared for a new time: the field error on Date and time (st2). The alternative drawn for UM12 (an alert at the top, st3) was not chosen.
  - A new time in the past: the built check and the approved text come first, before the submit; the server also checks it before result_declared (REQ-M023) (st4).
  - Other refusals and failures: unchanged (event-types screen 05; events screen 05).
- Draw dialog (M-05):
  - 409 result_declared (a winner was declared after this page was loaded, for example from another tab): the alert, final; the event is read again (st1). After Cancel the page shows the result and "Draw again" disabled; no notice (st2).
  - Other refusals and failures: unchanged (event-types screen 04).
- Room page, Points (M-03):
  - Loading: only the section waits (st4).
  - No connection: the section error with the REUSED network text and "Try again" (st5).
  - 5xx: the same with the REUSED server text (st6).
  - 404 (the viewer is no longer in the room, or the room was deleted) and 401: the room page's own 404 and the login page, unchanged (build: section 10.2, PT1).
  - Every member has 0 points: the list is shown, never empty (st3).

## 4. Screen and state inventory
- M-01 Event page of a football match, Teams section (screens/01-event-page-teams.html; REQ-M022, REQ-M060, REQ-M062, REQ-M063). 11 states, all to be built:
  1. creator, teams drawn, before the match time;
  2. creator, after the match time, no result yet;
  3. creator, just declared Team B the winner (F-M1);
  4. creator, a result, no notice (page opened later, or the same team saved again);
  5. creator, just cleared the result (F-M2);
  6. member in the winning team;
  7. member, the match is over and no result is declared;
  8. Team A won; one of its players left the event after the draw;
  9. creator, after the match time, no draw yet;
  10. creator, a result, and the browser clock is behind the server (rare);
  11. the winning team has nobody to show (rare).
- M-02 Declare winner dialog (screens/02-declare-winner-dialog.html; REQ-M061). 11 states, all to be built:
  1. opened from "Declare winner": nothing chosen;
  2. Team B chosen: ready;
  3. opened from "Change result": the current result chosen, "No result" offered;
  4. "No result" chosen;
  5. saving;
  6. 409 event_not_finished;
  7. 409 draw_not_latest;
  8. 403 not_creator;
  9. 409 no_draw (not reachable);
  10. no connection (origin noted);
  11. failed (5xx, 400, 409 not_football_match, any other answer). Its note names the N1 alternative, which was not chosen.
  - Not dialog states: 404 (the dialog closes, F-E7) and 401 (login).
- M-03 Room page with the Points section (screens/03-room-page-points.html; REQ-M064, REQ-M051, REQ-M052). 8 states:
  1. member, Points directly below Events (UM1 (a), approved);
  2. room creator, the built creator order;
  3. every member has 0 points;
  4. loading the points;
  5. load error, no connection;
  6. load error, server error;
  7. UM1 alternative (b), Points below Members: not chosen, do not build;
  8. UM1 alternative (c), Points above Events: not chosen, do not build.
- M-04 Edit event dialog of a match with a result (screens/04-edit-event-dialog.html; REQ-M023, REQ-M065). 4 states:
  1. unchanged dialog;
  2. 409 result_declared on Date and time (UM12 (a), approved);
  3. UM12 alternative (b), an alert at the top: not chosen, do not build;
  4. a new time in the past (unchanged check).
- M-05 Draw teams dialog refused by a result (screens/05-draw-teams-dialog.html; REQ-M022, REQ-M065). 2 states, both to be built:
  1. 409 result_declared, final (UM13);
  2. after Cancel: the page with the result.
- M-06 Messages (screens/06-messages.html): every text of section 6 in place, with its tag, its key and where it shows. Groups:
  - A. Teams section: controls and reasons;
  - B. Winner badge and notices;
  - C. Declare winner dialog: labels;
  - D. Declare winner dialog: refusals and failures (it also shows the N1 alternative, not chosen);
  - E. Refusals in the edit and draw dialogs;
  - F. Room page: Points.
- components.html: every state of each new part (result control; "Draw again" disabled; section head; winning card; notices; dialog choices; "Save result" and "Cancel"; the dialog; Points rows with loading and error; the edit and draw refusals) and the contrast summary (section 7 here).
- Unchanged, not drawn again: the create-event page and the room page events row (they show no result, REQ-M065); the event page above the Teams section; the loading, error and not-available states of the event page and the room page; the confirmation dialogs.

## 4a. Match-results-only additions (tokens.css, appended after the event-types tokens)
Classes only. Every value is a token or a plain layout value; no custom property is added. The build copies this block (section 10.3).
- .section-controls, .section-controls .btn (the creator's group in the Teams section head: wraps, and the buttons fill the line when they stack; DM-2)
- .badge--winner (success border, fill and text), .team--winner (2 px success border; the padding is 1 px less so the card does not grow), .team--winner .team__title (title and badge on one line, wrapping; DM-5)
- .choice--described, .choice--described .choice__input (the radio lines up with the first line), .choice__text, .choice__desc (the players line: small, muted, wraps anywhere), .choice:has(input:disabled) .choice__desc (DM-7)
- .points-rows, .points-row (two columns: who, value), .points-row__who, .points-row__name (name and "You", wrapping), .points-row__login, .points-row__value (bold, tabular figures, no wrap, right; DM-10)
Nothing in the events or event-types classes is redefined. Selectors shared with event-types/tokens.css: none.

## 5. Screen questions: approved answers (every answer approved by the user at Gate A, 2026-12-08, "Gate A: approve all as recommended.")
- UM1 [approved 2026-12-08: (a)] Where does "Points" go on the room page? (a) directly below Events (M-03 st1, st2); (b) below Members (st7); (c) above Events (st8). Approved: (a). (b) puts the points below a member list of up to 50 people, out of view on a phone; (c) moves "Create event", the room page's primary action, below a list that grows with the room. This is DM-9.
- UM2 [approved 2026-12-08: yes] Mark the viewer's own row in Points with "You"? Approved: yes, the approved "You" badge after the name (M-03 st1), as in the member list and the teams.
- UM3 [approved 2026-12-08: no] Rank numbers (1, 2, 3) in Points? Approved: no. Equal points would need shared ranks, and the spec asks only for the order (REQ-M052). The order and the right-aligned values already show the ranking.
- UM4 [approved 2026-12-08] Points loading and error states: only the section waits or fails, with the built progress line and section error, NEW texts N2 and N3, and "Try again" that reloads the points only (M-03 st4 to st6).
- UM5 [approved 2026-12-08: (a)] Where are the creator's controls? (a) both in the Teams section head, "Draw again" then the result control (M-01, DM-2); (b) the result control below the team cards. Approved: (a): one place for the creator's actions, the focus target after the dialog sits right above the notice, and nothing moves when the teams change. (b) was not drawn.
- UM6 [approved 2026-12-08] Button emphasis: "Declare winner" primary, "Change result" secondary (M-01 st2, st3). While no result exists the declaration is the next step; after it, changing is rare. "Draw again" stays secondary.
- UM7 [approved 2026-12-08: (a)] How is the winner marked? (a) the text badge "Winner" in the card title and a 2 px success border on that card (M-01 st3, components section 4); (b) the badge only. Approved: (a). The word carries the meaning; the border repeats it and makes the winner easy to find at a glance. No colour carries meaning on its own (REQ-M062, REQ-T027).
- UM8 [approved 2026-12-08: (b)] What do the dialog choices show? (a) "Team A" and "Team B" only; (b) each with a second line listing its players (M-02 st1, components section 6). Approved: (b). The dialog covers the team cards, so without the names the creator would have to remember which team is A. The line is the radio's description, so the radio's name stays "Team A".
- UM9 [approved 2026-12-08: (a)] "Save result" while nothing is chosen: (a) aria-disabled, keeps the focus, no reason text (spec OQ-M16 (a): no new text); (b) the disabled attribute. Approved: (a), as the draw dialog's "Draw teams" (event-types U1) and events D-E5. A press sends nothing (M-02 st1, st7; components section 7).
- UM10 [approved 2026-12-08: (a)] Where is the focus when the dialog opens? (a) on Cancel, the built safe choice; (b) on the chosen radio, or Team A. Approved: (a), as the built dialogs: a key press at open cannot save anything. From Cancel, Tab reaches "Save result" and Shift+Tab reaches the choices; the arrow keys move between the choices. (Build note on the Tab stops of the radio group in the built Dialog: section 10.8, item 1.)
- UM11 [approved 2026-12-08] Dialog behaviour per refusal (section 3, M-02 st6 to st11): event_not_finished keeps the dialog open with the choice kept and "Save result" enabled, and reads the event again; draw_not_latest keeps it open, reads the event again and resets the choice to the current result; not_creator and no_draw are final (the choices and "Save result" disabled; Cancel closes and the page is read again); network and origin keep the choice; not_football_match, 400, 5xx and any other answer show N1 and keep the choice; 404 closes the dialog and reads the page; 401 opens the login page. The alert is read at once (role alert) and the focus goes to Cancel. Build table: section 10.2.
- UM12 [approved 2026-12-08: (a)] Where does the edit dialog show 409 result_declared? (a) as the field error of Date and time (M-04 st2); (b) as an alert at the top (st3). Approved: (a). It points at the field the user changed and is read with it, the way 409 max_below_participants shows on Maximum users.
- UM13 [approved 2026-12-08] Draw dialog 409 result_declared: an alert at the top and final (the checkboxes and "Draw teams" disabled; Cancel closes; the page then shows the result) (M-05 st1, st2). A new draw is not possible until the result is cleared, so a retry cannot help.
- UM14 [approved 2026-12-08: (a)] Should the edit dialog warn before the submit that the time is locked? (a) no: the server refuses a new time and the dialog shows the text (M-04 st1, st2); (b) a hint on Date and time, or the field disabled, while the match has a result. Approved: (a). (b) would add a rule and a text that the approved spec does not have (REQ-M065), so it would need a spec change.
- UM15 [approved 2026-12-08: (a)] A mobile pass (mobile-designer) for this feature? (a) no: the screens are fluid and were checked at 360 px (section 9), and the plan has no mobile step; (b) yes, before the build. Approved: (a). No mobile pass follows.

## 6. Copy table (EVENTS_COPY keys; ROOMS_COPY or COPY where marked). All approved by the user at Gate A, 2026-12-08.
Keys follow the structure of frontend/src/events/copy.ts. Placeholders are function arguments. Counts: 17 PROPOSAL, 3 NEW, 17 REUSED. No PROPOSAL text differs from spec 7.3. Every text below is approved: PROPOSAL P1 to P17, NEW N1 to N3, REUSED R1 to R17. The keys of this table are the final keys; the code form for the build (functions, arguments, the singular form) is section 10.1, with the same texts. Screen 06 shows every row in place. Texts of the approved screens that appear unchanged around the new parts (for example "Teams", "Draw teams", "Draw again", "Drawn {time}", "Not in a team", "No teams yet.", the edit dialog labels and hints) are not listed.

### 6.1 PROPOSAL (spec 7.3, word for word) - approved 2026-12-08
| # | Key | Text | Source | Where |
|---|---|---|---|---|
| P1 | result.declare, resultDialog.title | Declare winner | spec 7.3 event page (control and dialog title); REQ-M060, REQ-M061 | M-01 st1, st2, st5 (control); M-02 every state (title, and the name of the choices) |
| P2 | result.change | Change result | spec 7.3 event page; REQ-M060 | M-01 st3, st4, st8, st10; M-05 st2 |
| P3 | resultDialog.none | No result | spec 7.3 event page; REQ-M061 | M-02 st3, st4 |
| P4 | resultDialog.submit | Save result | spec 7.3 event page; REQ-M061 | M-02 st1 to st4, st6 to st11 |
| P5 | teams.winner | Winner | spec 7.3 event page (badge); REQ-M062 | M-01 st3, st4, st6, st8, st10, st11; M-05 st2 |
| P6 | notice.resultSaved | Result saved. | spec 7.3 event page (notice); REQ-M063 | M-01 st3 |
| P7 | notice.resultCleared | Result cleared. | spec 7.3 event page (notice); REQ-M063 | M-01 st5 |
| P8 | reason.resultNotYet | You can declare the winner after the match time has passed. | spec 7.3 event page (disabled reason); REQ-M060 | M-01 st1, st10 |
| P9 | reason.drawBlocked | Clear the result to draw again. | spec 7.3 event page ('Draw again' disabled reason); REQ-M022 | M-01 st3, st4, st8, st10; M-05 st2 |
| P10 | error.eventNotFinished | This match has not finished yet. | spec 7.3 refusals, event_not_finished; REQ-M012 | M-02 st6 |
| P11 | error.noDraw | Draw teams before you declare a winner. | spec 7.3 refusals, no_draw; REQ-M021 | M-02 st9 (not reachable) |
| P12 | error.drawNotLatest | The teams have changed. Check them and declare the winner again. | spec 7.3 refusals, draw_not_latest; REQ-M021 | M-02 st7 |
| P13 | error.resultDeclaredDraw | A winner has been declared. Clear the result to draw again. | spec 7.3 refusals, result_declared in the draw dialog; REQ-M022, REQ-M065 | M-05 st1 |
| P14 | error.resultDeclaredTime | A winner has been declared. Clear the result to change the time. | spec 7.3 refusals, result_declared in the edit dialog; REQ-M023, REQ-M065 | M-04 st2 (field error) |
| P15 | points.heading | Points | spec 7.3 room page (section title); REQ-M064 | M-03 every state |
| P16 | points.value(n), n other than 1 | {n} points | spec 7.3 room page (row value); REQ-M064 | M-03 st1, st2, st3 ("0 points") |
| P17 | points.value(1) | 1 point | spec 7.3 room page (row value for 1); REQ-M064 | M-03 st1, st2 |

### 6.2 NEW (written in this design) - approved 2026-12-08
| # | Key | Text | Source | Where |
|---|---|---|---|---|
| N1 | error.resultFailed | The result was not saved. Try again. | NEW: the spec has no text for an EV10 5xx, 400, 409 not_football_match or other answer. The pattern of the approved "The teams were not drawn. Try again." (event-types N4). Approved as written; the Gate A alternative (the REUSED EVENTS_COPY.error.change) was not chosen. | M-02 st11 |
| N2 | points.loading | Loading points... | NEW: the spec has no Points loading state (UM4). The pattern of the approved "Loading events..." | M-03 st4 |
| N3 | points.errorTitle | The points could not be loaded. | NEW: the spec has no Points error state (UM4). The pattern of the approved "The events could not be loaded." | M-03 st5, st6 (alert title) |

### 6.3 REUSED (approved earlier; unchanged; their use here approved 2026-12-08)
| # | Key | Text | Source | Where |
|---|---|---|---|---|
| R1 | ROOMS_COPY.form.cancel | Cancel | rooms; spec 7.3 lists it as reused | M-02 every state; M-04, M-05 (unchanged) |
| R2 | EVENTS_COPY.teams.teamA | Team A | event-types P9; spec 7.3 lists it as reused | M-01 cards; M-02 choices |
| R3 | EVENTS_COPY.teams.teamB | Team B | event-types P10; spec 7.3 lists it as reused | M-01 cards; M-02 choices |
| R4 | EVENTS_COPY.edit.saving | Saving... | events (edit dialog pending label) | M-02 st5 |
| R5 | EVENTS_COPY.error.notCreator | Only the creator of this event can do this. | events | M-02 st8 |
| R6 | ROOMS_COPY.common.network | We could not reach the server. Check your connection, then try again. | rooms | M-02 st10; M-03 st5 |
| R7 | ROOMS_COPY.common.origin | This request was blocked. Reload the page and try again. | rooms | M-02 (st10 note: 403 origin_forbidden) |
| R8 | ROOMS_COPY.common.server | Something went wrong on our side. Try again. | rooms | M-03 st6 |
| R9 | COPY.tryAgain | Try again | auth | M-03 st5, st6 |
| R10 | EVENTS_COPY.participants.you | You | events (same text as ROOMS_COPY.room.you) | M-03 Points rows (new place); M-01 team rows (unchanged) |
| R11 | EVENTS_COPY.teams.notInEvent | Not in the event | event-types P11 | M-01 st8 |
| R12 | EVENTS_COPY.teams.noMembers | No players to show. | event-types N5 | M-01 st11; M-02 the players line of a team with nobody to show (components section 6) |
| R13 | EVENTS_COPY.notAvailable.title | This event is not available. | events (F-E7) | after an EV10 404 and a 404 read (M-02 note) |
| R14 | EVENTS_COPY.notAvailable.body | It may have been deleted, or you may no longer be in this room. | events (F-E7) | same |
| R15 | EVENTS_COPY.notAvailable.backToRooms | Back to your rooms | events (F-E7) | same |
| R16 | EVENTS_COPY.notice.saved | Event saved. | events | F-M4: a save that keeps the time (M-04 st1 note) |
| R17 | EVENTS_COPY.error.timePast | Choose a time in the future. | events | M-04 st4 |

## 7. Contrast (computed 2026-12-08 from tokens.css; WCAG relative luminance; light / dark)
AA thresholds: 4.5:1 for text, 3:1 for control boundaries, focus rings and meaningful icons. 37 pairs, 33 with a minimum: all 33 pass in both schemes (0 failures). The same figures are in components.html section 11.

| Pair | Light | Dark |
|---|---|---|
| **Text (4.5:1)** | | |
| "Winner" badge text (success) on its fill | 6.86 | 7.98 |
| "Result saved." and "Result cleared." (text) on the success fill | 14.02 | 12.19 |
| Reason text (muted) on surface | 7.55 | 8.27 |
| Choice title (text) on surface | 15.65 | 13.93 |
| Choice title on hover | 13.92 | 12.31 |
| Players line (muted) on surface | 7.55 | 8.27 |
| Players line on hover | 6.71 | 7.31 |
| Points name and value (text) on surface | 15.65 | 13.93 |
| Points login (muted) on surface | 7.55 | 8.27 |
| "You" badge text on its fill | 13.92 | 12.31 |
| "Not in the event" badge text on surface | 15.65 | 13.93 |
| Field error on surface | 6.57 | 8.03 |
| Alert text on the error fill | 13.69 | 12.85 |
| Primary button text (Declare winner, Save result) | 6.09 | 7.91 |
| Same, hover | 7.90 | 10.02 |
| Same, active | 10.59 | 6.33 |
| Secondary button text (Change result, Draw again, Cancel, Try again) | 15.65 | 13.93 |
| Same, hover | 13.92 | 12.31 |
| Same, active | 11.23 | 10.23 |
| Disabled button text on the disabled fill (exempt) | 4.79 | 5.03 |
| Disabled choice title and players line on the disabled fill (exempt) | 4.79 | 5.03 |
| **Boundaries, focus and icons (3:1)** | | |
| Winning card border (success) on surface | 7.66 | 9.11 |
| Notice check mark (success) on the success fill | 6.86 | 7.98 |
| Choice border on surface | 4.61 | 5.42 |
| Choice hover border (border-strong) on hover | 6.71 | 7.31 |
| Checked choice border (primary) on surface | 6.09 | 6.88 |
| Checked choice border on hover | 5.42 | 6.07 |
| Radio checked fill (accent primary) on surface | 6.09 | 6.88 |
| Secondary button border on surface | 4.61 | 5.42 |
| Focus ring on surface | 10.04 | 10.52 |
| Focus ring on hover | 8.93 | 9.30 |
| Focus ring on the disabled fill (a focused aria-disabled control) | 8.54 | 9.41 |
| Reason icon ring (muted) on surface | 7.55 | 8.27 |
| Alert icon fill (error) on the error fill | 5.75 | 7.40 |
| Alert icon mark on its fill | 6.57 | 9.23 |
| **Decorative (no minimum)** | | |
| "Winner" badge border on its fill | 6.86 | 7.98 |
| Points row rule (divider) on surface | 1.39 | 1.36 |

Not computed: the unchecked native radio outline. The browser draws it, not a token; it follows color-scheme.

## 8. Gate A list and result
Result, 2026-12-08: the user answered "Gate A: approve all as recommended." (verbatim, relayed by the orchestrator). Every item below is approved as recommended; none was overridden. The orchestrator relayed the list as 29 items: item 1, DM-1 to DM-10, UM1 to UM15, item 4 and item 5.
1. Components (components.html). Recommendation: approve. Result: approved.
2. DM-1 to DM-10 (section 1). Recommendation: approve each. Result: all approved, including the two that change decisions the user approved earlier:
   - DM-4: "Draw again" is shown disabled with "Clear the result to draw again." while a result exists. It replaces event-types DT-6 ("never disabled"); it is forced by REQ-M022 of the approved spec. Approved.
   - DM-9: the room page gains the section "Points" directly below Events. It changes the events D-E3 layout. Approved.
3. UM1 to UM15 (section 5). Recommendation: as given for each. Result: all approved as recommended (section 5 lists each answer).
4. Texts (section 6): 17 PROPOSAL, word for word from spec 7.3 (none changed); 3 NEW (N1 to N3); 17 REUSED, unchanged. Recommendation: approve all, with N1 as written. Result: all approved, N1 as written.
5. Screens 01 to 06 and the gallery (index.html). Recommendation: approve. Result: approved. The UM1 and UM12 alternatives drawn in the screens (M-03 st7, st8; M-04 st3) are not chosen and are not built.

## 9. Checks run (2026-12-08)
- Tokens, prefix:
  - Command, from docs/design: `head -c 33046 match-results/tokens.css | cmp - event-types/tokens.css`. 33046 is the byte size of event-types/tokens.css (LF line endings).
  - Result: identical, exit 0 (run in call 1 and again in call 2). The file is 35948 bytes and 626 lines, so the appended block is 2902 bytes and 35 lines (lines 592 to 626).
- Tokens, appended block:
  - `tail -c 2902 match-results/tokens.css | grep -Ec '(^|[;{[:space:]])--[A-Za-z0-9-]+[[:space:]]*:'` gives 0, so no custom property is declared.
  - None of the new class names occurs in event-types/tokens.css or events/tokens.css, so no approved class is redefined.
  - `git status docs/design/event-types docs/design/events` shows no change.
- Contrast: a Python script computed the 37 pairs of section 7 from the token values (light and dark): 0 failures.
- Renders: see section 9.1.

### 9.1 Renders (2026-12-08, call 1)
- Method: headless Chrome (`--headless=new`) with its own profile in the session scratchpad, so no browser of the user was touched; no Chrome process of the check was left running (checked by command line). Each page in an iframe of the given width (1280 or 360 px; Chrome's window cannot be 360 px wide), 1800 px high, opened at a state anchor. Light: `--blink-settings=preferredColorScheme=1`. Dark: `--force-dark-mode` with `preferredColorScheme=0`. Output outside the repo: C:\Users\adrian\AppData\Local\Temp\claude\s\921134712777\scratchpad\mr\shots (142 PNG files).
- Captured, each at 1280 and 360 px, light and dark: components.html #c1, #c3, #c4, #c6, #c8, #c9, #c10; 01 #st1, #st3, #st5, #st8, #st10, #st11; 02 #st1, #st3, #st5, #st7, #st9, #st11; 03 #st1, #st3, #st5, #st7, #st8; 04 #st1, #st3; 05 #st1, #st2; 06 #g1 to #g6; index.html. Also index.html opened directly at 1280 px (and the approved event-types gallery, for comparison).
- Read: components #c4 1280 light (before and after the fix), #c3 360 dark, #c9 360 dark; 01 #st3 360 light, #st10 1280 dark, #st11 360 dark; 02 #st1 360 dark, #st7 1280 light; 03 #st1 360 light, #st5 1280 dark; 04 #st1 360 dark; 05 #st1 360 light; 06 #g1 1280 light, #g2 1280 dark (after the fix), #g3 360 light (after the fix), #g4 360 dark, #g6 360 light; index.html in the frame and opened directly.
- Found and fixed:
  - components.html section 4 and screen 06 group B: the lone "Winner" badge specimen stretched across its grid cell (the cell is a grid, and the badge was a direct item). Specimen layout only; the badge in the product is not affected. It now sits in an .actions row, like the comparison badges next to it.
  - Screen 06 group C: the dialog title specimen was a paragraph, which renders without the heading weight. It is now an h3, as in components.html section 8, so it looks as in the dialog.
- Seen, not a defect: inside the test frame the gallery was captured scrolled to its last card (with file access allowed, the anchors of the nested frames scroll their parent). Opened directly, index.html stays at the top and every frame shows its state. No change.
- Result: no clipping or overflow at 360 px; the section head buttons stack and fill the line; the team cards stack with the winner in its place; the Points value stays on the right and long names and logins wrap. Aria-disabled and disabled controls look different from enabled ones. "Winner", "You" and "Not in the event" are text in both schemes. Dark mode applies to every page.
- Not run: screen reader, keyboard-only and touch tests. The focus order and aria are written into the markup and are to be checked in the frontend journey tests (plan step P6).
- Call 2 did not render the screens again: none changed. index.html was checked after its badge change (section 11).

## 10. Handoff for the react-developer (plan step P6)
Read all of section 10 first. Then use the screens for the markup:
- 01 for the Teams section of the event page (all 11 states);
- 02 for the new Declare winner dialog (all 11 states);
- 03 states 1 to 6 for the Points section and its place on the room page (not states 7 and 8);
- 04 states 1, 2 and 4 for the edit dialog (not state 3);
- 05 for the draw dialog;
- 06 for every text with its key.
components.html shows every state of each new part. Where this section and a screen differ, this section wins; the differences are listed in 10.8. Everything not named here (the rest of the event page, the room page, the create page, the confirmation dialogs) stays as built.

### 10.1 EVENTS_COPY: final keys and texts (approved 2026-12-08)
Add these keys to `EVENTS_COPY` in frontend/src/events/copy.ts. Three groups are new: result, resultDialog, points. Four existing groups gain keys: teams, reason, error, notice. 20 new keys. The texts are exact, character for character; "..." is three full stops, as in the existing keys. No existing key is changed.

| Key | Exact text (placeholders in braces) | Argument comes from | Used in |
|---|---|---|---|
| result.declare | Declare winner | - | 01 result control, no current result |
| result.change | Change result | - | 01 result control, with a current result |
| resultDialog.title | Declare winner | - | 02 dialog title (also when opened from "Change result"), and the name of the radio group |
| resultDialog.none | No result | - | 02 third choice, only with a current result |
| resultDialog.submit | Save result | - | 02 submit |
| teams.winner | Winner | - | 01 badge in the title of the winning card |
| reason.resultNotYet | You can declare the winner after the match time has passed. | - | 01 reason under the head while the result control is aria-disabled |
| reason.drawBlocked | Clear the result to draw again. | - | 01 reason under the head while "Draw again" is aria-disabled |
| error.eventNotFinished | This match has not finished yet. | EV10 409 event_not_finished | 02 alert |
| error.noDraw | Draw teams before you declare a winner. | EV10 409 no_draw | 02 alert |
| error.drawNotLatest | The teams have changed. Check them and declare the winner again. | EV10 409 draw_not_latest | 02 alert |
| error.resultDeclaredDraw | A winner has been declared. Clear the result to draw again. | EV9 409 result_declared | 05 draw dialog alert |
| error.resultDeclaredTime | A winner has been declared. Clear the result to change the time. | EV4 409 result_declared | 04 field error of Date and time |
| error.resultFailed | The result was not saved. Try again. | EV10 400, 409 not_football_match, 5xx, any other failure | 02 alert |
| notice.resultSaved | Result saved. | outcomeOf(...) === 'saved' | 01 notice, top of the Teams section |
| notice.resultCleared | Result cleared. | outcomeOf(...) === 'cleared' | 01 notice, top of the Teams section |
| points.heading | Points | - | 03 section title (h2) and the name of the list |
| points.value(n) | n = 1: 1 point. Any other n: {n} points | n = PointsRow.points | 03 row value |
| points.loading | Loading points... | - | 03 progress line |
| points.errorTitle | The points could not be loaded. | - | 03 section error title |

Singular and plural: points.value has a singular form for 1 only. 0 uses the plural ("0 points"), as drawn in 03 state 3. Points are never negative (REQ-M041).

The code form, to merge into the existing object (`...` marks the existing keys, which stay as they are):

```ts
result: {
  declare: 'Declare winner',
  change: 'Change result',
},
resultDialog: {
  title: 'Declare winner',
  none: 'No result',
  submit: 'Save result',
},
teams: {
  ...,
  winner: 'Winner',
},
reason: {
  ...,
  resultNotYet: 'You can declare the winner after the match time has passed.',
  drawBlocked: 'Clear the result to draw again.',
},
error: {
  ...,
  eventNotFinished: 'This match has not finished yet.',
  noDraw: 'Draw teams before you declare a winner.',
  drawNotLatest: 'The teams have changed. Check them and declare the winner again.',
  resultDeclaredDraw: 'A winner has been declared. Clear the result to draw again.',
  resultDeclaredTime: 'A winner has been declared. Clear the result to change the time.',
  resultFailed: 'The result was not saved. Try again.',
},
notice: {
  ...,
  resultSaved: 'Result saved.',
  resultCleared: 'Result cleared.',
},
points: {
  heading: 'Points',
  value: (n: number): string => (n === 1 ? '1 point' : `${n} points`),
  loading: 'Loading points...',
  errorTitle: 'The points could not be loaded.',
},
```

Existing keys used by the new screens. Do not copy them into new keys:
- ROOMS_COPY.form.cancel: Cancel, the dialog's Cancel (R1).
- EVENTS_COPY.teams.teamA and teams.teamB: the radio labels (R2, R3).
- EVENTS_COPY.edit.saving: "Saving...", the submit label while pending (R4).
- EVENTS_COPY.error.notCreator (R5).
- ROOMS_COPY.common.network, common.origin and common.server (R6 to R8).
- COPY.tryAgain (auth), through the built FailureAlert (R9).
- EVENTS_COPY.participants.you: "You" on the viewer's Points row (R10).
- EVENTS_COPY.teams.notInEvent and teams.noMembers (R11, R12); noMembers is also the players line of a team with nobody to show.
- EVENTS_COPY.notAvailable.title, .body and .backToRooms (R13 to R15), through the built not-available page.
- EVENTS_COPY.notice.saved and error.timePast (R16, R17), unchanged in the edit dialog.

Text functions in frontend/src/events/failureMessages.ts:
- New `resultFailureText(failure: EventFailure): string | null` for the Declare winner dialog: the rows of the EV10 table in 10.2. It returns null for not_found and session.
- `drawFailureText` gains one case: `result_declared` returns EVENTS_COPY.error.resultDeclaredDraw. Today it falls to the default (error.drawFailed).
- `changeFailureText` does not change. The edit dialog shows result_declared on the field, never in its alert (10.2, EV4).

### 10.2 Failure tables (EV10, EV4, EV9, PT1)
The failure is failureOf(error) from failures.ts (P5 has the four new codes). "Read again" names what is read after the failure and who does it; "hook" means the P5 hook already does it.

EV10, the Declare winner dialog (UM11; screen 02):

| Failure | HTTP | Alert text | The dialog | Read again |
|---|---|---|---|---|
| origin | 403 origin_forbidden | ROOMS_COPY.common.origin | stays open; choice kept; "Save result" follows canSave | nothing |
| session | 401 | none | the session guard opens the login page with the auth notice | - |
| not_found | 404 | none | closes (F-E7); no notice | the event and the room's list (hook). A 404 read shows the not-available page (R13 to R15). |
| not_creator | 403 | EVENTS_COPY.error.notCreator | final: the fieldset (every choice) and "Save result" get the `disabled` attribute; Cancel and Escape close (02 st8) | the event, when the dialog closes (the screen does it, as the draw dialog's `close()`). The control is then gone. |
| not_football_match | 409 | EVENTS_COPY.error.resultFailed | stays open; choice kept (not reachable from the UI) | nothing |
| validation | 400 | EVENTS_COPY.error.resultFailed | stays open; choice kept (not reachable from the UI) | nothing |
| event_not_finished | 409 | EVENTS_COPY.error.eventNotFinished | stays open; choice kept; "Save result" stays enabled (02 st6) | the event (hook) |
| no_draw | 409 | EVENTS_COPY.error.noDraw | final, as not_creator (02 st9; not reachable from the UI) | the event (hook), and again when the dialog closes (harmless) |
| draw_not_latest | 409 | EVENTS_COPY.error.drawNotLatest | stays open; after the read the players lines show the new teams and the choice is reset to initialChoice(result after the read) (02 st7) | the event (hook) |
| network | - | ROOMS_COPY.common.network | stays open; choice kept (02 st10) | nothing |
| server, and any other failure | 5xx, 405, an answer that does not decode, any other code | EVENTS_COPY.error.resultFailed | stays open; choice kept (02 st11) | nothing |

Every row with an alert: the built `<Alert>` (role="alert") at the top of the dialog body, above the form; the focus goes to Cancel (the built Dialog's `failed`). The alert stays while the choice changes; it clears at the next submit and when the dialog closes.

EV4, the edit dialog (UM12 (a); screen 04 state 2). Only one row is new; every other refusal is unchanged:

| Failure | HTTP | Text | Where shown | The dialog | Read again |
|---|---|---|---|---|---|
| result_declared | 409 | EVENTS_COPY.error.resultDeclaredTime | the field error of Date and time (FormField `error` of startsAt: aria-invalid, and the error id in aria-describedby). No alert. | stays open; every typed value kept; "Save event" stays enabled (not final: a save that keeps the stored time succeeds); the focus goes to Cancel (built `failed`), as for 409 max_below_participants. The error clears when a field changes (the built `changed` calls update.reset()). | the event (hook, useUpdateEvent) |

In EditEventDialog: the startsAt error is `errors.startsAt ? startsAtMessage(errors.startsAt) : failure === 'result_declared' ? EVENTS_COPY.error.resultDeclaredTime : undefined`, and `alertText` is null for result_declared (as for max_below_participants). A new time in the past is still refused before the submit by the built check, with error.timePast (04 state 4). No check of the result runs before the submit (UM14 (a)).

EV9, the draw dialog (UM13; screen 05). Only one row is new; every other refusal is unchanged (event-types 10.1):

| Failure | HTTP | Alert text | The dialog | Read again |
|---|---|---|---|---|
| result_declared | 409 | EVENTS_COPY.error.resultDeclaredDraw | final: add result_declared to `final` beside not_creator and not_football_match, so every checkbox and "Draw teams" get the `disabled` attribute; Cancel and Escape close; the focus goes to Cancel (05 st1) | the event (hook, useDrawTeams, before the alert shows); `close()` reads it again because the refusal is final (harmless). After the close the focus returns to "Draw again", now aria-disabled with its reason, and the page shows the result. No notice (05 st2). |

PT1, the Points section of the room page (UM4; screen 03 states 4 to 6). The section body shows exactly one of: the error, the loading line, the rows. A failed list never shows stale rows (as the built Events section).

| State or failure | Text | Where shown | Behaviour |
|---|---|---|---|
| loading (no data yet) | EVENTS_COPY.points.loading | the built progress line in the section, below the title | only this section waits; the rest of the room page is usable |
| network | title EVENTS_COPY.points.errorTitle, text ROOMS_COPY.common.network | the built `<FailureAlert>` (role="alert") in the section, in place of the rows | "Try again" (COPY.tryAgain, built into FailureAlert) calls the points query's refetch: PT1 only |
| origin | title points.errorTitle, text ROOMS_COPY.common.origin | same | same. PT1 is a GET with no Origin check, so this is not expected; loadFailureText covers it. |
| server, and any other failure | title points.errorTitle, text ROOMS_COPY.common.server | same | same |
| not_found | title points.errorTitle, text ROOMS_COPY.common.server (loadFailureText, as the Events section) | same | also read the room again (refreshRoom from rooms/queries.ts): the room read is then 404 and the room page shows its own not-available page (RM-10), the approved outcome of a 404 (section 3). R3 and PT1 are read together when the page opens, so the usual case is already the room page's own 404; this row is the race where the viewer is removed between the two reads. |
| session | none | - | the session guard opens the login page |

The text is `loadFailureText(failureOf(error))` from failureMessages.ts, as EventsSection uses it.

### 10.3 CSS: the block to copy into frontend/src/events/events.css
- Copy lines 596 to 626 of docs/design/match-results/tokens.css, verbatim, to the end of frontend/src/events/events.css. They run from the comment "/* Teams section head with the creator's controls (DM-2)..." to the line `.points-row__value { ... }`, the last line of the file.
- Do not copy lines 592 to 595 (the design file's header comment and a blank line). Write a one-line header instead, for example "/* Match-results classes (docs/design/match-results/handoff.md, section 4a), copied verbatim from the approved design tokens.css. */".
- Lines 1 to 591 are the event-types tokens and classes. The app has them already (events.css holds the events and event-types blocks). Do not copy them.
- The block adds no custom property. It uses 10 tokens: --space-1, --space-2, --space-3, --space-4, --text-sm, --color-text-muted, --color-divider, --color-success, --color-success-bg, --color-disabled-text. All 10 exist in frontend/src/styles/tokens.css (checked 2026-12-08).
- The block has no `.is-hover` or `.is-focus` selectors.
- None of its class names is used in the app yet (checked 2026-12-08), so nothing built changes.
- The Points classes are used on the room page. events.css is loaded there already (EventsSection imports it); PointsSection imports './events.css' too, as EventsSection does.

### 10.4 Markup and aria patterns
Teams section (TeamsSection.tsx; 01; the creator's head, the reasons, the winning card):
- Use the P5 helpers on the live event: `drawControl(event)`, `resultControl(event, now)` (now = useNow(), which ticks every 30 s, so "Declare winner" becomes enabled within 30 s of the start minute with no reload) and `winnerOf(event.result)`.
- Head: `<div className="event-section__head"><h2 className="section__title" id={titleId}>{teams.heading}</h2>{group}</div>`.
- Group, only when drawControl is not hidden (the event creator, rule A): `<div className="section-controls">`, holding in this order:
  1. the draw button (built, unchanged label and class rules): "Draw teams" (`btn btn--primary`) before the first draw, "Draw again" (`btn btn--secondary`) after it. While `blockedByResult`: `aria-disabled="true"` and `aria-describedby={drawReasonId}`; a press does nothing (the click handler returns before opening the dialog).
  2. the result button, only when resultControl is not hidden: one `<button type="button">` whose class and label change: kind 'declare': `btn btn--primary` with result.declare; kind 'change': `btn btn--secondary` with result.change. While `finished` is false: `aria-disabled="true"` and `aria-describedby={resultReasonId}`; a press does nothing.
  - The draw button is always the first child of the group, and the result button is added after it, so the draw button stays the same element when the result button appears (DM-2). Each button stays one element across its label changes, so the focus can return to it.
  - Without aria-disabled, do not set aria-disabled or aria-describedby at all (as the built ParticipantList and DrawTeamsDialog do).
- Below the head, in this order (DM-2):
  1. the page notice of place 'teams', when set: the built `<Notice kind="success">` (role="status");
  2. `<p className="reason" id={drawReasonId}>{reason.drawBlocked}</p>`, only while blockedByResult;
  3. `<p className="reason" id={resultReasonId}>{reason.resultNotYet}</p>`, only while the result control is shown and not finished;
  4. as built: "No teams yet." in the empty box, or "Drawn {time}" and the cards.
- Winning card: in the TeamCard of Team A or Team B whose team equals winnerOf(event.result):
  - `<section className="team team--winner" aria-labelledby={titleId}>`;
  - `<h3 className="team__title" id={titleId}>{title}{' '}<span className="badge badge--winner">{teams.winner}</span></h3>`. The space text node matters: the heading, the card and its list are named "Team B Winner", not "Team BWinner". The flex layout of `.team--winner .team__title` ignores the space visually and uses its gap.
  - The list keeps `aria-labelledby={titleId}`, so it is named "Team B Winner" too.
  - The other card and "Not in a team" stay plain (`team`). With no result neither card is marked. The cards keep their places and order (A, then B).
  - A winning team with nobody to show keeps the badge and shows the built `<p className="team__empty">{teams.noMembers}</p>` (01 st11).
- Members (any viewer who is not the creator): no group, no reasons, the cards with the badge (01 st6, st7).

Declare winner dialog (new frontend/src/events/DeclareWinnerDialog.tsx; 02). Use the built Dialog, as DrawTeamsDialog does:
- `title={EVENTS_COPY.resultDialog.title}`; `busy = declare.isPending || declare.isSuccess`; `failed = failure !== null`; `onDismiss = close` (the same close as Cancel); `returnFocusRef` = the page's opener ref. No `descriptionId`: see 10.8, item 3.
- Actions, in this order:
  - `<button type="button" className="btn btn--secondary" disabled={busy} onClick={close}>{ROOMS_COPY.form.cancel}</button>`;
  - `<button type="submit" form={formId} className="btn btn--primary" disabled={busy || final} aria-busy={busy} aria-disabled={blocked ? true : undefined}>{busy ? EVENTS_COPY.edit.saving : EVENTS_COPY.resultDialog.submit}</button>`, where `blocked = !canSave(choice, event.result) && !busy && !final`. No aria-describedby: "Save result" has no reason text (UM9 (a), OQ-M16 (a)).
- Body, in this order:
  1. `<Alert>{alertText}</Alert>` when `resultFailureText(failure)` is not null;
  2. `<form id={formId} className="form" noValidate onSubmit={onSubmit}>` holding one fieldset:
     `<fieldset className="choice-group" aria-label={EVENTS_COPY.resultDialog.title} disabled={busy || final}>`. No legend (no new text): the group is named by the dialog title (10.8, item 2).
- Team option (Team A, then Team B), one per team:
  `<label className="choice choice--described"><input className="choice__input" type="radio" name={groupName} value="A" checked={choice === 'A'} onChange={() => setChoice('A')} aria-describedby={descAId} /><span className="choice__text"><span>{EVENTS_COPY.teams.teamA}</span><span className="choice__desc" id={descAId} aria-hidden="true">{playersA}</span></span></label>`
  - The players line is `aria-hidden="true"` and is the radio's description through aria-describedby. So the radio's name is "Team A" (the label text without the hidden line) and its description is the players line, as drawn (UM8 (b)).
  - playersA: the members of `teamsOf(event.latestDraw, event.participants).teamA`, as `${name} ${surname}`, joined with ", ", in the order of the team card. It includes players who are no longer in the event, without badges. A team with no member to show: EVENTS_COPY.teams.noMembers.
  - groupName: one useId() per dialog, so the radios form one native group.
- "No result" option, only when `choicesOf(event.result)` includes 'none' (a current result exists):
  `<label className="choice"><input className="choice__input" type="radio" name={groupName} value="none" checked={choice === 'none'} onChange={() => setChoice('none')} />{EVENTS_COPY.resultDialog.none}</label>`. No second line, no `choice--described`.
- Chosen option: the built `.choice:has(input:checked)` draws the 2 px primary border. Disabled: the fieldset's `disabled` disables every radio and `.choice:has(input:disabled)` greys them, the players line included.

Edit dialog (EditEventDialog.tsx; 04 state 2): the Date and time FormField gets the result_declared text as its `error` (10.2, EV4). FormField already sets aria-invalid and adds the error id to aria-describedby, so the field reads its label, hint and error. No other markup changes.

Draw dialog (DrawTeamsDialog.tsx; 05 state 1): no markup change. The alert text comes from drawFailureText (10.1), and `final` includes result_declared (10.2, EV9).

Points section (new frontend/src/events/PointsSection.tsx; 03 states 1 to 6), with `usePoints(roomId)` from queries.ts:
- `<section className="section" aria-labelledby={titleId}><h2 className="section__title" id={titleId}>{points.heading}</h2>{body}</section>`. No head group and no button: the section has no action.
- Body, as EventsBody in EventsSection.tsx:
  - error: `<FailureAlert title={EVENTS_COPY.points.errorTitle} text={loadFailureText(failureOf(error))} onRetry={() => void points.refetch()} />`;
  - no data yet: `<p className="progress" role="status"><span className="spinner" aria-hidden="true" />{EVENTS_COPY.points.loading}</p>`;
  - data: `<ol className="points-rows" aria-labelledby={titleId}>` with one row per PointsRow, in the server's order (do not sort). There is no empty branch: the list always holds the viewer (REQ-M051).
- Row: `<li className="points-row"><div className="points-row__who"><span className="points-row__name"><span>{name} {surname}</span>{you}</span>{' '}<span className="points-row__login">{login}</span></div>{' '}<span className="points-row__value">{EVENTS_COPY.points.value(points)}</span></li>`
  - `you`, only on the viewer's row (row.userId === the session user's id): `{' '}<span className="badge badge--you">{EVENTS_COPY.participants.you}</span>`.
  - The space text nodes keep the row's text readable as one string ("Mira Patel You mira.patel 1 point"), as the draw dialog rows do; the grid and flex layouts ignore them visually.
  - Key: row.userId. The rows are not links and not buttons; no rank numbers (UM3).
- Place on the room page (RoomPage.tsx, DM-9): render `<PointsSection roomId={roomId} viewerId={me.id} ... />` directly after `<EventsSection roomId={roomId} />`, before everything else, for the creator and for members. Member page: Events, Points, Members, Membership. Creator page: Events, Points, Invitation link, Members (and the "only you" line), Room settings. Nothing else moves.

### 10.5 Focus rules
- Teams section: "Draw again" and the result control are both Tab stops in DOM order (draw first), also while aria-disabled. A focused aria-disabled control reads its label and its reason (aria-describedby). Enter or Space on it does nothing.
- Declare winner dialog, open: the focus goes to Cancel, the first enabled action (the built Dialog; UM10 (a)). An aria-disabled "Save result" is not `disabled`, but Cancel comes first, so Cancel takes the focus.
- Dialog, Tab: Tab stays inside the dialog. From Cancel, Tab reaches "Save result" (also while aria-disabled: it keeps the focus, a press and Enter send nothing) and Shift+Tab reaches the choices. The arrow keys move between the radios and choose (native). See 10.8, item 1 for the built Dialog's Tab stops.
- Dialog, pending: the focus goes to the dialog itself (built). Escape does nothing.
- Refusal that keeps the dialog open, final or not: the focus goes to Cancel (the built `failed`), and the alert is read (role="alert").
- Success: the dialog closes and the built Dialog returns the focus to the result control. Close the dialog in the mutate call's onSuccess: useDeclareResult's own onSuccess waits for the event read, so the control already reads "Change result" (after a save) or "Declare winner" (after a clear) when it gets the focus. The notice sits right under the head (DM-6).
- Cancel or Escape: the dialog closes and the focus returns to the result control. After not_creator or no_draw the page is read again after the close; if the control is then gone, no further focus move is required (as built for the draw dialog).
- 404: the dialog closes and the page is read again. A 404 read shows the not-available page (F-E7).
- Edit dialog after 409 result_declared: the focus goes to Cancel (built, as max_below_participants); the error is on Date and time and is read with that field.
- Draw dialog after 409 result_declared: the focus goes to Cancel. After Cancel or Escape the focus returns to "Draw again", which is now aria-disabled and reads "Clear the result to draw again." (05 state 2).
- Points section: no new focus rule. "Try again" in the section error is the built FailureAlert button, as in the Events section.

### 10.6 Behaviour: Teams section, Declare winner dialog and notices
- Opening: the result control, when not aria-disabled, opens the dialog through the page's existing `openDialog` (a new OpenDialog kind, for example `{ kind: 'result' }`). openDialog clears the page notice and alert, as for every dialog. Each open mounts a new dialog: the choice starts as `initialChoice(event.result)` (the current team, or nothing), with no alert.
- The dialog takes latestDraw, participants and result from the live event query (props from EventDetails), not from a copy taken at open, so a read updates the players lines and the "No result" option.
- Submit (button or Enter): when `!canSave(choice, event.result) || busy || final`, send nothing. Otherwise remember `before = event.result` and call `declare.mutate(requestOf(choice, event.latestDraw))` (useDeclareResult). A "Save result" press with nothing chosen sends nothing and shows nothing (UM9 (a)).
- Success: close the dialog, then set the page notice from `outcomeOf(before, answer)`:
  - 'saved': `{ kind: 'success', text: EVENTS_COPY.notice.resultSaved, place: 'teams' }`;
  - 'cleared': the same with EVENTS_COPY.notice.resultCleared;
  - 'unchanged' (REQ-M032: the current team again): no notice. The notice was already cleared when the dialog opened.
  - The notice uses the existing `place: 'teams'` of EventDetails (as "Teams drawn."), never above the content. At most one notice shows on the page.
- After 409 draw_not_latest: useDeclareResult has read the event before the mutate's onError runs. Then set the choice to `initialChoice(page.result)`, with the page read from `client.getQueryData(eventKey(roomId, eventId))` (as DrawTeamsDialog's keepCurrentParticipants). With no current result nothing is chosen and "Save result" is aria-disabled again (02 st7).
- After 409 event_not_finished, network, origin and the N1 failures: the choice is kept. If a read meanwhile removed the current result while "No result" is chosen, canSave is false and "Save result" is aria-disabled (P5 canSave).
- Final (not_creator, no_draw): `final = failure === 'not_creator' || failure === 'no_draw'`. Close reads the event again (refreshEvent), as the draw dialog's close does.
- 404: in the mutate's onError, close the dialog (onCancel). The hook reads the event and the list.
- Double submit: "Save result" is disabled while pending (REQ-E073).
- "Draw again" while a result exists: aria-disabled with its reason; a press opens nothing (DM-4). After "Result cleared." it is enabled again in the same render, because the page read shows result null.
- The edit dialog and the draw dialog show no result and check none before the submit (UM14 (a)); they only show the server's refusal (10.2).

### 10.7 PT1 invalidation: when the Points section must be read again
- Every room page open reads PT1. usePoints uses ON_LOAD_ONLY (staleTime Infinity, gcTime 0), so no points survive leaving the room page. So the room page shows current points with no extra step after: a declaration, a change or a clear on the event page (F-M1, F-M2); an event delete, which opens the room page (REQ-M043); a join through an invitation, or a rejoin (REQ-M051).
- After an EV10 success, useDeclareResult already calls refreshPoints (P5). On the event page no points query is mounted, so this marks nothing; keep it, it is harmless and covers a points query that is mounted.
- On the room page itself, after the room creator removes a member (R7, MembersSection): the room is read again (useRemoveMember) and Members drops the person, but the points query is still fresh (staleTime Infinity), so Points would still list the person. Points must list exactly the active members (REQ-M051), so read PT1 again whenever the room's member list changes after the first load. One way, inside P6's files: RoomPage passes a key made of the members' user IDs (for example `data.members.map((m) => m.userId).join(',')`) to PointsSection, and PointsSection calls `refreshPoints(client, roomId)` in an effect when the key changes, skipping the first render. The rows stay shown while the read runs (the query has data), and a failed read shows the section error with no stale rows.
- After a PT1 404: read the room again (refreshRoom), 10.2.
- Not needed: after a draw (EV9; no draw is possible while a result exists, so points cannot change), an edit (EV4), a join, leave or removal in an event (EV6 to EV8; points come from the stored draw members, not the participants, REQ-M040), a room rename or an invitation change.
- Not live: a result declared by someone else, or a member who joins or leaves the room from elsewhere, shows at the next room page open. There is no polling (as Events and Members, ON_LOAD_ONLY).
- The event page (EV3) is read again: after an EV10 success (hook, with the points); after EV10 event_not_finished, no_draw and draw_not_latest (hook); after an EV10 404 (hook, with the list); after the close of a final not_creator or no_draw (the screen); after EV9 and EV4 result_declared (hooks, P5).

### 10.8 Notes outside the screens, and differences from the mockups
1. Radio group and Tab in the built Dialog (needs the orchestrator's decision, because it is in frontend/src/components, outside P6's files):
   - The built Dialog moves Tab itself, over every `input:not([disabled])`. So inside a dialog each radio is its own Tab stop. In a browser a radio group is one Tab stop (the checked radio, or the first one when none is checked), and the arrow keys move between them; UM10 assumes that.
   - This is the first dialog with radios (the create page's radio group is not in a dialog).
   - Recommended: the Dialog's Tab cycle keeps only one radio per group: the checked radio of a group, or its first radio when none is checked. The other dialogs are not affected (they have no radios).
   - If P6 may not touch components/, build with the built Dialog. Every choice is still reachable and the arrow keys still work; record it as a known difference.
2. Name of the radio group: the mockups name the fieldset by the dialog title (aria-labelledby on the title's id). The built Dialog keeps the title id inside, so use `aria-label={EVENTS_COPY.resultDialog.title}`: the same name, the same text, no new text.
3. Dialog description: the mockups give the dialog no description. The built Dialog describes it by its whole body by default. Here that is short: the alert text, when there is one, and "Team A", "Team B" and "No result", because the players lines are aria-hidden (they are read as the radios' descriptions instead). So do not pass descriptionId. Keep `aria-hidden="true"` on the players lines; without it the radios would be named by the players too.
4. Mockup differences that are not design changes:
   - The alerts are the built `<Alert>` (no `alert__body` wrapper); the section errors are the built `<FailureAlert>`.
   - The dialog buttons sit in the built Dialog's `btn-row` (the mockups have `dialog__actions` inside the form), and the submit uses `form={formId}`, as EditEventDialog and DrawTeamsDialog do.
   - The mockups mark the loading Points section with aria-busy="true". The built Events section does not; build the Points section as the Events section (the progress line has role="status").
   - The mockups' radio value for "No result" is empty; the build uses the ResultChoice 'none' (P5).
5. Tests that render the room page now also call PT1. Tests that stub the network for the room page need a PT1 answer, or the Points section shows its error (it does not break the rest of the page).
6. The UM1 and UM12 alternatives (03 states 7 and 8, 04 state 3) and the N1 alternative (02 state 11 note, 06 group D) are not chosen. Build 03 states 1 to 6, 04 states 1, 2 and 4, and N1 as written.
7. Tests (journey tests B8 on the real route table, the network stubbed, a frozen clock), at least:
   - Teams section, creator: before the match time "Declare winner" is aria-disabled with the description "You can declare the winner after the match time has passed." and a press opens no dialog; after the time it is enabled and primary; with no draw there is no result control; members see no result control and no draw control (AC-M015).
   - Dialog: opens with "Team A" and "Team B", nothing chosen, focus on Cancel, "Save result" aria-disabled, and no request on a press or on Enter; choosing "Team A" enables it (AC-M015, OQ-M16 (a)); the radios are named "Team A" and "Team B" and have the players line as their description.
   - Save: "Saving..." with disabled and aria-busy while pending; then the dialog closes, "Result saved." shows in the Teams section, the card heading is "Team A Winner", the focus is on "Change result", and "Draw again" is aria-disabled with "Clear the result to draw again." and opens nothing.
   - Change: the current team is chosen and "No result" is offered; "No result" then "Save result" sends winningTeam null with the latest drawId, shows "Result cleared.", no badge, focus on "Declare winner", "Draw again" enabled. Saving the current team again shows no notice.
   - Every row of the EV10 table: the text, final or not (disabled controls), the choice kept or reset, and the read on close for not_creator; draw_not_latest shows the new players lines and resets the choice.
   - Edit dialog: 409 result_declared puts the text on Date and time (toHaveAccessibleDescription) with no alert, and Save event stays enabled; a save that keeps the time succeeds with "Event saved.".
   - Draw dialog: 409 result_declared shows the alert, disables the checkboxes and "Draw teams", and after Cancel the focus is on the aria-disabled "Draw again".
   - Points: the section sits directly after Events for a member and for the room creator; the rows keep the server's order; "You" on the viewer's row only; "1 point", "0 points", "{n} points"; the loading line; the error with "Try again" reading PT1 only; after a member removal on the room page Points drops the member.

## 11. Call 2 record (D6, D7), 2026-12-08
- Input: the user's Gate A answer, verbatim "Gate A: approve all as recommended.", relayed by the orchestrator with the 29 items and their recommendations.
- D6: no item was overridden, so the look did not change. No screen, tokens.css or components.html was changed, and no screen was rendered again.
- D7, this file:
  - the status line, `Status: approved-style (2026-12-08)`, and the approval record at the top;
  - every DM (section 1) and UM (section 5) marked approved, with the answer chosen;
  - every PROPOSAL, NEW and REUSED text marked approved (section 6); the keys are final;
  - sections 3 and 4 note the alternatives that were not chosen; section 8 holds the Gate A result;
  - section 10, the build handoff for the react-developer;
  - the stale labels of the approved files, at the top.
- D7, index.html: the status badge "Status: draft - awaiting approval (Gate A)" became "Status: approved-style (2026-12-08)"; every "For review" badge became "Approved 2026-12-08"; the header text says what was approved; the alternatives of screens 03, 04 and 06 are marked "not chosen". The approved badge is a gallery-only class in index.html's own style block (`.badge--approved`, success border, fill and text from tokens.css; the same colours as the "Winner" badge, 6.86 / 7.98). tokens.css was not changed.
- Checks run in call 2:
  - The tokens prefix check was repeated: `head -c 33046 match-results/tokens.css | cmp - event-types/tokens.css`, exit 0. The appended block is lines 592 to 626; the build copies lines 596 to 626 (10.3).
  - The 10 var() names of lines 596 to 626 were checked against frontend/src/styles/tokens.css: all present. None of the new class names occurs in frontend/src.
  - The key names in 10.1 match the keys shown on screens/06-messages.html and section 6.
  - The texts in 10.1 match sections 6.1 and 6.2, and each PROPOSAL text occurs word for word in spec 7.3.
  - index.html was captured once after the change (headless Chrome, 1280 px, light, own profile in the scratchpad) and read: the badges render.
  - `git status` shows docs/design/events and docs/design/event-types unchanged.

## Feedback for ui-ux-designer (mobile-designer writes; id, screen, problem, proposed change, severity, state)
None. No mobile pass is planned (UM15 (a), approved 2026-12-08).

## Responses (ui-ux-designer writes)
None.
