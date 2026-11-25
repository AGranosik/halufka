# Handoff: auth
Status: approved-style (style A, Plain; approved by the user after E3)

Spec: docs/spec/auth.md (READY). Plan: .orchestrator/plan.md, phase E. This file covers step E1 only:
flows, screen inventory, three style directions. Tokens, components, all screens and copy are E2.
Style approval is the user's alone. Nothing here is approved yet.

## Decisions

### D-0 (2026-11-25) Style chosen: A (Plain)
- The user answered "go with a style" and did not name one, so the orchestrator picked A. Reasons: system fonts only (no network, see D-4), lowest learning cost, comfortable density that reads well at 390 px.
- This records the direction for E2 only. It is NOT approval: Status stays "draft" until the user approves the rendered E2/E3 screens.
- The 15 questions below are still open; E2 uses the recommendation for each and marks it.

### D-1 (2026-11-25) Scope of E1
- Written: this file, styles/style-a.html, styles/style-b.html, styles/style-c.html. Nothing else.
- Each style file is standalone: its own token block (same variable names in all three, so E2 can lift one into tokens.css), login screen rendered at desktop width (about 1100 px) and at phone width (390 px), same markup in both.
- Layout responds to the frame width with container queries, not to the browser window, so the two frames show the real phone layout even on a desktop.

### D-2 (2026-11-25) Accessibility checks made for the three directions
- Every text pair and control boundary used in the files was measured with the WCAG relative-luminance formula, light and dark. All pass: body and error text at 4.5:1 or more, control borders and focus rings at 3:1 or more.
- 44 px minimum hit area on every control (inputs, buttons, toggle, links).
- Visible focus ring (3 px) on every focusable element; the header in style C uses a light ring on the dark bar.
- Error status is shown by an icon and text, never by colour alone.
- prefers-color-scheme dark palette and prefers-reduced-motion are honoured in all three.
- Inputs use 16 px text, so iOS Safari does not zoom on focus.

### D-3 (2026-11-25) Copy in E1
- Labels in the style files ("Login", "Password", "Show", "Log in", "Create an account") are placeholders. Final copy is E2.
- The only message text used is the approved REQ-039 text: "The details you entered do not match."
- All UI text is English (REQ-029).

### D-4 (2026-11-25) Fonts
- System font stacks only in all three directions. No network request. Style B adds a serif stack for headings; style C adds a monospace stack. Question Q14 asks whether a Google Fonts link is wanted.

### D-5 (2026-11-25) No self-service "forgot password"
- The spec has no self-service reset (REQ-021, REQ-046). The login screen therefore has no "forgot password" link. See Q11.

## Flows

Notation: Sx = screen (inventory below). "->" = next screen. Status codes are from REQ-062.

### F1 Register (visitor)
1. S1 Login -> "Create an account" -> S2 Register.
2. S2 has login, password, name, surname on one screen. No e-mail field (REQ-001, REQ-003).
3. Submit with validation errors -> 400 -> inline error on each field; stays on S2 (AC-003).
4. Duplicate login -> 409 -> inline error on login field, "This login is already taken" (REQ-012); stays on S2.
   Duplicate name and surname pair -> 409 -> "This name and surname are already registered" (REQ-012); stays on S2.
5. Too many attempts -> 429 -> S13 state on S2 (REQ-027).
6. Success -> account created, logged in automatically (REQ-036) -> S3 Welcome.
7. Double submit (REQ-061): the second submit gets the duplicate-login result on S2; the first account stays. The submit button is disabled while a request is pending, so the UI does not rely on this.

### F2 Log in (user and admin)
1. S1 Login -> enter login and password -> submit.
2. Success (user or admin) -> session cookie set -> S3 Welcome (REQ-013). Only the admin sees the "Admin" link (REQ-063).
3. Wrong login, wrong password, deleted user, or old password during an open reset -> 401 -> S1 alert "The details you entered do not match." (REQ-039, REQ-044, REQ-059). Password field is cleared; login is kept.
4. Too many attempts -> 429 -> S13 state on S1 (REQ-027).
5. Network or server failure -> generic error state on S1 (copy in E2).

### F3 Log out (user and admin)
1. S3 header "Log out" -> this device's session ends only (REQ-014, REQ-038) -> S1 Login.
2. Sessions on other devices keep working (AC-009).

### F4 Admin starts a password reset
1. S3 -> header "Admin" -> S7 User list -> row -> S8 User view (active).
2. "Start password reset" -> all of the user's sessions end at once (REQ-026) and the one-time link is returned -> S10 shows the link once, with "Cancel reset" (REQ-021).
3. The admin hands the link over outside the app. Leaving S10 means the link is not shown again (REQ-021, "once").
4. Replace: from S8 with a reset already open, "Start password reset" again -> S10 with the new link. The old link stops working. No error is shown (REQ-048).
5. Cancel: S8 or S10 "Cancel reset" -> reset cancelled (REQ-047) -> S8 shows no open reset. The link now returns 404 (see F5 step 5).
6. Admin resets own password: same steps from the admin's own row (REQ-021; spec section 3, round 5 OQ-4(2)). Starting it ends the admin's own session too (REQ-026). See Q2.

### F5 User completes a reset
1. The user opens the one-time link -> public reset page, no login needed (REQ-046) -> S4 Identity check.
2. S4 asks for login, name and surname in one window (REQ-022). Submit.
3. Match -> S5 New password (REQ-023). Enter a new password (8 to 128 characters, no white space, different from the current one: REQ-008, REQ-009, REQ-023).
4. Submit -> reset completed, all sessions of the user have ended (REQ-026) -> S1 Login (REQ-050). The user logs in with the new password.
5. Link not valid (cancelled, already used, replaced, or the user is deleted) -> 404 -> S6 Link not valid (REQ-047, REQ-048, REQ-060, REQ-062).
6. Identity mismatch -> 401 -> S4 alert "The details you entered do not match." (REQ-024). Stays on S4.
7. Too many attempts on the check -> 429 -> S13 state on S4 (REQ-027).
8. Password rule failure on S5 -> inline error (copy in E2). Same as the current password -> inline error (REQ-023).
9. The admin starts a new reset while the user is typing (REQ-049): the typed form is not saved. The next submit gets the 404 of step 5.

### F6 Admin lists, views and deletes users
1. S3 -> "Admin" -> S7 User list: login, name, surname, status (active or deleted). No search, sort or paging (REQ-042).
2. Row -> S8 User view (active): login, name, surname, status, registration date. No password is shown or settable (REQ-043).
3. Row with status deleted -> S9 User view (deleted): the same data, read only, no reset or delete actions (REQ-042, REQ-045).
4. Delete: S8 "Delete user" -> S11 confirmation dialog (REQ-020) -> "Delete user" confirmed -> the user's sessions end at once, the user cannot log in, open resets stop (REQ-044, REQ-060) -> back to S7 with the user's status "deleted". No restore (REQ-020).
5. The admin's own row: delete is not offered (REQ-020). See Q8.
6. The admin acts on a user deleted in the meantime: nothing happens and nothing is shown (REQ-045). See Q9.
7. A visitor or a non-admin user opens /admin -> redirected to S1 Login (REQ-019). See Q7 for the logged-in case.

### F7 Session ended
1. A user route is called without a valid session (logout elsewhere, reset started, deletion, 30-day limit, or 7-day idle timeout): 401 (REQ-062, REQ-033, REQ-057).
2. -> S12: the login screen (S1) with a notice that the session has ended. The page shows no data from the old session. See Q6.

## Screen inventory (S1 to S13) mapped to the spec

| ID | Screen | Spec reference | States in E2 |
|---|---|---|---|
| S1 | Log in (users and admin) | REQ-013, REQ-039, REQ-019, REQ-014, REQ-050, AC-007, AC-008, AC-039, AC-040 | default, field entered, 401 alert, loading, 429 (S13), error, session-ended notice (S12), reset-success notice (Q5) |
| S2 | Create account | REQ-001 to REQ-012, REQ-034, REQ-037, REQ-061, REQ-027, AC-001 to AC-006 | default, field errors 400, duplicate 409 (login and pair), loading, 429, error |
| S3 | Welcome | REQ-036, REQ-014, REQ-063, AC-002, AC-039 | loading (skeleton name), normal user, admin (with "Admin" link), error |
| S4 | Reset: identity check (public) | REQ-022, REQ-024, REQ-046, AC-014 | default, 401 alert, loading, 429, link not valid goes to S6 |
| S5 | Reset: new password (public) | REQ-023, REQ-008, REQ-009, AC-014 | default, field errors (length, white space, same as current), loading, error; done goes to S1 |
| S6 | Reset link not valid (public) | REQ-047, REQ-048, REQ-060, REQ-062 (404), AC-017 | one state: message and "Go to log in" link |
| S7 | Admin: user list | REQ-018, REQ-042, REQ-019, AC-012 | loading (skeleton rows), populated (active and deleted rows), empty (only the admin, see Q1), error |
| S8 | Admin: user view (active) | REQ-042, REQ-043, REQ-021, REQ-047, REQ-048, REQ-020, REQ-045, AC-012, AC-013 | no open reset, reset open (see Q3), own account (see Q8), loading, error |
| S9 | Admin: user view (deleted) | REQ-042, REQ-045, AC-012 | read only, status "deleted", no actions, loading, error |
| S10 | Admin: reset started | REQ-021, REQ-026, REQ-047, REQ-048, AC-013 | link shown once with "Cancel reset", copy action (Q12), busy while generating, error (retry) |
| S11 | Admin: delete confirmation dialog | REQ-020, AC-020 | default, busy, error; cancel returns to S8 |
| S12 | Session ended notice | REQ-062 (401), REQ-026, REQ-044, REQ-057, AC-015 | a notice on S1 (see Q6) |
| S13 | Too many attempts (state of S1, S2, S4) | REQ-027, AC-041 | message "Too many attempts. Try again later.", submit disabled until the window ends (see Q13) |

## Unhappy paths (applies to all screens)

| Case | Where it appears | How it is shown |
|---|---|---|
| Empty | S7 list when only the admin account exists | empty-list message in place of rows (copy in E2; see Q1) |
| Loading | S1, S2, S4, S5 submit; S3, S7, S8, S9; S10 link generation | submit button busy and disabled; skeleton rows or placeholders; no layout jump |
| Error (5xx, network, timeout, offline) | every screen | alert on the current screen with a retry action; no data is lost on forms. The spec does not define offline behaviour; it is handled as a network error |
| 429 | S1, S2, S4 | S13 state: approved text "Too many attempts. Try again later.", submit disabled until the window ends (REQ-027) |
| 404 reset link | S4, S5 | S6 Link not valid |
| 401 session ended | any user or admin route | S12: S1 with a notice |
| 403 admin route by non-admin | /admin | no 403 screen; redirect to S1 (REQ-019, REQ-041). See Q7 |
| 400 validation | S2, S5 | inline per field, with text in E2 |
| 409 duplicate | S2 | inline on the login field or on the name and surname fields (REQ-012 text) |
| 403 Origin refused | any data-changing request | should not happen in normal use; shown as the generic error state (REQ-056) |

## Style directions (for GATE 1)

Files: docs/design/auth/styles/style-a.html, style-b.html, style-c.html. Open each in a browser by file path.

| | A - Plain | B - Editorial | C - Compact console |
|---|---|---|---|
| Palette | cool greys, blue primary (#1F5FBF / #7AA8FF dark) | warm paper, deep green primary (#2E5E4E / #8FC7B0), burnt-orange focus | cool slate, dark header bar, teal primary (#00655E / #3CC7BC), amber focus |
| Type pairing | system UI sans only | serif headings (Georgia stack) over system UI sans | system UI sans, monospace for brand and labels |
| Density | comfortable (32 px card padding, 16 px body) | airy (40 px card padding, 17 px body, 1.6 line height) | compact (20 px card padding on phone, 15 px body, 3 rem header) |
| Shape | 10 px radius, soft shadow, bordered inputs | 2 px radius, hairline borders, flat card, green rule above heading | square corners, hard 1 px borders, 4 px top bar on card, no shadow |
| Feel | familiar, lowest learning cost | calm, printed, more personal | dense, tool-like, fits more on a phone |

All three use the same content on the login screen: header with "halufka", heading "Log in", the approved error alert, Login and Password fields, a Show toggle, the primary button, and "Create an account".

## Assumptions to confirm (used where the spec is silent)
- A-1 Single password field on S5 (no confirm field; the spec has none).
- A-2 Starting a reset and cancelling a reset need no confirmation dialog. Only delete has one (REQ-020).
- A-3 A replaced link (REQ-048) shows the same S6 view as a cancelled link (see Q4).
- A-4 The Show toggle on password fields is in scope (a visual aid, not a spec feature).
- A-5 Admin list shows the admin's own row (see Q1).

## Questions for the user (E2 needs these)
Answer "all recommended" to accept every recommendation, or give the numbers you want to change. "Not decided" is allowed for any item; E2 then uses the recommendation and marks it.

1. Admin list and own account: does the admin list include the admin's own row?
   (a) yes, marked as "you", with no delete action (recommended; needed for own reset, REQ-021)
   (b) no, the list shows other users only
   (c) not decided
   Effect: the empty state of S7 is only shown under (b).

2. Admin resets own password: starting the reset ends the admin's own session at once (REQ-026), so the admin is signed out while the link is shown.
   (a) S10 shows the link; the next action sends the admin to S1 with the session-ended notice (recommended)
   (b) S10 shows the link and says that the session has ended, so the link must be copied before leaving
   (c) not decided

3. Reopening a user who has an open reset: the link is shown once (REQ-021), so S8 cannot show it again.
   (a) S8 shows "reset open" with "Cancel reset" and "Start new reset" (which replaces the open link) (recommended)
   (b) S8 can show the open link again (conflicts with "once"; needs a spec change)
   (c) not decided

4. Replaced link (REQ-048) on the reset page. REQ-062 does not name a status for it.
   (a) same S6 view as a cancelled or used link (recommended)
   (b) its own message (copy in E2; status code decided in planning)
   (c) not decided

5. Notices on S1 (login screen): show a one-line notice after a completed reset ("password changed, log in with the new one") and a notice when the session has ended (S12).
   (a) both notices (recommended)
   (b) no notices
   (c) not decided

6. Session ended (S12): how the user is told.
   (a) S1 with a notice (recommended)
   (b) silent redirect to S1
   (c) not decided

7. Logged-in non-admin opens /admin. REQ-019 says "redirected to the login page", which for a logged-in user is odd.
   (a) show S1 as the spec says (recommended; no spec change)
   (b) redirect to S3 Welcome instead (changes REQ-019; needs your approval as a spec change)
   (c) not decided

8. Admin's own row in the user view (S8): the delete action.
   (a) hidden
   (b) visible but disabled, with a short reason (recommended; the reason is visible without hover)
   (c) not decided

9. Admin acts on a user deleted in the meantime (REQ-045 says nothing is shown).
   (a) the view refreshes silently and shows status "deleted" from the data (recommended)
   (b) the view stays as it was until the next manual refresh
   (c) not decided

10. Welcome page (S3), separator between name and surname (REQ-036 leaves it to design).
   (a) a single space, for example "Welcome, Anna Kovacs" (recommended)
   (b) not decided

11. Login screen, forgotten password.
   (a) no helper text (recommended; there is no self-service reset in the spec)
   (b) helper line pointing to the admin (copy in E2)
   (c) not decided

12. Reset link on S10: copy action.
   (a) "Copy link" button beside the link, for handing it over on a phone (recommended)
   (b) select-to-copy only
   (c) not decided

13. Rate limit (S13): what is shown.
   (a) the approved message only; submit disabled until the window ends (recommended; matches the approved text)
   (b) also a countdown from Retry-After (needs one more line of copy)
   (c) not decided

14. Fonts.
   (a) system fonts only, no network (recommended; the default in all three styles)
   (b) allow one Google Fonts family (adds a network request; needs your yes)
   (c) not decided

15. Admin list on a phone width: a row shows login, name, surname and status. Layout:
   (a) stacked cards, one per user (recommended for 390 px)
   (b) a compact list with two lines per user
   (c) not decided
   Note: this is only the list structure. Phone-specific patterns (bottom nav, sheets, thumb zones) are for mobile-designer.

## E2 - tokens, components, screens and copy (style A)
Status: still "draft". E2 is built; nothing is approved. E3 (review at 360 px and 1280 px, unhappy-state check, approval gate) follows.

Files:
- docs/design/auth/tokens.css: tokens (light and dark), base, components (buttons, fields, alerts, notices, badges, facts list, user list, dialog, link box, skeleton). Lifted from style A; the frontend step copies it to frontend/src/styles/.
- docs/design/auth/screens.html: every screen and state (S1 to S11 plus the generic error), each at 1100 px and 390 px. Open the file in a browser.

### D-6 (2026-11-25) Recommended answers applied (E2)
| # | Applied | Note |
|---|---|---|
| Q1 | (a) own row in the admin list, marked "You" | |
| Q2 | (a) S10 shows the link; next action goes to S1 with the session-ended notice | |
| Q3 | (a) "reset open" with "Start new reset" and "Cancel reset" | REQ-069 |
| Q4 | (a) replaced link shows the S6 page | REQ-070; HTTP 404 (OQ-81 decided, round 14) |
| Q5 | (a) both notices on S1 | wording is the E2 copy (OQ-82 decided, round 14) |
| Q6 | (a) S1 with a notice | REQ-072 |
| Q7 | (a) non-admin on /admin sees S1, no spec change | |
| Q8 | (b) delete visible but disabled, with the reason shown as text (user decision, OQ-80, round 13) | see below |
| Q9 | withdrawn: no refresh (user decision, OQ-83, round 13); the "deleted" status shows on next load | see below |
| Q10 | (a) single space: "Welcome, Anna Kovacs" | REQ-036 |
| Q11 | (a) no forgotten-password text | REQ-074 |
| Q12 | (a) "Copy link" button | REQ-075 |
| Q13 | (a) approved message only, submit disabled, no countdown | REQ-076 |
| Q14 | (a) system fonts only, no network | REQ-077 |
| Q15 | (a) stacked cards on the phone; one row per user when wide | |

Both former conflicts are now decided by the user (spec round 13):
- Own row, delete (OQ-80): the delete control is shown disabled, with the reason "You cannot delete your own account." (Q8 (b) as built).
- Refresh after deletion (OQ-83): no refresh. The view is not updated while open; the status "deleted" shows when the admin next loads it (Q9 (a) is withdrawn). No screen change is needed: S9 already shows the deleted state.

### Copy (E2, final unless you change it)
| Where | Text |
|---|---|
| Log in heading / button | Log in |
| Log in foot | No account yet? Create an account |
| Wrong details (REQ-039) | The details you entered do not match. |
| Too many attempts (REQ-027) | Too many attempts. Try again later. |
| Session ended notice (REQ-072) | Your session has ended. Log in again. |
| Password changed notice (REQ-050, REQ-071) | Your password has been changed. Log in with your new password. |
| Show / Hide toggle | Show (aria: Show password); the toggle changes to Hide while the password is shown |
| Logging in (busy) | Logging in… |
| Create account heading / button | Create an account / Create account |
| Create account foot | Already have an account? Log in |
| Login hint | 5 to 30 letters, digits, dot, underscore or hyphen. |
| Login error (400) | Use 5 to 30 letters, digits, dot, underscore or hyphen. |
| Password hint | 8 to 128 characters, no spaces. |
| Password error (400) | Use 8 to 128 characters with no spaces. |
| Name / surname hint | 2 to 50 characters. |
| Name error (400) | Use 2 to 50 letters, spaces, hyphens or apostrophes. |
| Login taken (REQ-012) | This login is already taken |
| Name and surname taken (REQ-012) | This name and surname are already registered |
| Welcome (REQ-036) | Welcome, <name> <surname>. Body: You are logged in. |
| Confirm identity heading | Confirm your identity |
| Confirm identity lead | Enter the login, name and surname of the account. Letter case and accents do not matter. |
| Confirm identity button | Continue |
| Identity mismatch (REQ-024) | The details you entered do not match. |
| New password heading / button | Choose a new password / Save new password |
| New password hint | 8 to 128 characters, no spaces. It must differ from your current password. |
| Same as current (REQ-023) | Choose a password different from your current one. |
| Link not valid (S6) | This link is not valid. The link was used, cancelled or replaced. Ask an administrator for a new link. Button: Go to log in |
| Generic error | Something went wrong. Check your connection and try again. Button: Try again |
| User list | Users. Load error: Users could not be loaded. Try again. |
| Status labels | Active, Deleted, You |
| User view labels | Login, Name, Surname, Status, Registered |
| Buttons (admin) | Start password reset, Start new reset, Cancel reset, Delete user, Back to users |
| Reset open notice | Reset open. The link was shown when it was started and is not shown again. |
| Own account delete reason | You cannot delete your own account. |
| Deleted account notice | This account is deleted. It cannot be changed. |
| Reset link ready (S10) | Reset link ready. Give this link to the user. It is shown once and will not be shown again after you leave this page. Buttons: Copy link, Cancel reset |
| Delete dialog (S11, REQ-020) | Delete this user? Anna Kovacs will not be able to log in, and their sessions end now. The account stays in the list as deleted. This cannot be undone. Buttons: Cancel, Delete user |

Placeholder texts from the backend (400, 403, logout, me) are replaced by the texts above in the frontend step; the backend codes stay the same.

### Component rules for the build (from E2)
- Every control has a 44 px minimum hit area; the focus ring is 3 px.
- Errors: an icon ("!") and text, never colour alone. Badges carry text ("Deleted", "You").
- Field errors: aria-describedby links the hint and the error to the input; aria-invalid on error.
- Disabled submit buttons (429, busy) keep their text, so the reason is still visible next to the alert.
- Dialogs: role="dialog", aria-modal, focus moves into the dialog and returns to the trigger.
- Reset link box: monospace, wraps long text; the copy button is the only way to copy on a phone.
- Dark mode and reduced motion follow the OS setting.

## E3 - review and approval gate (2026-11-25)
Status: approved-style. Approved by the user; style A (Plain) is the design for the frontend.

### What was checked (mockup only)
- Gallery: 40 screens and states, each at two widths, 80 frames in total. Run with `docs/design/auth/screens.html?phone=360&desk=1280`: 0 frames overflow. The gallery counts overflow itself and prints the result at the top.
- Default widths (390 px and about 1100 px): checked in dark mode (OS setting) and light mode. Layout matches in both.
- Contrast: the text and control pairs in tokens.css are at 4.5:1 for text and 3:1 for control boundaries. Measured for E3: danger button 6.57 (light) and 9.23 (dark); success text on success background 6.86 (light) and 7.98 (dark); text on hover 13.92 (light) and 12.31 (dark); muted text 7.55 (light) and 8.27 (dark); control border 4.61 (light) and 5.42 (dark). Disabled text is exempt from the rule; 4.79 (light) and 5.03 (dark) are shown for reference.
- Unhappy states added in E3: S2 submitting, S2 429, S4 submitting, S4 429, S5 submitting, S8 loading, S8 load error, S9 loading, S10 create error (nothing changed, retry), S11 delete error (user stays active, nothing changed, retry).

### Unhappy-path coverage (from the table above)
| Case | Covered by |
|---|---|
| Empty | not shown: Q1 (a) keeps the admin's own row, so the admin list is never empty |
| Loading | S1, S2, S3, S4, S5, S7, S8, S9, S10 and S11 (busy state) |
| Error (5xx, network, timeout) | generic error page; S7, S8, S10, S11 error states. Forms keep their values |
| 429 | S1, S2, S4 |
| 404 reset link | S6 |
| 401 session ended | S1 with the session-ended notice |
| 403 admin route, non-admin | redirect to S1 (no screen; Q7) |
| 400 validation | S2, S5 |
| 409 duplicate | S2 (login field, name field) |
| 403 Origin refused | generic error (should not happen in normal use) |

### Copy added in E3
| Where | Text |
|---|---|
| S2 busy | Creating account… |
| S4 busy | Checking… |
| S5 busy | Saving… |
| S8 load error | This user could not be loaded. Try again. |
| S10 create error | The reset link could not be created. Nothing was changed. Try again. Buttons: Try again, Back to user |
| S11 delete error | The user could not be deleted. Nothing was changed. Try again. |

### Limits of this review
- Only headless Chrome was used. Edge, Firefox and Safari are not checked; those are manual checks (W11).
- No real phone was used. The 390 px and 360 px frames are CSS widths, and the 44 px touch targets are set in CSS, not measured on a device.
- Notice wording (OQ-82) is decided: the E2 copy above is the approved wording.
- OQ-80 and OQ-83 are decided (spec round 13); the design follows them.

### Approval gate
Approve the style and the screens, or list the changes. On approval the status line becomes `approved-style`; nothing else changes. Until then the React work (F1-F3) does not start.

### Not yet done
- No mobile-designer pass yet. It writes its feedback here once it runs.
- The product frontend has not started (F1-F3 waits for approval).

## Feedback for ui-ux-designer
(none yet; mobile-designer writes here)

## Responses
(none yet)

## Next step
Style A (Plain) is picked (D-0). Next: answer the questions above, or reply "all recommended", then E2 builds tokens, components and all screens in style A. Style approval is yours; the status line stays "draft" until you say so.
