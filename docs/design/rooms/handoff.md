# Handoff: rooms
Status: style-chosen (auth style A reused for rooms. U1 approved by the user on 2026-11-30. U2 built: tokens, components, screens 01 to 07, index. Look and copy are NOT approved yet: they wait for the user's answer at the U2 gate.)

Spec: docs/spec/rooms.md (READY; OQ-R1 the only open item, left open by the user). Plan: .orchestrator/plan-rooms.md, phase U. Decisions: .orchestrator/state.md (checkpoint 2, 2026-11-29; "approve and proceed", 2026-11-30).
Section 1 to 7 below are U1 (inventory and copy list). The U2 build is recorded in the decisions D-4 to D-6 and the files are listed in D-5. Copy in section 5 is DRAFT until the user approves it at the U2 gate.

Notation used below:
- RM-nn = a screen or dialog in section 3 (rooms IDs; they do not clash with the auth screens S1 to S13).
- R1 to R11 = the routes of spec section 7.1. Error codes are those of spec section 7.2.
- "->" = next screen. "REQ-R..." = spec requirement.
- GIVEN = wording written in the spec or the auth design; not a draft; do not change without a spec change.
- REUSED = wording from the approved auth design (docs/design/auth/handoff.md, copy table); not a draft.
- DRAFT = wording written in this step. Needs the user's approval (section 5 and section 7).

## Decisions

### D-1 (2026-11-29) Inputs of U1
- Spec sections read: 3, 4, 5, 7.1 to 7.4, 8 to 12 (rooms.md, READY). Plan U1. Checkpoint 2 answers from state.md.
- Accepted at checkpoint 2 and binding on U1: Q-U1 auth style A (Plain) is the look to reuse; Q-U2 reuse the auth look; Q-U3 the session-ended notice is the auth text "Your session has ended. Log in again."; Q-U4 confirmations are modal dialogs; Q-U5 phone-specific patterns are covered in U3, not here; Q-U6 the join-page rate-limit text is the auth text "Too many attempts. Try again later."; Q-U7 "This room is full." appears on the join page only, and the room-limit text appears on the create form and on the join page; Q-U8 review widths 360 px and 1280 px (U3).
- Routes (Q-F2, spec section 7.4): rooms list `/rooms`; create form `/rooms/new`; room page `/rooms/{id}`; join page `/` (the root path, token in the fragment; ACCEPT-F1). Landing page after a normal login is unchanged.

### D-2 (2026-11-29) Scope of U1
- This file is the only output. No screen, no tokens.css, no components.html, no index.html yet. These come in U2 after the user approves this inventory and the copy.
- Mobile-specific patterns (bottom bars, sheets, thumb zones, gestures) are left to U3 (Q-U5). Nothing in U1 depends on a device.

### D-3 (2026-11-29) Status of this file
- Status: draft. The user approves U1 in the reply to this step. Until then no design step after U1 starts.

### D-4 (2026-11-30) U1 approved by the user
- The user said "approve and proceed" on 2026-11-30. U1 (flows, screen and state inventory, section 5 copy list) is approved as the basis of U2. This is approval of the inventory only: the style and the copy are not approved (see D-6 and the U2 gate).
- Recorded in .orchestrator/state.md the same day. The U1 answers to section 7 that the user did not change are the recommendations. They are applied in U2 and listed in D-6 so the user can confirm or change each one.

### D-5 (2026-11-30) U2 build: what was made (for review, not approved)
- Look: auth style A (Plain), reused as approved for the auth module (Q-U1, Q-U2, Q-U3). Values copied from docs/design/auth/tokens.css. Rooms-only additions are marked "rooms" in tokens.css: --color-danger-hover, --color-danger-active, --color-pressed, --color-readonly-bg, --color-border-strong, --color-scrim, --measure-form, --measure-page, --measure-dialog. No new font, radius, shadow or type size.
- Modal dialogs for every confirmation and for rename and the invitation link (Q-U4).
- Phone-width patterns (bottom bars, sheets, thumb zones) are NOT in U2. They are the U3 review (Q-U5). U2 only makes the layout fluid, with 44 px targets and wrapping navigation.
- Widths: every screen was checked at 360 px and 1280 px (Q-U8). The check was made in headless Chrome with a 360 px frame, light and dark (OS setting). The formal review is U3.
- Files written (docs/design/rooms/ only): tokens.css; components.html (every component in every state); screens/01-rooms-list.html (4 states), 02-create-room.html (8), 03-room-creator.html (8), 04-room-member.html (4), 05-join.html (7), 06-unavailable-and-login.html (3), 07-dialogs.html (12 dialogs and states); index.html (gallery, device frames at 360 px and 1280 px, status badges); handoff.md.
- Each screen links only tokens.css. No script in a screen. index.html has a small script that scales the 1280 px frames for the gallery only.
- Dates in the mockup: "Expires on 7 December 2026, 14:30 CET" (example). Format is question U2-4.
- Contrast: every text and control pair used in tokens.css was measured. Text pairs are 4.5:1 or more; control boundaries are 3:1 or more; the new pairs are: danger hover 9.07 (light) and 10.72 (dark); danger active 11.82 and 7.71; read-only box border 4.37 (light) and 5.79 (dark); input hover border 7.55 and 8.27; creator badge text 6.09 (light) and 6.88 (dark).

### D-6 (2026-11-30) U1 recommendations applied in U2 (confirm or change at the U2 gate)
| Q (U1 section 7) | Applied | Where |
|---|---|---|
| Q2 Rename | dialog on the room page (RM-05) | screen 07 |
| Q3 Notices after an action | one short success or info notice above the content | screens 03, 04 |
| Q4 Login from invitation | "Log in to open this invitation." added to the login screen | screen 05, state 7 |
| Q5 Member who opens own room's link | no message | screen 04 (no notice in state 1) |
| Q6 Successful join | "You joined "Book club"." on the room page | screen 04, state 2 |
| Q7 Room not available | separate result page (RM-10) with the wording of section 5.10 | screen 06, state 2 |
| Q8 Invitation link dialog | link always in a read-only text box next to Copy link; the note appears when there is no clipboard | screen 07, dialogs lk1 to lk3 |
| Q9 Revoke wording | "Turn off link" | screens 03, 07 |
| Q10 Delete wording | no "This cannot be undone." sentence | screen 07, C3 |
| Q11 Dates | "Expires on 7 December 2026, 14:30 CET" (local time with the zone shown) | all screens; question U2-4 |
| Q12 After session ends | normal landing page (not applied to a link; see screen 06, state 3) | screen 06 |
| Q13 Rate limit | one action "Go to your rooms", no retry, no countdown | screen 05, state 5 |
| Q14 Admin | Rooms entry shown; admin sees own rooms | components (header) |

- Q1 (flows) and Q15 (copy as a whole) are for the user at the U2 gate.

## 1. Users and what they need from the UI
- Signed-in user (member of 0 to 20 rooms): finds a room, opens it, creates a room, joins by link, leaves a room.
- Creator (a signed-in user who made the room): everything a member does, plus rename, remove member, delete room, create and turn off invitation links.
- Visitor (not signed in) who opens an invitation link: must log in or register first. The room name and whether the link is valid are not shown before login (REQ-R008).
- Admin (auth account): no room powers. Sees the rooms entry in the header and only the rooms it is a member of (REQ-R054). Question 14.

## 2. Flows

### F1 Create a room (signed-in user)
1. RM-01 Rooms list -> "Create room" -> RM-02 Create room form (route `/rooms/new`).
2. RM-02: type the name. The form runs all name checks before submit (REQ-R020, ANSWER-R77). Submit "Create room" (R1). The button is disabled while the request is pending (REQ-R064).
3. 201 -> RM-03 room page (creator), route `/rooms/{id}` (REQ-R059). The page shows "Only you are in this room. Share the link to invite people." and the link area shows "No invitation link. Create one." (REQ-R062). No link dialog opens here; the link is created on purpose (F2).
4. Failures on RM-02: 400 validation_failed -> field error, no room created (REQ-R020, REQ-R048). 409 room_limit_reached -> form alert with the limit text, no room created (REQ-R026). 401 -> RM-12 session ended. 403 origin_forbidden, 5xx, network -> generic alert, typed name kept.

### F2 Create an invitation link (creator)
1. RM-03 (no active link) -> "Create invitation link" (R8, 201) -> RM-06 invitation link dialog opens over RM-03 (REQ-R055, REQ-R059).
2. RM-03 (active link) -> "Create new link" -> C5 confirmation (says the current link will stop working, REQ-R060) -> R8 (201) -> RM-06 shows the new link. The old link is revoked (REQ-R015).
3. RM-06 closes with its close control or Escape. The link is not shown again, not after a reload either (REQ-R055). RM-03 then shows "Active. Expires on {date}." and no link.
4. A creator who needs the link again creates a new link (step 2). The current link is revoked by that step.

### F3 Join by invitation link (visitor, not signed in)
1. The visitor opens `<base address>#<token>`. The page is the root path `/` with the token in the fragment (REQ-R050).
2. Not signed in -> RM-13 login screen (with the invitation context line, question 4). No room name, no validity hint, no room name in the page title (REQ-R008).
3. The visitor logs in, or chooses "Create an account" (the link and fragment are kept, REQ-R008 and ANSWER-R78). After success the browser goes back to `/` with the token.
4. RM-08 join page: "Checking the invitation link..." (R10). Valid link -> "Joining the room..." (R11, at once, no button; REQ-R017) -> RM-04 room page of the joined room (REQ-R018), with a join notice (question 6).
5. Failures are shown on RM-08 (section 3), and RM-09 "link not valid" for every dead, expired, revoked, replaced, refused or malformed link (REQ-R032, REQ-R076). The visitor is never told which of these it was.

### F4 Join by invitation link (signed-in user)
- Same as F3 steps 4 and 5, without the login step.

### F5 A member opens a link to a room they are in
- R10 (isMember true) and R11 (joined false) -> RM-04 room page, no change to membership (REQ-R016). No message (question 5).

### F6 Leave a room (member who is not the creator)
1. RM-04 "Leave room" -> C1 confirmation (REQ-R060).
2. "Leave room" in C1 -> R6 (204) -> RM-01 rooms list (REQ-R059). The room is gone from the list.
3. Failures in C1: error state inside the dialog, nothing changed (REQ-R056). 404 not_found (the membership has ended, or the room is gone) -> RM-10 room not available (proposed, question 7).
4. The creator never sees "Leave room" (REQ-R073). If the creator's request is refused (409 creator_cannot_leave), it is shown as the generic error text (section 5, common.error.creatorCannotLeave).

### F7 Creator manages the room (RM-03 only)
1. Rename: "Rename room" -> RM-05 rename dialog (same name checks as F1, REQ-R029, ANSWER-R81) -> "Save name" (R4, 200) -> RM-03 with the new name.
2. Remove a member: the member row "Remove" -> C2 confirmation (REQ-R060) -> R7 (204) -> RM-03 (REQ-R059). The removed member loses access at once (REQ-R052). A removed member who opens the same old link is refused (REQ-R031, RM-09). If the target is no longer an active member (404 not_found), RM-03 refreshes and shows a notice (section 5, room.notice.memberGone).
3. Turn off the link: "Turn off link" -> C4 confirmation -> R9 (204) -> RM-03 shows "No invitation link. Create one." (REQ-R013, REQ-R059). The turn-off action is shown only while a link is active.
4. Delete the room: "Delete room" -> C3 confirmation -> R5 (204) -> RM-01 rooms list (REQ-R051, REQ-R059). The room is hidden for everyone.
5. Each of these actions that fails: error inside its dialog or as a notice, nothing changed (REQ-R056).

### F8 Session ended (any signed-in screen)
1. Any route returns 401 unauthenticated (REQ-R048).
2. -> RM-12 login screen with the notice "Your session has ended. Log in again." (REUSED, Q-U3). No data from the old session is shown. The action that failed is not retried. Where the user goes after the next login: question 12.

### F9 Room not available
1. A room route answers 404 not_found: the room does not exist, is deleted, or the user is not a member (the same answer for all three, REQ-R048, round 2 item 14).
2. -> RM-10 room not available. The text does not say which case it was.

### F10 Open the rooms list
1. Header "Rooms" (RM-11) -> RM-01 (any signed-in user, admin included; question 14). The entry is hidden for visitors.

## 3. Screen and state inventory

Every state is listed so that U2 can build it. "Default" is the first state of each screen.

### RM-01 Rooms list (`/rooms`) (REQ-R009, REQ-R061, REQ-R062)
| State | What the user sees | Source |
|---|---|---|
| Default | Title "Your rooms", primary "Create room", one row per room: name (link to the room), role label, member count. Sorted by name, then created_at, then room ID. | REQ-R061 |
| Loading | Placeholder rows, "Loading your rooms..." (DRAFT) | REQ-R061 |
| Empty | No rows; the empty text in place of the list. Primary "Create room" stays. | REQ-R062 |
| Error (5xx, network) | Alert "Your rooms could not be loaded." with "Try again" (DRAFT) | REQ-R056 |
| Session ended | RM-12 | F8 |
| Two rooms with the same name | Both rows shown, order by room ID (REQ-R024) | REQ-R061 |

### RM-02 Create room form (`/rooms/new`) (REQ-R020 to REQ-R023, REQ-R075, REQ-R063, REQ-R064)
| State | What the user sees | Source |
|---|---|---|
| Default | Heading "Create a room", field "Room name" with the hint, "Create room" (primary), "Cancel" (back to RM-01). | REQ-R063 |
| Client error: empty after trimming | Field error text under the field, field marked (not by colour alone) | REQ-R020, REQ-R022 |
| Client error: longer than 50 characters | Field error text with the count | REQ-R020 |
| Client error: characters outside REQ-R023 | Field error text that lists the allowed characters | REQ-R023 |
| Server 400 validation_failed | Field error on the name field; the typed name is kept | REQ-R048 |
| Server 409 room_limit_reached | Form alert with the limit text (GIVEN) and a hint to leave a room | REQ-R026, Q-U7 |
| Submitting | Button disabled, "Creating room..."; fields read-only | REQ-R064 |
| Network or 5xx or 403 origin_forbidden | Alert with the generic text and "Try again"; typed name kept | REQ-R056 |
| Session ended | RM-12 | F8 |

### RM-03 Room page, creator (`/rooms/{id}`) (REQ-R010, REQ-R055, REQ-R059, REQ-R062, REQ-R073)
Shows: room name (heading), role label "Creator", members section, invitation section, creator actions. No leave action (REQ-R073).

| State | What the user sees | Source |
|---|---|---|
| Default, link active | Invitation section: "Active. Expires on {date}." Actions: "Create new link", "Turn off link". Member list with the creator labelled. Actions: "Rename room", "Delete room". | REQ-R055, REQ-R013, REQ-R014 |
| Default, no link | Invitation section: "No invitation link. Create one." and "Create invitation link". | REQ-R055 |
| Only the creator | Member list has one entry (the creator, "You"). Text "Only you are in this room. Share the link to invite people." | REQ-R062 |
| Several members | Member list, one row per active member: login, name, surname; "Remove" on each member row, never on the creator row. Up to 50 rows. | REQ-R010, REQ-R025 |
| Loading | Placeholder sections, "Loading room..." | REQ-R044 |
| Error | Alert "This room could not be loaded." with "Try again" | REQ-R056 |
| Notice after an action | One line above the content, for example "Room renamed." (question 3) | REQ-R059 |
| Action failed | Alert "The change was not saved. Nothing changed. Try again." (REQ-R056) | REQ-R056 |
| Not available | RM-10 | F9 |
| Session ended | RM-12 | F8 |

The link itself is never shown on this page (REQ-R055). After a reload the page shows only the status and expiry.

### RM-04 Room page, member (`/rooms/{id}`) (REQ-R010, REQ-R027, REQ-R059)
Shows: room name, role label "Member", member list, "Leave room". No invitation section at all: the member response has no invitation field (REQ-R055, ACCEPT-F6).

| State | What the user sees | Source |
|---|---|---|
| Default | Member list (the creator labelled "Creator", the user labelled "You"); "Leave room" | REQ-R010, REQ-R027 |
| Joined just now | Default plus one notice "You joined "{room}"." (question 6) | REQ-R018 |
| Loading, error, action failed, not available, session ended | As RM-03 | as RM-03 |

### RM-05 Rename dialog (on RM-03) (REQ-R029, REQ-R020 to REQ-R023, REQ-R075, ANSWER-R81)
| State | What the user sees |
|---|---|
| Default | Title "Rename room", field "Room name" pre-filled, "Save name" (primary), "Cancel" |
| Client error | The same field errors as RM-02 |
| Server 400 | Field error, dialog stays open |
| Submitting | "Saving...", button disabled |
| Network or 5xx | Error inside the dialog, typed name kept, dialog stays open |
| Success | Dialog closes, RM-03 shows the new name and a notice (question 3) |

### RM-06 Invitation link dialog (on RM-03) (REQ-R055, REQ-R059)
| State | What the user sees | Source |
|---|---|---|
| Default (clipboard available) | Title, body with the expiry date, the warning that the link is not shown again, the link in a read-only text box, "Copy link" (primary), "Close" | REQ-R055 |
| Copied | Status text "Link copied." next to the button (announced to screen readers) | REQ-R055 |
| No clipboard (plain HTTP on a LAN) | The link in a selectable, read-only text box, "Copy link" still shown, note "Select the link and copy it." (GIVEN) | REQ-R055, ACCEPT-F5 |
| Closed by the close control or Escape | Dialog closes. The link is gone from the screen and from the page. RM-03 shows the status only. | REQ-R055 |
| Click outside | Nothing happens. The dialog stays open. | REQ-R055 |
| Page left while open | The dialog ends. The link cannot be shown again. | REQ-R055 |

Question 8 asks whether the text box shows in both cases (the recommendation) or only without a clipboard.

### RM-07 Confirmation dialogs (modal, Q-U4) (REQ-R060)
Five dialogs. Each has a title, a body, a submit button with a verb, and "Cancel". The submit button is styled as destructive for C1 to C3 and C4 (text is the cue, not colour alone). Escape and Cancel close the dialog without any change.

| Dialog | Opens from | Submit | Route on success |
|---|---|---|---|
| C1 Leave room | RM-04 "Leave room" | "Leave room" | R6, then RM-01 |
| C2 Remove member | RM-03 member row "Remove" | "Remove member" | R7, then RM-03 |
| C3 Delete room | RM-03 "Delete room" | "Delete room" | R5, then RM-01 |
| C4 Turn off link | RM-03 "Turn off link" | "Turn off link" | R9, then RM-03 |
| C5 Create new link (a link is active) | RM-03 "Create new link" | "Create new link" | R8, then RM-06 |

States of every dialog: default; busy (submit disabled, label changes to "Working..."); error (message inside the dialog, nothing changed, dialog stays open, REQ-R056); session ended (RM-12).

### RM-08 Join page (`/`, after login, from an invitation link) (REQ-R007, REQ-R008, REQ-R016, REQ-R017, REQ-R018, REQ-R025, REQ-R026, REQ-R034, REQ-R032)
There is no join button (REQ-R017). The page goes straight from checking to joining, or stops with one of the states below.

| State | What the user sees | Source |
|---|---|---|
| Checking | Heading "Checking the invitation link..." with a progress indicator | REQ-R008 |
| Joining | "Joining the room..." (joined true or joined false next; both go to RM-04) | REQ-R017 |
| Valid, new member | RM-04 (joined true), with a notice (question 6) | REQ-R018 |
| Valid, already a member | RM-04 with no message (joined false) | REQ-R016 |
| Room full (409 room_full) | Heading "This room is full." (GIVEN, Q-U7), body with the reason, "Go to your rooms" | REQ-R025 |
| Room limit (409 room_limit_reached) | Heading "You have reached the limit of 20 rooms." (GIVEN, Q-U7), body with the way out, "Go to your rooms" | REQ-R026 |
| Rate limited (429 rate_limited, R10) | Heading "Too many attempts. Try again later." (REUSED, Q-U6), body, "Go to your rooms". No retry button, no countdown. | REQ-R034 |
| Link not valid (404, 400, no token) | RM-09 | REQ-R032, REQ-R076 |
| Network or 5xx | Alert with the network text and "Try again" (retries the check, not the join) | REQ-R056 |
| Session ended (401) | RM-12. The link is kept in the address for the next login (question 12). | F8 |

### RM-09 "link not valid" page (`/`, after login; REQ-R032)
One state, one page for every dead link, every refused link, every malformed or missing token. Same page, same HTTP outcome for all (REQ-R032). It never says why.
- Page title: "link not valid" (GIVEN).
- Heading, body and action: section 5 (invalid.*).

### RM-10 Room not available (`/rooms/{id}`, after 404 not_found) (REQ-R010, REQ-R048; section 7.2)
One state. The text does not say whether the room exists, which is how the 404 works for a non-member (round 2 item 14). Question 7.

### RM-11 Header rooms entry (every signed-in page) (REQ-R044)
| State | What the user sees |
|---|---|
| Default | "Rooms" link in the header navigation, after the app name |
| Hover | Underline or the hover colour from tokens |
| Focus | Visible focus ring (keyboard) |
| Active (current section: `/rooms`, `/rooms/new`, `/rooms/{id}`) | Marked as the current page (text weight and `aria-current`, not colour alone) |
| Visitor (not signed in) | Hidden. The login screen has no room entry. |

### RM-12 Session ended (login screen with notice) (REQ-R048, REQ-R033; auth S12)
- The auth login screen (S1 of the auth design) with the notice "Your session has ended. Log in again." (REUSED, Q-U3). Empty password, login kept if the browser kept it. No data from the old session is shown.

### RM-13 Login screen opened from an invitation link (REQ-R008)
- The auth login screen, unchanged except for the context line "Log in to open this invitation." (DRAFT, question 4). It does not name the room, does not say whether the link is valid, and "Create an account" keeps the link (REQ-R008).

## 4. Shared patterns (for U2 components)
- Error text: says what happened and what to do next. Never by colour alone (icon and text).
- Notices: one line, above the content, in a status region for screen readers. Dismissed by the next action.
- Dialogs: modal, focus moves in on open, Tab stays inside, Escape closes unless busy, focus returns to the trigger on close.
- Busy buttons: disabled while the request is pending (REQ-R064); label changes to the -ing form.
- Dates: "Expires on {date}" (question 11 for format and time zone).
- Keyboard: every action can be used with the keyboard (REQ-R063). Hit areas 44 by 44 px minimum (sets the U2 rule).
- Nothing is shown from the link before the join or check has passed (REQ-R008).

## 5. Copy (text keys)
Each key has one wording. Status tags: GIVEN (spec), REUSED (auth design), DRAFT (this step, needs approval). Change a key's text in U2 only after approval. Placeholders are in braces.

### 5.1 Given texts (do not change)
- common.given.full: "This room is full." (spec 7.3; Q-U7 join page only)
- common.given.limit: "You have reached the limit of 20 rooms." (spec 7.3; Q-U7 create form and join page)
- rooms.given.empty: "You are not in any room yet. Create one." (spec 7.3; REQ-R062; "Create one." links to `/rooms/new`)
- rooms.given.onlyYou: "Only you are in this room. Share the link to invite people." (spec 7.3; REQ-R062)
- rooms.given.noLink: "No invitation link. Create one." (spec 7.3; REQ-R055)
- invalid.given.title: "link not valid" (spec 7.3; page title)
- common.given.copyNote: "Select the link and copy it." (spec 7.3 item 13; ACCEPT-F5)

### 5.2 Reused from the auth design (do not change)
- session.reused.notice: "Your session has ended. Log in again." (auth copy table; Q-U3)
- rate.reused.title: "Too many attempts. Try again later." (auth copy table; Q-U6)
- link.reused.copy: "Copy link" (auth copy table, Q12 of the auth design)
- common.reused.you: "You" (auth status label, used in the member list)

### 5.3 Header and roles
- header.rooms.label: "Rooms" (DRAFT)
- common.role.creator: "Creator" (DRAFT; role label, also the creator label in the member list, REQ-R010)
- common.role.member: "Member" (DRAFT; role label)

### 5.4 Rooms list (RM-01)
- rooms.list.title: "Your rooms" (DRAFT)
- rooms.list.create: "Create room" (DRAFT)
- rooms.list.loading: "Loading your rooms..." (DRAFT)
- rooms.list.error.title: "Your rooms could not be loaded." (DRAFT)
- rooms.list.members.one: "1 member" (DRAFT)
- rooms.list.members.many: "{count} members" (DRAFT)

### 5.5 Create room form (RM-02) and rename dialog (RM-05)
- rooms.create.title: "Create a room" (DRAFT)
- rooms.form.name.label: "Room name" (DRAFT; label of the name field in both forms)
- rooms.form.name.hint: "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed." (DRAFT)
- rooms.form.error.empty: "Enter a room name." (DRAFT; spec 5 REQ-R022)
- rooms.form.error.tooLong: "Use 50 characters or fewer. This name has {count}." (DRAFT; REQ-R020)
- rooms.form.error.chars: "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :." (DRAFT; REQ-R023)
- rooms.form.error.server: "The name was not accepted. Check it and try again." (DRAFT; server 400 without a field match)
- rooms.create.submit: "Create room" (DRAFT)
- rooms.create.submitting: "Creating room..." (DRAFT)
- rooms.create.limitHint: "Leave a room you no longer need, then try again." (DRAFT; RM-02 under the given limit text)
- rooms.form.cancel: "Cancel" (DRAFT; shared with all dialogs)
- rooms.rename.title: "Rename room" (DRAFT)
- rooms.rename.submit: "Save name" (DRAFT)
- rooms.rename.submitting: "Saving..." (DRAFT)

### 5.6 Room page (RM-03, RM-04)
- room.back: "Back to your rooms" (DRAFT)
- room.members.heading: "Members" (DRAFT)
- room.members.remove: "Remove" (DRAFT; the button on each member row, with the name for screen readers: "Remove {name}")
- room.invite.heading: "Invitation link" (DRAFT)
- room.invite.active: "Active. Expires on {date}." (DRAFT; spec 7.3 item 10)
- room.invite.create: "Create invitation link" (DRAFT)
- room.invite.createNew: "Create new link" (DRAFT)
- room.invite.turnOff: "Turn off link" (DRAFT; the spec's "revoke", question 9)
- room.actions.rename: "Rename room" (DRAFT)
- room.actions.delete: "Delete room" (DRAFT)
- room.actions.leave: "Leave room" (DRAFT)
- room.loading: "Loading room..." (DRAFT)
- room.error.title: "This room could not be loaded." (DRAFT)
- room.notice.renamed: "Room renamed." (DRAFT; question 3)
- room.notice.memberRemoved: "{name} was removed from the room." (DRAFT; question 3)
- room.notice.memberGone: "This person is no longer in the room." (DRAFT; the 404 on a removal)
- room.notice.linkTurnedOff: "The invitation link is turned off." (DRAFT; question 3)
- room.notice.joined: "You joined "{room}"." (DRAFT; question 6)

### 5.7 Invitation link dialog (RM-06)
- linkDialog.title: "Invitation link created" (DRAFT)
- linkDialog.body: "Share this link. Anyone who is signed in and opens it can join the room. It expires on {date}." (DRAFT)
- linkDialog.warning: "You cannot see this link again after you close this dialog. To get a new link, create one. The current link then stops working." (DRAFT)
- linkDialog.textbox.label: "Invitation link" (DRAFT; the read-only text box)
- linkDialog.copied: "Link copied." (DRAFT; status text after copy)
- linkDialog.close: "Close" (DRAFT)

### 5.8 Confirmation dialogs (RM-07)
- confirm.leave.title: "Leave "{room}"?" (DRAFT)
- confirm.leave.body: "You will lose access to this room. The creator can invite you again with a new link." (DRAFT)
- confirm.leave.submit: "Leave room" (DRAFT)
- confirm.remove.title: "Remove {name} from the room?" (DRAFT)
- confirm.remove.body: "{name} loses access at once. To join again, they need a link created after this removal." (DRAFT; REQ-R031, REQ-R052)
- confirm.remove.submit: "Remove member" (DRAFT)
- confirm.delete.title: "Delete "{room}"?" (DRAFT)
- confirm.delete.body: "Every member loses access to this room, and its invitation link stops working." (DRAFT; question 10)
- confirm.delete.submit: "Delete room" (DRAFT)
- confirm.turnOff.title: "Turn off this invitation link?" (DRAFT)
- confirm.turnOff.body: "The link stops working at once. Anyone who opens it will see that the link is not valid." (DRAFT)
- confirm.turnOff.submit: "Turn off link" (DRAFT)
- confirm.newLink.title: "Create a new invitation link?" (DRAFT)
- confirm.newLink.body: "The current link will stop working. Share the new link instead." (DRAFT; REQ-R060 requires this meaning)
- confirm.newLink.submit: "Create new link" (DRAFT)
- confirm.busy: "Working..." (DRAFT; label of a submit button while busy)
- confirm.cancel: "Cancel" (DRAFT)

### 5.9 Join page (RM-08) and link not valid (RM-09)
- join.checking: "Checking the invitation link..." (DRAFT)
- join.joining: "Joining the room..." (DRAFT)
- join.login.context: "Log in to open this invitation." (DRAFT; RM-13; question 4)
- join.full.body: "The room already has 50 members. Ask the creator to remove a member, then open the link again." (DRAFT)
- join.limit.body: "Leave a room to make space, then open the link again." (DRAFT)
- join.rate.body: "Wait a few minutes, then open the link again." (DRAFT; no countdown)
- join.action.rooms: "Go to your rooms" (DRAFT; RM-08 and RM-09 action)
- join.network.title: "We could not reach the server." (DRAFT)
- join.network.body: "Check your connection, then try again." (DRAFT)
- join.network.retry: "Try again" (DRAFT)
- invalid.heading: "This link is not valid." (DRAFT)
- invalid.body: "It may have expired or been turned off. Ask the person who sent it for a new link." (DRAFT; must not say why)

### 5.10 Room not available (RM-10)
- notFound.title: "This room is not available." (DRAFT)
- notFound.body: "It may have been deleted, or you may no longer be a member. Check your rooms list." (DRAFT; does not say which)
- notFound.action: "Go to your rooms" (DRAFT)

### 5.11 Generic errors (all screens)
- common.error.network: "We could not reach the server. Check your connection, then try again." (DRAFT)
- common.error.server: "Something went wrong on our side. Try again." (DRAFT)
- common.error.origin: "This request was blocked. Reload the page and try again." (DRAFT; origin_forbidden, should not happen in normal use)
- common.error.notCreator: "Only the creator of this room can do this." (DRAFT; not_creator)
- common.error.creatorCannotLeave: "The creator cannot leave a room. Delete the room instead." (DRAFT; creator_cannot_leave, should not be reachable from the UI)
- common.error.cannotRemoveCreator: "The creator cannot be removed from the room." (DRAFT; cannot_remove_creator, should not be reachable from the UI)
- common.error.multiStep: "The change was not saved. Nothing changed. Try again." (DRAFT; REQ-R056)
- common.error.retry: "Try again" (DRAFT)

## 6. Accessibility and language checks for U2 (no user decision needed)
- All text is English (REQ-R043).
- Every form field has a visible label (REQ-R063). The hint is linked to the field.
- Each error is announced once, next to its field or in the dialog. Focus moves to the first error on submit.
- Dates and counts are read as text, not by colour.
- Contrast: all text and control boundaries at WCAG AA, as the auth design (4.5:1 text, 3:1 UI boundaries). Measured in U2.

## 7. Questions for the user (answer to approve U1)
1. Approve the flows (section 2) and the screen and state inventory (section 3) as written, or list the changes.
2. Rename (RM-05): a dialog on the room page (recommended, no new route is in the spec), or an inline form on the page?
3. After rename, remove member and turn off link, and after leave and delete: show one short notice (for example "Room renamed.") (recommended), or no notice? These notices are not in the spec; they are an addition.
4. Login screen from an invitation link (RM-13): add "Log in to open this invitation." (recommended; reveals nothing about the room or the link), or the plain login screen?
5. A member who opens a link to their own room (REQ-R016): the room page with no message (spec, recommended), or the notice "You are already in this room."?
6. A successful join (REQ-R018): the notice "You joined "{room}"." on the room page (recommended), or no notice?
7. Room not available (RM-10): a separate page (recommended, the spec has no page for it), or the message in the room page's place? Also: is "This room is not available." the right wording, given a non-member must not learn that the room exists?
8. Invitation link dialog (RM-06): always show the link in a read-only text box next to "Copy link" (recommended, so the creator sees what was copied), or show it only when the browser has no clipboard (the literal reading of REQ-R055)?
9. The button "Turn off link" for the spec's "revoke" (recommended), or "Revoke link" as in the spec?
10. Delete room (C3): the body without "This cannot be undone." (recommended: the spec gives no restore rule), or keep that sentence?
11. Dates and times ("Expires on {date}" and the dialog): the browser's local time with the time zone shown (recommended), or UTC?
12. After a session ends (RM-12) and the user logs in again: the normal landing page (recommended; the spec's return rule covers only invitation links), or back to the page the user was on?
13. Rate-limited join (RM-08): one action "Go to your rooms", with no retry and no countdown (recommended, as the auth design)?
14. Admin (REQ-R054): the header "Rooms" entry is shown, and the admin sees the rooms it is a member of (recommended), or the entry is hidden for the admin?
15. Copy: approve the DRAFT keys in section 5 as a whole, or list the keys to change (for example "rooms.form.error.chars").

Next step after your approval: U2 (tokens.css, components.html, screens/01 to 07, index.html) built from the auth style A. Then your approval of the look and copy at GATE 2 of the plan. Then U3.

### U2 gate: what the user approves (not yet answered)
1. Look: the rooms screens in auth style A with the rooms-only tokens listed in D-5. Approve, or name the change.
2. Copy: the DRAFT keys of section 5 as a whole, or the keys to change (Q15).
3. New copy added in U2 (not in section 5 before): "Room settings" (heading of the creator's actions); "Membership" (heading of the leave action); "The room was not created." with the network text (create form, network error); "Log out" (header, as in the auth header). Approve or change each.
4. Date format in "Expires on ...": "7 December 2026, 14:30 CET" (local time with the zone, Q11), or another format.
5. Two rooms with the same name look identical in the list (REQ-R024). The list response has no date or ID to tell them apart. Accept as is (recommended, no spec change), or ask for a spec change.
6. Actions and their styles: one primary per screen (Create invitation link when there is no link; Create room on the list; Go to your rooms on the result pages). Turn off link and Leave room are secondary; Delete room is danger. Approve, or name the change.
7. Error alerts use a secondary "Try again" button, and the screen's primary action stays where it is. Approve, or name the change.

## Feedback for ui-ux-designer
(None yet. mobile-designer writes here in U3 or later.)

## Responses
(None yet.)

## Explorations E-1 room list
Status: exploration-only (not approved). Written by ui-ux-designer on 2026-11-30 at the user's request. Screens 01 to 07, tokens.css, components.html and index.html are unchanged. Nothing here is approved, and the U2 gate still stands.

Files (all link ../../tokens.css; no new tokens):
- explore/room-list/A-tiles.html: rooms as compact tiles in a grid (two per row at 360 px, four per row at 1280 px). Role is a filled pill for Creator and an outlined pill for Member, both with text.
- explore/room-list/B-index.html: an index. Rooms are ruled lines with no box, under letter headings (the first letter after accent folding, so "Éclair club" sits under E). A row of letter chips at 360 px; a sticky letter rail at 1280 px. Role is text with a dot symbol. Most unexpected: the spec's own sort (REQ-R061) becomes the layout.
- explore/room-list/C-split.html: master and detail. At 1280 px the sorted list is on the left and the selected room (role, member count) is in a panel on the right. At 360 px the panel is hidden and the list is the page.

Spec check: all three keep the single REQ-R061 order. A list grouped by role (creator first) was not drawn, because REQ-R061 gives one sorted list.
Copy: DRAFT keys of section 5 and GIVEN rooms.given.empty. NEW copy only in B ("Jump to letter") and C ("Your role", "Open room"). "Log out" is the U2 gate item 3 copy.
Questions for the user to choose a direction:
1. Which direction: A, B or C, or a mix (for example B's letters with A's tiles)?
2. B letter rule: first letter after accent folding, names that start with a digit or symbol under "#" (NEW rule). Approve or change?
3. Role grouping conflicts with REQ-R061 (one sorted order). Keep one order (as drawn), change the spec to group by role, or add a filter (All, Created by me, Joined) that keeps the order?
4. C on a desktop: does a click select the room into the panel (as drawn), or open the room page as on a phone?
5. Two rooms with the same name look alike in A and B (same as U2 gate item 5). Accept, or ask for a spec change?
