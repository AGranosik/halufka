# Rooms: create a room and join through an invitation link
Status: DRAFT_WITH_OPEN_QUESTIONS (the only open question is OQ-R1, which is UNDECIDED BY USER (2026-11-29); not READY)
Sources: user goal, round 0 (verbatim, relayed by the orchestrator): "I want add feature where user can create room and other users can join these rooms via invitation link. user can be in multiple rooms."; rooms round 1, user answers 1 to 41 (relayed by the orchestrator; approved by the user; "answer N" = answer N of round 1); rooms round 2, the user accepted the orchestrator's recommendations for the 30 questions of round 2 (relayed by the orchestrator; "item N" = item N of that list; item 23 was not accepted and stays open as OQ-R1); rooms round 3, the user said "go with recommendations" for OQ-R50 to OQ-R59 (relayed by the orchestrator; applied as listed in section 13); spec writer's round 3 consistency check, which raised OQ-R60 to OQ-R67 (not user answers); rooms round 4, the user said "go with recommendations" for OQ-R60 to OQ-R67 (relayed by the orchestrator; applied as listed in section 13); spec writer's round 4 consistency check, which raised OQ-R68 to OQ-R71 (not user answers); rooms round 5, the user said "go with recommendation" for OQ-R68 to OQ-R71 (relayed by the orchestrator; applied as listed in section 13); spec writer's round 5 consistency check, which raised OQ-R72 (not a user answer); rooms round 6, the user said "apply" to the recommendation for OQ-R72 (relayed by the orchestrator; option (i) for both parts; applied as listed in section 13); spec writer's round 6 consistency check (no new user answers; no new open question); rooms round 7, the user said "leave r1 not answered, no need for that" for OQ-R1 (relayed by the orchestrator; OQ-R1 stays open, marked UNDECIDED BY USER; applied as listed in section 13); orchestrator brief (not a user answer; marked where used); repo files consulted: round 1: .orchestrator/state.md, docs/spec/auth.md, README.md, backend/internal/httpapi/router.go, backend/internal/httpapi/envelope.go, backend/internal/db/migrations/ (0001 to 0007), frontend/src/app/routes.tsx; round 2: docs/spec/auth.md, backend/internal/httpapi/envelope.go, backend/internal/db/migrations/0003_create_users_table.sql, 0005_create_sessions_table.sql, 0006_create_password_resets_table.sql; round 3: docs/spec/auth.md (REQ-010, REQ-037); round 4: docs/spec/auth.md (REQ-037, REQ-058, REQ-075); round 5: docs/spec/rooms.md, docs/spec/auth.md (lines 1 to 120, conventions only); round 6: docs/spec/rooms.md.

Rule for this file: a statement is included only if it has a source (a user answer with its round, a repo file, or the orchestrator brief, marked as such). Anything the user has not stated is an open question in section 12 and is not filled with a default. Where a field name, a table name or a response shape is written in this file and no user answer gave it, the file says so.

ID note: OQ-R1 to OQ-R49 are the round 1 and round 2 IDs of this file. The IDs OQ-R50 to OQ-R59 were added in the round 2 read-back and were answered in round 3 (section 12 and section 13). The IDs OQ-R60 to OQ-R67 were added in the round 3 consistency check and were answered in round 4 (section 13). The IDs OQ-R68 to OQ-R71 were added in the round 4 consistency check and were answered in round 5 (section 13). The ID OQ-R72 was added in the round 5 consistency check and was answered in round 6 (section 13).

## 1. Purpose and context
- Purpose (round 1, answer 1, verbatim): "Groups of people share a room through an invitation link."
- Success measure (round 1, answer 1): a second user joins by link and both see the room. Recorded as AC-R004.
- Why now, and what happens if the feature is not built: not stated. Open: OQ-R1 (round 2, item 23; not accepted by the user). UNDECIDED BY USER (2026-11-29, round 7): the user chose to leave it unanswered. It stays open; no default is chosen.
- Sign-in is required to create a room and to join a room (round 1, answer 4). Login and session rules are those of auth REQ-032 and REQ-033 (repo: docs/spec/auth.md). This feature does not change them (orchestrator brief).
- The Origin check applies to data-changing room routes and to the two invitation routes (round 1, answer 34; round 3 OQ-R58; REQ-R033).
- Users are told about the feature by hand at rollout (round 2, item 30).
- The auth module's run check and manual checks are not finished (repo: .orchestrator/state.md). Dependency only, not a question (section 9).

## 2. Scope
In scope (round 1, answers 2 and 3; round 2 added no item to scope):
- creating a room;
- the creator managing the room: renaming it, deleting it, removing members, creating invitation links, revoking them;
- members joining by invitation link;
- members leaving a room;
- a user in several rooms at the same time;
- a list of the user's rooms.

Out of scope (round 1, answer 2):
- chat or messages;
- a public room list;
- notifications;
- member roles beyond creator and member;
- anything not listed in the in-scope list above.

Later phases (round 1, answer 3): none.
Events and file interfaces: none (round 2, item 1).

## 3. Users and roles
- Visitor (not signed in): a visitor who opens an invitation link sees the login screen first, and the link is checked after login (round 2, item 13; REQ-R008). The room name is not shown before login (round 1, answer 9). A visitor is never told whether a link is valid (round 2, item 13). A visitor cannot create or join a room (round 1, answer 4).
- Signed-in user: may create a room (REQ-R001), join a room through a valid invitation link (REQ-R002, REQ-R007), and be a member of several rooms (REQ-R003). Sees only the rooms the user is a member of (round 1, answer 10; REQ-R009).
- Roles inside a room: creator and member only (round 1, answer 6; REQ-R005).
- Creator: the user who created the room. The creator is a member of the room (round 1, answer 5; REQ-R004). The creator:
  - is the only user who can create or revoke invitation links (round 1, answers 7 and 14; REQ-R006, REQ-R013, REQ-R014);
  - can rename the room (round 1, answer 2; REQ-R029);
  - can delete the room (round 1, answer 25; REQ-R030);
  - can remove members (round 1, answer 2; REQ-R031);
  - cannot leave the room (round 1, answer 24; REQ-R028; the creator sees no leave action, round 3 OQ-R54(d); REQ-R073);
  - is labelled in the member list (round 2, item 11; REQ-R010).
- Member: a user who joined the room. A member:
  - sees the room page and the member list (round 2, item 11; REQ-R010);
  - can leave the room (round 1, answer 23; REQ-R027);
  - does not see the invitation link (round 2, item 11 as changed by round 3 OQ-R50; REQ-R055).
- Any signed-in user who opens a valid link can join (round 1, answer 8; REQ-R007).
- Admin (auth account): has no room powers and cannot see rooms it is not a member of (round 2, item 20; REQ-R054).
- Volumes (round 1, answer 35, as stated by the user): "dozens of users; under about 100 rooms." Context only.

Known v1 limitation (round 2, item 7; recorded here, not an open question): if an admin soft-deletes the creator's account (auth REQ-020), the room keeps running with no creator who can manage it. Members keep access and can leave. Reason (round 2, item 7): auth has no disable action, only soft delete (auth REQ-020). This spec has no rule that moves the creator role to another member.

## 4. Functional requirements
Each requirement has a source. The numbers are used in sections 5, 10 and 13.

Rooms and roles
- REQ-R001 "The system shall let a signed-in user create a room." [round 0; round 1 answer 4]
- REQ-R002 "The system shall let a signed-in user join a room through an invitation link." [round 0; round 1 answers 4, 8]
- REQ-R003 "The system shall let one user be a member of several rooms at the same time." [round 0]
- REQ-R004 "The system shall make the creator of a room a member of that room when the room is created." [round 1 answer 5]
- REQ-R005 "The system shall give each member of a room one of two roles: creator or member." [round 1 answer 6]
- REQ-R006 "The system shall allow only the creator of a room to create invitation links for it." [round 1 answer 7]
- REQ-R007 "The system shall let any signed-in user who opens a valid invitation link join the room of that link." [round 1 answer 8. "Valid" is defined by REQ-R011, REQ-R013, REQ-R015, REQ-R032 and REQ-R051.]
- REQ-R008 "When a visitor who is not signed in opens an invitation link, the system shall show the login screen first, and after a successful login shall check the link. The system shall not show the room name before login, and shall not tell the visitor whether the link is valid before login." [round 1 answer 9; round 2 item 13]
- REQ-R009 "The system shall show a user only the rooms that the user is a member of." [round 1 answer 10]
- REQ-R010 "The system shall show the member list of a room to the members of that room. Each entry shows the member's login, name and surname, and the creator is labelled. A member whose account is soft-deleted is not shown (REQ-R074)." [round 1 answer 11; round 2 item 11; round 3 OQ-R53]
- REQ-R054 "The admin account shall have no room powers, and the system shall show the admin only the rooms the admin is a member of." [round 2 item 20]

Invitation links
- REQ-R011 "The system shall make an invitation link expire 7 days after the link is created." [round 1 answer 12; round 2 item 9]
- REQ-R012 "An invitation link shall have no limit on the number of uses within its lifetime." [round 1 answer 13]
- REQ-R013 "The creator of a room shall be able to revoke an invitation link of that room, without creating a new link. A room with no active invitation link is a normal state." [round 1 answer 14; round 2 item 10]
- REQ-R014 "The creator of a room shall be able to create a new invitation link for that room." [round 1 answer 14]
- REQ-R015 "A room shall have at most one active invitation link. When the creator creates a new invitation link, the system shall revoke the room's previous active link." [round 1 answer 15]
- REQ-R049 "The invitation token shall be 32 random bytes, encoded as base64url without '=' padding. The system shall store only a SHA-256 hash of the token, and shall never store the token itself." [round 2 item 3; round 3 OQ-R50(b)]
- REQ-R050 "The invitation link shall have the form `<base address>#<token>`. The token shall be in the URL fragment. The token shall never be in a URL path, and the server shall receive the token only in the JSON body of routes R10 and R11 (section 7.1)." [round 2 items 1, 3]
- REQ-R019 "The system shall build invitation links on a fixed base address taken from configuration, and not on the address of the incoming request. The default base address is `https://localhost:3443`. The base address shall be set to the LAN address when testing on a phone." [round 1 answer 18; round 2 item 22]
- REQ-R055 "The system shall show the invitation link to the creator only, and only in the response to the creation of the link (REQ-R014, REQ-R015). Right after that response, the system shall show the link in a dialog on the room page (REQ-R059), with a copy button. The dialog closes when the creator presses its close control or the Escape key. A click outside the dialog does nothing. Leaving the room page also ends the dialog. Once the dialog is closed or ended, the system shall not show the link again, and a reload of the room page shall not show it. The room page shall show the creator whether the room has an active invitation link and when that link expires. The room page shall not show the link itself. When the room has no active link, the link area shall show 'No invitation link. Create one.'" [round 2 item 11, as changed by round 3 OQ-R50. Reason (round 3 OQ-R50): the server stores only a hash of the token (REQ-R049), so it cannot show the link again. Dialog, copy button, close and no display after reload: round 4 OQ-R60. What closes the dialog, and leaving the room page: round 5 OQ-R71. The change is recorded in section 13.]

Joining
- REQ-R017 "A join through a valid invitation link shall take effect at once, with no confirmation step and no join button." [round 1 answer 17; round 2 item 13]
- REQ-R018 "After a successful join, the system shall show the room page of the joined room." [round 1 answer 28]
- REQ-R016 "When a current member of a room opens an invitation link of that room, the system shall make no change to the membership and shall show the room page." [round 1 answer 16; round 2 item 19]
- REQ-R025 "A room shall hold at most 50 members, counting the creator. Only members who are active under REQ-R074 count. A join that would make the 51st member shall be refused with HTTP 409 and the message 'This room is full.'" [round 1 answer 21; round 2 item 12; round 3 OQ-R53]
- REQ-R026 "A user shall be a member of at most 20 rooms. The count includes the rooms the user created and the rooms the user joined. A create or a join that would make the 21st room shall be refused with HTTP 409 and the message 'You have reached the limit of 20 rooms.'" [round 1 answer 22; round 2 item 12. Derived from round 2 items 4 and 5: a membership that has ended, and a membership of a deleted room, is not counted. How ended memberships are stored: REQ-R069; how a rejoin adds a row: REQ-R077.]
- REQ-R057 "The member cap (REQ-R025) and the room cap (REQ-R026) shall be checked in the same transaction as the join. When one seat is free, one user shall get it, and the other user shall be refused with HTTP 409." [round 2 item 19]
- REQ-R052 "When the creator removes a member, that member's access to the room shall end at once." [round 2 item 5]
- REQ-R031 "Only the creator of a room shall be able to remove a member from the room. A removed member who opens the same invitation link while it is active shall be refused with HTTP 404 and the 'link not valid' page of REQ-R032. 'The same link' means a link created before the removal. A removed member may join with an invitation link created after the removal." [round 1 answer 2; round 2 items 5, 6; round 3 OQ-R51. The meaning of 'the same link' is a derivation from the existing wording of this requirement, not a separate user answer.]
- REQ-R034 "The system shall apply a rate limit to join attempts: 5 failed attempts per fixed 15-minute window, per client IP address and per endpoint, with the window rule and the refusal of auth REQ-027. A request refused with HTTP 429 shall not be counted. A failed attempt is a request to the check route R10 that is refused with HTTP 404 invitation_not_valid. That covers a dead link (REQ-R032), a refusal of a removed member (REQ-R031), and a well-formed token that matches no link (REQ-R076). A request to R10 refused with HTTP 400 validation_failed for a malformed token, for a missing token field, or for a token that is not a text value is not a failed attempt (REQ-R076). The join route R11 shall keep no failed-attempt count, so it returns no HTTP 429. A full room (REQ-R025) and a room cap (REQ-R026) refusal shall not be counted." [round 1 answer 37; round 2 items 14, 24; round 3 OQ-R58(b) and OQ-R51; round 4 OQ-R67(a) and (b); round 5 OQ-R69. The 429 message text: section 7.3.]
- REQ-R032 "When a user opens a link to a deleted room, an expired link, a revoked link, a link replaced by a newer link, or a link refused to a removed member under REQ-R031, the system shall show one 'link not valid' page with HTTP 404 (code invitation_not_valid). The response shall be the same for all these cases, and no membership shall be created. A well-formed token that matches no link shall get the same page and status (REQ-R076). A malformed token shall get the 'link not valid' page on the join page, while its API response is HTTP 400 validation_failed (REQ-R076). A request to R10 or R11 with no token field, or with a token that is not text, shall get HTTP 400 validation_failed (REQ-R076) and, on the join page, the 'link not valid' page. A URL with no token after '#' shall show the 'link not valid' page on the join page after login (REQ-R008)." [round 1 answer 26; round 2 items 8, 13, 15; round 3 OQ-R51; round 4 OQ-R67(a) and (b); round 5 OQ-R70; round 6 OQ-R72 (option (i) for both parts: the shared page). Part (a) is the URL with no token after '#'; part (b) is the request with no token field or with a non-text token.]
- REQ-R076 "A token sent to route R10 or R11 shall be classed by its form. A malformed token shall be refused with HTTP 400 and code validation_failed, shall create no membership, and shall not be counted for the rate limit. A request with no token field, or with a token that is not a text value, shall be refused with HTTP 400 and code validation_failed, shall create no membership, and shall not be counted for the rate limit. A malformed token is one that has a length other than 43 characters, or that has characters outside the base64url alphabet, or that has '=' padding. A well-formed token is 43 characters of the base64url alphabet without padding. A well-formed token that matches no invitation link shall be refused with HTTP 404 and code invitation_not_valid, shall show the 'link not valid' page, shall create no membership, and shall be counted for the rate limit at R10 (REQ-R034). A malformed token shall show the 'link not valid' page on the join page (REQ-R032). A request with no token field, or with a token that is not a text value, shall get HTTP 400 validation_failed (as the malformed token) and the same page on the join page (REQ-R032; round 6 OQ-R72(b))." [round 4 OQ-R67(a), (b), (c). The length of 43 characters is the length of 32 bytes in base64url without padding (REQ-R049); this is a spec writer's derivation from REQ-R049, not a user answer. Round 5: the missing or non-text token gets HTTP 400 validation_failed (OQ-R69); the page for a malformed token is the shared 'link not valid' page (OQ-R70). Round 6 OQ-R72 (option (i)): the join page shows the 'link not valid' page for a URL with no token after '#' (part (a)), and for a request with no token field or a non-text token (part (b)); the API status for part (b) stays HTTP 400 validation_failed.]

Joining and membership rows
- REQ-R077 "When a user joins a room, the system shall add a new membership row for that join. The system shall not change or reuse an earlier membership row. At most one membership row per user and room may have ended_at set to null. Earlier rows are kept as history (REQ-R069)." [round 4 OQ-R61, the recommendation accepted by the user: a new row for each join; one active row per user and room, enforced by a partial unique index on active rows; earlier rows kept as history]

Leaving, the creator, and management
- REQ-R027 "A member who is not the creator shall be able to leave a room." [round 1 answer 23]
- REQ-R028 "The creator of a room shall not be able to leave that room. A leave by the creator shall be refused with HTTP 409." [round 1 answer 24; round 2 item 14]
- REQ-R029 "Only the creator of a room shall be able to rename the room. The new name shall follow REQ-R020 to REQ-R023." [round 1 answer 2; round 2 item 21]
- REQ-R030 "Only the creator of a room shall be able to delete the room." [round 1 answer 25]
- REQ-R051 "A room delete shall be a soft delete. The system shall hide the room, revoke all its invitation links, end all its memberships, and keep the room row. No purge of deleted rooms is made in v1." [round 2 item 4; round 3 OQ-R52 for the field and the membership end: REQ-R069]
- REQ-R058 "The creator of a room shall be able to revoke the active invitation link of that room." [round 2 item 10]
- REQ-R060 "The system shall show a confirmation step before: a member leaves a room; the creator removes a member; the creator deletes a room; the creator revokes a link; the creator creates a new link while an active link exists. The confirmation for creating a new link shall say that the current link will stop working." [round 2 item 17]
- REQ-R059 "After each action the system shall show the following page: create a room, the room page of the new room; rename, the room page; delete, the rooms list; remove a member, the room page; leave, the rooms list; create an invitation link, the room page (with the link dialog of REQ-R055 shown on it); revoke an invitation link, the room page." [round 2 item 16; round 4 OQ-R60 for the dialog]
- REQ-R072 "When the creator removes a member, the system shall refuse a removal of the creator's own user ID with HTTP 409 and code cannot_remove_creator, and shall refuse a removal of a user who is not an active member with HTTP 404 and code not_found. A soft-deleted member (REQ-R074) is not an active member." [round 3 OQ-R54(c); round 4 OQ-R64(a), (b) and (c)]
- REQ-R073 "The room page of the creator shall show no leave action. A leave request by the creator shall be refused with HTTP 409 (REQ-R028)." [round 3 OQ-R54(d); round 1 answer 24]
- REQ-R074 "A member whose account is soft-deleted (auth REQ-020) shall not be shown in the room member list, and shall not count toward the member cap of REQ-R025." [round 3 OQ-R53]

Rooms and names
- REQ-R020 "A room name shall be 1 to 50 characters long, counted in characters, after leading and trailing spaces are removed." [round 1 answer 19; round 2 item 21]
- REQ-R021 "The system shall remove leading and trailing spaces from a room name before it checks the name, and shall collapse repeated inner spaces to one space." [round 1 answer 19; round 2 item 21]
- REQ-R022 "The system shall refuse an empty room name." [round 1 answer 19]
- REQ-R023 "A room name shall contain only letters and digits of any script (including accented letters), spaces, and these punctuation characters: . , ! ? ' - ( ) & :. The apostrophe may be U+0027 or U+2019. No other character is accepted. The name is normalised before the checks and before storage (REQ-R075)." [round 1 answer 19; round 2 item 21; round 3 OQ-R56; round 4 OQ-R66]
- REQ-R075 "The system shall normalise a room name to Unicode NFC before the checks of REQ-R020 to REQ-R023 and before the name is stored. The system shall store an apostrophe as U+0027, whichever apostrophe was typed (U+0027 or U+2019)." [round 4 OQ-R66(a) and (b). NFC as auth REQ-037 does for names (repo: docs/spec/auth.md).]
- REQ-R024 "The system shall allow two rooms to have the same name. Room names shall have no case or accent rules." [round 1 answer 20]
- REQ-R061 "The rooms list shall show each room with its name, its member count and the user's role in it, sorted by name, then by created_at with the oldest first, then by room ID, lowest first. The names shall be compared as auth REQ-010 compares names (ignoring letter case and accents, with full case folding, and with U+2019 treated as U+0027). The member count shown is the number of active members, counted as the member list counts them (REQ-R074)." [round 2 item 18; round 3 OQ-R57(a); round 4 OQ-R65 (sort keys) and OQ-R62 (member count); round 5 OQ-R68 (room ID, lowest first).]
- REQ-R062 "When the user's rooms list is empty, the system shall show 'You are not in any room yet. Create one.'. When a room has only the creator as member, the room page shall show 'Only you are in this room. Share the link to invite people.'" [round 2 item 18; round 3 OQ-R57(b)]

Screens and interface rules
- REQ-R044 "The UI shall have these screens: a rooms list; a create-room form; a room page (name, members, the invitation status and expiry time for the creator (the link itself: REQ-R055), the management actions for the creator, and the leave action for a member); the invitation link dialog that the room page shows right after a link is created (REQ-R055); a join page; a rooms entry in the header navigation. The join page is the page that the invitation link opens." [round 1 answer 27; round 2 items 11, 13, 16, 18; round 3 OQ-R50; round 4 OQ-R60]
- REQ-R043 "The user interface, and all messages, shall be in English." [round 1 answer 29]
- REQ-R063 "Form fields shall have labels, and every action shall be usable with the keyboard." [round 2 item 29]
- REQ-R056 "A multi-step action shall run in one transaction. When it fails, nothing shall change and the user shall see an error." [round 2 item 19]
- REQ-R064 "The UI shall disable the submit button of a form while the form is being submitted. The server shall not de-duplicate a double submit." [round 2 item 19]

Success statuses
- REQ-R071 "The system shall return these success statuses: create a room, HTTP 201 with the room (REQ-R001); read the rooms list or a room page, HTTP 200; rename a room, HTTP 200 with the updated room; leave a room, HTTP 204; delete a room, HTTP 204; remove a member, HTTP 204 (REQ-R031, REQ-R052); create or replace an invitation link, HTTP 201 with url and expiresAt (REQ-R014, REQ-R015); revoke an active invitation link, HTTP 204; revoke an invitation link when the room has no active link, HTTP 204 with no change to the room; check an invitation link (R10), HTTP 200; join through an invitation link (R11), HTTP 200 with joined true for a new member and with joined false for a user who is already a member (REQ-R016)." [round 3 OQ-R54(a) and (b); round 4 OQ-R63(a) to (e)]

Logging and data
- REQ-R035 "The system shall write one structured log line for each successful action of these: create a room, join a room, leave a room, rename a room, delete a room, remove a member, create or revoke an invitation link. Each line shall carry the user ID, the action, the room ID and the time. The route-name field of auth REQ-055 applies to room routes. A join that changes nothing (REQ-R016) shall write no log line. A revoke when the room has no active link shall write no log line." [round 1 answer 38; round 2 item 25; round 3 OQ-R59; round 4 OQ-R63(f)]
- REQ-R036 "The invitation token shall never be written to a log, and a log line shall not carry a user's login, name or surname." [round 1 answer 38; round 2 items 3, 25]
- REQ-R037 "The system shall store rooms, memberships and invitation links in PostgreSQL." [round 1 answer 30]
- REQ-R038 "The feature shall have no existing data to migrate." [round 1 answer 30]
- REQ-R042 "The migrations of this feature shall only add tables, and shall follow the migration conventions of auth REQ-058." [round 1 answer 41; round 2 item 28]
- REQ-R067 "The migrations of this feature shall have no down step, because auth REQ-058 is forward-only. Reverting the commit does not drop the added tables." [round 2 item 28; derived from auth REQ-058 and round 1 answer 41]
- REQ-R068 "Every foreign key of the rooms tables shall be defined with ON DELETE RESTRICT." [round 3 OQ-R52(a)]
- REQ-R069 "When a membership ends (by leave, removal, or room delete), the system shall keep its row, set ended_at to the time it ended, and set end_reason to one of: left, removed, room_deleted." [round 3 OQ-R52(b): kept, with an end-time field named ended_at (name given by the user). The field end_reason and its three values were named by the spec writer under the round 3 grant to name the other fields as needed; they are not separate user answers. Rejoin after an end: REQ-R077 (round 4 OQ-R61).]
- REQ-R070 "The rooms feature shall make no hard delete of a row in rooms, room_memberships or room_invitations." [round 3 OQ-R52]

Release, tests and interfaces
- REQ-R039 "The feature shall run in local Docker Compose only." [round 1 answer 41]
- REQ-R040 "The feature shall have no feature flag." [round 1 answer 41]
- REQ-R041 "The feature shall be rolled back by reverting its commit." [round 1 answer 41]
- REQ-R045 "The rooms smoke test shall use the HTTPS address, as auth REQ-066 does for the auth cases, and each request in it shall time out after 10 seconds." [round 1 answer 40; round 2 item 26]
- REQ-R066 "Each run of the rooms smoke test shall create its own new accounts and rooms through the API, with unique names. It shall use no seed data." [round 2 item 27]
- REQ-R046 "Browsers and devices for the feature shall be those of auth section 8." [round 1 answer 39]
- REQ-R047 "Route names and request and response fields shall be those of section 7 of this spec." [round 1 answer 31; round 2 item 1]
- REQ-R048 "Status and error codes shall follow the mapping of section 7.2 of this spec, which uses the auth status set: 400, 401, 403, 404, 409 and 429." [round 1 answer 32; round 2 items 12, 14, 15]
- REQ-R033 "The data-changing room routes R1, R4, R5, R6, R7, R8 and R9, and the invitation routes R10 and R11 (section 7.1), shall be protected by the Origin check of auth REQ-056." [round 1 answer 34; round 3 OQ-R58(a)]

## 5. Edge cases and error behaviour
- Dead link (deleted room, expired link, revoked or replaced link): "link not valid" page, HTTP 404, code invitation_not_valid, no membership created (REQ-R032, AC-R008). Counts as a failed attempt at R10 for the rate limit (REQ-R034).
- Well-formed token that matches no link: "link not valid" page, HTTP 404, code invitation_not_valid, no membership created. Counts as a failed attempt at R10 (REQ-R076; round 4 OQ-R67(a)).
- Malformed token (wrong length, characters outside base64url, or '=' padding): HTTP 400, code validation_failed, no membership created. Does not count for the rate limit (REQ-R076; round 4 OQ-R67(b) and (c)). The join page shows the "link not valid" page for it (REQ-R032; round 5 OQ-R70).
- Request with no token field, or with a token that is not a text value: HTTP 400, code validation_failed, no membership created. Does not count for the rate limit (REQ-R076; round 5 OQ-R69). The join page shows the "link not valid" page for these requests (REQ-R032; round 6 OQ-R72(b)). A URL with no token after "#" shows the same page after login (round 6 OQ-R72(a)).
- Visitor (not signed in) opens a link: login first, then the link is checked. A dead link is shown only after login, with the same page (REQ-R008; round 2 item 13).
- Member opens a valid link of its own room: no change; room page (REQ-R016). The join is not counted for the rate limit.
- Join when the room has 50 members: HTTP 409 room_full, "This room is full." (REQ-R025). Not counted for the rate limit (REQ-R034).
- Create or join when the user has 20 rooms: HTTP 409 room_limit_reached, "You have reached the limit of 20 rooms." (REQ-R026). Not counted for the rate limit (REQ-R034).
- Two joins for the last seat at the same moment: one user joins, the other gets HTTP 409 (REQ-R057).
- Room name rejected (empty after trimming, longer than 50 characters, or characters outside REQ-R023): no room is created; HTTP 400 validation_failed (REQ-R048). Message text: section 7.3. The name is normalised to NFC before the check (REQ-R075; round 4 OQ-R66).
- Creator tries to leave (REQ-R028): HTTP 409 creator_cannot_leave; membership unchanged. The creator's room page shows no leave action (REQ-R073). Message text: section 7.3.
- Member who is not the creator tries a creator-only action (REQ-R006, REQ-R013, REQ-R014, REQ-R029 to REQ-R031, REQ-R058): HTTP 403 not_creator; nothing changes (REQ-R048).
- Non-member opens a room page or a member list, or asks for a room that does not exist: HTTP 404 not_found (round 2 item 14). The member list is part of the room page response (section 7.1, route R3).
- Removed member opens the same link while it is active: HTTP 404 invitation_not_valid and the "link not valid" page (REQ-R031, REQ-R032). Counts as a failed attempt at R10 (REQ-R034).
- Creator removes own user ID: HTTP 409 with code cannot_remove_creator (REQ-R072; round 4 OQ-R64(a)).
- Creator removes a user who is not an active member, or a soft-deleted member: HTTP 404 with code not_found (REQ-R072; round 4 OQ-R64(b) and (c)).
- Member leaves (REQ-R027): confirmation step (REQ-R060), then the rooms list (REQ-R059); HTTP 204 (REQ-R071).
- Creator creates a new link while an active link exists: the confirmation says the current link will stop working (REQ-R060); the old link is revoked (REQ-R015); the new link is shown in the dialog (REQ-R055).
- Creator revokes a link: no new link is created; the room has no active link (REQ-R013); the link area shows the text of REQ-R055.
- Creator revokes when the room has no active link: HTTP 204, no change, no log line (REQ-R071, REQ-R035; round 4 OQ-R63(f)).
- Creator deletes a room (REQ-R051): the room is hidden; its links are revoked; its memberships end (end_reason room_deleted, REQ-R069); the rooms list is shown (REQ-R059). The rows are kept (REQ-R070). HTTP 204 (REQ-R071).
- Creator removes a member (REQ-R052): access ends at once; rejoin with the same link is refused (REQ-R031); rejoin with a link created after the removal is allowed (REQ-R031). Status of the remove request: HTTP 204 (REQ-R071; round 4 OQ-R63(a)).
- Creator's account soft-deleted by an admin: known v1 limitation (section 3).
- A member's account soft-deleted by an admin: not shown in the member list and not counted toward the member cap (REQ-R074). Not counted in the member count shown (REQ-R061; round 4 OQ-R62).
- Rejoin after leave or removal: a new membership row is added; the earlier row is kept (REQ-R077; round 4 OQ-R61).
- Link display right after the creator creates it: a dialog with a copy button (REQ-R055; round 4 OQ-R60). The dialog closes with its close control or the Escape key. A click outside the dialog does nothing. Leaving the room page also ends the dialog (round 5 OQ-R71). After the dialog is closed or ended, the link cannot be shown again. To get a link again, the creator creates a new link, which revokes the current one (REQ-R014, REQ-R015, REQ-R055).
- Session ended on a room route: HTTP 401 session_required (REQ-R048; section 7.2).
- Origin refused on a route of REQ-R033: HTTP 403 origin_refused (REQ-R033, REQ-R048).
- Join attempts over the rate limit at R10: HTTP 429 with Retry-After (REQ-R034).
- Partial failure of a multi-step action: nothing changes and the user sees an error (REQ-R056).
- Double submit: the UI disables the submit button while submitting (REQ-R064). The server does not de-duplicate (round 2 item 19).
- Empty states: rooms list with no rooms (REQ-R062); room page with only the creator (REQ-R062).
- Two rooms with the same name: allowed (REQ-R024). Order of such rooms in the list: REQ-R061 (round 4 OQ-R65; round 5 OQ-R68: room ID, lowest first).
- Success statuses and responses of the routes: REQ-R071 (round 4 OQ-R63).
- Log line for a join that changes nothing: none (REQ-R035, round 3 OQ-R59). Log line for a revoke with no active link: none (REQ-R035, round 4 OQ-R63(f)).

## 6. Data model
Entities (round 0; round 1 answer 30): room, membership, invitation link. Fields (round 2, item 2, listed here by the spec writer). Table names follow the repo convention of plural snake_case names (repo: 0003_create_users_table.sql, 0005_create_sessions_table.sql, 0006_create_password_resets_table.sql). Key type follows the repo's users table: bigint identity primary key (repo: 0003). Every foreign key needs an index on its column (auth REQ-058) and an explicit ON DELETE rule, which is RESTRICT for every foreign key of this feature (REQ-R068; round 3 OQ-R52(a)). Repo fact, not a decision for rooms: the auth migrations use ON DELETE RESTRICT for user references, with the comment that users are soft-deleted (repo: 0005, 0006).

Index plan (spec writer's derivation, round 4, from the rule above and from auth REQ-058, not a user answer): plain indexes on rooms.creator_user_id, room_memberships.room_id, room_memberships.user_id and room_invitations.room_id. The partial unique index of room_memberships (REQ-R077) covers only rows with ended_at null, so it does not replace the plain indexes.

rooms
- id: bigint identity, primary key.
- name: text, not null, 1 to 50 characters (REQ-R020, REQ-R023, REQ-R024). Stored in NFC form, with an apostrophe stored as U+0027 (REQ-R075; round 4 OQ-R66).
- creator_user_id: bigint, not null, foreign key to users (id), ON DELETE RESTRICT (REQ-R068).
- created_at: timestamptz, not null.
- deleted_at: timestamptz, null. Set by a room delete (REQ-R051; round 3 OQ-R52). A room with deleted_at set is hidden everywhere.

room_memberships
- id: bigint identity, primary key. [Spec writer's derivation, round 4: the key-type rule above, applied to this table, which had no key field in round 2. Not a user answer.]
- room_id: bigint, not null, foreign key to rooms (id), ON DELETE RESTRICT (REQ-R068).
- user_id: bigint, not null, foreign key to users (id), ON DELETE RESTRICT (REQ-R068).
- role: text, not null, one of creator or member (REQ-R005).
- joined_at: timestamptz, not null. The time of the join that created this row (REQ-R077).
- ended_at: timestamptz, null. Set when the membership ends (REQ-R069; round 3 OQ-R52(b), field name given by the user).
- end_reason: text, null; one of left, removed, room_deleted. Set together with ended_at (REQ-R069). Named by the spec writer under the round 3 grant to name other fields as needed.
- Rows per user and room (REQ-R077; round 4 OQ-R61): each join adds a new row, and earlier rows are kept as history (REQ-R069). At most one row per user and room may be active (ended_at null). This is enforced by a partial unique index on (room_id, user_id) where ended_at is null. This replaces the round 2 derivation "at most one membership row per room" (section 13, round 4 entry).
- Active membership: ended_at is null, the room is not deleted (REQ-R051), and the user's account is not soft-deleted (REQ-R074). The member list, the member cap (REQ-R025) and the room cap (REQ-R026) count active memberships only. Member count shown in lists: the active memberships counted as the member list counts them (REQ-R061; round 4 OQ-R62).
- Removed-member refusal (REQ-R031): a link is refused to a user who has, in that room, a membership row with ended_at set and end_reason = removed, where the link was created before that ended_at. Derived from REQ-R031 and round 3 OQ-R51. With several rows of one user in one room, any such row counts (spec writer's derivation after round 4 OQ-R61). The field use follows REQ-R069.

room_invitations
- id: bigint identity, primary key.
- room_id: bigint, not null, foreign key to rooms (id), ON DELETE RESTRICT (REQ-R068).
- token_hash: SHA-256 of the 32-byte token, not null, unique (REQ-R049). The token itself is never stored.
- created_at: timestamptz, not null.
- expires_at: timestamptz, not null, equal to created_at plus 7 days (REQ-R011; round 2 item 9).
- revoked_at: timestamptz, null. Set by a revoke (REQ-R013), by a new link that replaces it (REQ-R015), and by a room delete (REQ-R051).
- Active link: revoked_at is null, expires_at is later than now, and the room is not deleted (REQ-R015, REQ-R011, REQ-R051). Creating a link sets revoked_at on every earlier link of the room that has no revoked_at, so that the room has at most one active link (derived from REQ-R015, which covers expired links as well).
- A replaced link is a revoked link (round 2 item 8).

Storage: PostgreSQL (REQ-R037). Existing data: none (REQ-R038). Retention: no purge in v1 (REQ-R051). No hard delete of any row (REQ-R070). The log stores nothing beyond the log line (REQ-R035).

## 7. Interfaces

### 7.1 API
- Prefix: `/api/v1` (round 2, item 1; repo: backend/internal/httpapi/router.go; auth REQ-054).
- Format: JSON request and response bodies. Field names are camelCase, as in the error envelope (repo: backend/internal/httpapi/envelope.go).
- Error envelope: `{ "error": { "code", "message", "requestId" } }` (repo: backend/internal/httpapi/envelope.go).
- Events and file interfaces: none (round 2, item 1).
- Routes, methods and paths: round 2, item 1 (accepted). The field names and the response shapes below are the spec writer's refinement of item 1, which asked for the details to be refined. Success statuses: REQ-R071 (round 4 OQ-R63 for R7 to R11).
- All routes need a signed-in user. Without a valid session: HTTP 401 session_required (REQ-R048).
- Data-changing routes R1, R4, R5, R6, R7, R8 and R9, and the invitation routes R10 and R11, need the Origin check (REQ-R033; round 3 OQ-R58(a)).

| # | Method and path | Who | Request fields | Response fields on success | Errors |
|---|---|---|---|---|---|
| R1 | POST /api/v1/rooms | signed-in user | name (string) | id (integer), name (string), role ("creator"), memberCount (integer); status 201 (REQ-R071) | 400 validation_failed; 409 room_limit_reached; 401 session_required; 403 origin_refused |
| R2 | GET /api/v1/rooms | signed-in user | none | rooms: list of { id, name, role, memberCount }, sorted per REQ-R061; status 200 (REQ-R071) | 401 session_required |
| R3 | GET /api/v1/rooms/{id} | member of the room | none | id, name, role of the caller; members: list of { userId, login, name, surname, role } (active members only, REQ-R074); invitation, only for the creator: { active (boolean), expiresAt (timestamp or null) }. The link itself is not returned (REQ-R055). Status 200 (REQ-R071) | 404 not_found (not a member, or no such room); 401 session_required |
| R4 | PATCH /api/v1/rooms/{id} | creator | name (string) | same as R1 (id, name, role, memberCount); status 200 (REQ-R071) | 400 validation_failed; 403 not_creator; 404 not_found; 401 session_required; 403 origin_refused |
| R5 | DELETE /api/v1/rooms/{id} | creator | none | none; status 204 (REQ-R071) | 403 not_creator; 404 not_found; 401 session_required; 403 origin_refused |
| R6 | POST /api/v1/rooms/{id}/leave | member who is not the creator | none | none; status 204 (REQ-R071) | 409 creator_cannot_leave; 404 not_found; 401 session_required; 403 origin_refused |
| R7 | DELETE /api/v1/rooms/{id}/members/{userId} | creator | none (userId is a path value) | none; status 204 (REQ-R071; round 4 OQ-R63(a)) | 403 not_creator; 404 not_found (room; caller not a member; target not an active member, a soft-deleted member included; REQ-R072; round 4 OQ-R64(b) and (c)); 409 cannot_remove_creator (the creator's own user ID; REQ-R072; round 4 OQ-R64(a)); 401 session_required; 403 origin_refused |
| R8 | PUT /api/v1/rooms/{id}/invitation | creator | none | url (string: base address, then "#", then token), expiresAt (timestamp); status 201 (REQ-R071; round 4 OQ-R63(b)). The url is shown in the dialog of REQ-R055. | 403 not_creator; 404 not_found; 401 session_required; 403 origin_refused |
| R9 | DELETE /api/v1/rooms/{id}/invitation | creator | none | none; status 204 in both cases: with no active link, no change (REQ-R071); with an active link, the link is revoked (REQ-R013; round 4 OQ-R63(c)) | 403 not_creator; 404 not_found; 401 session_required; 403 origin_refused |
| R10 | POST /api/v1/invitations/check | signed-in user | token (string, read from the URL fragment) | roomId (integer), roomName (string), isMember (boolean); status 200 (REQ-R071; round 4 OQ-R63(d)) | 400 validation_failed (malformed token, missing token field, or token that is not text; not counted for the rate limit, REQ-R076; round 5 OQ-R69); 404 invitation_not_valid (dead link, REQ-R032; refusal of a removed member, REQ-R031; well-formed token that matches no link, REQ-R076; counted for the rate limit, REQ-R034); 429 rate_limited; 401 session_required; 403 origin_refused |
| R11 | POST /api/v1/invitations/join | signed-in user | token (string, read from the URL fragment) | roomId (integer), roomName (string), joined (boolean); status 200 with joined true for a new member and joined false when the user was already a member (REQ-R016) (REQ-R071; round 4 OQ-R63(e)) | 400 validation_failed (malformed token, missing token field, or token that is not text; REQ-R076; round 5 OQ-R69); 404 invitation_not_valid (not counted for the rate limit, REQ-R034); 409 room_full; 409 room_limit_reached; 401 session_required; 403 origin_refused |

Flow of the join page (the spec writer's description of round 2 items 13 and 1): the page reads the token from the URL fragment, calls R10 after login, and when the link is valid calls R11 at once. No button is shown (REQ-R017). The browser does not send the fragment to the server, so the token is sent in the JSON body (REQ-R050). A removed member's refusal (REQ-R031) is returned by R10 as well as by R11, because the join page calls R10 first (round 3 OQ-R51 and OQ-R58; derived). A malformed token gets HTTP 400 at R10 (REQ-R076), and the join page shows the "link not valid" page (REQ-R032; round 5 OQ-R70). A missing or non-text token, and a URL with no token after "#", also show the "link not valid" page on the join page, after login (round 6 OQ-R72, option (i)). The spec does not state whether the join page calls R10 for a URL with no token (derivation, not a user answer): either way the page is the same, because an empty token is malformed and gets HTTP 400 (REQ-R076), and a request with no token field gets HTTP 400 (REQ-R076).

### 7.2 Error codes
Codes are fixed in this section (round 2, item 15). The code strings are the spec writer's names, in the snake_case style of the repo's existing code "not_found" (repo: backend/internal/httpapi/envelope.go). The names are accepted by the user (round 3 OQ-R55). The two codes of REQ-R072 were given in round 4 (OQ-R64).
- 400 validation_failed: room name rules (REQ-R020 to REQ-R023, REQ-R075); malformed, missing or non-text invitation token at R10 and R11 (REQ-R076; round 4 OQ-R67(b); round 5 OQ-R69). For these token cases the join page shows the "link not valid" page (REQ-R032; round 5 OQ-R70; round 6 OQ-R72(b)).
- 401 session_required: no valid session (REQ-R048).
- 403 origin_refused: Origin check refused (REQ-R033).
- 403 not_creator: creator-only action by another user (REQ-R006, REQ-R013, REQ-R014, REQ-R029 to REQ-R031, REQ-R058).
- 404 not_found: room not found, or caller not a member. The same response for both, so that a non-member cannot tell whether the room exists (round 2 item 14). Also used for R7 when the target is not an active member, a soft-deleted member included (REQ-R072; round 4 OQ-R64(b) and (c)).
- 404 invitation_not_valid: dead link (REQ-R032); refusal of a removed member (REQ-R031); well-formed token that matches no link (REQ-R076; round 4 OQ-R67(a)). Page title: "link not valid" (round 1 answer 26).
- 409 cannot_remove_creator: the creator's own user ID in R7 (REQ-R072; round 4 OQ-R64(a)).
- 409 creator_cannot_leave: creator leave (REQ-R028).
- 409 room_full: room has 50 members (REQ-R025).
- 409 room_limit_reached: user has 20 rooms (REQ-R026).
- 429 rate_limited: join rate limit at R10 (REQ-R034).

### 7.3 Texts
Given in round 2 (use as given):
- "This room is full." (item 12)
- "You have reached the limit of 20 rooms." (item 12)
- "You are not in any room yet. Create one." (item 18)
- "Only you are in this room. Share the link to invite people." (item 18; shown on the room page, round 3 OQ-R57(b), REQ-R062)
- "No invitation link. Create one." (item 11; link area when there is no active link; REQ-R055)
- "link not valid" (round 1 answer 26; page title)

Texts the UI design step must provide (round 2, item 15: messages are written in the UI design step, as auth did). This list is the input to that step:
1. Room name errors: empty; longer than 50 characters; characters outside REQ-R023.
2. The message of each error code in section 7.2 that has no text above (validation_failed, session_required, origin_refused, not_creator, not_found, creator_cannot_leave, cannot_remove_creator, rate_limited). For rate_limited the auth text "Too many attempts. Try again later." exists (auth REQ-027); whether the rooms text reuses it is the UI step's decision.
3. Confirmation texts for: leave; remove member; delete room; revoke link; create a new link while an active link exists (which must say that the current link will stop working; round 2 item 17).
4. The label that marks the creator in the member list (round 2 item 11).
5. The role labels in the rooms list and on the room page.
6. The label of the header rooms entry (REQ-R044).
7. The labels of form fields and of the create, rename, leave, remove, revoke and create-link actions.
8. The error shown when a multi-step action fails (REQ-R056).
9. The refused rejoin by a removed member uses the "link not valid" page (round 3 OQ-R51, closed); no separate text is needed.
10. The invitation status text for the creator when a link is active, which shows its expiry time (REQ-R055; round 3 OQ-R50).
11. The link dialog of REQ-R055, shown on the room page right after a link is created (round 4 OQ-R60): its title, its copy button label, the text shown after copying, and its close button label. The dialog is decided; its texts are written in the UI design step.
12. Malformed invitation token (HTTP 400 validation_failed, REQ-R076): no separate text. The join page shows the "link not valid" page (round 5 OQ-R70; REQ-R032). The page for a URL with no token after "#", and for a missing or non-text token: the "link not valid" page, after login (round 6 OQ-R72, option (i)). The API status for a missing or non-text token stays HTTP 400 validation_failed (round 5 OQ-R69).

### 7.4 Screens (REQ-R044)
- Rooms list: REQ-R061 and REQ-R062 texts; sort order per REQ-R061 (round 4 OQ-R65; round 5 OQ-R68: room ID, lowest first).
- Create-room form: name field (REQ-R020 to REQ-R023, REQ-R075). After create: room page (REQ-R059).
- Room page: name; the user's role; member list (REQ-R010, REQ-R074); for the creator only (REQ-R055): whether a link is active and its expiry time, or the text "No invitation link. Create one." (section 7.3) when no link is active; the link itself is not shown on the room page (round 3 OQ-R50). Right after a link is created, the room page shows the link in a dialog with a copy button (REQ-R055; round 4 OQ-R60). The dialog closes with the creator's close control or the Escape key; a click outside it does nothing; leaving the room page also ends it (REQ-R055; round 5 OQ-R71). Once it is closed or ended, the link cannot be shown again, and a reload does not show it. Create-new-link button (confirmation, REQ-R060); revoke action (confirmation, REQ-R060); management actions for the creator: rename (REQ-R029), delete (REQ-R030, confirmation), remove member (REQ-R031, confirmation). The text "Only you are in this room. Share the link to invite people." when only the creator is a member (REQ-R062). Leave action for a member (REQ-R027, confirmation). The creator sees no leave action (REQ-R073).
- Invitation link dialog: shown on the room page right after a link is created (REQ-R055). Texts: section 7.3, item 11. Closing: the close control or the Escape key closes it; a click outside it does nothing; leaving the room page also ends it (round 5 OQ-R71).
- Join page: the page the invitation link opens (section 7.1, flow).
- Header navigation: rooms entry (label: section 7.3).

### 7.5 Other interfaces
- Third-party services: none (round 1 answer 33).
- The user copies the link by hand (round 1 answer 33). The dialog of REQ-R055 adds a copy button (round 4 OQ-R60) and closes as set in REQ-R055 (round 5 OQ-R71).

## 8. Non-functional requirements
- Scale: dozens of users at the same time (round 2 item 29; round 1 answer 35). Under about 100 rooms (round 1 answer 35). Member cap 50 per room (REQ-R025). Room cap 20 per user (REQ-R026).
- Performance: no numeric target (round 1 answer 36). Smoke test: each request times out after 10 seconds (REQ-R045; round 2 item 26).
- Availability: no target (round 2 item 29).
- Accessibility: form fields have labels, and every action can be used with the keyboard (REQ-R063). No formal standard (round 2 item 29).
- Privacy and compliance: no rules beyond auth (round 2 item 29). The member list shows login, name and surname (REQ-R010).
- Browsers and devices: as auth section 8 (REQ-R046; round 1 answer 39).
- Security:
  - sign-in required (REQ-R001, REQ-R002);
  - Origin check on the data-changing room routes and on R10 and R11 (REQ-R033);
  - join rate limit at R10 (REQ-R034);
  - invitation token: 32 random bytes, base64url without '=' padding, stored as a hash only, never in a path, never logged (REQ-R049, REQ-R050, REQ-R036); malformed, missing and non-text tokens, and unknown tokens: REQ-R076;
  - base address from configuration (REQ-R019).
- Logging: one structured line per successful room action (REQ-R035); no token and no names in the log (REQ-R036).
- Localisation: English (REQ-R043).

## 9. Constraints and dependencies
- Depends on the auth module: login and sessions (auth REQ-032, REQ-033), Origin check (auth REQ-056), error envelope (auth REQ-062), soft delete of users (auth REQ-020), registration (auth REQ-006) for the smoke test. The auth module's run check and manual checks are not finished (repo: .orchestrator/state.md). Dependency only.
- Local Docker Compose only (REQ-R039). No deadline (round 1 answer 41).
- Budget: no limit (round 2 item 30). Team: the user (round 2 item 30).
- Known risk: a leaked invitation link, handled by revoking the link (round 2 item 30).
- Stack: unchanged. Go with net/http and pgx; goose migrations; React 19 with Vite; PostgreSQL 17; Docker Compose; nginx in front of the API (round 2 item 30; repo: README.md, compose.yaml; docs/spec/auth.md section 9).
- Repo fact: migration files 0001 to 0007 exist (repo: backend/internal/db/migrations/). The room migrations are added after them.
- How the app runs (repo: README "Quickstart"): `docker compose up --build`, then open http://localhost:3000. HTTPS for LAN testing: README "HTTPS for phone testing".
- Quality gates (repo: README "Quality gates", .orchestrator/state.md): G-vet, G-lint, G-unit, G-cover, G-front, G-build, G-smoke, G-run. The rooms smoke check is part of G-run and G-smoke (orchestrator brief).

## 10. Acceptance criteria
Sign-off: the user signs off the feature (round 1 answer 40).
Smoke test (round 1 answer 40; round 2 items 26, 27): runs over HTTPS (REQ-R045), creates its own accounts and rooms with unique names through the API (REQ-R066), each request has a 10-second timeout (REQ-R045), and covers the six cases of AC-R027.

Each criterion is blocked by the open questions in brackets. Do not verify a criterion until its brackets are closed.

- AC-R001 (REQ-R001, REQ-R004, REQ-R005, REQ-R020 to REQ-R023, REQ-R062, REQ-R071): Given a signed-in user, When the user creates a room named "Trip", Then the room exists, the user is its creator and a member, the response has HTTP 201 with the room, the room page is shown (REQ-R059) with the text "Only you are in this room. Share the link to invite people.", and the room is in the user's rooms list with role creator and member count 1.
- AC-R002 (REQ-R006, REQ-R014, REQ-R015, REQ-R049, REQ-R050, REQ-R055, REQ-R071): Given the creator of room R, When the creator creates an invitation link, Then the response has HTTP 201, a url of the form base address, "#", token, and an expiresAt; the link is the one active link of R; the base address is the configured one (AC-R030); and the room page shows the link in a dialog with a copy button (REQ-R055). Given the creator presses the close control or the Escape key of the dialog, Then the dialog closes and the link cannot be shown again, not after a reload and not on any other page (REQ-R055). Given the dialog is open, When the creator clicks outside it, Then the dialog stays open. Given the dialog is open, When the creator leaves the room page, Then the dialog ends and the link cannot be shown again (REQ-R055). Given the creator reloads the room page, Then the page does not show the link, shows that a link is active and when it expires, and the room read response (R3) has no url field (round 5 OQ-R71).
- AC-R003 (REQ-R006, REQ-R048): Given a member M of room R who is not the creator, When M tries to create an invitation link, Then no link is created and the request is refused with HTTP 403 and code not_creator.
- AC-R004 (REQ-R002, REQ-R007, REQ-R008, REQ-R017, REQ-R018, REQ-R071): Given a valid link for room R and a signed-in user U who is not a member of R, When U opens the link, Then U is a member of R at once, the response is HTTP 200 with joined true, the room page of R is shown, and the member count of R is 2. This is the smoke case "a second user joins".
- AC-R005 (REQ-R008): Given a visitor who is not signed in and a valid link for R, When the visitor opens the link, Then the login screen is shown, the name of R is not shown, and the link is checked only after a successful login, and then AC-R004 applies.
- AC-R006 (REQ-R009, REQ-R003, REQ-R061): Given user U is a member of rooms A and B and is not a member of room C, When U opens the rooms list, Then A and B are shown with their name, member count and role, C is not shown, and the list is sorted as REQ-R061 says (by name, then created_at oldest first, then room ID lowest first; round 5 OQ-R68).
- AC-R007 (REQ-R016, REQ-R071, REQ-R077): Given U is a member of R, When U opens a valid link for R, Then the response is HTTP 200 with joined false, no membership row is added, no log line is written (REQ-R035), and U sees the room page of R.
- AC-R008 (REQ-R032, REQ-R051, REQ-R076): Given a link that is expired, or revoked, or a link to a deleted room, or a well-formed token that matches no link, When a signed-in user opens it, Then the "link not valid" page is shown with HTTP 404 and code invitation_not_valid, and no membership is created. Given a malformed token, When the join page checks it, Then the API response is HTTP 400 with code validation_failed, the join page shows the "link not valid" page (round 5 OQ-R70), and no membership is created. Given a request to R10 or R11 with no token field, or with a token that is not text, Then the response is HTTP 400 with code validation_failed and no membership is created (round 5 OQ-R69), and the join page shows the 'link not valid' page (round 6 OQ-R72(b)). Given a URL with no token after '#', When a signed-in user opens it, Then after login the join page shows the 'link not valid' page, and no membership is created (round 6 OQ-R72(a)).
- AC-R009 (REQ-R014, REQ-R015, REQ-R032): Given an active link L1 for room R, When the creator creates link L2, Then L1 is revoked, opening L1 gives the page of AC-R008, and L2 joins a user as in AC-R004.
- AC-R010 (REQ-R013, REQ-R032, REQ-R055, REQ-R058, REQ-R071): Given an active link L1 for room R, When the creator revokes L1 without creating a new link, Then the response is HTTP 204, the room has no active link, the link area shows "No invitation link. Create one.", and opening L1 gives the page of AC-R008. Given the room has no active link, When the creator revokes again, Then the response is HTTP 204 and nothing changes (REQ-R071).
- AC-R011 (REQ-R011, REQ-R012): Given a valid link for R, When several different signed-in users open it within its 7-day lifetime, Then each of them joins R, with no use limit. Given a link whose 7-day lifetime has ended, When a signed-in user opens it, Then AC-R008 applies.
- AC-R012 (REQ-R027, REQ-R059, REQ-R060, REQ-R071): Given a member M of room R, When M leaves R after the confirmation, Then the response is HTTP 204, M is no longer a member of R, the rooms list is shown, and R is not in M's rooms list.
- AC-R013 (REQ-R028, REQ-R048, REQ-R073): Given the creator C of room R, When C tries to leave R, Then C stays a member of R and the request is refused with HTTP 409 and code creator_cannot_leave. The room page of C shows no leave action.
- AC-R014 (REQ-R029, REQ-R020 to REQ-R023): Given the creator of R, When the creator renames R to a valid name, Then the response is HTTP 200 with the updated room (REQ-R071), R shows the new name, and the room page stays on screen. Given a member who is not the creator, When the member tries to rename R, Then the name does not change and the request is refused with HTTP 403 and code not_creator.
- AC-R015 (REQ-R030, REQ-R051, REQ-R059, REQ-R069, REQ-R071): Given the creator of R, When the creator deletes R after the confirmation, Then the response is HTTP 204, R is hidden from every user, its links are revoked (AC-R008 applies to them), its memberships end with end_reason room_deleted, and the rooms list is shown. Given a member who is not the creator, When the member tries to delete R, Then R is not deleted and the request is refused with HTTP 403 and code not_creator.
- AC-R016 (REQ-R031, REQ-R052, REQ-R069, REQ-R072, REQ-R077): Given the creator C and a member M of R, When C removes M after the confirmation, Then the response is HTTP 204 (REQ-R071), M's access to R ends at once, and M's rooms list no longer shows R. Given M opens the link that was active at the removal, Then the check call (R10) and the join call (R11) each return HTTP 404 with code invitation_not_valid and the "link not valid" page (REQ-R031, REQ-R032). Given a link created after the removal, When M opens it, Then M joins R again with a new membership row, and the earlier row is kept with end_reason removed (REQ-R077, REQ-R069). Given C removes C's own user ID, Then the request is refused with HTTP 409 and code cannot_remove_creator, and the room is unchanged. Given C removes a user who is not an active member, or a soft-deleted member, Then the request is refused with HTTP 404 and code not_found. Given a member who is not the creator, When the member tries to remove another member, Then the removal does not happen and the request is refused with HTTP 403 and code not_creator.
- AC-R017 (REQ-R033): Given a signed-in user, When the user sends a data-changing room request (R1, R4 to R9), or a request to R10 or R11, with no Origin header, or with an Origin that the check refuses, Then the request is refused with HTTP 403 and code origin_refused.
- AC-R018 (REQ-R034, REQ-R076): Given 5 failed attempts at R10 (HTTP 404 invitation_not_valid, from dead links, refusals of removed members, or well-formed tokens that match no link) from one client IP address within a 15-minute window, When a sixth check at R10 comes from that address, Then the response is HTTP 429 with a Retry-After header and code rate_limited. Given 5 requests to R10 with malformed tokens, or with no token field, or with a token that is not text (each HTTP 400 validation_failed), from one client IP address, When a sixth request with a well-formed token that matches no link comes from that address, Then the sixth gets HTTP 404 invitation_not_valid, not HTTP 429, because refusals for malformed, missing or non-text tokens are not counted (round 5 OQ-R69). Given 5 requests to R11 refused for a full room from one client IP address, When a sixth request comes from that address to R11, Then the sixth gets HTTP 409 room_full, not HTTP 429, because R11 keeps no failed-attempt count. The 429 text: UI step.
- AC-R019 (REQ-R035, REQ-R036): Given each of the seven actions of REQ-R035, When the action succeeds, Then one structured log line is written with the user ID, the action, the room ID and the time, and the invitation token and the user's login, name and surname do not appear in any log line. Given a refused action, When it is refused, Then no log line is written. Given a join that changes nothing (REQ-R016), Then no log line is written (round 3 OQ-R59). Given a revoke when the room has no active link, Then the response is HTTP 204 and no log line is written (REQ-R071; round 4 OQ-R63(f)).
- AC-R020 (REQ-R020 to REQ-R023, REQ-R075): Given a room name that is empty after trimming, or longer than 50 characters, or contains a character outside REQ-R023, When the user creates the room, Then no room is created and the request is refused with HTTP 400 and code validation_failed. The length and the characters are checked after the name is normalised to NFC (REQ-R075).
- AC-R021 (REQ-R024): Given a room named "Trip" exists, When a second user creates a room named "Trip", Then both rooms exist.
- AC-R022 (REQ-R025, REQ-R057): Given a room with 50 members, When a 51st user opens a valid link for that room, Then the user does not join, the request is refused with HTTP 409 room_full, and the message is "This room is full.".
- AC-R023 (REQ-R026): Given a user who is a member of 20 rooms, counting created and joined rooms, When the user creates a room, Then the request is refused with HTTP 409 room_limit_reached and the message is "You have reached the limit of 20 rooms.". The same applies to a join.
- AC-R024 (REQ-R057): Given a room with one free seat under the 50-member cap, When two users join at the same moment, Then one user joins and the other is refused with HTTP 409 and "This room is full.".
- AC-R025 (REQ-R056, REQ-R064): Given a form is being submitted, When the user looks at its submit button, Then the button is disabled. Given a multi-step action that fails part way (for example, creating a new link fails after the old link is revoked), When it fails, Then nothing changes and the user sees an error.
- AC-R026 (REQ-R042, REQ-R037, REQ-R038, REQ-R067, REQ-R068, REQ-R070, REQ-R077): Given the migrations of this feature are applied to a database that has the auth tables, Then only new tables are added, no existing table is changed, no down step exists, every foreign key is ON DELETE RESTRICT, every foreign key column has a plain index, the partial unique index of REQ-R077 exists on room_memberships, and no hard delete is part of the feature.
- AC-R027 (REQ-R045, REQ-R066, round 1 answer 40): Given the rooms smoke test run over HTTPS against the local Docker Compose stack, Then it runs these cases in order, each request within 10 seconds: (1) create a room (AC-R001); (2) create an invitation link, HTTP 201 (AC-R002); (3) a second user joins by the link, HTTP 200 with joined true (AC-R004); (4) a user is in two rooms (AC-R006); (5) a dead link (a revoked link) is refused with HTTP 404 invitation_not_valid at the check call R10 (AC-R008); (6) a member leaves, with HTTP 204 (AC-R012).
- AC-R028 (REQ-R010, REQ-R028 to REQ-R031): Given a user who is not a member of room R, When the user asks for the room page or the member list of R, Then HTTP 404 is returned and no member list is returned.
- AC-R029 (REQ-R054): Given the admin account, When it asks for a room it is not a member of, Then HTTP 404 is returned; and the admin's rooms list shows only the rooms the admin is a member of.
- AC-R030 (REQ-R019): Given the configured base address is https://localhost:3443 (the default), When the creator creates a link, Then the url starts with https://localhost:3443# whatever address the request came from.
- AC-R031 (REQ-R004, REQ-R028, REQ-R074): Given the creator of room R has been soft-deleted by an admin (known v1 limitation, section 3), When a member of R opens the room page, Then the room is still shown, the deleted creator is not in the member list, and the member can leave R.
- AC-R032 (REQ-R031, REQ-R032): Given a member M was removed from room R, When M asks for the room page of R, Then HTTP 404 is returned (round 2 item 14: a non-member).
- AC-R033 (REQ-R019, REQ-R004): Given a link created on the configured base address, When the link is opened by a signed-in user who is not a member, Then the join flow of AC-R004 applies.
- AC-R034 (REQ-R075, REQ-R023): Given a room name typed with the letter e followed by the combining acute accent U+0301, When the user creates the room, Then the name is stored with the single character é (U+00E9). Given a room name with the apostrophe U+2019, When the user creates the room, Then the apostrophe is stored as U+0027.
- AC-R035 (REQ-R077, REQ-R069, REQ-R016): Given user U has left room R (one membership row, with end_reason left), When U joins R again through a valid link, Then R has a second membership row for U, the first row is kept with end_reason left, U is counted once in the member count, and a further join by U while the second row is active returns HTTP 200 with joined false and adds no row. Given the database, When a second active membership row for the same user and room is inserted, Then the insert is refused by the partial unique index (REQ-R077).

Smoke case mapping: create a room = AC-R001; create a link = AC-R002; a second user joins = AC-R004; a user in two rooms = AC-R006; a dead link is refused = AC-R008 (revoked link, at R10); a member leaves = AC-R012.

## 11. Rollout and migration
- Deployment: local Docker Compose only (REQ-R039).
- Feature flag: none (REQ-R040).
- Existing data: none (REQ-R038).
- Migrations: add tables only (REQ-R042), following auth REQ-058 (round 2 item 28). No down step (REQ-R067).
- Rollback: revert the commit (REQ-R041). Tables already added stay in the database, because no down step exists (REQ-R067).
- Backward compatibility: existing tables are not changed (REQ-R042).
- Deadline: none (round 1 answer 41).
- Communication to users: the user tells users about the feature by hand at rollout (round 2 item 30).
- Budget: none (round 2 item 30).

## 12. Open questions
Count of open questions: 1 (OQ-R1). Status of OQ-R1 since 2026-11-29 (round 7): UNDECIDED BY USER; the user chose to leave it unanswered; it stays open and no default is chosen. Owner: user. Date asked: 2026-11-28 (OQ-R1 in round 1). History: 2026-11-29 (OQ-R68 to OQ-R71, round 4 consistency check; closed in round 5); 2026-11-29 (OQ-R72, round 5 consistency check; closed in round 6).

| ID | Question | Why it blocks | Owner | Date asked |
|---|---|---|---|---|
| OQ-R1 | Why now, and what happens if the feature is not built? (answer, or decline). Round 2 item 23, not accepted. **UNDECIDED BY USER (2026-11-29): the user chose to leave it unanswered. It stays open; no default is chosen.** | Section 1 | user | 2026-11-28 |

Closed in round 3 (user answers "go with recommendations" for OQ-R50 to OQ-R59; see section 13): OQ-R50 (link shown only in the creation response; token without padding), OQ-R51 (removed member: 404 "link not valid"; counts for the rate limit), OQ-R52 (ON DELETE RESTRICT; memberships kept with ended_at; deleted_at on rooms; no hard delete), OQ-R53 (soft-deleted member: not shown in the member list, not counted toward the cap), OQ-R55 (code names of section 7.2 accepted, except the two codes of REQ-R072, closed in round 4 as OQ-R64), OQ-R56 (letters, digits and the apostrophe; its normalisation part was closed in round 4 as OQ-R66), OQ-R57 (sort rule and the text placement; the order of equal names was closed in round 4 as OQ-R65), OQ-R58 (Origin check on R10 and R11; rate-limit count on R10 only), OQ-R59 (no log line for a join that changes nothing).
OQ-R54 is closed in full by round 4 (see below): its answered parts are REQ-R071 (statuses), REQ-R072 (the 409 and 404 cases) and REQ-R073 (creator sees no leave action). Its open parts were carried into OQ-R63 (statuses) and OQ-R64 (codes), and both are closed in round 4.

Closed in round 4 (user said "go with recommendations" for OQ-R60 to OQ-R67; the answers are recorded in section 13, round 4 entry, with the REQ and AC IDs they changed): OQ-R60 (link dialog after creation), OQ-R61 (new membership row per join; one active row per user and room), OQ-R62 (member count counts active members, as the member list does), OQ-R63 (success statuses and the no-op revoke log rule), OQ-R64 (cannot_remove_creator and not_found; a soft-deleted member is not a member), OQ-R65 (sort by name, then created_at oldest first, then room ID), OQ-R66 (NFC normalisation; apostrophe stored as U+0027), OQ-R67 (well-formed unknown token: 404 invitation_not_valid, counted; malformed token: 400 validation_failed, not counted).

Closed in round 5 (user said "go with recommendation" for OQ-R68 to OQ-R71; the answers are recorded in section 13, round 5 entry, with the REQ and AC IDs they changed): OQ-R68 (rooms with the same name and created_at: room ID, lowest first), OQ-R69 (no token field, or a token that is not text: HTTP 400 validation_failed, not counted for the rate limit), OQ-R70 (malformed token: the join page shows the "link not valid" page; the API status stays HTTP 400 validation_failed), OQ-R71 (the dialog closes with its close control or the Escape key; a click outside does nothing; leaving the room page also ends the dialog).

Closed in round 6 (user said "apply" to the recommendation for OQ-R72; the answer is recorded in section 13, round 6 entry, with the REQ and AC IDs it changed): OQ-R72 (option (i) for both parts: the join page shows the shared "link not valid" page; part (a): a URL with no token after "#", after login; part (b): a request to R10 or R11 with no token field or a non-text token, where the API status stays HTTP 400 validation_failed).

Closed in round 1 (answered; see section 13): OQ-R2 to OQ-R17, OQ-R20 to OQ-R30, OQ-R32 to OQ-R35, OQ-R39, OQ-R40 (round 1 IDs; the decisions are in section 13).

Closed in round 2 (accepted recommendations; see section 13): OQ-R-A, OQ-R-B, OQ-R-C, OQ-R-D, OQ-R-E, OQ-R-F, OQ-R-G, OQ-R-H, OQ-R-I, OQ-R-J, OQ-R-K, OQ-R-L, OQ-R-M, OQ-R-N, OQ-R-O, OQ-R-P, OQ-R-Q, OQ-R-R, OQ-R-S, OQ-R-T, OQ-R-U, OQ-R-V, OQ-R18, OQ-R19, OQ-R31, OQ-R36, OQ-R37, OQ-R38, OQ-R41. Note: round 2 item 23 (OQ-R1) is not closed.

## 13. Decision log
- 2026-11-28, round 0 (user goal, relayed by the orchestrator): the feature lets a user create a room, lets other users join through an invitation link, and lets a user be in several rooms. Recorded as REQ-R001, REQ-R002, REQ-R003.
- 2026-11-28, orchestrator brief (not a user decision): rooms sit on top of login, reuse the auth conventions (requirement IDs, acceptance criteria IDs, error envelope, `/api/v1`), and do not change auth behaviour.
- 2026-11-28, orchestrator brief (not a user decision): the rooms smoke check is part of gate G-run and the smoke gate (section 9, from .orchestrator/state.md).
- 2026-11-28, rooms round 1 (user answers relayed by the orchestrator; approved by the user). Where each answer is recorded: answer 1 (purpose, success measure) section 1, AC-R004; answer 2 (scope) section 2, REQ-R001, R002, R003, R027, R029 to R031, R033; answer 3 (no later phases) section 2; answer 4 (sign-in) REQ-R001, R002; answer 5 (creator is a member) REQ-R004; answer 6 (two roles) REQ-R005; answer 7 (only the creator creates links) REQ-R006; answer 8 (any signed-in user with a valid link joins) REQ-R007; answer 9 (visitor sees login first; name hidden) REQ-R008; answer 10 (own rooms only) REQ-R009; answer 11 (member list: login, name, surname) REQ-R010; answer 12 (7-day lifetime) REQ-R011; answer 13 (no use limit) REQ-R012; answer 14 (revoke and create) REQ-R013, R014; answer 15 (one active link) REQ-R015; answer 16 (member opens own link: no change) REQ-R016; answer 17 (immediate join) REQ-R017; answer 18 (fixed base address) REQ-R019; answer 19 (room name rules) REQ-R020 to R023; answer 20 (names not unique) REQ-R024; answer 21 (member cap 50) REQ-R025; answer 22 (room cap 20) REQ-R026; answer 23 (member can leave) REQ-R027; answer 24 (creator cannot leave) REQ-R028; answer 25 (creator may delete) REQ-R030; answer 26 (dead link page, 404) REQ-R032; answer 27 (screens) REQ-R044; answer 28 (room page after join) REQ-R018; answer 29 (English) REQ-R043; answer 30 (PostgreSQL; no existing data) REQ-R037, R038; answer 31 (routes fixed in section 7) REQ-R047; answer 32 (status codes of the auth set) REQ-R048; answer 33 (no third-party services; link copied by hand) section 7.5; answer 34 (Origin check) REQ-R033; answer 35 (volumes) sections 3 and 8; answer 36 (no numeric performance target) section 8; answer 37 (join rate limit) REQ-R034; answer 38 (log line; token never logged) REQ-R035, R036; answer 39 (browsers) REQ-R046; answer 40 (sign-off; smoke test; HTTPS) section 10, REQ-R045; answer 41 (no flag; revert; add tables only; Docker Compose only; no deadline) REQ-R039 to R042.
- 2026-11-28, rooms round 1 (orchestrator brief, not a user decision): the removal and ownership questions were recorded as open questions. Nothing was decided for them in round 1. Round 2 decided them (below).
- 2026-11-28, rooms round 2 (user accepted the orchestrator's recommendations; relayed by the orchestrator). Each item and where it is recorded:
  - item 1 (routes fixed now, with `/api/v1`; no events or file interfaces): section 7.1; REQ-R047.
  - item 2 (data fields listed now): section 6.
  - item 3 (token: 32 random bytes, base64url; SHA-256 hash only; link `<base address>#<token>`; token in the fragment; never in a path; never logged): REQ-R049, REQ-R050, REQ-R036. Base64url padding: closed by round 3 OQ-R50(b).
  - item 4 (room delete is a soft delete: hide, revoke links, end memberships, keep the row; no purge in v1): REQ-R051.
  - item 5 (removal ends access at once; rejoin with the same link refused): REQ-R052, REQ-R031. Status of the refusal: closed by round 3 OQ-R51.
  - item 6 (after removal, a link created later may be used; no ban list in v1): REQ-R031.
  - item 7 (creator's account soft-deleted: room keeps running with no manager; members keep access and can leave; known v1 limitation, reason: auth has no disable action): section 3, section 5, AC-R031. Not an open question.
  - item 8 ("revoked" means a revoked invitation link): REQ-R032.
  - item 9 (7-day lifetime from link creation): REQ-R011.
  - item 10 (creator may revoke without a new link; no active link is a normal state): REQ-R013, REQ-R058.
  - item 11 (only the creator sees the active link; members see the room and the member list; no-link text; creator labelled): REQ-R010, REQ-R055. Changed in round 3, see the entry below; the dialog after creation was added in round 4.
  - item 12 (full room: 409 "This room is full."; room cap: 409 "You have reached the limit of 20 rooms."; creator counts as one of the 50): REQ-R025, REQ-R026.
  - item 13 (visitor: login first, then the link is checked; dead link after login shows "link not valid"; never told whether a link is valid before login; no join button): REQ-R008, REQ-R017.
  - item 14 (HTTP statuses: non-member 404; non-creator creator-only action 403; creator leave 409; full room 409; room cap 409; Origin refused 403; session ended 401; dead link 404; rate limit 429): REQ-R028, REQ-R025, REQ-R026, REQ-R033, REQ-R032, REQ-R034, section 7.2.
  - item 15 (error codes fixed now; message texts written in the UI step; list of texts): section 7.2 (codes), section 7.3 (texts). Code names: closed by round 3 OQ-R55; the two codes of REQ-R072 were closed in round 4 (OQ-R64).
  - item 16 (page after each action): REQ-R059.
  - item 17 (confirmation before leave, remove, delete, revoke, and creating a new link while an active link exists): REQ-R060.
  - item 18 (rooms list: empty text; name, member count and role; sorted by name; "Only you are in this room..." text): REQ-R061, REQ-R062. Sort rule and text placement: closed by round 3 OQ-R57. Sort ties and member count: closed by round 4 (OQ-R65, OQ-R62).
  - item 19 (cap checked in the same transaction as the join; double submit: UI disables the button, server does not de-duplicate; joining as a member: no change; multi-step actions in one transaction): REQ-R057, REQ-R064, REQ-R016, REQ-R056.
  - item 20 (admin account has no room powers; sees only its own rooms): REQ-R054.
  - item 21 (allowed punctuation . , ! ? ' - ( ) & :; repeated inner spaces collapse to one; length in characters; same rules for rename): REQ-R020, REQ-R021, REQ-R023, REQ-R029. Letters, digits and apostrophe variant: closed by round 3 OQ-R56; normalisation: round 4 OQ-R66 (REQ-R075).
  - item 22 (base address from configuration; default https://localhost:3443; LAN address for phone tests): REQ-R019.
  - item 23 (why now and what happens if not built): not accepted. Stays open as OQ-R1.
  - item 24 (only dead links, 404, count as failed joins for the rate limit): REQ-R034. Endpoints that keep the count: closed by round 3 OQ-R58(b). Unknown and malformed tokens: closed by round 4 OQ-R67.
  - item 25 (log fields: user ID, action, room ID, time; no token; no names; successful actions only; route-name field of auth REQ-055): REQ-R035, REQ-R036. A join that changes nothing: closed by round 3 OQ-R59. A revoke with no active link: closed by round 4 OQ-R63(f).
  - item 26 (smoke test: 10 seconds per request): REQ-R045, AC-R027.
  - item 27 (smoke test data: each run creates new accounts and rooms with unique names through the API; no seed data): REQ-R066.
  - item 28 (migrations: follow auth REQ-058; a down step only if those conventions require one; they do not, because auth REQ-058 is forward-only): REQ-R042, REQ-R067.
  - item 29 (no availability target; accessibility: labelled fields and keyboard use, no formal standard; no privacy rules beyond auth; dozens of users at once): section 8; REQ-R063.
  - item 30 (no budget; team: the user; known risk: a leaked link, handled by revoking it; stack confirmed, no change; users told by hand at rollout): section 9, section 11.
- 2026-11-28, rooms round 2 (spec writer, not a user decision): OQ-R50 to OQ-R59 were added to section 12 because the round 2 decisions leave them unanswered or conflicting. OQ-R50 (items 3 and 11 conflict on the link display after a reload). OQ-R51 (status of a refused rejoin by a removed member). OQ-R52 (ON DELETE and membership end, which auth REQ-058 and item 4 leave open). OQ-R53 (member whose account is deleted). OQ-R54 (success statuses and bodies, and three edge cases not covered by round 2). OQ-R55 (code names). OQ-R56 (letters, digits and apostrophe in room names). OQ-R57 (sort order and text placement). OQ-R58 (route scope of the Origin check and the rate-limit count). OQ-R59 (log line for a join that changes nothing). None has a chosen default.
- 2026-11-28, rooms round 3 (user said "go with recommendations" for OQ-R50 to OQ-R59; relayed by the orchestrator). Each decision and where it is recorded:
  - OQ-R50 (link display; token encoding): the server stores only the hash, so the link is shown only in the response to creating it. The room page shows whether a link is active and when it expires, but not the link. To get a link again the creator creates a new link, which revokes the current one (REQ-R014, REQ-R015, REQ-R060). Token: base64url without '=' padding (REQ-R049). Response R3: the url field is removed (section 7.1). Where the link appears right after creation: round 4 OQ-R60.
  - CHANGE TO ROUND 2 ITEM 11 (round 3 OQ-R50; recorded explicitly). Item 11 said that the creator sees the active link on the room page (the orchestrator quotes this as "the creator sees the active link on the room page"; the spec's round 2 paraphrase reads "only the creator sees the active link"). Changed to: the creator still sees on the room page that a link is active and when it expires, but not the link itself. The link is shown only in the response to its creation. Reason (round 3 OQ-R50): the server stores only a SHA-256 hash of the token (REQ-R049), so it cannot show the link again. The places changed are: REQ-R044, REQ-R055, section 3 (member bullet wording), section 7.1 (R3 response), section 7.3 (texts list items 10 and 11), section 7.4 (room page), AC-R002 (display after reload), AC-R010 (link area). The rule that the creator alone sees the invitation area is unchanged.
  - OQ-R51 (removed member opens the same link): HTTP 404 with the "link not valid" page; counts as a failed join for the rate limit (REQ-R031, REQ-R032, REQ-R034). Derived by the spec writer, not stated by the user: the refusal is returned at R10 (the first call of the join page; the rate-limit count is on R10, round 3 OQ-R58) and also at R11; and "the same link" means a link created before the removal (REQ-R031).
  - OQ-R52 (foreign keys and membership end): ON DELETE RESTRICT for every foreign key (REQ-R068); memberships kept when they end, with ended_at (user's name for the field), and end_reason (named by the spec writer under the grant to name other fields as needed; values left, removed, room_deleted) (REQ-R069); room delete is a soft delete with deleted_at on rooms (REQ-R051); no hard delete of any row (REQ-R070).
  - OQ-R53 (soft-deleted member): not shown in the room member list and not counted toward the 50-member cap (REQ-R074, REQ-R010, REQ-R025).
  - OQ-R54 (success statuses and edge cases): 201 with the room for create (REQ-R001, REQ-R071); 200 for reads (REQ-R071); 200 with the updated room for rename (REQ-R071); 204 for leave and for delete (REQ-R071); 204 with no change for revoke with no active link (REQ-R071); removing the creator's own ID: 409 (REQ-R072); removing a user who is not a member: 404 (REQ-R072); the creator sees no leave action, and the server refuses a leave by the creator with 409 (REQ-R073). Carried into round 4 (OQ-R63 and OQ-R64).
  - OQ-R55 (error code names): the snake_case names of section 7.2 are accepted (section 7.2). The two codes of REQ-R072 were closed in round 4 (OQ-R64).
  - OQ-R56 (room name characters): letters and digits of any script, including accented ones; apostrophe U+0027 and U+2019; the other punctuation as before (REQ-R023). Normalisation: round 4 OQ-R66 (REQ-R075).
  - OQ-R57 (rooms list order and message location): sorted by name, compared as auth REQ-010 compares names (REQ-R061); "Only you are in this room. Share the link to invite people." is shown on the room page (REQ-R062). Order of equal names: round 4 OQ-R65.
  - OQ-R58 (Origin check and rate limit): the Origin check applies to R10 and R11 as well as to the data-changing room routes (REQ-R033). Failed attempts are counted for the rate limit on R10 only, per client IP address and per endpoint (REQ-R034).
  - OQ-R59 (a join that changes nothing): no log line is written (REQ-R035).
  - OQ-R1: unchanged; still open (section 1, section 12).
- 2026-11-28, rooms round 3 (spec writer, not a user decision): the consistency check after the round 3 decisions. Changes that follow from the decisions, not new user answers: R3 no longer returns url (OQ-R50); section 7.1 routes R7 to R11 get their error lists updated for the decisions; R11 no longer lists 429, because R11 keeps no failed-attempt count (REQ-R034, OQ-R58); AC-R018 rewritten for R10; AC-R027 case 5 names R10; section 6 field list gains ended_at, end_reason and the RESTRICT rule. New questions raised: OQ-R60 to OQ-R67 (decided in round 4, below).
- 2026-11-29, rooms round 4 (user said "go with recommendations" for OQ-R60 to OQ-R67; relayed by the orchestrator). Each decision, the REQ and AC IDs it changed, and where the text changed:
  - OQ-R60 (link after creation): a dialog shows the link with a copy button right after the creation. It stays until the creator closes it. After it is closed the link cannot be shown again. A reload does not show it. Changed: REQ-R055 (dialog, copy button, no display after close or reload), REQ-R044 (screen list), REQ-R059 (dialog on the room page), section 5 (link display edge case; the dialog is lost to the creator once closed, and a new link is then needed), section 7.1 (R8 response, dialog), section 7.3 (items 11 and 12), section 7.4 (room page; dialog), section 7.5, AC-R002 (display and no re-display). The creator's dialog closing method is open: OQ-R71.
  - OQ-R61 (rejoin): a new membership row for each join; at most one active row per user and room, enforced by a partial unique index on active rows (ended_at null); earlier rows kept as history. New: REQ-R077. Changed: REQ-R069 (rejoin pointer), REQ-R026 (pointer), section 5 (rejoin edge case), section 6 (room_memberships: joined_at meaning, rows per user and room, removed-member refusal with any row), AC-R016 (new row on rejoin), AC-R026 (index check), AC-R035 (new). CHANGE TO ROUND 2 DERIVATION: section 6 of round 2 said "at most one membership row per room" (spec writer's derivation from REQ-R016, not a user answer). That rule is withdrawn and replaced by this entry.
  - OQ-R62 (member count): memberCount counts active members, the same members as the member list (REQ-R074). Changed: REQ-R061, section 5 (soft-deleted member edge case), section 6 (member count), AC-R006 (bracket closed). The member count in R1, R2 and R4 follows REQ-R061.
  - OQ-R63 (success statuses and no-op revoke): (a) remove a member: 204 (REQ-R071; section 7.1 R7; AC-R016); (b) create or replace an invitation link: 201 with url and expiresAt (REQ-R071; section 7.1 R8; AC-R002; AC-R027 step 2); (c) revoke an active link: 204 (REQ-R071; section 7.1 R9; AC-R010); (d) check: 200 with roomId, roomName, isMember (REQ-R071; section 7.1 R10); (e) join: 200 with joined true for a new member and joined false when already a member (REQ-R071; section 7.1 R11; AC-R004; AC-R007; AC-R027 step 3); (f) revoke with no active link: no log line (REQ-R035; AC-R019; section 5).
  - OQ-R64 (codes for REQ-R072): (a) removing the creator's own user ID: 409 with code cannot_remove_creator (REQ-R072; section 7.2; section 7.1 R7; section 5; AC-R016); (b) removing a user who is not a member: 404 with code not_found (REQ-R072; section 7.2; section 7.1 R7; section 5; AC-R016); (c) a soft-deleted member counts as not a member, so (b) applies (REQ-R072; REQ-R074; section 5; AC-R016).
  - OQ-R65 (order of rooms with equal names): sorted by name (compared as REQ-R061 says), then by created_at, oldest first, then by room ID. Changed: REQ-R061, section 5 (two rooms with the same name), section 7.4 (rooms list), AC-R006. The direction of the room ID sort is open: OQ-R68.
  - OQ-R66 (room name normalisation): the name is normalised to NFC before the checks and before storage, as auth REQ-037 does; an apostrophe is stored as U+0027, whatever was typed (U+0027 or U+2019). New: REQ-R075. Changed: REQ-R023, section 5 (name rejected), section 6 (rooms.name), section 7.4 (create-room form), AC-R020 (checks after normalisation), AC-R034 (new).
  - OQ-R67 (tokens that are not a valid link): (a) a well-formed token that matches no link: HTTP 404 invitation_not_valid, the same page as a dead link (REQ-R032), counted for the rate limit at R10 (REQ-R034); (b) a malformed token (wrong length or characters, or not base64url without '=' padding): HTTP 400 validation_failed, not counted for the rate limit (REQ-R034); (c) as stated in (a) and (b). New: REQ-R076. Changed: REQ-R032, REQ-R034, section 5, section 7.1 (R10 and R11 errors), section 7.2 (codes), section 8 (security), AC-R008 (unknown token), AC-R018 (rate limit cases).
- 2026-11-29, rooms round 4 (spec writer, not user decisions): the consistency check after the round 4 decisions. These changes follow from the decisions or from the rules the spec already had; none is a new user answer:
  - Section 7.1: R10 and R11 gain 400 validation_failed for a malformed token (OQ-R67(b)); R7 gains 409 cannot_remove_creator; success statuses of R7 to R11 are given (OQ-R63), and R11's 200 covers joined true and joined false.
  - Section 7.2: codes cannot_remove_creator (409) and not_found (R7 target) added as in OQ-R64; the malformed-token case is added to validation_failed.
  - Section 6: the index plan. Plain indexes on rooms.creator_user_id, room_memberships.room_id, room_memberships.user_id and room_invitations.room_id, derived from the rule "an index on every foreign key column" (auth REQ-058, approved in round 7). The partial unique index (REQ-R077) does not cover ended rows, so it does not replace the plain indexes.
  - Section 6: room_memberships gets an id column (bigint identity primary key), derived from the key-type rule of section 6 (repo: 0003). The table had no key field before this round.
  - Section 6: the removed-member refusal (REQ-R031) applies if any membership row of the user in the room has end_reason removed, derived after OQ-R61.
  - REQ-R076: the 43-character length of a well-formed token is the length of 32 bytes in base64url without padding (REQ-R049). The length rule is derived from REQ-R049, not a user answer.
  - OQ-R54 (round 3): its open parts were carried into OQ-R63 and OQ-R64 and are closed by this round's entries above.
  - New open questions, none answered: OQ-R68 (direction of the room ID sort, REQ-R061 and OQ-R65); OQ-R69 (request with no token field, REQ-R050 and REQ-R076); OQ-R70 (the page the join page shows for a malformed token, REQ-R032 and REQ-R076); OQ-R71 (what closes the link dialog, REQ-R055). None has a chosen default. OQ-R1 is unchanged.
- 2026-11-29, rooms round 5 (user said "go with recommendation" for OQ-R68 to OQ-R71; relayed by the orchestrator). Each decision, the REQ and AC IDs it changed, and where the text changed:
  - OQ-R68 (order of rooms with the same name and created_at): room ID, lowest first. Changed: REQ-R061, AC-R006, section 5 (two rooms with the same name), section 7.4 (rooms list). Closed.
  - OQ-R69 (request with no token field, or a token that is not a text value, to R10 or R11): HTTP 400 validation_failed, no membership created, not counted for the rate limit, the same as a malformed token (OQ-R67(b)). Changed: REQ-R076, REQ-R034 (the not-counted list), section 5, section 7.1 (R10 and R11 error cells), section 7.2 (validation_failed), section 8 (security), AC-R008 (new case), AC-R018. Closed for the API response. The page the join page shows for these requests: open, OQ-R72.
  - OQ-R70 (join page for a malformed token): the join page shows the same "link not valid" page as a dead link. The status stays HTTP 400 validation_failed, as decided in round 4 (OQ-R67(b)). Changed: REQ-R032 (the HTTP 404 of the page applies to the dead-link cases; a malformed token gets the page with the API status 400), REQ-R076, section 5, section 7.1 (flow paragraph), section 7.3 item 12 (no separate text), AC-R008 (new case). Closed.
  - OQ-R71 (closing the link dialog): the dialog closes with its close control or the Escape key. A click outside the dialog does nothing. Leaving the room page also ends the dialog, and the link can no longer be shown after that. Changed: REQ-R055, section 5 (link display), section 7.4 (room page and dialog entry), section 7.5 (dialog line), AC-R002. Note: the dialog entry is in section 7.4; section 7.5 also mentions the dialog, and both were changed. Closed.
  - Spec writer's consistency changes after round 5 (not user answers; they follow from the four decisions above): section 12 (count is now 2; OQ-R68 to OQ-R71 moved to the closed list); section 7.1 R10 and R11 error cells, section 7.2 validation_failed, and section 8 security bullet (missing and non-text tokens); REQ-R034 (a missing or non-text token is not a failed attempt, following OQ-R69); AC-R008 and AC-R018 (new cases for OQ-R69 and OQ-R70).
  - New open question, raised by the spec writer's round 5 consistency check (not a user answer; open): OQ-R72. Part (a): the page the join page shows when the link has no token after "#". Part (b): the page the join page shows for a request to R10 or R11 with no token field or a token that is not text. OQ-R69 and OQ-R70 decided the API status and the malformed-token page, but not these two cases. Blocks: REQ-R032, REQ-R076, section 7.3 item 12.
  - Derivations kept visible for the read-back (flagged in round 4; not decisions; not changed in round 5): (1) the memberships id column (section 6, room_memberships); (2) plain indexes on rooms.creator_user_id, room_memberships.room_id, room_memberships.user_id and room_invitations.room_id (section 6, index plan); (3) the removed-member refusal applies if any membership row of the user in the room has end_reason removed (section 6; derived after OQ-R61); (4) the 43-character length of a well-formed token, the length of 32 bytes in base64url without padding (REQ-R076, from REQ-R049); (5) the withdrawn one-row rule: the round 2 derivation "at most one membership row per room" is withdrawn and replaced by REQ-R077 (round 4 OQ-R61).
  - Spec writer's wording, not a user answer, in the round 5 changes: REQ-R032 and REQ-R076 say that a malformed token gets the shared page while its API response is HTTP 400; this follows the decided status (OQ-R67(b)) and the decided page (OQ-R70).
  - OQ-R1: unchanged; still open (section 1, section 12).
- 2026-11-29, rooms round 6 (user said "apply" to the recommendation for OQ-R72; relayed by the orchestrator). Option (i) for both parts: the shared "link not valid" page.
  - OQ-R72 part (a) (a link with no token after "#"): the join page shows the "link not valid" page after login, as for a malformed token (OQ-R70). Changed: REQ-R032, REQ-R076, section 5 (no-token URL), section 7.1 (join flow), section 7.3 item 12, AC-R008 (new case: URL with no token). Closed.
  - OQ-R72 part (b) (a request to R10 or R11 with no token field, or with a token that is not text): the API response stays HTTP 400 validation_failed (OQ-R69), and the join page shows the "link not valid" page. Changed: REQ-R032, REQ-R076, section 5, section 7.1 (join flow), section 7.2 (validation_failed line), section 7.3 item 12, AC-R008 (page added to the existing case). Closed.
  - Checked, no change needed: section 7.1 R10 and R11 error cells (they already list the 400 cases under REQ-R076; the page is in the join flow paragraph); AC-R018 (its cases count the rate limit only and do not concern the page).
  - Spec writer's consistency changes after round 6 (not user answers; they follow from the decision above): section 12 (count is now 1, OQ-R1 only; OQ-R72 moved to the closed list); ID note and Sources line (round 6 entries); section 7.2 and section 7.3 wording of the page.
  - Spec writer's derivation, not a user answer: the spec does not state whether the join page calls R10 for a URL with no token after "#". Either way the page is the same: an empty token is a malformed token (length other than 43, REQ-R076) and gets HTTP 400, and a request with no token field gets HTTP 400 (REQ-R076). No HTTP status is given for part (a) itself, because the spec describes no request for it.
  - OQ-R1: unchanged; still open (section 1, section 12). The spec stays DRAFT.
- 2026-11-29, rooms round 7 (user said "leave r1 not answered, no need for that" for OQ-R1; relayed by the orchestrator). The user chose not to answer OQ-R1. Effect:
  - OQ-R1 (why now, and what happens if the feature is not built): UNDECIDED BY USER. It stays open. No answer, purpose text or default is written for it. Changed: section 1 (pointer line), section 12 (count line and OQ-R1 row), the status line, and the Sources line.
  - Spec status: DRAFT_WITH_OPEN_QUESTIONS. The only open question is OQ-R1. The spec is not READY.
  - No other decision was changed in this round. No REQ, AC or section content was added or removed.
