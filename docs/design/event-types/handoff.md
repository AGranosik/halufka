# Handoff: event-types
Status: approved-style (2026-12-06)

Gate A approval, 2026-12-06. The user's answer, verbatim: "approve all". The orchestrator put the Gate A list of section 8 to the user, with the designer's recommendation "approve" on every item, and relayed the answer to design call 2. The approval covers the whole list:
1. the components (components.html);
2. the decisions DT-1 to DT-10 (section 1);
3. the answers U1 to U12, F10 and F11 (section 5);
4. every text (section 6): 24 PROPOSAL, word for word from spec 7.3; 5 NEW (N1 to N5); 15 REUSED;
5. PSC-1: the notice "Teams drawn." shows at the top of the Teams section (section 5);
6. the screens 01 to 06 and the gallery (index.html).
The orchestrator's items 1 to 6 are items 1, 2 to 11, 12 to 25, 26, 27 and 28 of section 8. No item was overridden, so D5 made no change.

Next step: plan step P6 (react-developer) builds the screens from section 10. A mobile pass (D7) is not planned in plan step P4.

Design call 1 of plan step P4 started 2026-12-05 (cut off by a usage limit after the six screens) and finished 2026-12-06 (tokens check, components.html, index.html, this file). Design call 2 ran 2026-12-06:
- D5: no changes were needed, so no screen, tokens.css, components.html or index.html was changed.
- D6: this file. It records the approval, marks every item approved and completes the build handoff (section 10).
- The call 2 record is in section 11.

Sources (read, not changed): docs/spec/event-types.md (Status READY, approved by the user 2026-12-05; REQ-T040 to REQ-T047, sections 5, 7.1 to 7.3, AC-T015, AC-T025, AC-T027); .orchestrator/plan.md (step P4; Checkpoint 2 decision C5 (a): "go with recommendations", the designer proposes answers to U1-U12 and the user approves or overrides at Gate A); docs/design/events/ (handoff.md D-E1 to D-E14, sections 4 to 5; tokens.css; components.html; index.html; screens 01 to 06); the built frontend screens frontend/src/events/ (EventDetails.tsx, EventPage.tsx, EventsSection.tsx, ParticipantList.tsx, FormField.tsx, copy.ts, failureMessages.ts) and the P5 logic (teamDraw.ts, eventForm.ts checkTeamSize, useDrawTeams.ts, failures.ts); frontend/src/rooms/copy.ts (ROOMS_COPY keys); frontend/src/components/ (Dialog.tsx, Alert.tsx, Notice.tsx; read in call 2 for section 10). Backend contract as given in the brief (type, teamSize, latestDraw; teams A then B; members sorted by the server; error codes).

Files in this folder: tokens.css, components.html, index.html, handoff.md, screens/01-room-page-row.html, 02-create-event.html, 03-event-page.html, 04-draw-teams-dialog.html, 05-edit-event-dialog.html, 06-messages.html. docs/design/events/, the spec and the code are not changed. Call 2 changed handoff.md only.

Stale labels in the approved files. They were not changed, because call 2 may edit handoff.md only. This file is the record where they differ:
- index.html still shows "Status: draft - awaiting approval (Gate A)" and a "For review" badge on every card.
- Screen 03 state 3 is labelled "PROPOSED SPEC CHANGE PSC-1", and state 2 says the notice sits "as the spec says".
- components.html section 9 calls PSC-1 "proposed".
- PSC-1 is approved. Build state 3 of screen 03. State 2 (the notice above the content) is the alternative that was not chosen; do not build it.

Notation: T-nn = a screen (section 4). F-T n = a flow (section 2). DT-n = a decision of this design (section 1). U n, F10, F11 = screen questions (section 5). PSC-n = a proposed spec change. PROPOSAL = spec 7.3 text, kept word for word. NEW = written in this design. REUSED = an approved events, rooms or auth text.

## 1. Decisions (proposed 2026-12-05, recorded 2026-12-06; all approved by the user at Gate A, 2026-12-06, "approve all")
- DT-1 [approved 2026-12-06] Look and tokens: the approved events look is inherited (events D-E1, REQ-T047), so there is no styles/ step. tokens.css is a byte-identical copy of docs/design/events/tokens.css with one class block appended (section 4a). No custom property is added, removed or changed (check in section 9).
- DT-2 [approved 2026-12-06] Event type control (create page only): a radio group, not a select. A fieldset with the legend "Event type" and two options one per line, each a 44 px label with a 2 px primary border when chosen. It is the fourth field, after Maximum users. "No type" is chosen at the start (REQ-T040). The edit dialog shows no type (REQ-T046).
- DT-3 [approved 2026-12-06] Team size field: on the create page it appears under the "Football match" option, inside the group, indented with a rule on its left. It is removed from the form, not just hidden, while "No type" is chosen. It starts empty, with the hint and errors on the field. Number input, step 2. In the edit dialog of a football match it is the fourth field, after Maximum users, filled with the stored team size. For an event with no type, neither field is shown.
- DT-4 [approved 2026-12-06] Room page row: "Football match" is plain text right after the name link on the name line, in muted small bold. It is not a badge (row badges mean a state: Full, Past) and not a link (the row's stretched name link covers it). The row shows no team size (REQ-T041, U9).
- DT-5 [approved 2026-12-06] Event page meta line: one item, "Football match, {half} v {half}", after the Creator badge and before the time (REQ-T042).
- DT-6 [approved 2026-12-06] Teams section: the last section, below Participants (REQ-T043). Its head is the events section head: the title "Teams" and, for the event creator only, the draw control (rule A). Before any draw the control is "Draw teams" (primary) and the section shows "No teams yet." in the events empty box. After a draw the control is "Draw again" (secondary). The control is never disabled, because a draw is allowed at any time and the dialog checks the selection. Note: this gives the creator's page one primary button before the first draw. The events screens had none (events D-E10); the user approved this difference.
- DT-7 [approved 2026-12-06] Teams layout: the line "Drawn {time}" in the event time format, then Team A and Team B as two cards of the same style. They sit side by side from 40rem container width and stack below that. Below them, "Not in a team" is a third card of the same style. A team with no member to show reads "No players to show." (NEW). No colour carries meaning (REQ-T027).
- DT-8 [approved 2026-12-06] Labels in the teams: member rows are the participant row without actions (name, then login). Two text badges: "You" on the viewer's own row and "Not in the event" on a member who is no longer a current participant (REQ-T030). There is no "Creator" badge in the teams. Team members keep the server's order (REQ-T032). "Not in a team" uses the participant order and is hidden when empty (U8).
- DT-9 [approved 2026-12-06] Draw teams dialog: the built modal Dialog, titled "Draw teams". It has one checkbox row per current participant, in participant order, all checked at the start (REQ-T021, U7). The whole row is the label, 44 px high, with "You" on the creator's own row. The list scrolls inside the dialog (at most min(22rem, 50vh)), so the count and the buttons stay in view. The count line is a polite live region, with a check mark when it equals the team size. While the count is wrong, the check text describes the aria-disabled "Draw teams" button (U1). The buttons are Cancel (secondary) and Draw teams (primary). There is no confirmation step (REQ-T044).
- DT-10 [approved 2026-12-06] After the dialog:
  - Success: the dialog closes, the page reads the event again and shows "Teams drawn." at the top of the Teams section (REQ-T045 with PSC-1, approved), and the focus returns to the draw control, which now reads "Draw again".
  - "Draw again" opens the dialog with every current participant checked again. The previous selection is not remembered (REQ-T021).
  - Refusals show as an alert at the top of the dialog. 409 selected_not_participant and 400 keep the dialog open with the list read again (U3, U4). 403 and 409 not_football_match disable the draw, and closing the dialog reads the page again (U11, F11). 404 closes the dialog (F-E7).

## 2. Flows
F-T1 Creator draws the teams (spec 7.1):
  event page (T-03, creator, "No teams yet.") -> "Draw teams" -> dialog (T-04), every participant checked, "{n} of {team size} selected" -> uncheck the people who do not play until the count equals the team size -> "Draw teams" ("Drawing...") -> event page with the notice "Teams drawn.", Team A, Team B and "Not in a team"; focus on "Draw again".
F-T2 Member creates a football match:
  room page (T-01) -> "Create event" -> create page (T-02), "No type" chosen -> choose "Football match" -> Team size appears, empty -> fill it -> "Create event" ("Creating event...") -> event page with "Event created." (REUSED), meta line "Football match, 5 v 5" and "No teams yet.".
F-T3 Creator draws again:
  event page with teams -> "Draw again" -> dialog with every current participant checked -> as F-T1 -> the new teams replace the shown ones. Earlier draws are not shown (REQ-T029).
F-T4 Creator changes the team size:
  event page -> "Edit event" -> edit dialog (T-05) with Team size filled -> change it -> "Save event" ("Saving...") -> "Event saved." (REUSED). The meta line shows the new size; the teams stay the earlier draw until the next draw (REQ-T019, REQ-T030, U10).
F-T5 Member sees the teams:
  room page row with "Football match" -> event page -> Teams section, read only, no draw control. "You" marks the viewer's row. Someone who left after the draw shows "Not in the event"; someone who joined after the draw is listed under "Not in a team".

## 3. Unhappy paths
- Create and edit:
  - Before submit: Team size empty, not an even whole number from 2 to 50, or above Maximum users. The error shows on the field and the focus goes to the first field with an error (REQ-T040, REQ-T046).
  - Maximum users not valid: only its own error shows (U5).
  - A server 400: the form alert "The event was not created. Try again." (REUSED).
  - 409 max_below_participants on edit: unchanged.
  - Network, origin or 5xx: the REUSED texts.
- Draw dialog:
  - Count is not the team size: "Draw teams" is aria-disabled and the check text shows (U1).
  - Fewer participants than the team size: the NEW line of U2.
  - 409 selected_not_participant: U3.
  - 400 because the team size changed meanwhile: U4.
  - 403 not_creator: U11.
  - 404 (event deleted, or the creator left the room): F-E7, U11.
  - 409 not_football_match: F11.
  - No connection or origin refused: the REUSED alert, with the selection kept.
  - 5xx: "The teams were not drawn. Try again." (NEW).
  - Double submit: "Draw teams" is disabled while pending (AC-T025).
  - 401: the login page with the auth notice (unchanged).
- Event page:
  - Loading, errors and the not-available page: unchanged (events screen 03, states 18 to 21).
  - A team with every member's account deleted: "No players to show." (03 state 8).
  - An event with no type, including events created before this feature: no Teams section (03 state 9).
  - Time passed: "Draw teams" stays enabled (REQ-T023; 03 state 10).
  - Event creator no longer an active member: nobody sees a draw control, and the last draw stays visible (REQ-T020).

## 4. Screen and state inventory
- T-01 Room page row (screens/01-room-page-row.html; REQ-T041). 3 states:
  - rows with and without a type (creator view);
  - hover and focus;
  - a 50-character name.
  - Not drawn again: loading, empty, error and the notice after a delete (events screen 01, unchanged).
- T-02 Create event (screens/02-create-event.html; REQ-T040). 10 states:
  1. "No type" (default);
  2. "Football match" with Team size empty;
  3. filled;
  4. Team size empty;
  5. not allowed;
  6. above Maximum users;
  7. Maximum users not valid (U5);
  8. "No type" chosen again (U6);
  9. creating;
  10. failed.
- T-03 Event page (screens/03-event-page.html; REQ-T042, REQ-T043, REQ-T045). 10 states:
  1. creator, no teams;
  2. creator just drew, with the notice above the content (the alternative not chosen at Gate A; do not build);
  3. the notice at the top of the Teams section (PSC-1, approved; build this one);
  4. participant, no teams;
  5. participant, teams drawn;
  6. someone left and someone joined after the draw;
  7. team size changed after the draw (U10);
  8. a team with nobody to show;
  9. an event with no type;
  10. creator, time passed.
- T-04 Draw teams dialog (screens/04-draw-teams-dialog.html; REQ-T044). 9 states:
  1. opened with more people than the team size;
  2. ready;
  3. fewer participants than the team size (U2);
  4. drawing;
  5. 409 selected_not_participant, with the end of the list showing a new joiner (U3);
  6. 400 team size changed (U4);
  7. 403 not_creator (U11);
  8. no connection (origin noted);
  9. failed.
  - Not dialog states: 404 (the dialog closes, F-E7) and 409 not_football_match (F11; text on 06).
- T-05 Edit event dialog (screens/05-edit-event-dialog.html; REQ-T046). 8 states:
  1. filled;
  2. Team size empty;
  3. not allowed;
  4. Maximum users below the team size (U5);
  5. Maximum users not valid (U5);
  6. 409 below the participants (unchanged);
  7. saving;
  8. an event with no type.
- T-06 Messages (screens/06-messages.html): every new text with its key, its tag and where it shows. Groups:
  - A. team size checks;
  - B. dialog count;
  - C. refusals;
  - D. page texts;
  - E. labels.
- Unchanged, not drawn: the confirmation dialogs and the event-not-available page (spec section 0, item 1).
- components.html: every state of each new component (section 8, item 1), and the contrast record (section 7).

## 4a. Event-types-only additions (tokens.css, appended after the events tokens)
These are classes only. Every value is a token or a plain layout value, and no custom property was added.
- .event-row__title (name line: the name link plus the type text; not positioned, so the stretched link still covers the row), .event-type (the type text)
- .choice-group, .choice-group__legend, .choice (hover / .is-hover, checked via :has, disabled via :has), .choice__input (shared with .pick-row__input: 1.25rem, accent-color primary, color-scheme light dark)
- .choice-reveal (the field a choice reveals: indent and left rule)
- .pick-list (scrolls, max-height min(22rem, 50vh)), .pick-row, .pick-row__label (44 px, hover / .is-hover, disabled via :has), .pick-row__who, .pick-row__name, .pick-row__login
- .draw-status, .draw-count, .draw-count--done (check mark before the count; the mark is hidden from screen readers)
- .teams-drawn, .teams (container rule: 2 columns from 40rem), .team, .team__title, .team__list, .team-member, .team-member__who, .team-member__name, .team-member__login, .team-member__badges, .team__empty
- Specimen pages only: .doc--wrap (long titles wrap at 360 px), .modal-demo--grow (a dialog frame grows with its dialog)
Nothing in the events classes is redefined. Buttons, fields, alerts, notices, badges, dialogs, the empty box, reason text and the section head are the events/rooms classes.

## 5. Screen questions: approved answers (decision C5 (a); every answer approved by the user at Gate A, 2026-12-06, "approve all")
- U1 [approved 2026-12-06] Draw submit while the count is wrong: aria-disabled="true", with the check text (and the U2 line when shown) as its aria-describedby, as events D-E5. The button keeps focus, its reason is read, and a press sends nothing. While the request is pending it uses the real disabled attribute with aria-busy and reads "Drawing..." (NEW). This is not a spec change: the "disabled" of REQ-T044 and AC-T015 is met under D-E5 (the product does not run the action). Build note: tests check aria-disabled and that no request is sent; AC-T025 checks disabled while pending.
- U2 [approved 2026-12-06] Fewer participants than the team size: below the count and the check text, the line "Only {n} people are in this event. To draw now, edit the event and lower the team size." For one person: "Only 1 person is in this event. To draw now, edit the event and lower the team size." (NEW). It does not ask to wait for joins, because after the event time nobody can join (REQ-E020).
- U3 [approved 2026-12-06] After 409 selected_not_participant:
  - The dialog stays open with the spec alert, and the event is read again (spec section 5).
  - People who left disappear from the list. They are neither counted nor sent (teamDraw.selectedIds).
  - Everyone still in the event keeps their check or no check.
  - New joiners appear unchecked at their place in the participant order.
  - If the read is 404: F-E7.
- U4 [approved 2026-12-06] After 400 during a draw:
  - The dialog stays open and reads the event again.
  - If the team size has changed: the alert "The team size has changed. Check the list and draw again." (NEW). The count and the check text use the new size, and the selection is kept.
  - If the team size is the same: "The teams were not drawn. Try again." (NEW).
  - Build note: useDrawTeams (P5) does not read the event again on a 400 today. P6 must add that.
- U5 [approved 2026-12-06] Edit dialog and create page:
  - "The team size cannot be more than the maximum users." shows on Team size, the one place for this check.
  - When Maximum users is itself not valid, only the Maximum users error shows. Team size is then checked only against its own rule (even, 2 to 50), and the comparison runs on the next submit.
  - This matches P5 checkTeamSize(raw, maximum or null).
- U6 [approved 2026-12-06] Football match -> No type -> Football match: the typed team size is kept in the form state. While "No type" is chosen, the field is removed, its error is cleared and the request carries no team size. Choosing "Football match" again shows the kept value.
- U7 [approved 2026-12-06] Dialog list: the participant order of the page (creator first, then join order, from the server). "You" marks the creator's own row, because the viewer is always the creator. There is no "Creator" label.
- U8 [approved 2026-12-06] "Not in a team":
  - It uses the participant order and is hidden when empty.
  - Team rows carry only "You" and "Not in the event". There is no "Creator" label in the teams.
- U9 [approved 2026-12-06] Room row: "Football match" sits right after the name on the name line, in muted small bold. It wraps after a long name.
- U10 [approved 2026-12-06] New team size in the meta line while the teams show the old draw: no extra text.
- U11 [approved 2026-12-06] EV9 refusals:
  - 403: the REUSED "Only the creator of this event can do this." in the dialog. Draw teams and the checkboxes are disabled, and Cancel closes the dialog and reads the page again (the control is then gone).
  - 404: the dialog closes and the page is read again. If the read is 404, the not-available page shows "This event is not available." with "Back to your rooms" (events F-E7, REUSED).
- U12 [approved 2026-12-06] Base for the unchanged parts: the built frontend, where it differs from the events mockups. Two places differ:
  - fields are label, hint, input, error (FormField.tsx; the events mockups put the hint after the input);
  - the not-available action reads "Back to your rooms" (EVENTS_COPY.notAvailable.backToRooms), not "Back to the room".
  The screens draw the built version.
- F10 [approved 2026-12-06] Draw time: "Drawn {time}" in the event time format, to the minute ("Drawn 5 December 2026, 18:42 CET"). Two draws in the same minute show the same time. This is accepted: the latest draw is chosen by ID, and the teams and the "Teams drawn." notice show the change.
- F11 [approved 2026-12-06] 409 not_football_match during a draw: this cannot happen from the UI (the control exists only on a football match, and the type cannot change). If it happens anyway, for example after the local database was reset and the ID now names another event:
  - The spec text "Teams can be drawn only for a football match." shows as the dialog alert.
  - Draw teams and the checkboxes are disabled, as for 403.
  - Cancel closes the dialog and reads the event again. The page then shows the event as it is.
  - The hook does not read the event again on this code; the read on close is the screen's job (P6), as for 403.
- PSC-1 [approved by the user 2026-12-06] REQ-T045 takes the position of the notice "Teams drawn." from events REQ-E071 ("above the content"). The approved position is the top of the Teams section, where the focus returns after the dialog closes (03 state 3). The page is long, so a notice above the content would be out of view. The spec-writer adds the note to REQ-T045 in a parallel call; this design does not edit the spec. 03 state 2 (above the content) is the alternative that was not chosen.

## 6. Copy table (EVENTS_COPY keys; ROOMS_COPY where marked). All approved by the user at Gate A, 2026-12-06.
Keys follow the structure of frontend/src/events/copy.ts. Placeholders are function arguments. Counts: 24 PROPOSAL, 5 NEW, 15 REUSED. No PROPOSAL text differs from spec 7.3. Every text below is approved: PROPOSAL P1 to P24, NEW N1 to N5, REUSED R1 to R15. The code form for the build (the exact functions, arguments and singular form) is section 10.1. It has the same texts.

### 6.1 PROPOSAL (spec 7.3, word for word) - approved 2026-12-06
| # | Key | Text | Where |
|---|---|---|---|
| P1 | form.type | Event type | 02 |
| P2 | form.typeNone | No type | 02 |
| P3 | type.footballMatch | Football match | 01 row; 02 option |
| P4 | teams.heading | Teams | 03 |
| P5 | teams.empty | No teams yet. | 03 st1, st4 |
| P6 | teams.draw, draw.title, draw.submit | Draw teams | 03 control; 04 title and submit |
| P7 | teams.drawAgain | Draw again | 03 st2 |
| P8 | ROOMS_COPY.form.cancel (existing key, same text) | Cancel | 04 |
| P9 | teams.teamA | Team A | 03 |
| P10 | teams.teamB | Team B | 03 |
| P11 | teams.notInEvent | Not in the event | 03 st6 |
| P12 | teams.notInTeam | Not in a team | 03 st2, st6 |
| P13 | notice.teamsDrawn | Teams drawn. | 03 st3 (PSC-1, approved) |
| P14 | teams.drawnAt(time) | Drawn {time} | 03 |
| P15 | error.notFootballMatch | Teams can be drawn only for a football match. | 04 alert (F11; not reachable) |
| P16 | error.selectedNotParticipant | Someone you selected is no longer in the event. Check the list and draw again. | 04 st5 |
| P17 | form.teamSize | Team size | 02, 05 |
| P18 | form.teamSizeHint | Players in both teams together. An even number from 2 to 50. | 02, 05 |
| P19 | error.teamSizeEmpty | Enter the team size. | 02 st4, 05 st2 |
| P20 | error.teamSizeRange | Enter an even number from 2 to 50. | 02 st5, 05 st3 |
| P21 | error.teamSizeAboveMaximum | The team size cannot be more than the maximum users. | 02 st6, 05 st4 |
| P22 | meta.footballMatch(half) | Football match, {half} v {half} | 03 meta line |
| P23 | draw.count(n, teamSize) | {n} of {team size} selected | 04 |
| P24 | draw.check(teamSize) | Select exactly {team size} people. | 04 |

### 6.2 NEW (written in this design) - approved 2026-12-06
| # | Key | Text | Where |
|---|---|---|---|
| N1 | draw.drawing | Drawing... | 04 st4 (U1) |
| N2 | draw.tooFew(n) | Only {n} people are in this event. To draw now, edit the event and lower the team size. / for 1: Only 1 person is in this event. To draw now, edit the event and lower the team size. | 04 st3 (U2) |
| N3 | error.teamSizeChanged | The team size has changed. Check the list and draw again. | 04 st6 (U4) |
| N4 | error.drawFailed | The teams were not drawn. Try again. | 04 st9 (5xx; 400 with the same team size; any other code) |
| N5 | teams.noMembers | No players to show. | 03 st8 |

### 6.3 REUSED (approved earlier; unchanged; their use here approved 2026-12-06)
| # | Key | Text | Where |
|---|---|---|---|
| R1 | error.notCreator | Only the creator of this event can do this. | 04 st7 (U11) |
| R2 | ROOMS_COPY.common.network | We could not reach the server. Check your connection, then try again. | 04 st8; 02, 05 |
| R3 | ROOMS_COPY.common.origin | This request was blocked. Reload the page and try again. | 04 (note) |
| R4 | notAvailable.title | This event is not available. | 404 (F-E7) |
| R5 | notAvailable.body | It may have been deleted, or you may no longer be in this room. | 404 (F-E7) |
| R6 | notAvailable.backToRooms | Back to your rooms | 404 (F-E7) |
| R7 | notice.created | Event created. | after F-T2 |
| R8 | notice.saved | Event saved. | after F-T4 |
| R9 | form.submitting | Creating event... | 02 st9 |
| R10 | edit.saving | Saving... | 05 st7 |
| R11 | form.failed | The event was not created. Try again. | 02 st10 |
| R12 | error.maximumRange | Enter a number from 2 to 50. | 02 st7, 05 st5 |
| R13 | error.maximumBelow(count) | Set the maximum to {count} or more. {count} people are in this event. | 05 st6 |
| R14 | participants.you | You | 03 team rows; 04 list |
| R15 | participants.heading | Participants | 04 list name (aria-label) |

## 7. Contrast (computed 2026-12-06 from tokens.css; WCAG relative luminance; light / dark)
AA thresholds: 4.5:1 for text, 3:1 for control boundaries, focus rings and meaningful icons. All 35 pairs pass in both schemes (0 failures).

| Pair | Light | Dark |
|---|---|---|
| **Text (4.5:1)** | | |
| Type text, login, draw time, "No players to show.", check text (muted) on surface | 7.55 | 8.27 |
| Type text (muted) on row hover | 6.71 | 7.31 |
| Option labels, member names, count line (text) on surface | 15.65 | 13.93 |
| Same on hover | 13.92 | 12.31 |
| Pick row login (muted) on hover | 6.71 | 7.31 |
| "Not in the event" badge text | 15.65 | 13.93 |
| "You" badge text on its fill | 13.92 | 12.31 |
| "Teams drawn." on the success fill | 14.02 | 12.19 |
| Field error | 6.57 | 8.03 |
| Hint | 7.55 | 8.27 |
| Draw teams (primary) text | 6.09 | 7.91 |
| Draw again (secondary) text | 15.65 | 13.93 |
| Disabled text, exempt (on the disabled fill) | 4.79 | 5.03 |
| Disabled text, exempt (on surface) | 5.63 | 5.63 |
| **Boundaries, focus and icons (3:1)** | | |
| Option border on surface | 4.61 | 5.42 |
| Option border on page | 4.26 | 6.01 |
| Option hover border | 6.71 | 7.31 |
| Checked option border (primary) on surface | 6.09 | 6.88 |
| Checked option border on hover | 5.42 | 6.07 |
| Radio and checkbox checked fill (accent primary) on surface | 6.09 | 6.88 |
| Same on hover | 5.42 | 6.07 |
| Focus ring on surface | 10.04 | 10.52 |
| Focus ring on hover | 8.93 | 9.30 |
| Focus ring on page | 9.28 | 11.67 |
| Check mark (success) on the dialog surface | 7.66 | 9.11 |
| Team size input border | 4.61 | 5.42 |
| Team size error border | 6.57 | 8.03 |
| Reason icon ring | 7.55 | 8.27 |
| **Decorative (no minimum)** | | |
| Team card border (divider; the cards are named by their headings) | 1.39 | 1.36 |
| Badge border | 4.61 | 5.42 |
| Reveal rule | 4.61 | 5.42 |

Not computed: the unchecked native radio and checkbox outlines. The browser draws them, not a token; they follow color-scheme.

## 8. Gate A list and result
Result, 2026-12-06: the user answered "approve all" (verbatim, relayed by the orchestrator). Every item below is approved; none was overridden.
1. Components (components.html). Recommendation: approve. Result: approved.
   - Event type radio group;
   - Team size field revealed under its option;
   - room row type text;
   - meta line item;
   - Teams section: draw control, team cards, member labels, "Not in a team", draw time, empty team;
   - checkbox list row;
   - count line and check text;
   - Draw teams dialog.
2. to 11. DT-1 to DT-10 (section 1). Recommendation: approve each. DT-6 differs from events D-E10: one primary button on the creator's page before the first draw. Result: all approved.
12. to 25. U1 to U12, F10 and F11 (section 5). Recommendation: approve each. Result: all approved.
26. Texts (section 6). Recommendation: approve all. Result: all approved.
   - 24 PROPOSAL, word for word from spec 7.3; none differs.
   - 5 NEW: N1 to N5.
   - 15 REUSED, unchanged.
27. PSC-1: notice position (section 5). Recommendation: approve. Result: approved; the spec-writer adds the note to REQ-T045 (parallel call).
28. Screens 01 to 06 and the gallery (index.html). Recommendation: approve. Result: approved.

## 9. Checks run (2026-12-06)
- Tokens, prefix:
  - Command, from docs/design: `head -c 27401 event-types/tokens.css | cmp - events/tokens.css`. 27401 is the byte size of events/tokens.css.
  - Result: identical, exit 0. The file is 33637 bytes, so the appended block is 6236 bytes and 94 lines.
- Tokens, appended block:
  - `grep -Ec '(^|[;{[:space:]])--[A-Za-z0-9-]+[[:space:]]*:'` on it gives 0, so no custom property is declared.
  - Selectors shared with events/tokens.css: only the `@container (min-width: 40rem)` header, a new block. No events class is redefined.
  - `git status docs/design/events` shows no change.
  - So no token is added or changed.
- Contrast: a Python script computed 35 pairs from the token values (light and dark): 0 failures (section 7).
- Renders, headless Chrome (Windows):
  - Method: the page in an iframe of the given width, cut into 1800 px slices. 360 px uses the iframe because Chrome's minimum window is wider than 360. Dark: --force-dark-mode. Light: --blink-settings=preferredColorScheme=1.
  - components.html, 1280 px, dark: slices 0, 1800, 3600, 5400 and 7200, all read. Found and fixed: the specimen headings were h4 and h5, which keep the browser's default margins (tokens reset only h1 to h3), so the team cards showed a gap the product will not have. They are now h3. Slice 3600 was read again after the fix.
  - components.html, 1280 px, light: slices 0 and 5400 read; slice 3600 taken, not read.
  - components.html, 360 px, dark: slices 3600 and 9000 read. Found and fixed: one heading said "side by side" while the 360 px frame stacks the cards. It was reworded.
  - Screens, 360 px: 01 dark slice 0; 02 light slice 900; 03 dark slices 1700 and 3400 (the teams stack); 04 light slice 0 (the list scrolls inside the dialog, and the buttons stack); 05 dark slice 0; 06 light slice 0. All read.
  - Result: no clipping or overflow seen. Aria-disabled and disabled controls are visibly different from enabled ones. Labels and badges are text in both schemes.
  - The six screens were also rendered by the cut-off call on 2026-12-05 (its last check: the dialog in dark); that call left no record of the other renders.
- index.html:
  - The full gallery captured blank in headless Chrome. This is the same iframe-capture limit the events run recorded (docs/design/events/handoff.md 10.3).
  - A copy with the iframes removed was read at 1280 px, dark: the header, status badges, cards and state links render.
  - Each iframe target was rendered on its own (above).
  - Open index.html in a browser to see the full gallery.
- Not run: screen reader, keyboard-only and touch tests. The focus order and aria are written into the markup and are to be checked in the frontend journey tests (P6).

## 10. Handoff for the react-developer (plan step P6)
Read all of section 10. Then use the screens for the markup:
- 02 for the create page;
- 01 for the room row;
- 03 state 3 and states 1, 4 to 10 for the event page;
- 04 for the draw dialog;
- 05 for the edit dialog.
components.html shows every state of each new component. Where this section and a screen differ, this section wins. The differences are listed in 10.3 and 10.7.

### 10.1 EVENTS_COPY: final keys and texts (approved 2026-12-06)
Add these keys to `EVENTS_COPY` in frontend/src/events/copy.ts. Four existing groups gain keys: form, meta, error, notice. Three groups are new: type, teams, draw. The texts are exact, character for character; "..." is three full stops, as in the existing keys. 30 new keys. No existing key is changed.

| Key | Exact text (placeholders in braces) | Argument comes from | Used in |
|---|---|---|---|
| form.type | Event type | - | 02 legend |
| form.typeNone | No type | - | 02 option |
| form.teamSize | Team size | - | 02, 05 label |
| form.teamSizeHint | Players in both teams together. An even number from 2 to 50. | - | 02, 05 hint |
| type.footballMatch | Football match | - | 02 option; 01 row type text |
| meta.footballMatch(half) | Football match, {half} v {half} | half = halfOf(event.teamSize) (teamDraw.ts) | 03 meta line |
| error.teamSizeEmpty | Enter the team size. | checkTeamSize error 'missing' | 02, 05 field error |
| error.teamSizeRange | Enter an even number from 2 to 50. | error 'invalid' | 02, 05 field error |
| error.teamSizeAboveMaximum | The team size cannot be more than the maximum users. | error 'above_maximum' | 02, 05 field error (on Team size) |
| error.notFootballMatch | Teams can be drawn only for a football match. | 409 not_football_match | 04 alert |
| error.selectedNotParticipant | Someone you selected is no longer in the event. Check the list and draw again. | 409 selected_not_participant | 04 alert |
| error.teamSizeChanged | The team size has changed. Check the list and draw again. | 400, team size changed (U4) | 04 alert |
| error.drawFailed | The teams were not drawn. Try again. | 400 with the same team size; 5xx; any other failure | 04 alert |
| teams.heading | Teams | - | 03 section title (h2) |
| teams.empty | No teams yet. | - | 03 empty box |
| teams.draw | Draw teams | - | 03 control, before any draw |
| teams.drawAgain | Draw again | - | 03 control, after a draw |
| teams.drawnAt(time) | Drawn {time} | time = formatEventTime(latestDraw.drawnAt) (eventForm.ts; to the minute, F10) | 03 |
| teams.teamA | Team A | - | 03 card title (h3) |
| teams.teamB | Team B | - | 03 card title (h3) |
| teams.notInTeam | Not in a team | - | 03 card title (h3) |
| teams.notInEvent | Not in the event | member.inEvent === false | 03 member badge |
| teams.noMembers | No players to show. | a team with no members | 03 |
| draw.title | Draw teams | - | 04 dialog title |
| draw.submit | Draw teams | - | 04 submit |
| draw.drawing | Drawing... | - | 04 submit while pending |
| draw.count(n, teamSize) | {n} of {team size} selected | n = selectionStatus(...).count; teamSize = event.teamSize now (after any re-read) | 04 count line |
| draw.check(teamSize) | Select exactly {team size} people. | event.teamSize now | 04 check text |
| draw.tooFew(n) | n = 1: Only 1 person is in this event. To draw now, edit the event and lower the team size. Any other n: Only {n} people are in this event. To draw now, edit the event and lower the team size. | n = event.participants.length | 04, while n < team size |
| notice.teamsDrawn | Teams drawn. | - | 03 notice, top of the Teams section |

Singular and plural:
- draw.tooFew has a singular form for 1, as shown.
- draw.count has no singular form ("1 of 10 selected" is correct).
- draw.check is always plural, because the team size is even and at least 2.
- n is at least 1 in practice, because the creator is always a participant. 0 would use the plural form.

The code form, to merge into the existing object (`...` marks the existing keys, which stay as they are):

```ts
form: {
  ...,
  type: 'Event type',
  typeNone: 'No type',
  teamSize: 'Team size',
  teamSizeHint: 'Players in both teams together. An even number from 2 to 50.',
},
type: { footballMatch: 'Football match' },
meta: {
  ...,
  footballMatch: (half: number): string => `Football match, ${half} v ${half}`,
},
error: {
  ...,
  teamSizeEmpty: 'Enter the team size.',
  teamSizeRange: 'Enter an even number from 2 to 50.',
  teamSizeAboveMaximum: 'The team size cannot be more than the maximum users.',
  notFootballMatch: 'Teams can be drawn only for a football match.',
  selectedNotParticipant: 'Someone you selected is no longer in the event. Check the list and draw again.',
  teamSizeChanged: 'The team size has changed. Check the list and draw again.',
  drawFailed: 'The teams were not drawn. Try again.',
},
teams: {
  heading: 'Teams',
  empty: 'No teams yet.',
  draw: 'Draw teams',
  drawAgain: 'Draw again',
  drawnAt: (time: string): string => `Drawn ${time}`,
  teamA: 'Team A',
  teamB: 'Team B',
  notInTeam: 'Not in a team',
  notInEvent: 'Not in the event',
  noMembers: 'No players to show.',
},
draw: {
  title: 'Draw teams',
  submit: 'Draw teams',
  drawing: 'Drawing...',
  count: (n: number, teamSize: number): string => `${n} of ${teamSize} selected`,
  check: (teamSize: number): string => `Select exactly ${teamSize} people.`,
  tooFew: (n: number): string =>
    n === 1
      ? 'Only 1 person is in this event. To draw now, edit the event and lower the team size.'
      : `Only ${n} people are in this event. To draw now, edit the event and lower the team size.`,
},
notice: {
  ...,
  teamsDrawn: 'Teams drawn.',
},
```

Existing keys used by the new screens. Do not copy them into new keys:
- ROOMS_COPY.form.cancel: Cancel. This is the draw dialog's Cancel (P8).
- EVENTS_COPY.error.notCreator (R1).
- ROOMS_COPY.common.network (R2) and ROOMS_COPY.common.origin (R3).
- EVENTS_COPY.notAvailable.title, .body and .backToRooms (R4 to R6).
- EVENTS_COPY.notice.created and notice.saved (R7, R8).
- EVENTS_COPY.form.submitting and edit.saving (R9, R10).
- EVENTS_COPY.form.failed (R11).
- EVENTS_COPY.error.maximumRange and error.maximumBelow (R12, R13).
- EVENTS_COPY.participants.you (R14).
- EVENTS_COPY.participants.heading (R15). This is the aria-label of the dialog list.
- The edit dialog's existing alert texts (changeFailureText) do not change.

Draw dialog failures, from failureOf(error) in failures.ts. Each failure needs its text, what the dialog does, and what is read again:

| Failure | HTTP | Alert text | The dialog | Read again |
|---|---|---|---|---|
| selected_not_participant | 409 | error.selectedNotParticipant | stays open; selection rule of 10.6 (U3) | the event (useDrawTeams does this today) |
| validation | 400 | error.teamSizeChanged if the team size after the read differs from the team size at submit; otherwise, or if the read fails, error.drawFailed | stays open; selection kept (U4) | the event: P6 adds this to useDrawTeams |
| not_creator | 403 | error.notCreator | stays open; checkboxes and Draw teams disabled; Cancel and Escape work (U11) | the event, when the dialog closes (the screen does it) |
| not_football_match | 409 | error.notFootballMatch | as not_creator (F11) | the event, when the dialog closes (the screen does it) |
| not_found | 404 | none | closes (F-E7) | the event and the room's list (useDrawTeams does this today). A 404 read shows the not-available page (R4 to R6). |
| network | - | ROOMS_COPY.common.network | stays open; selection kept | nothing |
| origin | 403 origin_forbidden | ROOMS_COPY.common.origin | stays open; selection kept | nothing |
| server, and any other failure | 5xx and others | error.drawFailed (not ROOMS_COPY.common.server) | stays open; selection kept | nothing |
| session | 401 | none: the session guard opens the login page with the auth notice | - | - |

### 10.2 CSS: the block to copy into frontend/src/events/events.css
- Copy lines 502 to 583 of docs/design/event-types/tokens.css, verbatim, to the end of frontend/src/events/events.css. They run from the comment "/* Room page row: the type text on the name line..." to the closing brace of `@container (min-width: 40rem) { .teams {...} }`.
- Do not copy lines 498 to 500. They are the design file's header comment. Write a one-line header instead, for example "Event-types classes (docs/design/event-types/handoff.md, section 4a)".
- Do not copy lines 585 to 591. Those are specimen-only classes (.doc--wrap, .modal-demo--grow).
- Lines 1 to 497 are the events tokens and classes that the app already has. Do not copy them.
- The block adds no custom property. It uses 20 tokens, and all 20 exist in the app (checked 2026-12-06):
  - --color-border-strong is in frontend/src/styles/rooms.css;
  - the other 19 are in frontend/src/styles/tokens.css.
- The `.is-hover` selectors in the block are specimen state classes. They are harmless in the app, so keep them so the copy stays verbatim.
- Container: `.teams` goes to two columns at 40rem container width. In the app the container is `.screen` (frontend/src/index.css), as for the events classes; no change is needed.

### 10.3 Markup and aria patterns
Room page row (EventsSection.tsx, 01):
- Wrap the existing name link in `<div className="event-row__title">`.
- Inside that wrapper, after the link, add `<span className="event-type">{EVENTS_COPY.type.footballMatch}</span>`, only when the event type is football_match.
- The type text is not inside the link. The link's stretched box still covers the row.
- The row shows no team size.

Meta line (EventMeta in EventDetails.tsx, 03):
- For a football match, add `<span>{EVENTS_COPY.meta.footballMatch(halfOf(event.teamSize))}</span>`.
- It goes after the Creator badge (when shown) and before the time.

Event type control (create page only, 02):
- `<fieldset className="choice-group">` with `<legend className="choice-group__legend">{EVENTS_COPY.form.type}</legend>`.
- Two options, in this order:
  - `<label className="choice"><input className="choice__input" type="radio" name="type" .../>{EVENTS_COPY.form.typeNone}</label>`;
  - the same for `{EVENTS_COPY.type.footballMatch}`.
- The fieldset is the fourth field, after Maximum users.
- "No type" is checked at the start.
- While "Football match" is chosen, `<div className="choice-reveal">` follows the Football match label inside the fieldset. It holds the Team size FormField. The div is not mounted while "No type" is chosen.
- While the create request is pending, set the `disabled` attribute on the fieldset. That disables both radios and Team size.

Team size field (02, 05):
- FormField with label form.teamSize and hint form.teamSizeHint, so the order is label, hint, input, error (U12).
- `type="number"`, `inputMode="numeric"`, `min={2}`, `max={50}`, `step={2}`.
- FormField has no `step` prop today. Add it (FormField.tsx is in frontend/src/events).
- The field error uses the error.teamSize* keys. The field takes aria-invalid and aria-describedby from FormField.
- In the edit dialog it is the fourth field, after Maximum users. It is filled with String(event.teamSize) and shown only for a football match. The edit dialog shows no type control.

Teams section (03; only when the type is football_match; the last section, after Participants):
- `<section className="section" aria-labelledby={h2Id}>`.
- `<div className="event-section__head"><h2 className="section__title" id={h2Id}>{teams.heading}</h2>{control}</div>`.
- The control is shown only when event.isCreator:
  - no draw yet: `<button type="button" className="btn btn--primary">{teams.draw}</button>`;
  - after a draw: `className="btn btn--secondary"` with `{teams.drawAgain}`.
  - Render it as one button element whose class and label change, so the focus can return to it (10.4).
  - Never disable it.
- The notice "Teams drawn.", when set (10.6), comes next: the built `<Notice kind="success">`, which has role="status".
- No draw: `<div className="empty"><p>{teams.empty}</p></div>`.
- With a draw:
  - `<p className="teams-drawn">{teams.drawnAt(formatEventTime(draw.drawnAt))}</p>`;
  - then `<div className="teams">` with two cards: `<section className="team" aria-labelledby={h3Id}><h3 className="team__title" id={h3Id}>Team A</h3>...</section>`, then the same for Team B;
  - after that div, and only when notInTeam is not empty, a third `section.team` titled teams.notInTeam.
- Card body:
  - `<ul className="team__list" aria-labelledby={h3Id}>`, with one row per member, using teamsOf(draw, participants) from teamDraw.ts.
  - A team with no members shows `<p className="team__empty">{teams.noMembers}</p>` instead of the list.
- Member row:
  - `<li className="team-member"><div className="team-member__who"><span className="team-member__name">{name} {surname}</span><span className="team-member__login">{login}</span></div>{badges}</li>`.
  - Badges go in `<div className="team-member__badges">`, only when there is at least one, in this order:
    - `<span className="badge badge--you">{participants.you}</span>` when it is the viewer;
    - `<span className="badge">{teams.notInEvent}</span>` when inEvent is false.
  - There is no Creator badge.
- Team members keep the server's order. "Not in a team" keeps the participant order.

Draw teams dialog (04). Use the built Dialog:
- Title: draw.title. busy = isPending || isSuccess, as EditEventDialog does. failed = there is a failure. Actions, in this order:
  - `<button type="button" className="btn btn--secondary">{ROOMS_COPY.form.cancel}</button>`;
  - `<button type="submit" form={formId} className="btn btn--primary">`.
- Body, in this order:
  1. the built `<Alert>` (role="alert") when there is an alert text (10.1 failure table);
  2. `<form id={formId} className="form" noValidate onSubmit=...>`, which holds:
     - `<ul className="pick-list" aria-label={EVENTS_COPY.participants.heading}>`;
     - `<div className="draw-status">`.
- Checkbox group:
  - The `ul` named "Participants" is the group's label. There is no fieldset or legend here; this is as drawn.
  - Each row: `<li className="pick-row"><label className="pick-row__label"><input className="pick-row__input" type="checkbox" checked=... onChange=.../><span className="pick-row__who"><span className="pick-row__name">{name} {surname}</span><span className="pick-row__login">{login}</span></span>{you badge}</label></li>`.
  - The label wraps the checkbox, so the checkbox's name is the name, the login and "You".
  - The rows follow event.participants, in its order.
  - The "You" badge (`badge badge--you`) goes on the viewer's row.
- Count line: `<p className={ready ? 'draw-count draw-count--done' : 'draw-count'} id={countId} role="status">{draw.count(n, teamSize)}</p>`.
  - role="status" is the polite live region of DT-9. The mockups write aria-live="polite", which works the same; use role="status", as the app's other status lines do.
  - The check mark is CSS content with empty alt text, so it is not read.
- Check text: `<p className="reason" id={checkId}>{draw.check(teamSize)}</p>`, shown only while n is not the team size.
- Too-few line: `<p className="reason" id={fewId}>{draw.tooFew(participants.length)}</p>`, shown only while participants.length < teamSize. It goes after the check text.
- Submit button states:
  - n equals the team size: enabled, no aria-disabled, no aria-describedby. Label draw.submit.
  - n is not the team size: `aria-disabled="true"` and `aria-describedby="{checkId}"`, plus ` {fewId}` when the too-few line shows. It stays focusable. The submit handler sends nothing while not ready, whether the button is pressed or the form is submitted with Enter (U1, D-E5).
  - Pending: the real `disabled` attribute, `aria-busy="true"` and the label draw.drawing. Cancel and every checkbox are disabled too. The built Dialog sets aria-busy on the dialog and ignores Escape.
  - After 403 or 409 not_football_match: Draw teams and every checkbox have the real `disabled` attribute, not aria-disabled, because the refusal is final. Cancel stays enabled.
- Dialog description: the mockups describe the dialog by the count line (aria-describedby = the count line's id). The built Dialog sets aria-describedby to its whole body, which here would read every participant name when the dialog opens. See 10.7.

### 10.4 Focus rules
- Create page:
  - The radio group is one Tab stop. The arrow keys change the choice (native radios).
  - When "Football match" is chosen, the focus stays on the radio. The next Tab goes to Team size.
  - When "No type" is chosen, the field is removed and the focus stays on the radio.
  - On a submit with errors, the focus goes to the first field with an error, in this order: Name, Date and time, Maximum users, Team size.
- Edit dialog: as built, with Team size added last to the same order (name, startsAt, maximumUsers, teamSize).
- Draw dialog, open: the focus goes to Cancel (the built Dialog's safe choice).
- Draw dialog, Tab: Tab stays inside the dialog and moves in DOM order: the checkboxes in list order, then Cancel, then Draw teams, then back to the first checkbox. An aria-disabled Draw teams is a Tab stop and reads its reason. Space toggles the focused checkbox.
- Draw dialog, pending: the focus goes to the dialog itself (built). Escape does nothing.
- Refusal that keeps the dialog open (409 selected_not_participant, 400, 403, 409 not_football_match, network, origin, 5xx): the focus goes to Cancel (the built Dialog's `failed`), and the alert is read (role="alert").
- Success (DT-10): the dialog closes, and the built Dialog returns the focus to the control that opened it. Close the dialog in the mutate call's onSuccess. useDrawTeams' own onSuccess waits for the re-read, so the control already reads "Draw again" when it gets the focus. The notice "Teams drawn." sits right under it.
- Cancel or Escape: the dialog closes, and the focus returns to the control.
  - After 403 or not_football_match, the page is read again after the close. If the control is then gone, no further focus move is required. This is the built behaviour of the events refusals, and the case cannot happen from the UI.
- 404: the dialog closes and the page is read again. When the read is 404, the not-available page shows as built (F-E7).

### 10.5 Behaviour: create page and edit dialog
- U6, team size kept across a type switch:
  - The create form keeps the typed team size in its state when "No type" is chosen.
  - While "No type" is chosen, the Team size field is unmounted and its error is cleared. The request carries no team size: checkEventForm with `{ type: null }`; EV1 gets no teamSize, or null.
  - Choosing "Football match" again shows the kept value, with no error.
- Team size starts empty on the create page (REQ-T040).
- U5:
  - The above-maximum check shows on Team size only.
  - When Maximum users is not valid, call checkTeamSize(raw, null). Maximum users shows its own error. Team size shows only its own errors: empty, or not an even number from 2 to 50.
  - The "above the maximum" message clears when either Maximum users or Team size changes. Other errors clear when their own field changes, as built.
  - The checks run again on the next submit.
- Server refusals: no new texts.
  - Create page: 400 shows form.failed (R11).
  - Edit dialog: the built changeFailureText alert, plus 409 max_below_participants on the field (R13, unchanged).
  - Network, origin and 5xx: the REUSED texts.
- After a save, "Event saved." shows above the content (unchanged), and the meta line shows the new size. The Teams section keeps the earlier draw, with no extra text (U10).

### 10.6 Behaviour: Teams section and draw dialog
- DT-10, opening:
  - Each open mounts a new dialog. The selection starts as selectAll(event.participants), with no alert.
  - "Draw again" works the same way: every current participant is checked, and the previous selection is not remembered.
  - Opening the dialog clears the page notice, as openDialog does for the other dialogs.
- The dialog takes the participants and the team size from the live event query, not from a copy taken at open. So a re-read updates the list, the count and the check text.
- DT-10, success:
  - Close the dialog.
  - Show "Teams drawn." at the top of the Teams section (PSC-1, approved), in the place given in 10.3, never above the content.
  - It is the page's notice: at most one notice shows on the page. It clears when another notice is set, and when any dialog opens (the existing openDialog rule). One way: give EventNotice a place, 'top' or 'teams'.
  - Focus as 10.4.
- U3, after 409 selected_not_participant:
  - The dialog stays open with error.selectedNotParticipant. useDrawTeams reads the event again.
  - After the read, the selection is the earlier selection minus anyone who is no longer a participant. People who left disappear from the list, and they are neither counted nor sent (selectedIds already does this).
  - Everyone still in the event keeps their check or no check.
  - Newcomers appear unchecked at their place in the participant order. Removing the people who left from the selection also brings back unchecked anyone who left and joined again.
  - If the read is 404, the not-available page shows (F-E7).
- U4, after 400 validation_failed:
  - Before sending, remember the team size used for the submit.
  - P6 adds a read of the event on 'validation' to useDrawTeams. Today it reads again only on 404 and selected_not_participant.
  - After the read:
    - the team size differs from the one remembered: error.teamSizeChanged;
    - it is the same, or the read failed: error.drawFailed.
  - The dialog stays open and the selection is kept. The count and the check text use the new size, for example "10 of 8 selected" and "Select exactly 8 people.".
- Alert lifetime: the alert stays while the user changes checks. It clears on the next submit, and when the dialog closes (04 state 5).
- U11, 403 not_creator:
  - Alert error.notCreator. The checkboxes and Draw teams are disabled. Cancel and Escape close the dialog.
  - On close, the screen reads the event again (invalidate eventKey(roomId, eventId)). The control is then gone if the viewer is not the creator.
- U11, 404: the dialog closes. useDrawTeams already reads the event and the list again. If the event read is 404, the not-available page shows (R4 to R6). If it loads, the page shows the event as it is, with no notice.
- F11, 409 not_football_match: as 403, with error.notFootballMatch. The close reads the event again (the screen does it, as for 403).
- Network, origin, 5xx and other failures: the alert of the table in 10.1. The selection is kept, and Draw teams follows the count rule again.
- Double submit: Draw teams is disabled while pending (AC-T025).
- Time passed: the control and the dialog work the same (REQ-T023).

### 10.7 Notes outside the screens, and differences from the mockups
1. Dialog description (needs the orchestrator's decision, because it is outside P6's files):
   - The built Dialog (frontend/src/components/Dialog.tsx) sets aria-describedby to the whole body. For this dialog the body is the alert, every participant row (up to 50) and the count, all read when the dialog opens.
   - The approved mockups describe the dialog by the count line only.
   - Recommended: an optional prop on Dialog that points aria-describedby at a given id, here the count line's id. The other dialogs keep their default.
   - If P6 may not touch components/, build with the default description. It works, but it is long; record it as a known difference.
2. FormField needs a `step` prop for Team size (step 2). It is in frontend/src/events.
3. Mockup differences that are not design changes:
   - the count line uses role="status" (the mockups have aria-live="polite");
   - the buttons sit in the built Dialog's `btn-row` (the mockups have `dialog__actions` inside the form);
   - the submit uses `form={formId}`, as EditEventDialog does.
4. Stale labels in index.html, screen 03 and components.html: see the top of this file. Build screen 03 state 3, not state 2.
5. Tests:
   - aria-disabled="true" on Draw teams while the count is wrong, and no request on a press;
   - disabled with aria-busy and "Drawing..." while pending;
   - the count text and the check text;
   - the too-few line, singular and plural;
   - U3: newcomers unchecked, and the people who left are gone from the request;
   - U4: both texts;
   - 403 and not_football_match: disabled, and a read on close;
   - success: the notice in the Teams section and the focus on "Draw again";
   - U6: the value is kept and no teamSize is sent.

## 11. Call 2 record (D5, D6), 2026-12-06
- D5: the user approved every item ("approve all"), so nothing was changed. No screen, tokens.css, components.html or index.html changed.
- D6: this file changed:
  - the status;
  - the approval record;
  - every DT, U, F, PSC and text marked approved;
  - section 4 notes on 03 states 2 and 3;
  - section 10, which replaces the earlier "Notes for the build".
- Checks run in call 2:
  - The tokens prefix check was repeated: `head -c 27401 event-types/tokens.css | cmp - events/tokens.css`, exit 0. The two files have 497 and 591 lines, so the appended block is lines 498 to 591.
  - The 20 var() names used in lines 502 to 583 were checked against frontend/src/styles/tokens.css and styles/rooms.css. All are present.
  - The key names in 10.1 match the keys shown on screens/06-messages.html.
  - The texts in 10.1 match sections 6.1 and 6.2 and spec 7.3.
  - `git status` shows docs/design/events unchanged.

## Feedback for ui-ux-designer (mobile-designer writes; id, screen, problem, proposed change, severity, state)
None yet. A mobile pass (D7) is not planned in plan step P4.

## Responses (ui-ux-designer writes)
None yet.
