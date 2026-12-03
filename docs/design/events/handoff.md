# Handoff: events
Status: approved-style
Approved 2026-12-03. Source: user, 2026-12-03, "approve all recommendations" (read by the orchestrator as approval of the style check in section 6, the copy in section 5 with every PROPOSAL line as written, and the join-404 flow of open item 1). Screens (S3) are built and await the user's approval (section 10); the screens are not approved yet.

Steps done: S1 (flows, screen and state inventory, copy draft), S2 (style check), S3 (screens, section 10).

Sources: docs/spec/events.md (committed a61a939 and the round 8 text; sections 4, 5, 7.1 to 7.3, 9, 10, 12, 13 read for this step); .orchestrator/events-ui-recommendations.md (Q1 to Q12, approved by the user with the exception that the spec now says otherwise; checked against the spec, see section 7); docs/design/rooms/ (approved 2026-12-01, style A; handoff.md D-9, D-10, D-13 and section 5; tokens.css; components.html; screens 04 and 06); .orchestrator/plan.md (P4).

Notation: E-nn = a screen or dialog (section 3). F-nn = a flow (section 2). REQ-E, EV, OQ-E = spec IDs. "GIVEN" = spec wording, approved by the user in the spec. "REUSED" = approved rooms or auth wording. "PROPOSAL" = written in this step, needs the user's approval (section 5).

## 1. Decisions (2026-12-03)
- D-E1 Look: the approved rooms look is inherited (spec section 9; plan item 25; recommendation Q10). No styles/ folder. The events screens sit on the same room page and use the same components.
- D-E2 Tokens: docs/design/events/tokens.css is a byte-identical copy of docs/design/rooms/tokens.css, plus the events-only classes of section 4a appended after it. No custom property was added, removed or changed (check in section 6). docs/design/rooms/ is not changed.
- D-E3 Room page: the events section sits directly under the room header, above Members, Invitation link and Room settings. "Create event" is its primary action (spec 7.1; REQ-E069; plan item 13). On the creator's room page, "Create invitation link" becomes secondary. This is the one change to an approved rooms screen. It is recorded here and applied in S3, not in rooms.
- D-E4 Controls on the event page follow spec REQ-E068 and recommendation Q3: rule A (a control that belongs to another role is hidden) and rule B (a control refused because of the event state is shown disabled, with the reason as text next to it).
- D-E5 Rule B controls use aria-disabled="true", not the disabled attribute. The control keeps focus, so its reason is read with it (aria-describedby). The product must not run the action while it is aria-disabled. The pending state of a request uses disabled plus aria-busy (REQ-E073), as rooms does.
- D-E6 Event row: the whole row is the click target, with the event name as its only link, as the approved rooms list (D-9). The spec (REQ-E040) names the event name as the link; the whole-row target is a presentation choice that follows D-9. Open item 2.
- D-E7 Date and time: a native datetime-local input at one-minute steps (REQ-E010; recommendation Q7). The saved and shown time uses the rooms format, "7 December 2026, 14:30 CET" (REQ-E012).
- D-E8 Event page: three sections: "Your seat" (Join event or Leave event; not shown to the creator, rule A), "Manage event" (Edit event and Delete event; creator only), "Participants". A "Joined" badge on the page meta line. Open item 4.
- D-E9 Notices follow REQ-E071 (page after each action; one status notice above the content). Delete returns to the room page.

## 2. Flows
F-E1 Member creates an event (member of the room):
  room page (E-01) -> "Create event" -> create page (E-02) -> submit -> event page of the new event (E-04/E-05 as creator), notice "Event created."
  Refusals on the way: name, time and maximum checks before submit (REQ-E075); time in the past or maximum out of range on the field; network or 5xx: form alert, typed values kept.
F-E2 Member joins an event:
  room page (E-01) -> event row -> event page (E-03) -> "Join event" -> event page with notice "You joined "{name}"." (E-04). A join that changes nothing (joined false) shows no notice.
F-E3 Participant leaves an event (not the creator):
  event page (E-04) -> "Leave event" -> confirmation (E-08) -> "Leave event" -> event page with notice "You left "{name}"." (E-03 after leave, Join enabled again while the time has not passed and seats are free).
F-E4 Creator edits an event:
  event page (E-05) -> "Edit event" -> edit dialog (E-07) -> "Save event" -> event page with notice "Event saved.". No confirmation step (REQ-E042).
F-E5 Creator removes a participant:
  event page (E-05) -> "Remove" on a row -> confirmation (E-08) -> "Remove participant" -> event page with notice "{name} {surname} was removed from the event.".
F-E6 Creator deletes an event:
  event page (E-05) -> "Delete event" -> confirmation (E-08) -> "Delete event" -> room page (E-01) with notice "Event "{name}" was deleted.".
F-E7 Former creator or changed role (edit, delete or remove refused):
  dialog or page shows the refusal (403 not_creator: alert "Only the creator of this event can do this."). 404 on edit or delete (no longer an active room member, or the event was deleted): the event page is shown in place of the dialog, or E-09 if the event page itself is 404.
F-E8 Removed participant presses Join: see open item 1 (copy depends on the cause of the 404).
F-E9 Unhappy paths on every screen: loading (skeleton), no connection (alert with Try again, no action offered until loaded), 5xx (same, server text), session ended (401: login screen with the auth notice, REUSED), origin refused (403: rooms text, REUSED), event not available (E-09), room not available (rooms page, GIVEN OQ-E72), empty events list (REQ-E072), a removed-by-room or deleted-room event (E-09 when the page is opened; the list no longer shows it).

## 3. Screen and state inventory
Each state is drawn in components.html (section numbers in brackets) or in the composed event page (section 10). Screens are built in S3.

E-01 Room page, events section (rooms screen 04 and 03 with an events section first) (REQ-E040, E069, E072; spec 7.1)
  States: default, creator (Create event primary; invitation link secondary), empty ("No events yet. Create one."), loading, error (no connection), error (5xx), notice "Event "{name}" was deleted." after a delete, rows Full and Past. [1, 1a, 1b]
E-02 Create event page, /rooms/{id}/events/new (REQ-E041, E075, E073)
  States: default, field errors (name empty, name 50+ characters, name character not allowed, time missing, time in the past, maximum out of range), form alert (create failed, network, 5xx), busy ("Creating event..."). Non-member: rooms page "This room is not available." (REUSED). [6, 8]
E-03 Event page, member not joined (/rooms/{id}/events/{eventId}) (REQ-E067, E068)
  States: seats free (Join event primary), full (Join aria-disabled with "This event is full."), time passed (Join aria-disabled with reason), joining (pending), no connection, 5xx. [3, 10 A and E]
E-04 Event page, participant (not creator)
  States: joined (Leave event secondary; "Joined" badge), just joined (notice), leave confirmation open, leaving (pending), time passed (Leave aria-disabled with reason), leave refused as not a participant (alert "You are no longer in this event." then reload). [10 B, 3, 5]
E-05 Event page, creator
  States: open (Edit and Delete; Remove on each row except own), time passed (Edit and Delete enabled; Remove aria-disabled with one reason above the list), notice "Event saved." or "{name} {surname} was removed from the event.", Remove target gone (notice "This person is no longer in the event." and list reloaded), removal pending ("Removing..."), refusals (alert). [10 C and D, 4, 5]
E-06 Event page, removed participant (REQ-E021, OQ-E54)
  States: Join enabled; after the press, the alert above Join (404). Open item 1 for the copy and the flow. [10 F, 5]
E-07 Edit event dialog (REQ-E070, E034, E035, E075)
  States: default (values filled), time in the past (error on Date and time), maximum out of range, maximum below participants (error on Maximum users, server), name errors (as E-02), saving ("Saving..."), refusal alert. [7]
E-08 Confirmation dialogs (REQ-E042, OQ-E59)
  States: leave, remove participant, delete (default), confirm pending ("Working...", REUSED from rooms confirm.busy). [7]
E-09 Event not available (404 on an event route) (spec 7.1, 7.3)
  One page for a deleted event, an event of a room the user is not in, or a former creator's 404. [9]

Shared rooms screens reused without change: room not available (rooms screen 06), session ended (auth login with notice), error alerts and generic errors (rooms 5.11), dialogs (rooms components section 9).

## 4. Shared patterns and rules used
- Rule A (hidden): Edit, Delete and Remove for a non-creator; Join for a current participant; Leave for the creator; Remove on the creator's own row (REQ-E068; OQ-E53).
- Rule B (shown disabled, reason as text): Join when full (REQ-E018) or passed (REQ-E020); Leave after the time (REQ-E024); each Remove after the time (REQ-E026), with the reason once above the list. Edit and Delete are not hidden or disabled after the time (REQ-E034, REQ-E037).
- Removed participant's Join: enabled always (REQ-E021, OQ-E54). The press gives 404.
- Status words "Full" and "Past" are text with a badge, never colour alone (REQ-E040).
- Hit areas 44 by 44 px (tokens control-min). Focus ring 3 px (tokens focus).
- Notices: one status region above the content (REQ-E071). Alerts: role alert with an icon and text.

## 4a. Events-only additions (tokens.css, appended after the rooms tokens)
These are classes only. They use tokens; no custom property was added.
- .event-section__head (events section header: title and Create event)
- .event-rows, .event-row, .event-row:hover / .is-hover, .event-row__name (stretched link, focus ring on the row), .event-row__meta, .event-row__status, .event-row.is-focus (specimen only), container rule for the two-column row at 40rem and above
- .reason (text with an icon, for rule B reasons)
- .control-group (a control with its reason under it)
- .input[type="datetime-local"] (colour scheme for the native picker)
- .event-status-line (Joined, Full, Past on the page meta line)
- .specimen__frame--narrow and .specimen__frame--page (gallery widths only; use the token measures)
Nothing else in the rooms classes was changed. Badges, buttons, fields, alerts, notices, dialogs, member rows and result layouts are the rooms classes.

## 5. Copy (text keys)
Tags: GIVEN (spec wording, approved in the spec), REUSED (approved rooms or auth wording), PROPOSAL (new in this step; needs the user's approval). Placeholders in braces.

### 5.1 Room page (E-01)
- event.section.heading: "Events" (PROPOSAL)
- event.create: "Create event" (GIVEN, spec 7.3 labels)
- event.list.empty: "No events yet. Create one." (GIVEN, REQ-E072)
- event.list.loading: "Loading events..." (PROPOSAL)
- event.list.error.title: "The events could not be loaded." (PROPOSAL)
- event.row.seats: "{N} of {M} seats taken" (PROPOSAL; spec 7.3 proposal list)
- event.row.full: "Full" (PROPOSAL; spec 7.3)
- event.row.past: "Past" (PROPOSAL; spec 7.3)
- event.notice.deleted: "Event "{name}" was deleted." (PROPOSAL; spec 7.3)

### 5.2 Create event page (E-02)
- event.new.title: "Create event" (GIVEN, the create label)
- event.field.name: "Name" (GIVEN, REQ-E041)
- event.field.time: "Date and time" (GIVEN, REQ-E041)
- event.field.max: "Maximum users" (GIVEN, REQ-E041)
- event.field.name.hint: "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed." (PROPOSAL; the rooms hint with "event")
- event.field.time.hint: "In your time zone, {zone}." (PROPOSAL; recommendation Q7; spec 7.3 leaves whether it is shown to this gate, open item 3)
- event.field.max.hint: "2 to 50 people, including you." (PROPOSAL; spec 7.3)
- event.error.name.empty: "Enter an event name." (PROPOSAL; spec 7.3)
- event.error.name.long: "Use 50 characters or fewer. This name has {count}." (REUSED wording of rooms, with "event"; PROPOSAL)
- event.error.name.chars: "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :." (REUSED wording of rooms, with "event"; PROPOSAL)
- event.error.time.missing: "Enter a date and time." (PROPOSAL; spec 7.3)
- event.error.time.past: "Choose a time in the future." (PROPOSAL; spec 7.3)
- event.error.max.range: "Enter a number from 2 to 50." (PROPOSAL; spec 7.3)
- event.error.max.below: "Set the maximum to {count} or more. {count} people are in this event." (PROPOSAL; spec 7.3)
- event.create.submit: "Create event" (GIVEN)
- event.create.submitting: "Creating event..." (PROPOSAL, the rooms -ing pattern)
- event.create.failed: "The event was not created. Try again." (PROPOSAL; spec 7.3)
- common.cancel: "Cancel" (REUSED)

### 5.3 Event page (E-03, E-04, E-05, E-06)
- event.back: "Back to {room name}" (PROPOSAL)
- event.meta.joined: "Joined" (PROPOSAL; badge on the page; open item 4)
- event.meta.creator: "Creator" (GIVEN, REQ-E067 label)
- event.section.seat: "Your seat" (PROPOSAL; open item 5)
- event.section.manage: "Manage event" (PROPOSAL; open item 5)
- event.section.participants: "Participants" (PROPOSAL)
- event.participant.creator: "Creator" (GIVEN)
- event.participant.you: "You" (GIVEN)
- event.participant.remove: "Remove" (GIVEN label; the screen-reader name is added: "Remove {name} {surname}", PROPOSAL, as rooms)
- event.join: "Join event" (GIVEN)
- event.leave: "Leave event" (GIVEN)
- event.edit: "Edit event" (GIVEN)
- event.delete: "Delete event" (GIVEN)
- event.join.busy: "Joining..." (PROPOSAL)
- event.leave.busy: "Leaving..." (PROPOSAL)
- event.remove.busy: "Removing..." (PROPOSAL)
- event.delete.busy: "Deleting..." (PROPOSAL)
- event.reason.full: "This event is full." (GIVEN, REQ-E018)
- event.reason.joinPassed: "This event has passed. You can no longer join it." (PROPOSAL; spec 7.3)
- event.reason.leavePassed: "This event has passed. You can no longer leave it." (PROPOSAL; spec 7.3)
- event.reason.removePassed: "This event has passed. Participants can no longer be removed." (PROPOSAL; spec 7.3, shown once above the list)
- event.notice.created: "Event created." (PROPOSAL)
- event.notice.saved: "Event saved." (PROPOSAL)
- event.notice.joined: "You joined "{name}"." (PROPOSAL; not shown when joined is false)
- event.notice.left: "You left "{name}"." (PROPOSAL)
- event.notice.removed: "{name} {surname} was removed from the event." (PROPOSAL)
- event.notice.memberGone: "This person is no longer in the event." (PROPOSAL)
- event.notice.notParticipant: "You are no longer in this event." (PROPOSAL; Q9)
- event.alert.removedJoin.title: "You cannot join this event again." (PROPOSAL; spec 7.3)
- event.alert.removedJoin.text: "The event creator removed you from it. You can still see the event and its participants." (PROPOSAL; spec 7.3; see open item 1 for the cause)
- event.error.notCreator: "Only the creator of this event can do this." (PROPOSAL; Q9, the rooms wording with "event")
- event.error.creatorCannotLeave: "The creator cannot leave this event. Delete the event instead." (PROPOSAL; not reachable from the UI)
- event.error.cannotRemoveCreator: "The creator cannot be removed from the event." (PROPOSAL; not reachable from the UI)
- event.error.change: "The change was not saved. Nothing changed. Try again." (REUSED, rooms REQ-R056 wording)

### 5.4 Edit event dialog (E-07)
- event.edit.title: "Edit event" (GIVEN)
- event.edit.submit: "Save event" (GIVEN)
- event.edit.saving: "Saving..." (PROPOSAL)
- The fields and their hints and errors are those of 5.2 (GIVEN labels, OQ-E58).

### 5.5 Confirmations (E-08)
- confirm.leave.title: `Leave "{event name}"?` (GIVEN, OQ-E59)
- confirm.leave.body: "You will no longer take part in this event. You can join it again while it has a free seat and its time has not passed." (GIVEN, OQ-E59)
- confirm.leave.submit: "Leave event" (GIVEN)
- confirm.remove.title: "Remove participant" (GIVEN, OQ-E59)
- confirm.remove.body: "{name} {surname} will no longer take part in this event. They cannot join it again." (GIVEN, OQ-E59)
- confirm.remove.submit: "Remove participant" (GIVEN, OQ-E59)
- confirm.delete.title: `Delete "{event name}"?` (GIVEN, OQ-E59)
- confirm.delete.body: "Every member will stop seeing this event, and everyone who joined it will leave it." (GIVEN, OQ-E59)
- confirm.delete.submit: "Delete event" (GIVEN)
- confirm.busy: "Working..." (REUSED, rooms confirm.busy)
- confirm.cancel: "Cancel" (REUSED)

### 5.6 Event not available (E-09)
- event.unavailable.title: "This event is not available." (PROPOSAL; spec 7.3)
- event.unavailable.body: "It may have been deleted, or you may no longer be in this room." (PROPOSAL; spec 7.3)
- event.unavailable.action: "Back to the room" (PROPOSAL; spec 7.3)
- room not available: "This room is not available." (GIVEN, OQ-E72; rooms page)

### 5.7 Generic (all screens)
- common.error.network: "We could not reach the server. Check your connection, then try again." (REUSED, rooms 5.11)
- common.error.server: "Something went wrong on our side. Try again." (REUSED)
- common.error.origin: "This request was blocked. Reload the page and try again." (REUSED)
- common.error.session: "Your session has ended. Log in again." (REUSED, auth)
- common.retry: "Try again" (REUSED)

## 6. S2 style check (2026-12-03)
What was checked:
- Token copy: docs/design/events/tokens.css was copied from docs/design/rooms/tokens.css. The first 446 lines (the whole rooms file, CRLF) are byte-identical (cmp). Diff: 0 lines removed or changed, 51 lines added (the events-only block of section 4a). Check script (outside the repo): custom property names and values compared for light (51) and dark (30) schemes: 0 differences; set of declaration names identical in both files (no events-only custom property).
- Contrast (computed from the token values; AA: 4.5:1 text, 3:1 UI boundary and icons). All pairs used by the events components pass in both schemes:
  Light: text on surface 15.65:1; muted on surface 7.55:1; muted on page 6.97:1; text on row hover 13.92:1; muted on row hover 6.71:1; link on surface 6.09:1; control border on surface 4.61:1; control border on page 4.26:1; focus on surface 10.04:1; focus over row hover 8.93:1; Join (primary) text 6.09:1, hover 7.90:1, active 10.59:1; Delete (danger) text 6.57:1, hover 9.07:1, active 11.82:1; field error text 6.57:1; alert body text 13.69:1; alert icon 6.57:1; status text 7.66:1; notice text 14.02:1; notice icon 6.86:1; creator badge border 6.09:1.
  Dark: text on surface 13.93:1; muted on surface 8.27:1; muted on page 9.17:1; text on row hover 12.31:1; muted on row hover 7.31:1; link 8.71:1; control border 5.42:1 (surface), 6.01:1 (page); focus 10.52:1; Join text 7.91:1, hover 10.02:1, active 6.33:1; Delete text 9.23:1, hover 10.72:1, active 7.71:1; field error 8.03:1; alert body 12.85:1; alert icon 9.23:1; status text 9.11:1; notice text 12.19:1; notice icon 7.98:1; creator badge border 6.88:1.
  Disabled text (exempt) 4.79:1 light, 5.03:1 dark; the reason text uses the muted colour, not the disabled colour.
- Render: components.html rendered in headless Chrome at 1280 px wide (full page, thumbnail check): sections in order, no overflow visible at thumbnail scale (not inspected at full size). The 360 px render was made but not inspected at full size. The 360 px check is for S3, with the screens.
- Light scheme by eye: not checked at full size yet (same limit as the rooms U3 record).

Limits: the check is by computed values and one render. No screen reader or keyboard test has been run; that comes with the screens (S3) and the frontend.

Changes to tokens in this step: none (the events-only classes are the only addition).

## 7. Check of the approved recommendations against the spec
The recommendations (events-ui-recommendations.md) were approved "except as the spec now says". Compared with the spec text (round 8):
- Q1 row layout, Full and Past words, no creator, no joined marker: matches REQ-E040.
- Q2 events section placement and primary: matches spec 7.1 and REQ-E069; the demotion of the invitation link is in spec 7.1 (plan item 13).
- Q3 rules A and B: matches REQ-E068 and AC-E035 exactly (including Edit and Delete not hidden after the time, and Join enabled for a removed participant).
- Q4 removed participant copy: matches spec 7.3; but the cause of the 404 is not known to the client (open item 1).
- Q5 notices: matches REQ-E071 and spec 7.3.
- Q6 not-available page: matches spec 7.1 and 7.3. The create-route non-member keeps the rooms page (OQ-E72).
- Q7 date and time, hint, checks before submit: matches REQ-E010, REQ-E014, REQ-E075; the hint is for this gate (plan item 23).
- Q8 participant order: matches REQ-E067 (OQ-E71).
- Q9 copy: matches spec 7.3, with the additions named in section 5.
- Q10 look: matches spec section 9 and plan item 25.
- Q11 OQ-E1: no screen depends on it. OQ-E1 stays open.
- Q12 tokens: done as a copy with a diff check (section 6).
No difference that needs a new decision, except open items 1 and 2 below.

## 8. Open items for the user (decisions and copy)
1. Join 404 cause (flow and copy change; PROPOSAL). REQ-E021 gives 404 to a removed participant's join. The same 404 is also given for a deleted event (REQ-E064) and for a user who is no longer in the room (REQ-E016). The client cannot tell these apart, so the copy "The event creator removed you from it" can be wrong (for example when the room was left or removed). Proposal: on a 404 from Join, the client re-reads the event page. If the re-read is 404, show E-09 "This event is not available." If the re-read loads, show the alert "You cannot join this event again." (the removed-participant copy). The Join control stays enabled (OQ-E54). This needs the user's approval; the spec text of 7.3 may need a note.
2. Whole-row link (D-E6). Approve the whole row as the click target (as rooms D-9), or name only the event name as the link.
3. Time zone hint "In your time zone, CET." under Date and time (recommendation Q7; plan item 23 leaves it to this gate). Show or hide.
4. "Joined" badge on the event page meta line (recommendation Q1 says the event page shows the joined marker; not a spec item). Show or hide.
5. New section headings "Your seat", "Manage event" and "Participants" (PROPOSAL copy). Approve or rename.
6. Busy labels: inline buttons use the -ing form ("Joining...", "Leaving...", "Removing...", "Deleting..."); confirmations keep "Working..." (rooms). Approve or change.
7. Create form default values: no default is given by the spec for Maximum users or the time. The composed specimen in section 8 shows 2 only as an example. Proposal: no default, empty fields (REQ-E007).
8. Name hint wording (5.2) is the rooms hint with "event". Approve.
9. Dark scheme of the native date picker: the input sets color-scheme so the browser draws its picker in the same scheme. Check it in the browser at S3 (the light scheme is not checked at full size yet).

## 9. Responses and feedback
- Responses (ui-ux-designer): none yet.
- Feedback for ui-ux-designer (mobile-designer writes): none yet.

## 10. S3 screens and checks (2026-12-03)
Status: screens built and checked by the designer; they await the user's approval (gate 2). Nothing in this section is approved. The status line above is "approved-style" (style and copy, section 6 and section 5), not "approved-final".

Files (all under docs/design/events/): index.html (gallery, status badges, links to every state); screens/01-room-page-events.html (8 states); screens/02-create-event.html (11); screens/03-event-page.html (21, including E-06 removed participant and E-09 not found); screens/04-edit-event-dialog.html (9, plus the 404 note); screens/05-confirmations.html (leave, remove, delete: default, busy, error); screens/06-messages.html (every refusal and notice, with where it shows). Also changed: components.html, one text value (the "58 characters" sample name was 53 characters; it is now a real 58-character name, "Board game night with the whole street and their five dogs"). tokens.css is unchanged: its first 446 lines are identical to docs/design/rooms/tokens.css (cmp, this step). docs/design/rooms/ and docs/spec/ are not changed.

### 10.1 Decisions made in S3 (for the user to confirm at gate 2)
- D-E10 The creator's event page has no primary button: Edit event is secondary, Delete event is danger (asks first). The room page's primary is Create event (D-E3).
- D-E11 The join-404 flow (open item 1) is built as approved: a removed participant's Join (enabled, OQ-E54) returns 404; the client re-reads the event page. Branch a (re-read loads): alert "You cannot join this event again." with its body above Join (03 state 16). Branch b (re-read 404): the not-available page (03 state 17, the same page as state 21). Note for the user: after branch a, Join stays enabled as the spec requires, so the alert and an enabled button appear together; a second press repeats the flow.
- D-E12 The leave refusal after a removal ("You are no longer in this event.", copy 5.3, Q9) is an alert, because the action was refused; the page then reloads (03 state 8). Copy 5.3 files it as a notice; the wording is the same.
- D-E13 Open items shown as proposed (not part of the approval sentence the orchestrator read; the user confirms at gate 2): 2 whole-row click target (shown); 3 time zone hint "In your time zone, CET." (shown); 4 "Joined" badge on the meta line (shown); 5 section headings "Your seat", "Manage event", "Participants" (shown); 6 busy labels "Joining...", "Leaving...", "Removing...", "Deleting..." on buttons and "Working..." in the dialogs (shown); 7 no default values on the create form (shown, empty); 8 name hint (shown); 9 date picker in dark scheme: the input sets color-scheme, the native picker is not opened in headless; the field and its calendar icon are legible in dark (checked at 1280).
- D-E14 Dialog busy label stays "Working..." (REUSED); the inline buttons use the -ing form.

### 10.2 New copy in S3 (not in section 5; needs the user's approval)
- NEW event.load.loading: "Loading event..." (03 state 18; 06 section F).
- NEW event.load.error.title: "The event could not be loaded." (03 states 19 and 20; 06 section F; the same pattern as the rooms title).
All other text in the screens is a section 5 key (approved as written) or a REUSED rooms or auth text. The copy keys are shown under each sample in screen 06.

### 10.3 Checks (2026-12-03)
Method: headless Chrome (Windows). 1280 px: the screen file in a 1280 px window, full height cut into 1800 px slices, and the slices listed below were read. 360 px: the screen file in a 360 px iframe in a 1800 px slice window, and the slices listed below were read. A first attempt at a 360 px window was rejected: Chrome laid out the page wider than 360 px (minimum window width), so the iframe method is the one used. Default colour scheme: dark. Light scheme: checked on screen 03 at 1280 px and 360 px (blink-settings preferredColorScheme=1); the other screens are not checked in light.
Found and fixed in the checks: (a) long route titles ("/rooms/{id}/events/{eventId}") did not wrap at 360 px and pushed the header text out of view; fixed with one specimen-page rule in each screen file (overflow-wrap, grid column minmax(0,1fr)); no token changed. (b) The gallery captured blank at first; removing loading="lazy" was kept (harmless) but did not fix it, see index.html below. (c) The components.html 58-character sample (see above).

Per screen, what was read:
- 01 room page with events. 1280: a whole-page overview (states 1 to 5, reduced) and slices 3 and 4 (states 5 to 8). 360: the 360 px iframe check (state 1 to 3), and slices 1 to 5 (states 2 to 8) read after the fix. Result: events section first; Create event the only primary; the creator's invitation link secondary; Full and Past shown as text; loading, error and notice states fit.
- 02 create event. 1280: slices 0 and 3 (states 1, 2, 7, 8). 360: slices 0 to 6 (all 11 states); slices 1 to 6 were read before the specimen rule, which does not change this page (its title already wraps); slice 0 was re-read after it. Result: errors show icon and text; the 58-character count is correct; the busy state disables fields and the submit; no clipping.
- 03 event page. 1280: slices 0, 4, 8 (states 1 to 2, 8 to 9, 16 to 17). 360: slices 0 to 12 after the fix (all 21 states). Result: rule A and rule B as drawn (Join and Leave aria-disabled with the reason as text; Remove aria-disabled once above the list on a past event); notices fit; branch a and branch b render; loading, error and not-found render. Light scheme: 1280 slice (states 4 to 6) and 360 slice (states 7 to 8) read.
- 04 edit dialog. 1280: slices 1 and 3 (states 3 to 5, 8 to 10). 360: slices 0 to 4 (all 9 states). Result: dialog stacks on narrow width; saving disables fields and Cancel; the 403 alert fits.
- 05 confirmations. 1280: slices 0 and 2 (leave default and busy; remove error, delete default). 360: slices 0 to 3 (all 9 dialog states); slice 4 holds only the end of the page. Result: the confirm verb is the button; danger style for remove and delete; the error alert is inside the dialog.
- 06 messages. 1280: slices 0 and 1 (all 7 groups). 360: slices 0 to 4 (all groups). Result: every refusal and notice has its sample and where it shows; one known specimen issue: in the narrow "Time in the past" sample cell at 1280, the native date text is cut at the right edge (the sample cell is narrow; a full-width field shows it whole).
- index.html (gallery). Checked: the page styling and text render (with the iframes removed); the first card's iframes render (read). Each other card's iframes, rendered alone, gave a non-blank capture (sized, not read). The full gallery with all twelve iframes in one headless capture came out blank, also with a longer virtual-time budget and with site isolation off. The blank is a headless capture limit found by testing, not a page fault: the iframes load, and the rest of the page is fine. Open index.html in a browser to confirm the full gallery; this is not verified in a browser here.

### 10.4 Limits
- No screen reader, keyboard-only or touch test has been run; focus order and aria are written into the markup (aria-disabled with aria-describedby, role alert and role status, aria-busy), to be checked with the frontend.
- The native date-time picker is the browser's own; it is not drawn by the design.
- Light scheme: checked on screen 03 only (see above).
- Nothing is approved. The S3 screens are for the user's review (gate 2).
