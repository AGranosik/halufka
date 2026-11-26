# Auth: login, register, admin panel, password reset (halufka)
Status: READY (no open questions in section 12; unverified assumptions are listed in section 13)
Sources: user goal (round 0, verbatim); user answers to round 1 Q1-Q8 (section 13); user answers to OQ-1..OQ-8 (round 2); user answers to OQ-9..OQ-26 (round 3, verbatim in section 13); user approval of conflicts C-1..C-7 (round 4, reply "yes, provided answers for conflicts are fine"); user approval "approve all" of the recommended answers (round 5, relayed by the orchestrator); round 6 user replies relayed by the orchestrator ("add https for lan testing", "go", "ok", "go with your recommendations"); round 7 user decisions relayed by the orchestrator (reply "approve all" for the listed items, the HTTPS answers, and the declined OQ-22 parts 3 and 4); round 8 user decisions relayed by the orchestrator (reply "approve all" for OQ-42, OQ-55, OQ-57, OQ-61 to OQ-67, with the sub-answers listed in section 13); round 9 user decisions relayed by the orchestrator (reply "approve all" for OQ-68 to OQ-72, with the sub-answers listed in section 13); round 10 user decisions relayed by the orchestrator (reply "approve all" for OQ-73, OQ-74 and OQ-75, with the parts listed in section 13); round 11 user decisions relayed by the orchestrator (reply "approve all" for OQ-76, OQ-77 and OQ-78, with the parts listed in section 13); round 12 decisions relayed by the orchestrator (reply "all recommended" for A1 to A4, B, C, D1 to D5 and E1 to E15, listed in section 13; E1 and E8 conflict, see OQ-80); round 13 user decisions (OQ-80 part 1 "b", part 2 "yes"; OQ-83 "no need to refresh"); repo files consulted: README.md, .gitignore, .env.example, .orchestrator/state.md, compose.yaml, backend/internal/db/migrations/0001_baseline.sql, backend/internal/httpapi/envelope.go, backend/internal/httpapi/health.go, backend/internal/httpapi/middleware.go (accessLog), frontend/default.conf (nginx), frontend/Dockerfile, git HEAD docs/plans/structure-agreement.md (deleted in the working tree; its migration conventions are used through the user's round 7 answer in REQ-058, and its "No bind mounts" note is raised in OQ-57).

## Conflicts (decided in round 4, user-approved; C-3 reversed in round 6; C-6 method decided in round 7)
- C-1: sessions are server-side, stored in PostgreSQL, identified by an HTTP-only cookie. Absolute lifetime 30 days, idle timeout 7 days. Logout ends that device's session only. An admin-started reset ends all of the user's sessions at once. The old design doc rule "no cross-request state" is dropped.
- C-2: delete is in scope, as a soft delete, admin only.
- C-3: local HTTPS is handled outside this feature, as a separate task. The local Docker Compose stack stays HTTP on :3000. HTTPS comes from hosting when deployed to Azure. Narrows the round 3 answer to OQ-20 (original: "a).").
  - REVERSED in round 6 (user reply "add https for lan testing", section 13, OQ-44 part 1): the local Docker Compose stack also serves HTTPS, for LAN testing (REQ-028, REQ-064). The Azure sentence above is unchanged (round 7 OQ-57 part 5, option (a)).
- C-4: the rate limit is counted per client IP address, per endpoint, not per user account.
- C-5: name and surname are on the same registration screen as login and password.
- C-6: no automated mobile test. The user checks the mobile layout manually. [Round 7 OQ-44 part 2: desktop and mobile browsers are checked manually by the user; no automated gate drives a browser.]
- C-7: a responsive web app that works at phone screen widths in real phone browsers. No native app.

## 1. Purpose and context
- Goal (user, round 0, verbatim): "I want to create login/register module for my app. I do not want to provide address email to registrator but login and password only. As additional info I need a Name & Surname as required additional info which has to be unique as well. Add admin panel which resposibility will be manage regisered users as well reset password. When password is reset for user, he need to provide a login,name and surname as validaiton process (in one window) then provide a new password."
- Problem statement (round 5, approved): "Friends need their own accounts to sign in, and the admin manages those accounts and resets passwords."
- Who has the problem: friends (round 5, approved, from the problem statement above).
- Why now, and what happens if we do nothing: user declined to answer (round 7, OQ-22 parts 3 and 4). Omitted from the spec.
- Repo state: the app has no application schema yet; only a no-op baseline migration exists; the next migration file is 0002. The app has a health-check walking skeleton (backend health endpoint, frontend status page, compose stack). [repo: backend/internal/db/migrations/0001_baseline.sql, README.md, compose.yaml]
- Success measure (round 5, approved): all README gates pass, plus the auth smoke cases listed in AC-029. Gates and commands: section 9.
- Cost and time limits (round 3 OQ-25, verbatim "none, it's just side project. count costs from now."): no deadline, no budget limit, no external teams or services, no known risks. Costs to count and how to report them (round 5, approved): agent calls and token usage, reported in `.orchestrator/state.md` and in the final report.
- Facts from the approved answers:
  - No e-mail address is used anywhere in this feature. [round 0; REQ-001]
  - Name and surname are required. [round 0; REQ-003]
  - Name and surname as a pair must be unique, compared ignoring letter case and accents. [round 3 OQ-9; round 5 approved; REQ-004, REQ-010]
  - Login must be unique, compared ignoring letter case and accents. [round 3 OQ-9; round 5 approved; REQ-005, REQ-011]

## 2. Scope
- In scope:
  - Registration with login, password, name and surname, on one screen. [round 0; C-5]
  - Automatic login after a successful registration, then the welcome page. [round 5 OQ-30; round 6 OQ-49 part 3; REQ-036]
  - Login and logout. Logout ends that device's session only. The logout button is in the header. Screen after logout: login screen. [round 3 OQ-15 "logout only"; C-1; round 5 OQ-36(3); round 7 OQ-60 part 9]
  - Several devices logged in for one user at the same time. [round 5 OQ-36(1)]
  - Server-side sessions in PostgreSQL, identified by an HTTP-only cookie named `halufka_session`, 30 days absolute lifetime, 7 days idle timeout. [C-1; round 5 OQ-38, OQ-39]
  - Admin panel at /admin: list users, view a user, start a password reset, cancel a started reset, delete a user (soft delete; a deleted user is shown in the admin list with status "deleted" and hidden everywhere else). The admin can open the view of a deleted user. [round 2 OQ-5(1); round 3 OQ-19; C-2; round 5 OQ-21, OQ-33, OQ-34; round 6 OQ-43 option (a); round 7 OQ-58 (a)]
  - Password reset started by an admin, with a one-time link handed over by the admin, and a public reset page reachable without login. [round 1 Q6 "b"; round 5 OQ-6]
  - Admin can reset their own password through the same reset flow. [round 5 OQ-4(2)]
  - Admin account created by a database script in the repo, with a recovery mode. [round 1 Q4; round 5 OQ-37; round 7 OQ-42]
  - Rate limiter on login, registration and reset check: failed attempts only, per client IP address and per endpoint, fixed 15-minute window. [round 2 OQ-8; C-4; round 5 OQ-8; round 6 OQ-46; round 7 OQ-59]
  - Password storage with Argon2id. [round 3 OQ-11 "a."; round 5 OQ-11; round 6 OQ-51]
  - Rewrite of the application code (backend and frontend). The auth screens replace the frontend status page. [round 2 OQ-1 "b"; round 5 OQ-1]
  - UI and error/validation messages in English. [round 3 OQ-16; round 5 OQ-16]
  - Responsive web app for desktop browsers and for phone screen widths in real phone browsers. No native app. [round 2 OQ-3; C-7; round 5 OQ-3]
  - Local Docker Compose only, for now. [round 3 OQ-17 "a) only for now."]
  - HTTPS on the local Docker Compose stack, for LAN testing with a phone, on port :3443. HTTP on :3000 is kept alongside it. [round 6 user reply "add https for lan testing"; round 7 OQ-57 parts 2, 3; REQ-064]
  - Local HTTPS certificate: a self-signed certificate made by a one-off `certgen` compose service that runs openssl inside a container. Nothing is installed on Windows, and there is no host script. Output folder: `certs/` at the repo root, git-ignored. certgen runs as part of `docker compose up`. If both `tls.crt` and `tls.key` exist in `certs/`, certgen keeps them and exits successfully; it never overwrites; repeated runs are harmless. If only one of them exists, certgen exits with exit code 1 (round 12 D4). Covers localhost, 127.0.0.1 and the LAN address (variable LAN_IP, set as an environment variable in the shell before `docker compose up`; the `.env` option is not used); without LAN_IP it covers localhost and 127.0.0.1 only. When the LAN address changes, the certificate is regenerated with the same steps as renewal: stop the stack with `docker compose down`, delete `certs/`, run `docker compose up`, and reinstall the certificate on the phone (round 12 D3). Validity 825 days. Installed once on the phone. [round 8 OQ-57 (a), (b), (b2), (c); round 9 OQ-68 parts 1-3; round 7 OQ-57 part 1; round 10 OQ-73 parts 1 and 2; REQ-065]
  - nginx config change: nginx sets the X-Real-IP header, sets the X-Forwarded-Proto header to the browser's scheme, and sets X-Forwarded-Host to the original host including the port (round 11 OQ-77). nginx passes the Origin header through unchanged. nginx has the fixed address 172.28.0.10 on a new compose network `halufka-net` (subnet 172.28.0.0/16). The API reads the trusted address from the environment variable `TRUSTED_PROXY_ADDR`. All services join `halufka-net`: db, migrate, api, web and certgen (round 9 OQ-69 part 1). The `web` service is the nginx container (repo: compose.yaml). compose.yaml sets `TRUSTED_PROXY_ADDR` to 172.28.0.10 for the api service (round 9 OQ-69 part 2). [round 8 OQ-55 parts 1-3; round 6 OQ-55 "go"; round 7 OQ-55 part 2; round 10 OQ-74; round 11 OQ-76 (a) and OQ-77; REQ-052, REQ-056]
  - Access log: a route-name field, used for per-endpoint metrics. [round 6 OQ-53 "ok"; REQ-055]
  - Migrations follow all migration conventions listed in REQ-058. [round 7 OQ-1 part 3 (a)]
  - Verification with the auth smoke cases in section 10. [round 5 OQ-14]
- Out of scope:
  - Any use of an e-mail address. [round 0; REQ-001]
  - User changes own password. [round 3 OQ-15]
  - User changes own name or surname. [round 3 OQ-15]
  - User deletes own account. [round 3 OQ-15]
  - Admin actions other than list, view, reset password, cancel reset, delete: edit user, disable or enable user, grant admin, remove admin, change login. [round 5 OQ-5(2)]
  - Admin deletes own account. [round 5 OQ-34(5)]
  - Restore of a deleted user. [round 5 OQ-34(4)]
  - Search, sorting and paging in the admin panel. [round 5 OQ-29(3)]
  - Admin seeing or setting a user's password. [round 5 OQ-29(4)]
  - Audit table for admin actions, and retention rules. [round 5 OQ-18]
  - Social login. [round 5 OQ-23]
  - Two-factor login. [round 5 OQ-23]
  - More than one admin. [round 5 OQ-23]
  - Azure deployment: a separate task. [round 5 OQ-23; round 3 OQ-17]
  - Native mobile app. [C-7]
  - Performance, availability and accessibility targets. [round 3 OQ-14(4); round 5 OQ-14]
- Later phases: Azure deployment is a separate task (round 5 OQ-23). No other later phase is stated.

## 3. Users and roles
- Visitor: any person who enters the site. May register, log in, and open a reset page with a valid link. [round 0; round 1 Q2, verbatim: "Everyone who enter the site."]
- Registered user: logs in with login and password, may log out. Several devices at the same time. [round 0; round 3 OQ-15; round 5 OQ-36(1)]
- Admin:
  - Exactly one admin account at all times. [round 5 OQ-4(1)]
  - Has a name and a surname. [round 5 OQ-4(3)]
  - Can reset their own password through the reset flow. [round 5 OQ-4(2)]
  - Logs in through the same login screen as users. [round 5 OQ-28]
  - Reaches /admin through an "Admin" link in the header, shown to the admin only. [round 7 OQ-60 part 8]
  - Manages registered users and starts password resets. [round 0; round 2 OQ-5(2) "only admin"]
  - Cannot see or set a user's password. [round 5 OQ-29(4)]
  - Cannot delete own account. [round 5 OQ-34(5)]
- Admin creation: a database script stored in the repo, run manually against the database. It asks at the console for the admin's name, surname, login and password (round 7 OQ-42 part 1). The login and password rules apply to the values it sets (round 7 OQ-42 part 2). If an admin already exists, it reports this and does nothing. The `--reset` mode finds the single admin itself and asks only for a new password (round 7 OQ-42 part 3). [round 1 Q4; round 5 OQ-37]. Name and surname rules for the script: REQ-037 (round 8 OQ-42). Effects of `--reset`: REQ-015 (round 8 OQ-61). Uniqueness checks in the script: REQ-015 (round 9 OQ-72 (a)). Soft-deleted records count there (round 10 OQ-75 (a)): see REQ-015.
- Lock-out recovery: if the only admin loses access, the script is re-run in `--reset` mode. [round 5 OQ-4(4), OQ-37]
- Expected number of registered users: about 20. [round 1 Q3; round 5 OQ-3(4)]
- Devices and browsers (round 5, approved): desktop browsers: current Chrome, Edge, Firefox and Safari. Mobile browsers: current Android Chrome and iOS Safari. [round 5 OQ-3(3)]. Checking method: manual check by the user (round 7 OQ-44 part 2). Which screens are checked: every screen in section 7 (round 8 OQ-67).

## 4. Functional requirements

### 4.1 Registration and accounts
- REQ-001 "The system shall not ask for, store, or use an e-mail address in registration, login, or password reset." [round 0]
- REQ-002 "The system shall require a login and a password to create an account." [round 0]
- REQ-003 "The system shall require a name and a surname to create an account, on the same registration screen as the login and the password." [round 0; C-5]
- REQ-004 "The system shall reject a registration whose name and surname pair is already in use, using the comparison in REQ-010." [round 3 OQ-9(1); round 5 approved]
- REQ-005 "The system shall reject a registration whose login is already in use, using the comparison in REQ-011." [round 3 OQ-9(4); round 5 approved]
- REQ-006 "Any visitor shall be able to create an account." [round 1 Q2]
- REQ-007 "The system shall require a login of 5 to 30 characters, made only of the letters A to Z (upper and lower case), digits, dot, underscore and hyphen. Accented letters are not allowed in a login." [round 5 OQ-10 approved; round 6 OQ-47]
- REQ-008 "The system shall require a password of 8 to 128 characters." [round 5 OQ-10 approved]
- REQ-009 "The system shall reject a login or a password that contains white space." [round 3 OQ-10; round 5 OQ-10 approved]
- REQ-010 "The system shall compare name and surname pairs for uniqueness ignoring letter case and ignoring accents (for example 'Jose' and 'José' are the same), with full case folding (so 'ß' and 'ss' are the same) and treating a U+2019 apostrophe as a plain apostrophe (U+0027)." [round 3 OQ-9(2),(3); round 5 approved; round 12 A1, A3]
- REQ-011 "The system shall compare logins for uniqueness ignoring letter case and ignoring accents." [round 5 OQ-9 approved. Logins cannot contain accents (REQ-007), so the accent part has no effect on logins.]
- REQ-012 "When a registration is rejected as a duplicate, the system shall return an error and show the message: 'This login is already taken' for a duplicate login, or 'This name and surname are already registered' for a duplicate name and surname pair." [round 3 OQ-26(1); round 5 OQ-26(1) approved]
- REQ-034 "The system shall count lengths of login, password, name and surname in characters (Unicode code points)." [round 5 OQ-10 approved]
- REQ-035 "The system shall not allow a registration with the login, or with the name and surname pair, of a deleted user." [round 5 OQ-19 and OQ-34(3) approved]
- REQ-036 "After a successful registration the system shall log the new user in automatically and show the welcome page. The welcome page shows the text 'Welcome, <name> <surname>', where <name> is the user's name and <surname> is the user's surname, with a single space between them. The welcome page has no logout button of its own; the logout button of REQ-014 is in the header." [round 5 OQ-30(a) approved; round 6 OQ-49 part 3; round 7 OQ-60 parts 7 and 10; round 8 OQ-64; round 12 E10]
- REQ-037 "The system shall require a name and a surname of 2 to 50 characters each. They may contain letters (including accented letters), spaces, hyphens and apostrophes. The only apostrophes accepted are U+0027 and U+2019; no other apostrophe-like character (for example U+02BC) is accepted. Before validation, the name and surname shall be normalised to Unicode NFC, so that an accent typed as two characters is accepted and equal to the single character. A typographic apostrophe (U+2019) is accepted and shall be stored and compared as a plain apostrophe (U+0027). Leading and trailing white space, including tabs and no-break spaces, shall be trimmed, not rejected. Spaces inside the name or surname are allowed. Inner tabs and inner no-break spaces (U+00A0) are not allowed and are rejected (OQ-79 decided). The rules of this requirement apply to the name and surname only; the login and password rules of REQ-007 to REQ-009 are not changed." [round 5 OQ-10 approved; round 12 A1, A2, A4; scope: Unverified assumptions, round 12, items 1 and 2]
- REQ-061 "When a second registration submit uses the login that the first submit has just created, the second submit shall get the duplicate-login error of REQ-012, and the account of the first submit shall stay." [round 6 OQ-56 (a)]

### 4.2 Login and logout
- REQ-013 "A registered user, and the admin, shall be able to log in with login and password. On successful login the system shall create a session as specified in REQ-032, and show the welcome page of REQ-036. The admin and a normal user get the same welcome page." [round 0; C-1; round 7 OQ-60 part 7]
- REQ-014 "A logged-in user shall be able to log out with the logout button in the header. Logout shall end the session on that device only. After logout the system shall show the login screen. The welcome page has no logout button of its own (round 8 OQ-64 part 1, option (a))." [round 3 OQ-15; C-1; round 5 OQ-36(3); round 7 OQ-60 part 9]
- REQ-038 "The system shall allow one user to be logged in on several devices or browsers at the same time." [round 5 OQ-36(1)]
- REQ-039 "A failed login shall show the message 'The details you entered do not match.'. The same message is used for an unknown login and for a wrong password." [round 5 OQ-31(a) and OQ-8(a) approved]

### 4.3 Admin account and password storage
- REQ-015 "The system shall have one admin account, created by a database script stored in the repo and run manually against the database. The script shall ask at the console for the admin's name, surname, login and password. The login and password rules of REQ-007, REQ-008 and REQ-009 apply to the values the script sets. If an admin already exists, the script shall report it and do nothing. The script's `--reset` mode shall find the single admin itself and ask only for a new password, which the password rules apply to. The name and surname the script sets follow the rules of REQ-037 (round 8 OQ-42). `--reset` ends all sessions of the admin account and cancels any open reset of the admin account (round 8 OQ-61 parts 1 and 2). A cancelled reset's link returns HTTP 404 (REQ-047). The script shall reject a login that is already in use, and a name and surname pair that is already in use, using the comparisons of REQ-011 and REQ-010 and the rules of REQ-004 and REQ-005. Soft-deleted records count as in use for the script: a deleted user's login, and a deleted user's name and surname pair, are reserved, as in REQ-035 (round 10 OQ-75 (a))." [round 1 Q4; round 5 OQ-4(1), OQ-37 approved; round 7 OQ-42 parts 1-3; round 8 OQ-42, OQ-61; round 9 OQ-72 (a); round 10 OQ-75 (a)]
- REQ-040 "The admin account shall have a name and a surname." [round 5 OQ-4(3) approved]
- REQ-016 "The system shall store passwords hashed with Argon2id, with memory 19 MiB, 2 iterations and parallelism 1, using the library default salt length and key length." [round 3 OQ-11 "a."; round 5 OQ-11 approved; round 6 OQ-51 (a)]

### 4.4 Admin panel
- REQ-017 "The admin panel shall be available at the route /admin inside the same React app." [round 1 Q5 "separate route."; round 2 OQ-6]
- REQ-018 "The admin panel shall allow an admin to list users, view a user, start a password reset for a user, cancel a started reset, and delete a user." [round 2 OQ-5(1); round 5 OQ-21 and OQ-33 approved; round 3 OQ-19; C-2]
- REQ-019 "Only an admin shall be able to open the admin panel. A visitor or a non-admin user who opens /admin shall be redirected to the login page." [round 2 OQ-5(2); round 5 OQ-27(1)(a) approved]
- REQ-063 "The header shall show an 'Admin' link to /admin to the admin account only. No other account shall see this link." [round 7 OQ-60 part 8]
- REQ-041 "The server shall return HTTP 401 for an admin API call made without a valid session, and HTTP 403 for an admin API call made by a logged-in non-admin user." [round 5 OQ-27(2) approved; round 6 OQ-48 (a)]
- REQ-042 "The admin list shall show each user's login, name, surname and status. The status is 'active' or 'deleted'. Deleted users stay in the admin list with status 'deleted'. The admin can open the view of any user in the list, including a deleted user. The admin view of a user shall show the user's data and the registration date. The admin panel shall have no search, sorting or paging." [round 5 OQ-29(1)-(3) approved; round 6 OQ-43 option (a); round 7 OQ-58 (a)]
- REQ-043 "The admin panel shall not show or allow setting a user's password." [round 5 OQ-29(4) approved]
- REQ-020 "The admin panel shall allow only an admin to delete a user. The delete shall be a soft delete: the record is kept, the user cannot log in, and the user is hidden everywhere except the admin list, where the status shows 'deleted' (REQ-042). Before the delete, the admin shall confirm it. No restore is possible. An admin cannot delete their own account." [round 3 OQ-19; C-2; round 5 OQ-34(4)-(6) approved; round 6 OQ-43 option (a)]
- REQ-044 "When a user is deleted, all of that user's sessions shall end at once, and the deleted user shall not be able to log in. A login by a deleted user shall return HTTP 401 with the message of REQ-039." [round 5 OQ-34(1),(2) approved; round 7 OQ-60 part 5]
- REQ-045 "When an admin acts on a user who was deleted in the meantime, nothing shall happen and nothing shall be shown." [round 5 OQ-26(4) approved]
- Routing library: a router may be added if needed. [round 2 OQ-5(4) "no, add it if neccessary."]

### 4.5 Password reset
- REQ-021 "An admin shall start a password reset for a chosen user from the admin panel. The system shall show the admin a one-time link, once, and a 'cancel reset' button." [round 1 Q6 "b"; round 2 OQ-6; round 5 OQ-6(2) and OQ-33 approved]. The admin can start a reset for their own account. [round 5 OQ-4(2)]
- REQ-046 "The reset link shall open a public reset page that is reachable without login." [round 5 OQ-6(1) approved]
- REQ-022 "The user shall validate identity by entering login, name and surname in one window. The login shall be compared with the comparison of REQ-011, and the name and surname with the comparison of REQ-010, so that letter case and accents are ignored." [round 0; round 1 Q6 "b" wording; round 5 OQ-6(3) approved; round 12 B]
- REQ-023 "After successful validation the user shall enter a new password. The new password shall follow the password rules of REQ-008 and REQ-009, and shall differ from the user's current password." [round 0; round 5 OQ-35(1),(2) approved]
- REQ-024 "A failed validation shall show the message 'The details you entered do not match.'." [round 1 Q8 "one generic"; round 5 OQ-8(a) approved]
- REQ-025 "A started password reset shall have no expiry time. It stays usable until it is completed, cancelled, or replaced." [round 3 OQ-21 "b."; round 5 approved]
- REQ-047 "An admin shall be able to cancel a started reset. A cancelled reset shall not be completable. The link of a cancelled reset shall return HTTP 404." [round 5 OQ-21 approved; round 7 OQ-60 part 1 (a)]
- REQ-048 "When an admin starts a second reset for a user whose reset is still open, the second reset shall replace the first. The first link shall stop working. No error shall be shown." [round 3 OQ-26(3) "it should not display error"; round 5 OQ-26(3) approved]
- REQ-049 "When an admin starts a reset while the user is typing in a form, the reset shall take effect and the typed form shall not be saved." [round 3 OQ-26(2); round 5 OQ-26(2) approved]
- REQ-050 "After a reset is completed, the user shall be sent to the login screen." [round 5 OQ-32(b) approved]
- REQ-059 "From the start of an admin-started reset, the user's old password shall not work for login, until the reset is completed or cancelled. A login with the old password during an open reset shall fail with HTTP 401 and the message of REQ-039." [round 6 OQ-45 (a); round 7 OQ-60 part 6 (a)]
- REQ-060 "When a user is deleted, every open reset of that user shall stop working. The link of such a reset shall return HTTP 404." [round 6 OQ-52 (a); round 7 OQ-60 part 2 (a)]
- Two-stage flow and link single use: the link completes one reset. After completion it stops working. [round 5 OQ-6(2) "one-time link"]

### 4.6 Session end on reset
- REQ-026 "When an admin starts a password reset for a user, all of that user's sessions shall end at once. When the user completes the reset, all of that user's sessions shall also end." ["at once" read as: the next request with an old session is not accepted as logged in. Round 1 Q7 verbatim "should end at once."; round 2 OQ-7 "a."; C-1; round 5 OQ-7(1),(2) approved]

### 4.7 Rate limiting
- REQ-027 "The system shall count as failed attempts, per client IP address and per endpoint, the following: a failed login (REQ-039); a registration rejected by a validation error (REQ-003 to REQ-011, REQ-037); a registration rejected as a duplicate (REQ-012); a failed reset check (REQ-024). The count is kept on the login, registration and reset-check endpoints, in a fixed 15-minute window that starts at the first failed attempt. A request refused with HTTP 429 shall not be counted. After 5 failed attempts in the window, the next attempt on that endpoint from that client IP address shall get HTTP 429, a Retry-After header, and the message 'Too many attempts. Try again later.' until the window ends." [C-4; round 2 OQ-8 "2)"; round 5 OQ-8(b),(d),(e) approved; round 6 OQ-46; round 7 OQ-59 (1) (b) and (2) (a)]
- REQ-052 "nginx shall set X-Real-IP to the connecting client address and overwrite any X-Real-IP value sent by the client. nginx shall set X-Forwarded-Proto to the scheme the browser used, and shall set X-Forwarded-Host to the original host, including the port, that the browser used (round 11 OQ-77). nginx shall pass the Origin header through unchanged. nginx shall have a fixed address on the compose network. The API shall trust X-Real-IP, X-Forwarded-Proto and X-Forwarded-Host only when the connection comes from that address. The environment variable is named TRUSTED_PROXY_ADDR. The fixed address is 172.28.0.10 on the compose network halufka-net (subnet 172.28.0.0/16). If TRUSTED_PROXY_ADDR is unset or is not a valid address, the API shall trust no address. For any other connection the API shall use the connecting address and ignore X-Real-IP. On that connection the scheme and host the API uses are the connection's own scheme and the Host header the client sent (round 11 OQ-76 (a)). Note: with the variable unset, `go run` on the host works, because a direct connection from the host is not from the trusted address and its connecting address is used. Note (derived from this rule, not a separate requirement): with the variable unset, requests that reach the API through nginx all carry the nginx address as connecting address, so they share one rate-limit count per endpoint. The client address selected by this rule is the one used for the rate limit (REQ-027)." [round 5 OQ-41 approved; round 6 OQ-55 "go"; round 7 OQ-55 part 2; round 8 OQ-55 parts 1-3; round 10 OQ-74 (forwarded scheme and host headers); round 11 OQ-76 (a) and OQ-77]

### 4.8 HTTPS and language
- REQ-028 "The system shall require HTTPS in every deployed environment. This is the Azure sentence of C-3, unchanged. The local Docker Compose stack shall also serve the app over HTTPS for LAN testing, as specified in REQ-064 to REQ-066." [round 3 OQ-20 "a)." (deployed part, C-3); round 6 user reply "add https for lan testing"; round 7 OQ-57 part 5 (a)]
- REQ-064 "The local Docker Compose stack shall serve the app over HTTPS on port :3443 for LAN testing. HTTP on port :3000 shall remain available alongside it. Login over HTTP on :3000: REQ-032 (round 8 OQ-62). The nginx listener port inside the container is left to the planning step; not decided by the user." [round 7 OQ-57 parts 2 and 3 (approved); round 6 user reply]
- REQ-065 "A one-off `certgen` compose service shall create a self-signed certificate for the local HTTPS listener by running openssl inside a container. Nothing is installed on Windows, and there is no host script. The certificate shall be written to `certs/tls.crt` and the key to `certs/tls.key` at the repo root, and git shall ignore that folder (round 12 D1, D4). The certificate shall cover localhost, 127.0.0.1 and the LAN address, which is set as the environment variable LAN_IP in the shell before `docker compose up` (round 10 OQ-73 part 2 (a)). The `.env` file is not used for LAN_IP. LAN_IP is documented in `.env.example` with comments, following the pattern of the existing variables (round 11 OQ-78). `.env` and `.env.*` are git-ignored (repo .gitignore), so this choice commits nothing. The validity shall be 825 days. When the LAN address changes, the certificate is regenerated with the same steps as renewal (round 10 OQ-73 part 1 (a)). The user installs the certificate once on the phone. The certificate reaches the nginx container by bind-mounting `certs/`. This is a deliberate exception to the rule 'No bind mounts (Windows traps)' of the old design doc (git HEAD docs/plans/structure-agreement.md); the exception covers this certificate. certgen runs as part of `docker compose up`, and uses the image `postgres:17-bookworm` (round 12 D2; rationale: Unverified assumptions, round 12, item 6). If neither `tls.crt` nor `tls.key` exists, certgen generates both. If both exist, certgen keeps them and exits successfully; it never overwrites; repeated runs are harmless. If only one of them exists, certgen exits with exit code 1 and does not succeed silently (round 12 D4). If LAN_IP is not given, the certificate covers only localhost and 127.0.0.1. The key file `tls.key` shall have mode 0644, because the nginx image runs as uid 101 and must read it. It is a development-only key, kept in the git-ignored `certs/` folder (round 12 D1). Whether nginx waits for certgen: left to the planning step; not decided by the user. Renewal after the 825-day validity, and a changed LAN_IP: stop the stack with `docker compose down`, delete `certs/`, run `docker compose up`, and reinstall the certificate on the phone. nginx loads the certificate only at container start (round 12 D3)." [round 9 OQ-68 parts 1-5; round 7 OQ-57 part 1 (a); round 8 OQ-57 (a), (b), (b2), (c), (d); round 10 OQ-73 parts 1 and 2; round 12 D1 to D4]
- REQ-066 "The smoke tests and RUN-CHECK shall use the HTTPS address for the auth cases, and the test client shall trust the local certificate. The other checks (health and gate checks) use http://localhost:3000 and http://localhost:8080 (round 8 OQ-65). The HTTPS base address of the auth smoke cases comes from the variable `SMOKE_HTTPS_BASE_URL`. The test client trusts the local certificate through the variable `SMOKE_CA_CERT`, which points at the certificate file; the exact trust approach is left to the planning step (round 9 OQ-71 parts 1-2). SMOKE_HTTPS_BASE_URL and SMOKE_CA_CERT are documented in `.env.example` with comments, following the pattern of the existing variables (round 11 OQ-78)." [round 7 OQ-57 part 4 (approved); round 8 OQ-65]
- REQ-029 "The user interface, and all error and validation messages, shall be in English." [round 3 OQ-16 "english."; round 5 OQ-16 approved]

### 4.9 Deployment, rewrite scope and migrations
- REQ-030 "The feature shall run in local Docker Compose only." [round 3 OQ-17 "a) only for now."]
- REQ-053 "The rewrite shall cover the application code (backend and frontend). It shall not change the compose stack, except for: the nginx configuration change, the fixed nginx address, the TRUSTED_PROXY_ADDR variable and the new network halufka-net in REQ-052; the HTTPS listener and port :3443 in REQ-064; and the certgen service and the bind mount of certs/ in REQ-065. Services on halufka-net: db, migrate, api, web and certgen (round 9 OQ-69 part 1)." [round 5 OQ-1 approved; round 6 user reply and OQ-55 / OQ-44; round 7 OQ-55 part 2, OQ-57]
- REQ-054 "The rewrite shall keep the `/api/v1` prefix, the JSON error envelope `{ error: { code, message, requestId } }`, the health endpoint, Go net/http with pgx, goose migrations, and React with Vite. The frontend status page is replaced by the auth screens." [round 5 OQ-1 approved; repo: backend/internal/httpapi/envelope.go, health.go]
- REQ-058 "Migrations shall follow all migration conventions of the old design doc (git HEAD docs/plans/structure-agreement.md): timestamptz for times; identity columns; snake_case names; explicit constraint names; file names NNNN_verb_object.sql (the baseline 0001_baseline.sql is excepted); primary key and foreign key column types match; explicit ON DELETE on every foreign key; an index on every foreign key column; one concern per migration; forward-only, with no down section; expand/contract only; `CREATE INDEX CONCURRENTLY` needs the goose directive `-- +goose NO TRANSACTION`. The migration tests shall include a blocking advisory-lock test: while a first migration run holds the advisory lock, a second migration run waits until the lock is released (round 12 C; the old design doc, git HEAD docs/plans/structure-agreement.md, lines 165 and 241, defers this test to the first real migration). The test-helper CREATEDB note of the same doc is not a migration rule and is not part of this feature (round 8 OQ-66)." [round 7 OQ-1 part 3 (a) approved; round 6 OQ-1 part 3 for the four named rules; round 12 C]

### 4.10 Audit and logging
- REQ-031 "The system shall not keep an audit table for admin actions and shall not define retention rules for records. Each admin action shall write one structured application log line that records who did it, what was done, and when." [round 3 OQ-18 "no need for tha." (no audit table); round 5 OQ-18 approved (one log line per admin action)]

### 4.11 Metrics
- REQ-055 "Per-endpoint metrics shall come from the existing access log. The access log shall gain a route-name field that identifies the endpoint without the reset-link token. The metrics shall use this field as the per-endpoint key, so that reset-link tokens do not create separate metric keys. There is no metrics endpoint." [round 3 OQ-14(5) "each endpoint metrics"; round 5 OQ-14(5) approved; round 6 OQ-53 "ok". Repo fact: the access log writes one JSON line per request with request_id, method, path, status and duration_ms, and has no route-name field (backend/internal/httpapi/middleware.go). The format of the route-name value falls under OQ-50 part 1 (planning step).]

### 4.12 Sessions
- REQ-032 "The system shall store each login session in PostgreSQL and identify it to the browser with an HTTP-only cookie named `halufka_session`. The cookie shall always have the Secure attribute and SameSite=Lax. Login over plain HTTP on http://localhost:3000 works in browsers that accept Secure cookies on localhost (round 8 OQ-62 approved answer lists Chrome, Edge and Firefox). Safari on that address is not verified and is a manual check (AC-044). Login over plain HTTP at any other address: no special handling; login works only where the browser keeps the Secure cookie. This is a known limitation; the phone uses HTTPS (round 9 OQ-70)." [C-1; round 5 OQ-38(1),(2),(4) approved; round 6: Secure kept; round 8 OQ-62; round 9 OQ-70]
- REQ-033 "A session shall end when 30 days have passed since the login that created it, or when 7 days have passed without any request that carries the session cookie." [C-1; round 5 OQ-39(1),(2) approved]
- REQ-056 "Data-changing requests shall be protected against cross-site request forgery by an Origin check. A data-changing request with no Origin header shall be refused. A data-changing request whose Origin is not accepted by the check shall be refused. Both refusals return HTTP 403 (REQ-062). The accepted origin is the request's own origin: the scheme, host and port the browser sent the request to. There is no fixed list (round 8 OQ-63). Requests reach the API from nginx on the compose network. When the connection comes from TRUSTED_PROXY_ADDR, the API takes the scheme from X-Forwarded-Proto and the host with port from X-Forwarded-Host (REQ-052), and compares the Origin header with that origin. nginx passes the Origin header through unchanged. For a connection that is not from TRUSTED_PROXY_ADDR, the API uses the connection's own scheme and the Host header the client sent, and compares the Origin header with that origin (round 11 OQ-76 (a))." [round 5 OQ-38(3) approved; round 6 OQ-54 (a); round 7 OQ-60 part 3; round 10 OQ-74; round 11 OQ-76 (a)]
- REQ-057 "When a session ends (logout, expiry, idle timeout, reset, or deletion of the user), the system shall delete its session record. No retention is kept." [round 5 OQ-40(1),(2) approved]

### 4.13 Status codes
- REQ-062 "The system shall return: HTTP 400 for a validation error; 409 for a duplicate login or a duplicate name and surname pair; 401 for a failed login (REQ-039), a login by a deleted user (REQ-044), a login with the old password during an open reset (REQ-059), a failed reset check (REQ-024), an admin API call without a valid session (REQ-041), and a call to any user route without a valid session (for example logout); 403 for an admin API call by a logged-in non-admin (REQ-041) and for a data-changing request refused by the Origin check (REQ-056); 404 for an unknown or used reset link, the link of a cancelled reset (REQ-047), the link of a deleted user's reset (REQ-060), and a replaced reset link (REQ-048, REQ-070; OQ-81 decided); 429 for the rate limit (REQ-027)." [round 6 OQ-49 part 1 and OQ-48 (a); round 7 OQ-60 parts 1-6 and 4]

### 4.14 Admin and login screen behaviour (round 12)
- REQ-067 "The admin list shall include the admin's own row, marked 'you'. The list shall show no delete action for that row. The admin's own user view shall show the delete action disabled, with the text 'You cannot delete your own account.'" [round 12 E1 part 1; round 12 E8; round 13 OQ-80 part 1 (b) and part 2 (yes); round 15 (placement)]
- REQ-068 "When an admin starts a password reset for the admin's own account, the one-time link shall stay on screen. The admin's next action shall send the admin to the login screen with the 'session ended' notice of REQ-072. The admin's sessions end as in REQ-026." [round 12 E2]
- REQ-069 "When an admin opens a user who has an open reset, the admin view shall show 'reset open' with the buttons 'Cancel reset' and 'Start new reset'. The one-time link shall not be shown again. 'Cancel reset' is REQ-047; 'Start new reset' is REQ-048." [round 12 E3]
- REQ-070 "When a reset link is replaced by a second reset (REQ-048), the replaced link shall show the same 'link not valid' page as a cancelled or used link. The HTTP status of that response is 404 (OQ-81 decided)." [round 12 E4]
- REQ-071 "The login screen shall show one notice after a reset is completed (REQ-050), and a 'session ended' notice when a session has ended (REQ-072). The wording of both notices is written in the UI design step (OQ-82 decided); the approved wording is in docs/design/auth/handoff.md, section E2 copy." [round 12 E5]
- REQ-072 "When a session ends while the user is on a page, the system shall show the login screen with the 'session ended' notice. The system shall not redirect the user silently." [round 12 E2, E6; scope: Unverified assumptions, round 12, item 3]
- REQ-073 "When a user is deleted while an admin is viewing that user, the admin view is not refreshed. The admin sees the status 'deleted' (REQ-042) when the view is next loaded. An action on that user after the deletion follows REQ-045." [round 12 E9 result; round 13 OQ-83 "no need to refresh"]
- REQ-074 "The login screen shall show no forgotten-password helper text." [round 12 E11]
- REQ-075 "The admin's one-time reset link (REQ-021) shall have a 'Copy link' button. When the link has been copied, the message 'Link copied.' shall be shown. When the clipboard is unavailable or refuses, the message 'The link could not be copied. Select it and copy it yourself.' shall be shown." [round 12 E12; round 15 (messages)]
- REQ-076 "When the request of a form is refused with HTTP 429 (REQ-027), the form shall show the message of REQ-027, and its submit control shall stay disabled until the window ends. No countdown shall be shown." [round 12 E13; scope: Unverified assumptions, round 12, item 5]
- REQ-077 "The web app shall use system fonts only, and shall make no network request for a font." [round 12 E14]
- REQ-078 "On phone widths, the admin list shall show one card per user." [round 12 E15]

## 5. Edge cases and error behaviour
- Duplicate login or duplicate name and surname pair at registration: error and message as in REQ-012, status 409 (REQ-062).
- Double submit of the same registration: the second submit gets the duplicate-login error, and the first submit's account stays (REQ-061). [round 6 OQ-56 (a)]
- Registration with a validation error (for example login of 4 or 31 characters, login with an accented letter, password of 7 or 129 characters, login or password with white space, name or surname outside 2 to 50 characters or with other characters): rejected with status 400 (REQ-062), and counted as a failed attempt (REQ-027). Validation message texts: deferred to the UI design step (section 7).
- Failed login (wrong login or wrong password): REQ-039, status 401 (REQ-062).
- Login by a deleted user: status 401 and the message of REQ-039 (REQ-044).
- Login with the old password during an open reset: status 401 and the message of REQ-039 (REQ-059).
- Failed reset validation: REQ-024, status 401 (REQ-062).
- Rate limit reached: REQ-027 (HTTP 429). Requests refused with 429 are not counted (REQ-027).
- Session ended by logout, reset start or completion, deletion, expiry or idle timeout: the request is not accepted as logged in. A user route called without a valid session: status 401 (REQ-062).
- Non-admin opens /admin: REQ-019. Admin API call without login: 401 (REQ-041). Admin API call by a logged-in non-admin: 403 (REQ-041).
- Reset started but not completed: no expiry (REQ-025). Cancel: REQ-047; link of a cancelled reset returns 404.
- Admin starts a reset while the user is typing: REQ-049.
- Second reset while the first is open: REQ-048.
- Admin acts on a user deleted in the meantime: REQ-045.
- Admin views a user who is deleted by someone else: the view is not refreshed; the status "deleted" shows when the view is next loaded (REQ-073; OQ-83 decided).
- Admin's own row: marked "you" in the admin list, with no delete action in the list for it; the admin's own user view shows the delete action disabled with the text "You cannot delete your own account." (REQ-067; OQ-80 decided; placement: round 15).
- Reset link replaced by a second reset: the "link not valid" page with HTTP 404 (REQ-070; OQ-81 decided).
- Session ends while the user is on a page: login screen with the "session ended" notice, no silent redirect (REQ-072).
- Name or surname with a U+2019 apostrophe, a two-character accent, or leading or trailing white space: REQ-037.
- Form request refused with HTTP 429: the message of REQ-027 and a disabled submit control until the window ends (REQ-076).
- Admin opens the view of a deleted user: shows the data and the registration date (REQ-042).
- Deleted user with an open reset: the reset stops working, and its link returns 404 (REQ-060).
- Deleted user: login, name and surname still block registration (REQ-035). The deleted user cannot log in (REQ-044). Their sessions end at once (REQ-044).
- Admin acting on own account: the admin can reset own password (REQ-021), cannot delete own account (REQ-020).
- Data-changing request with no Origin header, or with a refused Origin: refused with 403 (REQ-056, REQ-062).
- Partial failure, retries, concurrent requests beyond the cases above: not defined. No user answer yet. Not added to the open list as a separate item; if the user wants it specified, it is added as a new question.

## 6. Data model
- User account. Fields: login (unique, REQ-005, REQ-011; 5 to 30 characters, A-Z, a-z, digits, dot, underscore, hyphen, REQ-007), password hash (Argon2id, REQ-016), name and surname (REQ-037, unique as a pair, REQ-004, REQ-010), registration date (shown to admin, REQ-042), status (active or deleted, REQ-042), deleted marker (soft delete, REQ-020). Field names and types: left to the planning step (OQ-50 part 4, decided round 7).
- Uniqueness: login, comparison ignoring case and accents (REQ-011). Name and surname pair, comparison ignoring case and accents (REQ-010). Deleted records still count for these uniqueness checks (REQ-035).
- Admin account: one account (REQ-015), with a name and surname (REQ-040). How it is marked in the data: left to the planning step (OQ-50 part 2, decided round 7).
- Reset: at most one open reset per user (REQ-048). A started reset has no expiry (REQ-025). It can be completed once, cancelled (REQ-047), or replaced (REQ-048), and it stops when the user is deleted (REQ-060). One-time link format, storage (hashed or not), and the reset record fields: left to the planning step (OQ-50 part 3, decided round 7).
- Session record: stored in PostgreSQL (REQ-032). Deleted when the session ends (REQ-057). Field list: left to the planning step (OQ-50 part 4, decided round 7). The 30-day lifetime starts at login (REQ-033); the 7-day idle timeout counts from the last request with the cookie (REQ-033).
- Audit records: none (REQ-031). Structured log lines are written for admin actions (REQ-031).
- Retention: none for records (REQ-031). Session records deleted when ended (REQ-057). Soft-deleted users are kept (REQ-020); no retention period given.
- Migration rules for the tables: REQ-058.
- Existing data: none. [round 3 OQ-12 "no, project is clean."]

## 7. Interfaces
- User-facing screens (React SPA, English):
  - Login screen, used by users and by the admin (REQ-013, REQ-039, REQ-019, round 5 OQ-28). After a normal or an admin login: the welcome page (REQ-013, REQ-036). No forgotten-password helper text (REQ-074). Notices: REQ-071 and REQ-072.
  - Logout button in the header (REQ-014). After logout: the login screen (REQ-014). The logout button is in the header only; the welcome page has none (round 8 OQ-64 part 1).
  - Registration screen: login, password, name and surname on one screen; no e-mail field (REQ-001, REQ-003). After registration: the welcome page (REQ-036).
  - Welcome page: text "Welcome, <name> <surname>", with a single space between name and surname (REQ-036; round 12 E10). No logout button on this page; the logout button is in the header (REQ-014; round 8 OQ-64 part 1).
  - Header "Admin" link to /admin, shown to the admin only (REQ-063).
  - Reset page, public, reached by the one-time link (REQ-046). One window for login, name and surname (REQ-022), then the new-password step (REQ-023). After completion the user is sent to the login screen (REQ-050). A link that is cancelled, or belongs to a deleted user, or is used: HTTP 404 (REQ-062). A replaced link shows the same "link not valid" page as a cancelled or used link (REQ-070; HTTP status open, OQ-81).
  - Admin panel at /admin (REQ-017): user list with login, name, surname and status, deleted users included with status "deleted" (REQ-042); user view with the data and the registration date, also for a deleted user (REQ-042); start reset, which shows the one-time link once with a "cancel reset" button (REQ-021, REQ-047); delete with a confirmation (REQ-020). The admin's own row is marked "you" (REQ-067). The view of a user with an open reset shows "reset open" with "Cancel reset" and "Start new reset" (REQ-069); the one-time link is not shown again. A reset started for the admin's own account keeps the link on screen, and the admin's next action goes to the login screen with the "session ended" notice (REQ-068). The one-time reset link has a "Copy link" button (REQ-075). A user deleted while viewed refreshes to status "deleted" (REQ-073). On phone widths the admin list shows one card per user (REQ-078).
  - Non-admin or visitor who opens /admin: redirected to the login page (REQ-019). A logged-in non-admin who opens /admin sees the login screen (REQ-019; no change).
  - Session ended while on a page: login screen with the "session ended" notice, no silent redirect (REQ-072).
  - Error and validation message texts: approved texts in REQ-012, REQ-024, REQ-027 and REQ-039. Other texts are deferred to the UI design step (round 6 OQ-49 part 2; the texts are not written in this spec): length of login; length of password; white space in login or password; name and surname rules; reset link not valid or cancelled; notice texts (REQ-071; OQ-82).
- Session cookie: named `halufka_session`, HTTP-only, Secure, SameSite=Lax (REQ-032).
- API: `/api/v1` prefix (REQ-054). Error envelope `{ "error": { "code", "message", "requestId" } }` (REQ-054; repo: backend/internal/httpapi/envelope.go). Routes, request and response payloads: left to the planning step, where each owner proposes them (round 6 OQ-50 part 1). This spec keeps the screens, the actions and the status codes (REQ-062).
- Rate-limit response: HTTP 429, Retry-After header, message "Too many attempts. Try again later." (REQ-027).
- Data-changing requests: Origin check (REQ-056); accepted origin: the request's own origin (REQ-056; round 8 OQ-63).
- Frontend: React 19 with Vite, served by nginx on :3000 over HTTP (repo: README.md, frontend/default.conf; compose.yaml maps host port 3000 to the web container). HTTPS listener on :3443 for LAN testing (REQ-064).
- Client IP that the API uses for the rate limit: X-Real-IP, set by nginx, trusted only from nginx's fixed address (REQ-052). Repo fact: frontend/default.conf sets no forwarded header today, so the config changes (REQ-052).
- Access log: one JSON line per request (repo: backend/internal/httpapi/middleware.go). A route-name field is added (REQ-055). Used for per-endpoint metrics.
- Events, files, third-party systems: none. [round 3 OQ-25 "none"]

## 8. Non-functional requirements
- Browsers (REQ-029 and round 5 OQ-3(3)): desktop: current Chrome, Edge, Firefox and Safari. Mobile: current Android Chrome and iOS Safari.
- Browser checks: manual, by the user (round 7 OQ-44 part 2). No automated gate drives a browser. Which screens: every screen in section 7 (round 8 OQ-67).
- Responsive layout: the web app shall work at phone screen widths in real phone browsers. [C-7]. Manual check by the user; no automated mobile test. [C-6]. The phone reaches the app over the LAN HTTPS address (REQ-064).
- Fonts: system fonts only, and no network request for a font (REQ-077).
- Native mobile app: not wanted. [round 2 OQ-3; C-7]
- Scale: about 20 registered users. [round 5 OQ-3(4)]
- Security, password storage: Argon2id, 19 MiB, 2 iterations, parallelism 1, library default salt and key length (REQ-016).
- Security, transport: HTTPS in deployed environments (REQ-028). Local stack: HTTPS on :3443 for LAN testing (REQ-064); HTTP on :3000 kept (REQ-064); login over HTTP: REQ-032 (round 8 OQ-62).
- Security, sessions: HTTP-only, Secure, SameSite=Lax cookie (REQ-032). 30-day absolute lifetime, 7-day idle timeout (REQ-033). Session records deleted when they end (REQ-057).
- Security, abuse: 5 failed attempts per fixed 15-minute window per client IP per endpoint on login, registration and reset check (REQ-027). Client IP from X-Real-IP, trusted only from nginx's fixed address (REQ-052).
- Security, forgery: Origin check on data-changing requests; missing Origin refused with 403 (REQ-056).
- Performance, availability and accessibility targets: none. [round 3 OQ-14(4) "none for now"; round 5 OQ-14 approved]
- Logging: admin actions write one structured log line each (REQ-031). Per-endpoint metrics from the access log with a route-name field (REQ-055).
- Localisation: English (REQ-029).
- Verification: section 10 and section 9 gates.

## 9. Constraints and dependencies
- Stack (kept by the rewrite, REQ-054): PostgreSQL 17; Go with net/http and pgx; goose migrations; React 19 with Vite and Vitest; Docker Compose; nginx in front of the API. [repo: README.md, compose.yaml; round 5 OQ-1 approved]
- Compose stack: not rewritten (REQ-053), except the items listed in REQ-053. Repo (compose.yaml): db (postgres 17, host 127.0.0.1:5432) -> migrate -> api (Go, host port 8080) -> web (nginx, host port 3000 mapped to container 8080). The compose file defines no user-defined network today. The new network halufka-net (subnet 172.28.0.0/16) is a change (REQ-052, REQ-053; round 8 OQ-55). Services on it: db, migrate, api, web and certgen. The api service sets TRUSTED_PROXY_ADDR to 172.28.0.10 in compose.yaml (round 9 OQ-69).
- Sessions are stored in PostgreSQL. [C-1]. The old design doc rule "no cross-request state" is dropped by C-1. The old design doc rule "no sticky sessions" is not covered by any user answer (see Unverified assumptions, section 13).
- Old design doc rule "No bind mounts (Windows traps)" (git HEAD docs/plans/structure-agreement.md): deliberate exception. The certificate folder `certs/` is bind-mounted into the nginx container. The exception covers this certificate (REQ-065; round 8 OQ-57 part (d)).
- Migrations: goose format; next file `0002_...`. [repo: backend/internal/db/migrations/]. Migration rules: REQ-058.
- certgen image: `postgres:17-bookworm` (REQ-065; round 12 D2).
- Deployment: local Docker Compose only, for now. [round 3 OQ-17; REQ-030]. Azure: separate task (round 5 OQ-23).
- Gates (round 5 OQ-14 approved, commands from the repo README and `.orchestrator/state.md`): G-vet `go -C backend vet ./...`; G-lint `go -C backend tool golangci-lint run`; G-unit `go -C backend test ./...`; G-cover (unit and integration with coverage, total coverage 80% minimum); G-fe-check `docker build --target check ./frontend`; G-fe-build `docker build --target runtime ./frontend`; G-smoke `docker compose build`, `docker compose up -d --wait`, `go -C backend test -tags=smoke -count=1 ./smoke/...`, `docker compose down -v`; RUN-CHECK. Ordering: G-cover before G-smoke, never in parallel. Base URL for the auth cases of the smoke tests and RUN-CHECK: the HTTPS address given by `SMOKE_HTTPS_BASE_URL`, with the local certificate trusted through `SMOKE_CA_CERT` (REQ-066; round 9 OQ-71). The trust approach is left to the planning step. Base URL for the other checks: http://localhost:3000 and http://localhost:8080 (round 8 OQ-65), in the variables SMOKE_BASE_URL and SMOKE_API_URL named in the repo README.
- External dependencies: none. [round 3 OQ-25 "none"]
- Deadline: none. Budget limit: none. External teams or services: none. [round 3 OQ-25]
- Known risks: none stated by the user. Noted, not user-stated: a started reset has no expiry (REQ-025), so a link stays usable until it is completed or cancelled (REQ-047). Noted, not verified: login over HTTP on :3000 in Safari (AC-044). Known limitation (round 9 OQ-70): login over plain HTTP at an address other than localhost works only where the browser keeps the Secure cookie; the phone uses HTTPS. Noted, not verified: certgen is a one-off service started by `docker compose up`; its effect on `docker compose up -d --wait` is not checked until the gates run (round 9 OQ-68 part 1). Noted, not verified (round 12 D1): whether the 0644 mode of `tls.key` survives the Windows bind mount (Unverified assumptions, round 12, item 7).
- Cost counting: agent calls and token usage, reported in `.orchestrator/state.md` and in the final report. [round 5 OQ-25 approved]

## 10. Acceptance criteria
Verification method (round 5 OQ-14 approved): the README gates in section 9 pass, and the auth smoke cases listed in AC-029 pass. No automated gate drives a browser (round 7 OQ-44 part 2). Mobile and desktop browser checks: manual, by the user (C-6, OQ-44 part 2).

- AC-001 (REQ-001): Given a visitor on the registration screen, When the form is shown, Then no e-mail field is present.
- AC-002 (REQ-002, REQ-003, REQ-006, REQ-036): Given a visitor, When they submit a registration with a login, password, name and surname that meet REQ-007, REQ-008, REQ-009 and REQ-037, Then an account is created, the user is logged in, and the welcome page with the text "Welcome, <name> <surname>" is shown, with the logout button in the header (round 8 OQ-64 part 1).
- AC-003 (REQ-007, REQ-008, REQ-009, REQ-034, REQ-037, REQ-062): Given the registration form, When the login is 4 characters, or 31 characters, or contains an accented letter, or the password is 7 characters, or 129 characters, or the login or password contains a space, or a name or surname is 1 or 51 characters, Then the registration is rejected with status 400. Validation message texts: deferred to the UI design step.
- AC-004 (REQ-004, REQ-010, REQ-012, REQ-062): Given an account exists with name and surname pair P, When a registration with the same pair P differing only in letter case or accents is submitted, Then the registration is rejected with status 409 and the message "This name and surname are already registered" is shown.
- AC-005 (REQ-005, REQ-011, REQ-012, REQ-062): Given an account exists with login L, When a registration with login L differing only in letter case is submitted, Then the registration is rejected with status 409 and the message "This login is already taken" is shown. Logins cannot contain accents (REQ-007).
- AC-006 (REQ-035, REQ-044): Given a deleted user with login L and pair P, When a registration uses L or P, Then the registration is rejected.
- AC-007 (REQ-013, REQ-032): Given a registered user, When they submit the correct login and password, Then a session is created, and its identifier is sent in an HTTP-only cookie named `halufka_session` with the Secure attribute and SameSite=Lax.
- AC-008 (REQ-013, REQ-039, REQ-062): Given a registered user, When they submit a wrong password, or an unknown login, Then the message "The details you entered do not match." is shown with status 401.
- AC-009 (REQ-014, REQ-038): Given a user logged in on devices D1 and D2, When the user logs out on D1, Then the session on D1 ends and the session on D2 still works.
- AC-010 (REQ-016): Given a registered user, When the stored password is read from the database, Then it is an Argon2id hash, not the plain password, with memory 19 MiB, 2 iterations and parallelism 1.
- AC-011 (REQ-019, REQ-041): Given a logged-in non-admin user, When they open /admin, Then they are redirected to the login page. When the user calls an admin API route, Then the server returns HTTP 403. When a visitor with no session calls an admin API route, Then the server returns HTTP 401.
- AC-012 (REQ-042, REQ-043): Given an admin on /admin, When the admin opens the user list, Then login, name, surname and status are shown, and deleted users are included with status "deleted". When the admin opens a user, Then the user's data and the registration date are shown, and no password is shown. When the admin opens a deleted user, Then the same view is shown.
- AC-013 (REQ-021): Given an admin on /admin, When the admin starts a reset for user U, Then the one-time link is shown once, with a "cancel reset" button.
- AC-014 (REQ-022, REQ-023, REQ-024): Given a reset link for U, When U enters login, name and surname that match, Then U reaches the new-password step. When the new password is shorter than 8 characters, or equal to the current password, Then it is rejected. When login, name or surname do not match, Then the message "The details you entered do not match." is shown with status 401. When login, name or surname differ from the stored values only in letter case or accents, Then they match (REQ-022; round 12 B).
- AC-015 (REQ-026, REQ-050): Given user U has a live session on device D, When an admin starts a reset for U, Then the next request with U's old session cookie is not accepted as logged in. When U completes the reset, Then U is sent to the login screen and all of U's sessions have ended.
- AC-016 (REQ-025): Given a reset was started and not completed, When time passes, Then the reset link is still usable.
- AC-017 (REQ-047, REQ-062): Given a started reset, When the admin cancels it, Then the link can no longer complete the reset, and the link returns HTTP 404.
- AC-018 (REQ-048): Given a reset R1 is open for U, When the admin starts reset R2 for U, Then the link of R1 no longer works, and no error is shown.
- AC-019 (REQ-049): Given U is typing in a form, When the admin starts a reset for U, Then the reset takes effect and the typed form is not saved.
- AC-020 (REQ-020, REQ-044, REQ-043, REQ-042): Given an admin on /admin, When the admin deletes user U after the confirmation, Then U's sessions end at once, U cannot log in, and U is shown in the admin list with status "deleted" and is hidden everywhere else. When the admin tries to delete their own account, Then the delete is refused. Restore is not possible.
- AC-021 (REQ-045): Given an admin acted on U, who was deleted in the meantime, Then nothing happens and nothing is shown.
- AC-022 (REQ-027, REQ-052): Given 5 failed login attempts from client IP X within one 15-minute window, When a 6th login attempt comes from IP X in that window, Then the response is HTTP 429 with a Retry-After header and the message "Too many attempts. Try again later.". When a login attempt comes from IP Y, Then the limit from X does not refuse it.
- AC-023 (REQ-052): Given requests arrive through nginx with different X-Real-IP values, When the limit is counted, Then each X-Real-IP address has its own counter per endpoint.
- AC-024 (REQ-033, REQ-057): Given a session created 30 days ago, When a request carries its cookie, Then the request is not accepted as logged in. Given a session with no request for 7 days, When a request carries its cookie, Then the request is not accepted as logged in. When a session ends, Then its record is deleted.
- AC-025 (REQ-056, REQ-062): Given a logged-in user, When a data-changing request comes with an Origin that the check does not accept, Then the request is refused with HTTP 403. When a data-changing request has no Origin header, Then the request is refused with HTTP 403. Accepted origin: the request's own origin (round 8 OQ-63). On a connection from TRUSTED_PROXY_ADDR the origin is built from X-Forwarded-Proto and X-Forwarded-Host (REQ-052, round 10 OQ-74). On any other connection it is built from the connection's own scheme and the Host header the client sent (round 11 OQ-76 (a)).
- AC-026 (REQ-028, REQ-064): Given the local Docker Compose stack is running, When the LAN HTTPS address on :3443 is requested, Then the app is served over HTTPS. When the HTTP address on :3000 is requested, Then it is still served (REQ-064). Login over :3000: AC-044.
- AC-027 (REQ-031): Given an admin action, When it is performed, Then one structured log line is written with who, what and when, and no audit table is written.
- AC-028 (REQ-055): Given requests to the auth endpoints, When the access log is read, Then each request has a log line with path, status, duration_ms and the route-name field, and reset-link tokens do not create separate metric keys.
- AC-029 (REQ-029, REQ-066, section 10 verification): Given the auth smoke suite, When it runs against the compose stack, Then these flows pass: registration, login, failed login, logout, reset, admin list, admin reset, admin delete. The auth cases use the HTTPS address (REQ-066). All UI text and error messages are in English.
- AC-030 (REQ-053, REQ-054): Given the rewrite, When it is reviewed, Then the compose stack is unchanged except for the items listed in REQ-053, the health endpoint is kept, and the `/api/v1` prefix and error envelope are kept.
- AC-031 (C-6, C-7, section 8, REQ-064): Given a phone-width screen in Android Chrome and iOS Safari, and a desktop in Chrome, Edge, Firefox and Safari, When every screen in section 7 is shown over the LAN HTTPS address, Then the user checks each screen manually and records pass or fail for each browser (round 8 OQ-67).
- AC-032 (section 9 gates): Given the code, When every gate in section 9 is run, Then each exits with code 0.
- AC-033 (REQ-052): Given a client sends its own X-Real-IP header, When the request passes nginx, Then nginx replaces the value with the connecting address, and the API uses that address for the limit.
- AC-034 (REQ-059): Given an admin-started reset is open for U, When U logs in with the old password, Then the login fails with HTTP 401 and the message of REQ-039. When the reset is cancelled, Then the old password works again.
- AC-035 (REQ-060): Given an admin started a reset for U, When the admin deletes U before U completes it, Then the reset link returns HTTP 404 and no longer completes the reset.
- AC-036 (REQ-061): Given a registration was submitted once and the account was created, When the same registration is submitted again with the same login, Then the second submit is rejected with status 409 and the message "This login is already taken", and the first account stays.
- AC-037 (REQ-062, REQ-027): Given the status code rules, When each case is run, Then a validation error returns 400, a duplicate returns 409, a failed login, a login by a deleted user, a login with the old password during an open reset, or a failed reset check returns 401, an unknown, used, cancelled or deleted-user reset link returns 404, an admin API call by a non-admin returns 403, an admin API call without a session returns 401, a user route without a valid session returns 401, a refused Origin returns 403, and the rate limit returns 429.
- AC-038 (REQ-058): Given the migration files, When they are reviewed, Then each follows every rule of REQ-058.
- AC-039 (REQ-013, REQ-036, REQ-063): Given a normal user and the admin, When each logs in, Then both see the welcome page with the text "Welcome, <name> <surname>". Only the admin sees the "Admin" link in the header.
- AC-040 (REQ-014): Given a logged-in user, When the user logs out, Then the login screen is shown.
- AC-041 (REQ-027): Given registration validation errors and duplicate registrations from client IP X, When the count reaches 5 failed attempts within the window, Then the next registration from X gets HTTP 429 with a Retry-After header. Given a request refused with 429, When it is sent, Then it does not increase the count.
- AC-042 (REQ-064, REQ-065): Given no `certs/` folder exists, When `docker compose up` runs with LAN_IP set, Then certgen creates the certificate in `certs/`, the folder is git-ignored, and the certificate file is not tracked by git (round 9 OQ-68 part 1).
- AC-043 (REQ-066): Given the smoke tests and RUN-CHECK, When the auth cases run, Then they use the HTTPS address given by SMOKE_HTTPS_BASE_URL and trust the local certificate given by SMOKE_CA_CERT (round 9 OQ-71). RUN-CHECK uses the HTTPS address for the auth cases.
- AC-044 (REQ-032, REQ-064): Given the local stack is running, When a user logs in at http://localhost:3000 in each desktop browser, Then the login result and whether the next request is accepted as logged in are recorded manually. Safari on that address is not verified and must be checked manually. The result for Chrome, Edge and Firefox is recorded too (round 8 OQ-62).
- AC-045 (REQ-052): Given TRUSTED_PROXY_ADDR is unset, When a request arrives with an X-Real-IP header, Then the header is ignored and the connecting address is used for the rate limit. Given the API is run with `go run` on the host, When it receives a request directly from the host, Then the request is handled with the connecting address (round 8 OQ-55 part 3). A data-changing request on that connection is checked against the connection's own scheme and the Host header the client sent (round 11 OQ-76 (a)).
- AC-046 (REQ-052, REQ-053): Given the compose file, When it is reviewed, Then the network halufka-net with subnet 172.28.0.0/16 is defined, and nginx has address 172.28.0.10 on it (round 8 OQ-55 part 2). Services on it: db, migrate, api, web and certgen. The api service sets TRUSTED_PROXY_ADDR to 172.28.0.10 (round 9 OQ-69). Given the nginx config, When it is reviewed, Then it sets X-Real-IP, X-Forwarded-Proto and X-Forwarded-Host, and passes the Origin header through unchanged (REQ-052, REQ-056; round 11 OQ-77).
- AC-047 (REQ-065): Given certgen ran with LAN_IP set to address L, When the certificate is inspected, Then it covers localhost, 127.0.0.1 and L, and its validity is 825 days (round 8 OQ-57 parts (b2) and (c)).
- AC-048 (REQ-015, REQ-047): Given an admin with a live session and an open reset of the admin's own account, When the script runs in `--reset` mode, Then the admin's sessions end, the open reset is cancelled, and its link returns HTTP 404 (round 8 OQ-61).
- AC-049 (REQ-015, REQ-037): Given the admin script, When the name or surname entered is 1 or 51 characters, or contains a character outside REQ-037, Then the script rejects the value (round 8 OQ-42).
- AC-050 (REQ-065): Given `certs/` already holds `tls.crt` and `tls.key`, When `docker compose up` runs again, Then certgen keeps the existing certificate, exits successfully, and does not change the files. Given LAN_IP is not set and `certs/` holds no certificate, When certgen runs, Then the certificate covers localhost and 127.0.0.1 only (round 9 OQ-68 parts 2 and 3).
- AC-051 (REQ-015, REQ-004, REQ-005, REQ-010, REQ-011): Given an account exists with login L, When the admin script is run with login L differing only in letter case, Then the script rejects the login. Given an account exists with name and surname pair P, When the script is run with P differing only in letter case or accents, Then the script rejects the pair (round 9 OQ-72 (a)). Given a deleted user with login L2 or with name and surname pair P2, When the script is run with L2 or P2, Then the script rejects it (round 10 OQ-75 (a)).
- AC-052 (REQ-065, REQ-066): Given the repo, When `.env.example` is reviewed, Then LAN_IP, SMOKE_HTTPS_BASE_URL and SMOKE_CA_CERT are listed with comments, following the pattern of the existing variables (round 11 OQ-78). When README.md is reviewed, Then it points to `docs/spec/auth.md` and not to `docs/plans/structure-agreement.md` (round 12 D5).
- AC-053 (REQ-037, REQ-010, REQ-012, REQ-062): Given the registration form, When a name or surname is entered with a U+2019 apostrophe (for example O’Neil), Then it is stored with a plain apostrophe (O'Neil). When an accent is typed as two characters (e followed by U+0301), Then it is accepted and equal to the single-character form. When a name or surname has a leading tab or a leading no-break space, Then it is trimmed and not rejected. Given an account with name "Anna" and surname "Strasse", When a registration with name "Anna" and surname "Straße" is submitted, Then it is rejected with status 409 and the message "This name and surname are already registered" is shown (round 12 A1 to A4).
- AC-054 (REQ-058): Given a migration run holds the advisory lock, When a second migration run starts, Then the second run waits until the lock is released (round 12 C).
- AC-055 (REQ-067): Given an admin on /admin, When the admin opens the user list, Then the admin's own row is in the list, marked "you", and the list shows no delete action for it. When the admin opens the admin's own user view, Then the delete action is shown disabled, with the text "You cannot delete your own account." (OQ-80 decided; placement: round 15).
- AC-056 (REQ-068, REQ-026, REQ-072): Given an admin on /admin, When the admin starts a password reset for the admin's own account, Then the one-time link stays on screen. When the admin's next action is sent, Then the login screen is shown with the "session ended" notice, and the admin's sessions have ended.
- AC-057 (REQ-069, REQ-047, REQ-048): Given an admin opens a user with an open reset, Then the view shows "reset open" with the buttons "Cancel reset" and "Start new reset", and the one-time link is not shown.
- AC-058 (REQ-070, REQ-048): Given reset link R1 is open for user U, When the admin starts reset R2 for U, Then R1 shows the "link not valid" page, the same page as a cancelled or used link. The HTTP status of that page is 404 (OQ-81 decided).
- AC-059 (REQ-071, REQ-072, REQ-050): Given a reset is completed, Then the login screen shows one notice about the completed reset. Given a session ends while the user is on a page, Then the login screen is shown with the "session ended" notice, and no silent redirect happens. Wording of the notices: the approved wording in docs/design/auth/handoff.md (OQ-82 decided).
- AC-060 (REQ-073): Given an admin views user U, When U is deleted by someone else, Then the view is not refreshed. When the admin next loads the view of U, Then the status "deleted" is shown (OQ-83 decided: no refresh).
- AC-061 (REQ-074, REQ-075): Given the login screen, Then no forgotten-password helper text is shown. Given the admin's one-time reset link, Then a "Copy link" button is shown. When the link has been copied, Then "Link copied." is shown. When the clipboard is unavailable or refuses, Then "The link could not be copied. Select it and copy it yourself." is shown (round 15).
- AC-062 (REQ-076, REQ-027): Given a form submit refused with HTTP 429, Then the form shows "Too many attempts. Try again later.", the submit control is disabled until the Retry-After window ends, and no countdown is shown.
- AC-063 (REQ-077, REQ-078, AC-031): Given the web app is loaded, When network requests are checked, Then no request is made for a font. Given a phone-width screen, When the admin list is shown, Then each user is one card (manual check, AC-031).
- AC-064 (REQ-065): Given only `tls.crt`, or only `tls.key`, exists in `certs/`, When `docker compose up` runs, Then certgen exits with exit code 1. Given the certificate was generated, When the nginx container reads `tls.key`, Then the file mode is 0644 and the read succeeds.
- AC-065 (REQ-065, AC-047): Given a certificate exists for LAN address A, and LAN_IP is now B, When the stack is stopped with `docker compose down`, `certs/` is deleted, and `docker compose up` runs, Then a new certificate covering B is created (AC-047 applies).

## 11. Rollout and migration
- Existing user data: none. [round 3 OQ-12 "no, project is clean."]
- First migration for this feature: file `0002_...` [repo]. Migration rules: REQ-058.
- The auth screens replace the frontend status page. The health endpoint is kept. [round 5 OQ-1]
- nginx config change (X-Real-IP, X-Forwarded-Proto, X-Forwarded-Host and fixed address, REQ-052, REQ-056), the HTTPS listener on :3443 (REQ-064), and the certgen service and git-ignored `certs/` folder (REQ-065) are part of this feature. The halufka-net network and TRUSTED_PROXY_ADDR (REQ-052) are part of this feature too.
- README.md points to `docs/spec/auth.md`, not to `docs/plans/structure-agreement.md`, which is deleted in the working tree. The current README.md line 14 names the deleted file (repo fact). [round 12 D5]
- Feature flag: not needed. Rollback plan: not needed. Release communication: not needed. [round 3 OQ-24 "no need, clean project."]

## 12. Open questions
Answered questions are recorded in section 13 and removed from this table. Items marked "part" are partly answered.


Deliberately deferred, recorded (not open): the validation and reset-link message texts are written in the UI design step (round 6 OQ-49 part 2, section 7).

## 13. Decision log
Source of the round 5 approval: the orchestrator relayed the user's reply "approve all" and listed the recommended answers. The spec-writer did not receive the user's reply directly. Each item was recorded as "decided (user-approved: approve all)" on the orchestrator's relay. The user should confirm the relay if in doubt.
Source of the round 6 decisions: the orchestrator relayed the user's replies (section entries marked round 6). The spec-writer did not receive the user's replies directly. Items marked "decided (user reply)" are recorded from the relay.
Source of the round 7 decisions: the orchestrator relayed the user's replies (entries marked round 7). The spec-writer did not receive the user's replies directly. Items marked "decided (user reply)" are recorded from the relay.

- 2026-11-25 (round 0, user): goal stated (section 1). Source of REQ-001, REQ-002, REQ-003, REQ-018, REQ-021, REQ-022.
- 2026-11-25 (round 1, user, Q1, verbatim "i want to start completly new."): the user wants a fresh start. Round 2 answer recorded below (OQ-1).
- 2026-11-25 (round 1, user, Q2, verbatim "Everyone who enter the site."): any visitor may create an account. REQ-006.
- 2026-11-25 (round 1, user, Q3, verbatim "It has to work on mobile device. probably 20 registered a t most."): mobile must work. Number of users now approved (round 5 OQ-3(4)).
- 2026-11-25 (round 1, user, Q4, verbatim "admin is created once via some database script which can be run manually."): first admin created by a manually runnable database script. REQ-015.
- 2026-11-25 (round 1, user, Q5, verbatim "separate route."): admin panel on a separate route. REQ-017.
- 2026-11-25 (round 1, user, Q6, answer "b"): reset is started by an admin for a chosen user; the user then completes the check and sets a new password. REQ-021, REQ-022. Wording confirmed in round 5.
- 2026-11-25 (round 1, user, Q7, verbatim "should end at once."): existing logins end at once. REQ-026.
- 2026-11-25 (round 1, user, Q8, verbatim "one generic." and "there should be just rate limitter on endpoint but not per user"): one generic failure message (REQ-024); rate limiter on endpoints, not per user (REQ-027).
- 2026-11-25 (round 2, answer to OQ-1, verbatim "b"): reading: existing code also discarded or rewritten. Approved in round 5 (REQ-053, REQ-054). Migration rules part: round 7, below.
- 2026-11-25 (round 2, answer to OQ-2, verbatim "c. it may be on the same screen."): closed by C-5 (round 4): same screen. REQ-003.
- 2026-11-25 (round 2, answer to OQ-3, verbatim "Its desktop browser only not a mobile app. It's just have to work on mobile screen."): web app in a desktop browser, usable at mobile screen sizes, no native app (C-7). Browsers and users approved in round 5 (section 3, section 8).
- 2026-11-25 (round 2, answer to OQ-4, verbatim "there is only a single admin, created via script in repo via db."): exactly one admin (REQ-039) created by a script in the repo (REQ-015). Round 5 approved: exactly one admin at all times; admin has name and surname; admin can reset own password; lock-out recovery by script `--reset`.
- 2026-11-25 (round 2, answer to OQ-5, verbatim "1) list user, view user, reset password 2) only admin. 3) a. 4) no, add it if neccessary."): actions, access, route form and router rule (REQ-017, REQ-018, REQ-019). Round 5 approved the out-of-scope list.
- 2026-11-25 (round 2, answer to OQ-6, verbatim "admin reaches it via special route /admin, click actions on user and reset his password."): REQ-017 and REQ-021. Round 5 approved: the reset window is reachable without login (REQ-046); the admin hands over a one-time link (REQ-021); round 1 option "b" wording confirmed (REQ-022).
- 2026-11-25 (round 2, answer to OQ-7, verbatim "a."): admin-started reset ends the user's existing sessions at once (REQ-026). Round 5 approved: completion also ends all sessions.
- 2026-11-25 (round 2, answer to OQ-8, verbatim "1) yes 2) general rate-limitter per endpoint i do not want to endpoints to be abused bu user."): generic message (REQ-024); rate limiter per endpoint (REQ-027). Round 5 approved the numbers, endpoints and response (REQ-027, REQ-024, REQ-039). Round 6 counting: REQ-027. Round 7 counting detail: REQ-027.
- 2026-11-25 (round 3, answer to OQ-9, verbatim "1) name + surname 2) yes 3) yes 4) yes."): name and surname as a pair must be unique (REQ-004); letter case and accents ignored for name and surname (REQ-010); login unique (REQ-005). Round 5 approved: login compared ignoring case and accents (REQ-011).
- 2026-11-25 (round 3, answer to OQ-10, verbatim "minimum 5 character for login and 8 for password. cannot contain white spaces."): login and password rules (REQ-007, REQ-008, REQ-009). Round 5 approved the full rules (REQ-007, REQ-008, REQ-034, REQ-037). Round 6 narrowed the login characters (REQ-007).
- 2026-11-25 (round 3, answer to OQ-11, verbatim "a."): Argon2id (REQ-016). Round 5 approved the parameters: 19 MiB, 2 iterations, parallelism 1. Round 6 salt and key length: library defaults (REQ-016).
- 2026-11-25 (round 3, answer to OQ-12, verbatim "no, project is clean."): no existing user data to migrate (section 11). Closed.
- 2026-11-25 (round 3, answer to OQ-13, verbatim "b."): signed token kept by the browser. Superseded by C-1 (round 4): server-side sessions in PostgreSQL with an HTTP-only cookie. Closed.
- 2026-11-25 (round 3, answer to OQ-14, verbatim "1) Unit tests, e2e tests are passing. 2) specify what do you mean 3) no need i will check manually. 4) none for now 5) each endpoint metrics."): round 5 approved: success = README gates plus auth smoke cases; no browser UI suite; no performance, availability or accessibility targets; metrics from the existing access log (section 9, section 10, REQ-055). Round 6 metrics key: REQ-055 (route-name field).
- 2026-11-25 (round 3, answer to OQ-15, verbatim "logout only."): logout in scope (REQ-014). Changing own password, changing own name or surname, and self-deletion out of scope (section 2). Closed.
- 2026-11-25 (round 3, answer to OQ-16, verbatim "english."): UI in English (REQ-029). Round 5 approved: error and validation messages in English too.
- 2026-11-25 (round 3, answer to OQ-17, verbatim "a) only for now."): local Docker Compose only (REQ-030). Closed. Azure: separate task (round 5 OQ-23).
- 2026-11-25 (round 3, answer to OQ-18, verbatim "no need for tha."): no audit table (REQ-031). Round 5 approved: no retention rules; each admin action writes one structured app-log line.
- 2026-11-25 (round 3, answer to OQ-19, verbatim "only admin can remove user (soft delete)."): only an admin can delete a user; soft delete (REQ-020). Round 5 approved: a deleted login cannot be registered again (REQ-035).
- 2026-11-25 (round 3, answer to OQ-20, verbatim "a)."): HTTPS in every environment, including local (original answer). Narrowed by C-3 (round 4): deployed environments only. Reversed for the local stack in round 6 (OQ-44 part 1); HTTPS on :3443 decided in round 7 (REQ-064).
- 2026-11-25 (round 3, answer to OQ-21, verbatim "b."): a started reset has no expiry (REQ-025). Round 5 approved: an admin can cancel a started reset (REQ-047).
- 2026-11-25 (round 3, answer to OQ-22, verbatim "i do not understand."): question reworded and re-asked. Round 5 approved the problem statement (section 1). Round 7: parts 3 and 4 declined by the user (see below).
- 2026-11-25 (round 3, answer to OQ-24, verbatim "no need, clean project."): no feature flag, no rollback plan, no release communication (section 11). Closed.
- 2026-11-25 (round 3, answer to OQ-25, verbatim "none, it's just side project. count costs from now."): no deadline, no budget limit, no external teams or services, no known risks (section 9). Round 5 approved: costs to count are agent calls and token usage, reported in `.orchestrator/state.md` and the final report.
- 2026-11-25 (round 3, answer to OQ-26, verbatim "1) should throw error and display message. 2) it should reset password. 3) it should not display error. 4) nothing happens."): round 5 approved: (1) duplicate messages (REQ-012); the double-submit reading is decided in round 6 (REQ-061); (2) REQ-049; (3) REQ-048, replacement of the first reset; (4) REQ-045, nothing shown.
- 2026-11-25 (round 3 follow-up, spec-writer): OQ-27 to OQ-33 asked. OQ-34 to OQ-37 added as round 3 questions.
- 2026-11-25 (round 4, user approval reply to the conflicts, verbatim "yes, provided answers for conflicts are fine"): the user approved conflicts C-1 to C-7 as written in the Conflicts section. C-3 was reversed in round 6 (below). The other conflicts are unchanged.
- 2026-11-25 (round 4, spec-writer): labels corrected; new questions OQ-38 to OQ-41 added (cookie attributes, session timing, session records, client IP).
- 2026-11-25 (round 5, orchestrator relay of user reply "approve all"): decided (user-approved: approve all). Each item below was in the orchestrator's list of recommended answers.
  - OQ-1 (decided, except part 3, open): keep the compose stack, `/api/v1` prefix, JSON error envelope, Go net/http and pgx, goose migrations, React and Vite, and the health endpoint. The frontend status page is replaced by the auth screens. The rewrite covers the application code (backend and frontend), not the compose stack. REQ-053, REQ-054. Round 6 changed the compose stack rule for the nginx change and the HTTPS listener (REQ-053). Part 3 decided in round 7 (below).
  - OQ-3: desktop browsers current Chrome, Edge, Firefox and Safari. Mobile browsers current Android Chrome and iOS Safari. About 20 registered users. Section 3, section 8.
  - OQ-4: exactly one admin at all times. The admin can reset own password through the reset flow. The admin has a name and surname. If the only admin loses access, the admin script is re-run in `--reset` mode (OQ-37). REQ-015, REQ-039, REQ-040. Script inputs: round 7 (below).
  - OQ-5: out of scope: edit user, disable or enable user, grant admin, remove admin, change login. Section 2.
  - OQ-6: the reset window is reachable without login. The admin starts a reset and gets a one-time link, which the admin hands to the user. The link opens a public reset page where the user enters login, name and surname, then the new password. Round 1 option "b" wording confirmed. REQ-021, REQ-022, REQ-046.
  - OQ-7: when the user completes a reset, all their sessions end too. "At once" means the next request with the old session is rejected. The orchestrator's reading is confirmed by the user's approval. REQ-026.
  - OQ-8: rate limit 5 attempts per 15 minutes per client IP per endpoint, on login, registration and reset check. When the limit is hit: HTTP 429, a Retry-After header, and the message "Too many attempts. Try again later.". Generic reset failure text: "The details you entered do not match." The generic login failure text is the same. REQ-024, REQ-027, REQ-039.
  - OQ-9: name and surname unique as a pair, compared case-insensitively and accent-insensitively. Login unique, compared case-insensitively and accent-insensitively. REQ-004, REQ-005, REQ-010, REQ-011.
  - OQ-10: login 5 to 30 characters, no spaces. Password 8 to 128 characters; no spaces. Name and surname 2 to 50 characters: letters including accented letters, spaces, hyphens, apostrophes; leading and trailing spaces trimmed; inner spaces allowed. Lengths counted in characters (code points). REQ-007, REQ-008, REQ-009, REQ-034, REQ-037. Login letters: round 6 (below).
  - OQ-11: Argon2id with 19 MiB memory, 2 iterations, parallelism 1. REQ-016. Salt and key length: round 6 (below).
  - OQ-14: success = all README gates pass, plus auth smoke cases: registration, login, failed login, logout, reset, admin list, admin reset, admin delete. No browser-driven UI suite. No performance, availability or accessibility targets. Per-endpoint metrics from the existing access log; no metrics endpoint. Section 9, section 10, REQ-055.
  - OQ-16: all error and validation messages are in English. REQ-029.
  - OQ-18: no audit table and no retention rules. Each admin action writes one structured app-log line (who, what, when). REQ-031.
  - OQ-19: a deleted login cannot be registered again. REQ-035.
  - OQ-21: an admin can cancel a started reset. REQ-047.
  - OQ-22 (part): problem statement "Friends need their own accounts to sign in, and the admin manages those accounts and resets passwords." Section 1. Parts 3 and 4: see round 7.
  - OQ-23: out of scope in addition to the existing list: social login, two-factor login, Azure deployment (a separate task), more than one admin. Section 2.
  - OQ-25: costs to count: agent calls and token usage. Reported in `.orchestrator/state.md` and in the final report. Section 9.
  - OQ-26: duplicate registration messages (REQ-012). A reset started while the user is typing: the reset takes effect and the typed form is not saved (REQ-049); the user's sessions end (REQ-026). A second reset while the first is open: replaces the first, the old link stops working, no error shown (REQ-048). An admin acting on a deleted user: nothing happens, nothing is shown (REQ-045).
  - OQ-27: a non-admin opening /admin is redirected to the login page (REQ-019). The server returns 403 on admin API calls by a logged-in non-admin (REQ-041); round 6 adds 401 for no session.
  - OQ-28: the admin logs in through the same login screen as users (section 3, section 7).
  - OQ-29: admin list shows login, name, surname and status. Admin view adds registration date. No search, sorting or paging. An admin cannot see or set a user's password (REQ-042, REQ-043). Deleted-user display: round 6 OQ-43 (below).
  - OQ-30: after registration the user is logged in automatically (REQ-036). Screen shown next: round 7 OQ-60 part 10 (below).
  - OQ-31: a failed login shows the same generic message as the reset check (REQ-039).
  - OQ-32: after a completed reset the user is sent to the login screen (REQ-050).
  - OQ-33: after starting a reset, the admin sees the one-time link (shown once) and a "cancel reset" button (REQ-021).
  - OQ-34: a soft-deleted user's sessions end at once (REQ-044); a deleted user cannot log in (REQ-044); the deleted login, name and surname still block new registration (REQ-035); no restore (section 2); an admin cannot delete their own account (REQ-020); the admin confirms before a delete (REQ-020); soft delete means hidden, record kept (REQ-020).
  - OQ-35: the new password in a reset follows the registration password rules, and must differ from the current password (REQ-023).
  - OQ-36: one user can be logged in on several devices at once (REQ-038); logout ends only that device's session (REQ-014); the logout button is in the header (REQ-014).
  - OQ-37: the admin script asks for the admin login and password at the console (REQ-015). If an admin already exists, it reports this and does nothing (REQ-015). A `--reset` mode sets a new password for the existing admin (REQ-015). Round 7 changed the inputs (below).
  - OQ-38: the session cookie always has the Secure attribute (REQ-032). SameSite=Lax (REQ-032). Data-changing requests are protected by an Origin check (REQ-056). Cookie name `halufka_session` (REQ-032). Accepted origins: OQ-63 (round 7).
  - OQ-39: the 30-day absolute lifetime starts at login. Any request carrying the session cookie resets the 7-day idle timeout (REQ-033).
  - OQ-40: when a session ends (logout, expiry, reset, deletion), its record is deleted. No retention (REQ-057).
  - OQ-41: the client IP for the rate limit is the original client address from a forwarded header, trusted only when the request comes from nginx. The nginx config must set the header (REQ-052). Header name and trust rule: round 6 (below); address details: round 7 (below).
- 2026-11-25 (round 5, spec-writer, consistency fixes made while recording the approvals):
  - REQ-031 rewritten. The old wording "shall not record audit records" conflicted with the approved log line per admin action (OQ-18). Now: no audit table, one structured log line per admin action.
  - REQ-027 filled with the approved numbers, endpoints and response (was "per endpoint, numbers open").
  - REQ-023 filled with the approved password rules and the rule that the new password differs from the current one.
  - REQ-026 extended: completion of a reset also ends all sessions (OQ-7(1)).
  - REQ-018 extended with cancel reset (OQ-21), and REQ-021 with the one-time link and admin's own reset (OQ-4(2), OQ-6, OQ-33).
  - REQ-019 and REQ-041 filled with the non-admin behaviour (OQ-27).
  - REQ-020 and REQ-044 filled with the soft delete rules (OQ-34). REQ-035 added (OQ-19, OQ-34(3)).
  - Repo fact recorded: the access log has method and path, and no route name (middleware.go). OQ-53 asked for the key (round 6).
  - Repo fact recorded: frontend/default.conf sets no forwarded header today (REQ-052).
- 2026-11-25 (round 5, spec-writer, new questions added): OQ-42 (admin script inputs), OQ-43 (admin list vs "hidden"), OQ-44 (phone check and Secure cookie over HTTP; desktop browser check method), OQ-45 (login during an open reset), OQ-46 (rate limit counting), OQ-47 (accented letters in login), OQ-48 (admin API without login), OQ-49 (status codes, validation texts, screen after registration), OQ-50 (routes and payloads, admin marker, reset link storage), OQ-51 (Argon2id salt and key length), OQ-52 (deleted user with an open reset), OQ-53 (metrics key), OQ-54 (Origin header missing), OQ-55 (forwarded header name and trust rule), OQ-56 (double submit of registration).

### Round 6 (user replies relayed by the orchestrator)
- 2026-11-25 (round 6, OQ-44 part 1, user reply "add https for lan testing"): decided (user reply). The local Docker Compose stack serves HTTPS for LAN testing. This reverses the approved C-3 for the local stack. Port, certificate and test base URL: round 7 (below).
- 2026-11-25 (round 6, OQ-43, user option (a)): decided (user reply). Deleted users stay in the admin list with status "deleted" and are hidden everywhere else. REQ-020, REQ-042. Round 7 OQ-58 for the view of a deleted user (below).
- 2026-11-25 (round 6, OQ-55, user reply "go" with the recommendation): decided (user reply). nginx sets X-Real-IP to the connecting address and overwrites any value the client sends. The API trusts X-Real-IP only when the connection comes from nginx. The nginx config change is part of this feature. REQ-052, REQ-053. Address details: round 7 (below).
- 2026-11-25 (round 6, OQ-53, user reply "ok" with the recommendation): decided (user reply). The access log gains a route-name field, used for per-endpoint metrics, so that reset-link tokens do not create separate metric keys. REQ-055. Format of the route-name value: under OQ-50 part 1.
- 2026-11-25 (round 6, OQ-1 part 3, "go with your recommendations"): decided (user reply) for the four rules named in the relay: timestamptz, snake_case names, explicit ON DELETE on foreign keys, forward-only. Extended in round 7 to all conventions (below).
- 2026-11-25 (round 6, OQ-45, "go with your recommendations"): decided (user reply). While an admin-started reset is open, the old password stops working until the reset is completed or cancelled. REQ-059. Status and message: round 7 OQ-60 part 6 (below).
- 2026-11-25 (round 6, OQ-46, "go with your recommendations"): decided (user reply). The rate limit counts failed attempts only, in a fixed 15-minute window that starts at the first failure. REQ-027. Counting detail: round 7 (below).
- 2026-11-25 (round 6, OQ-47, "go with your recommendations"): decided (user reply). Login uses A-Z, a-z, digits, dot, underscore and hyphen only. No accents in login. Login uniqueness stays case- and accent-insensitive (REQ-011). REQ-007, AC-005.
- 2026-11-25 (round 6, OQ-48, "go with your recommendations"): decided (user reply). An admin API call with no session returns 401. A logged-in non-admin returns 403. REQ-041, REQ-062, AC-011, AC-037.
- 2026-11-25 (round 6, OQ-49, "go with your recommendations"): decided (user reply) for these parts: status codes 400, 409, 401, 404, 403 (REQ-062). After automatic login: a page showing "Welcome, <name>" and a logout button (REQ-036). Exact validation texts: "to be written in the UI design step" (section 7). Remaining status and screen items: round 7 (below).
- 2026-11-25 (round 6, OQ-50 part 1, "go with your recommendations"): decided (user reply). API routes and request and response payloads are left to the planning step, where each owner proposes them. Parts 2-4: round 7 (below).
- 2026-11-25 (round 6, OQ-51, "go with your recommendations"): decided (user reply). Argon2id salt and key length: the library defaults. REQ-016, section 8.
- 2026-11-25 (round 6, OQ-52, "go with your recommendations"): decided (user reply). A deleted user's open reset link stops working. REQ-060, AC-035.
- 2026-11-25 (round 6, OQ-54, "go with your recommendations"): decided (user reply). A data-changing request with no Origin header is rejected. REQ-056, AC-025. Status code: round 7 OQ-60 part 3 (403).
- 2026-11-25 (round 6, OQ-56, "go with your recommendations"): decided (user reply). A second registration submit with the same login gets the duplicate error ("This login is already taken"). REQ-061, section 5, AC-036.
- 2026-11-25 (round 6, spec-writer, consistency fixes):
  - Cookie rules: Secure kept (REQ-032). Round 7: the login over plain HTTP on :3000 is open (OQ-62).
  - Phone check: C-6, C-7 and AC-031 refer to the LAN HTTPS address (OQ-57).
  - Migration rules: REQ-058 added.
  - Access log: REQ-055 and section 7 and AC-028 include the route-name field.
  - Deleted-user rules: "hidden" is defined in REQ-020 and REQ-042.
  - Admin API status codes: REQ-041 and REQ-062. AC-011 updated.
  - Rate limit: REQ-027 changed to failed attempts in a fixed window. AC-022 updated.
  - Login characters: REQ-007 changed. AC-005 accent variants removed.
  - nginx: REQ-052 changed to X-Real-IP.
  - Origin: REQ-056 changed. AC-025 updated.
  - REQ-053 changed: the compose stack exception for the nginx change and HTTPS listener.
  - New requirements and acceptance criteria: REQ-058 to REQ-062, AC-033 to AC-038.

### Round 7 (user decisions relayed by the orchestrator)
- 2026-11-25 (round 7, OQ-1 part 3, user reply "approve all", option (a) all apply): decided (user reply). All migration conventions of the old design doc apply, as listed in REQ-058. The test-helper CREATEDB note of the same paragraph is not a migration rule and is open: OQ-66.
- 2026-11-25 (round 7, OQ-42, user reply "approve all"): decided (user reply). Part 1: the script asks for the admin's name and surname. Part 2: the login and password rules apply to the values the script sets; the name and surname rules are open (OQ-42). Part 3: in `--reset` mode the script finds the single admin itself and asks only for a new password. REQ-015, section 3.
- 2026-11-25 (round 7, OQ-44 part 2, user reply "approve all"): decided (user reply). Desktop browsers (Chrome, Edge, Firefox, Safari) and mobile browsers (Android Chrome, iOS Safari) are checked manually by the user. No automated gate drives a browser. Screens in scope: OQ-67. REQ-066, section 8, AC-031.
- 2026-11-25 (round 7, OQ-50 parts 2, 3, 4, user reply "approve all"): decided (user reply). Left to the planning step: how the admin account is marked in the data; how the one-time reset link is made and stored, and the reset record fields; field names and types for the user, reset and session records. Sections 6, 7.
- 2026-11-25 (round 7, OQ-55 part 2, user reply "approve all"): decided (user reply). nginx gets a fixed address on the compose network. The API trusts X-Real-IP only from that address, which is set through an environment variable. A connection from any other address uses the connecting address, and the header is ignored. REQ-052. The variable name, the address value and the unset behaviour are open: OQ-55 (part).
- 2026-11-25 (round 7, OQ-57 part 1 to 5, user reply "a" and approval "approve all"): decided (user reply). (1) self-signed certificate made by a repo script on first run, stored in a git-ignored folder, installed once on the phone (REQ-065). (2) port :3443 (REQ-064). (3) HTTP on :3000 kept alongside HTTPS (REQ-064). (4) smoke tests and RUN-CHECK use the HTTPS address for the auth cases, and the test client trusts the local certificate (REQ-066). (5) the Azure sentence of C-3 is unchanged (REQ-028). Details of part 1: OQ-57 (open).
- 2026-11-25 (round 7, OQ-58, user reply "approve all", option (a)): decided (user reply). The admin can open a deleted user's view; it shows the data and the registration date. REQ-042, AC-012.
- 2026-11-25 (round 7, OQ-59, user reply "approve all"): decided (user reply). Registration validation errors and duplicate registrations count as failed attempts (option (b)). Requests refused with HTTP 429 do not count (option (a) for part 2). REQ-027, AC-041.
- 2026-11-25 (round 7, OQ-60, user reply "approve all", parts 1-10 as listed): decided (user reply).
  - Part 1: a cancelled reset link returns 404 (REQ-047).
  - Part 2: a deleted user's reset link returns 404 (REQ-060).
  - Part 3: a data-changing request refused by the Origin check returns 403 (REQ-056).
  - Part 4: a user route called without a valid session (for example logout) returns 401 (REQ-062).
  - Part 5: a login by a deleted user returns 401 with the generic message of REQ-039 (REQ-044).
  - Part 6: a login with the old password during an open reset returns 401 with the generic message of REQ-039 (REQ-059).
  - Part 7: after a normal login and after an admin login, the welcome page is shown (REQ-013, REQ-036).
  - Part 8: the admin reaches /admin through an "Admin" link in the header, shown to the admin only (REQ-063).
  - Part 9: after logout, the login screen is shown (REQ-014).
  - Part 10: the welcome page shows the name and surname (REQ-036). The separator and wording: OQ-64 part 2.
- 2026-11-25 (round 7, OQ-22 parts 3 and 4): user declined to answer. Recorded: "user declined; omitted from the spec." Section 1 has no "why now" or "cost of doing nothing" statement. The problem statement is unchanged.
- 2026-11-25 (round 7, note on round 5 entry OQ-41): the forwarded-header rule stays as recorded in round 6; its address details are now OQ-55 part 2 (round 7, above).
- 2026-11-25 (round 7, spec-writer, consistency fixes made while recording the decisions):
  - Section 1: the "why now" and "what happens if we do nothing" line removed (declined, omitted).
  - REQ-015 rewritten with the script inputs (OQ-42 parts 1-3). Section 3 admin creation rewritten.
  - REQ-027 rewritten: counted failures listed; 429 refusals not counted.
  - REQ-028 split: Azure sentence kept; local HTTPS moved to REQ-064 to REQ-066.
  - REQ-052 rewritten with the fixed nginx address and the environment-variable rule.
  - REQ-053 exception list completed (fixed nginx address, port :3443, certificate handling).
  - REQ-056 and REQ-062 rewritten with the status codes of OQ-60; origins open (OQ-63).
  - REQ-058 rewritten to list all conventions of the old doc.
  - REQ-013, REQ-014, REQ-036, REQ-042, REQ-044, REQ-047, REQ-059, REQ-060 updated with the OQ-60 and OQ-58 answers. REQ-063 added (Admin link).
  - New requirements REQ-064 (HTTPS :3443, HTTP :3000 kept), REQ-065 (certificate script, git-ignored folder), REQ-066 (auth cases on HTTPS, trusted certificate).
  - Section 5, section 7, section 8, section 9, section 10, section 11 updated to match.
  - AC-012, AC-017, AC-025, AC-026, AC-029, AC-031, AC-037, AC-038 updated. AC-039 to AC-043 added.
  - Repo fact recorded: compose.yaml maps host port 3000 to the web container (8080), host port 8080 for the api, 127.0.0.1:5432 for db, and defines no user-defined network (section 9).
  - Conflicts found and turned into open questions: login over plain HTTP on :3000 with a Secure cookie (OQ-62); the accepted origins for the Origin check (OQ-63); one or two logout buttons (OQ-64); base URL of the other smoke checks (OQ-65); the CREATEDB note (OQ-66); the screens of the manual browser check (OQ-67); the admin script's name and surname rules and the effects of `--reset` (OQ-42, OQ-61); the nginx address details (OQ-55); the certificate details, including the certificate reaching the nginx container, which conflicts with the old doc's "No bind mounts" note (OQ-57).
- 2026-11-25 (round 7, status): DRAFT. Open questions: section 12 (OQ-42 part, OQ-55 part, OQ-57 part, OQ-61 to OQ-67).

### Round 8 (user decisions relayed by the orchestrator, reply "approve all")
- 2026-11-25 (round 8, OQ-42, "approve all"): decided (user reply). The name and surname the admin script sets follow REQ-037 (2 to 50 characters; letters including accented letters, spaces, hyphens, apostrophes; leading and trailing spaces removed). REQ-015, REQ-037, AC-049. Related new question: OQ-72.
- 2026-11-25 (round 8, OQ-55, "approve all", parts 1-3): decided (user reply). (1) The environment variable is named TRUSTED_PROXY_ADDR. (2) nginx has the fixed address 172.28.0.10 on a new compose network `halufka-net` (subnet 172.28.0.0/16); compose.yaml has no custom network today, so the network is a change (REQ-053). (3) If TRUSTED_PROXY_ADDR is unset or not a valid address, the API trusts no address and ignores X-Real-IP. This lets `go run` on the host work (REQ-052, AC-045). Open: which services join the network and the variable's value in compose (OQ-69).
- 2026-11-25 (round 8, OQ-57, "approve all", parts (a), (b), (b2), (c), (d)): decided (user reply). (a) a one-off `certgen` compose service runs openssl inside a container; nothing is installed on Windows; there is no host script. (b) output folder `certs/` at the repo root, git-ignored. (b2) the certificate covers localhost, 127.0.0.1 and the LAN address, passed as LAN_IP at generation time; if the LAN address changes, the certificate is regenerated and installed on the phone again. (c) validity 825 days. (d) the certificate reaches nginx by bind-mounting `certs/`. This is a deliberate exception to the old design doc's "No bind mounts (Windows traps)" rule, for this certificate (REQ-065, section 9). Open: certgen trigger, overwrite, missing LAN_IP, file names, renewal (OQ-68).
- 2026-11-25 (round 8, OQ-61, "approve all", parts 1 and 2): decided (user reply). (1) `--reset` ends the admin's existing sessions. (2) `--reset` cancels the admin's own open reset, if any; its link returns 404 (REQ-015, AC-048).
- 2026-11-25 (round 8, OQ-62, "approve all"): decided (user reply). Login works over http://localhost:3000 in browsers that accept Secure cookies on localhost (Chrome, Edge, Firefox). Safari is not verified and is listed as a manual check (AC-044). The phone uses HTTPS. REQ-032, REQ-064. Other HTTP addresses: OQ-70.
- 2026-11-25 (round 8, OQ-63, "approve all"): decided (user reply). The accepted origin is the request's own origin: the scheme, host and port it was sent to. No fixed list. REQ-056, AC-025.
- 2026-11-25 (round 8, OQ-64, "approve all"): decided (user reply). (1) One logout button, in the header only; the welcome page has none (REQ-014, REQ-036, section 7, AC-002). (2) The separator in "Welcome, <name>" is left to the UI design step (REQ-036).
- 2026-11-25 (round 8, OQ-65, "approve all"): decided (user reply). The existing health and gate checks stay on http://localhost:3000 and http://localhost:8080. Only the auth smoke cases use the HTTPS address (REQ-066, section 9). How the auth cases get that address: OQ-71.
- 2026-11-25 (round 8, OQ-66, "approve all"): decided (user reply). The CREATEDB note of the old design doc is not part of this feature (REQ-058).
- 2026-11-25 (round 8, OQ-67, "approve all"): decided (user reply). Every screen in section 7 is checked manually by the user on desktop and on a phone, including the admin panel and the welcome page (AC-031, section 8).
- 2026-11-25 (round 8, spec-writer, consistency check and fixes):
  - Secure cookie (REQ-032) against HTTP :3000: REQ-032 keeps Secure; the :3000 login rule has the Safari caveat (AC-044); other HTTP addresses are open (OQ-70).
  - Bind mount: the old doc's "No bind mounts" rule and the certs/ bind mount are reconciled by the recorded exception (REQ-065, section 9).
  - Compose network against existing gates: the network is added (REQ-052, REQ-053, AC-046). The gate commands are unchanged. Open: which services join the network (OQ-69) and how certgen behaves under `docker compose up -d --wait` (OQ-68 part 1).
  - HTTPS smoke address against the health checks: auth cases use HTTPS; other checks stay on HTTP (REQ-066, section 9). The variable for the HTTPS address is open (OQ-71).
  - Welcome page: the logout button is removed from the page (REQ-036, AC-002, section 7, AC-039 unchanged: the admin and users see the same welcome page).
  - nginx and API: derived consequence with the variable unset, all requests through nginx share one rate-limit count per endpoint (REQ-052). Stated in REQ-052 as derived, not as a new rule.
  - Section 12: decided rows OQ-42, OQ-55, OQ-57, OQ-61 to OQ-67 removed. New open rows OQ-68 to OQ-72.
  - New acceptance criteria AC-044 to AC-049 added (sections 10, REQ-015, REQ-032, REQ-052, REQ-053, REQ-065).
- 2026-11-25 (round 8, status): DRAFT. Open questions: OQ-68 to OQ-72 (section 12).

### Round 9 (user decisions relayed by the orchestrator, reply "approve all")
- 2026-11-25 (round 9, OQ-68, "approve all"): decided (user reply: approve all). Parts:
  - (1) certgen runs as part of `docker compose up` (option a). REQ-065, section 2.
  - (2) If `certs/` already holds a certificate, certgen keeps it and exits successfully. It never overwrites. Repeated runs are harmless (other: keeps the existing certificate and exits successfully). REQ-065, AC-050.
  - (3) If LAN_IP is not given, the certificate covers only localhost and 127.0.0.1 (option b). REQ-065, AC-050.
  - (4) File names inside `certs/`: left to the planning step (option a). REQ-065.
  - (5) Renewal after the 825-day validity: delete `certs/`, run `docker compose up`, and reinstall the certificate on the phone (other). REQ-065.
- 2026-11-25 (round 9, OQ-69, "approve all"): decided (user reply: approve all).
  - (1) All services join halufka-net: db, migrate, api, web and certgen (option a). REQ-053, section 9, AC-046.
  - (2) compose.yaml sets TRUSTED_PROXY_ADDR for the api service to 172.28.0.10 (option a). REQ-052, section 2, AC-046.
- 2026-11-25 (round 9, OQ-70, "approve all"): decided (user reply: approve all). No special handling. Login works only where the browser keeps the Secure cookie. The phone uses HTTPS. Stated as a known limitation (option a). REQ-032, section 9.
- 2026-11-25 (round 9, OQ-71, "approve all"): decided (user reply: approve all).
  - (1) The HTTPS base address comes from a new variable named SMOKE_HTTPS_BASE_URL (option a). REQ-066, section 9, AC-043.
  - (2) The test client trusts the local certificate through a second variable named SMOKE_CA_CERT, which points at the certificate file (other). The exact approach is left to the planning step. REQ-066, section 9, AC-043.
- 2026-11-25 (round 9, OQ-72, "approve all"): decided (user reply: approve all). Option (a), both: the admin script checks that the login, and the name and surname pair, are not already in use, using REQ-004, REQ-005, REQ-010 and REQ-011. REQ-015, section 3, AC-051. Whether soft-deleted records count: OQ-75.
- 2026-11-25 (round 9, supersession note): the round 7 OQ-57 part 1 wording ("a repo script on first run") is superseded by round 8 OQ-57 (a) (certgen compose service, no host script) and by round 9 OQ-68 part 1. The round 7 entry is kept as history.
- 2026-11-25 (round 9, spec-writer, consistency check and fixes):
  - Header: round 9 source added.
  - Section 2 and REQ-065: the "regenerated when the LAN address changes" sentence no longer implies overwrite; the procedure is open (OQ-73).
  - REQ-015: the script's uniqueness rule written from OQ-72 (a); soft-deleted records open (OQ-75). Section 3 updated.
  - REQ-032: OQ-70 limitation written; the Safari and plain-HTTP notes kept.
  - REQ-036: stray comma corrected to a full stop. Text otherwise unchanged.
  - REQ-053, REQ-052, section 2, section 9, AC-046: halufka-net members and TRUSTED_PROXY_ADDR value (OQ-69).
  - REQ-056: origin behind nginx is open (OQ-74). Forwarding of scheme and port is not stated by the user.
  - REQ-065, AC-042, AC-050: certgen decisions (OQ-68).
  - REQ-066, AC-043, section 9: variable names SMOKE_HTTPS_BASE_URL and SMOKE_CA_CERT (OQ-71). TRUSTED_PROXY_ADDR is the only name used for the proxy address.
  - AC-051 added for the admin script uniqueness (OQ-72).
  - Section 9 risks: certgen and `docker compose up -d --wait` noted as not verified (OQ-68 part 1).
  - Section 12: OQ-68 to OQ-72 removed (answers recorded above). OQ-73 to OQ-75 added.
- 2026-11-25 (round 9, status): DRAFT. Open questions: OQ-73, OQ-74, OQ-75 (section 12).

### Round 10 (user decisions relayed by the orchestrator, reply "approve all")
- 2026-11-25 (round 10, OQ-73, "approve all"): decided (user reply).
  - (1) Regeneration is the same as renewal: delete `certs/`, run `docker compose up`, and reinstall the certificate on the phone. REQ-065, section 2.
  - (2) LAN_IP is given as an environment variable set in the shell before `docker compose up`. The `.env` option is not used. `.env` and `.env.*` are git-ignored (repo .gitignore), so this choice commits nothing. REQ-065, section 2.
- 2026-11-25 (round 10, OQ-74, "approve all"): decided (user reply). nginx forwards the browser's scheme in X-Forwarded-Proto, and the original host including the port. The API reads these headers only when the connection comes from TRUSTED_PROXY_ADDR. The API compares them with the browser's Origin header, which nginx passes through unchanged. REQ-052, REQ-056, AC-025. Open parts: the name of the host header (OQ-77); the behaviour on other connections (OQ-76).
- 2026-11-25 (round 10, OQ-75, "approve all"): decided (user reply): yes. The admin script counts soft-deleted records as in use, so a deleted login and its name and surname pair are reserved, as in REQ-035. REQ-015, section 3, AC-051.
- 2026-11-25 (round 10, spec-writer, consistency check and fixes):
  - REQ-052: nginx sets X-Forwarded-Proto and the forwarded host header, passes Origin through unchanged, and the API trusts these headers only from TRUSTED_PROXY_ADDR (OQ-74). Untrusted-connection behaviour left open (OQ-76).
  - REQ-056: the origin rule now states how the API learns the scheme and host (OQ-74). "How the API learns them: OQ-74" removed.
  - REQ-065 and section 2: LAN_IP is a shell variable (OQ-73 part 2). The "procedure is open" wording removed; regeneration uses the renewal steps (OQ-73 part 1). The `.env` note added (git-ignored).
  - REQ-015, section 3, AC-051: soft-deleted records count for the admin script (OQ-75). Open-question references removed.
  - Section 2 and section 11: the nginx change lists the new headers (REQ-052, REQ-056).
  - Section 9: the existing smoke variables SMOKE_BASE_URL and SMOKE_API_URL (repo README) named for the other checks. No new variable.
  - Section 12: OQ-73, OQ-74 and OQ-75 removed (answered, recorded above). OQ-76, OQ-77 and OQ-78 added.
  - Variable names checked: SMOKE_HTTPS_BASE_URL, SMOKE_CA_CERT, TRUSTED_PROXY_ADDR and LAN_IP are used the same way in REQ-052, REQ-053, REQ-064 to REQ-066, section 2, section 9, section 11 and AC-042 to AC-050.
- 2026-11-25 (round 10, new questions, spec-writer): OQ-76 (scheme and host on a connection that is not from TRUSTED_PROXY_ADDR; the approved answer to OQ-74 does not cover it), OQ-77 (name of the forwarded host header; the user did not name it), OQ-78 (where the new variables are documented, following the repo convention).
- 2026-11-25 (round 10, status): DRAFT. Open questions: OQ-76, OQ-77, OQ-78 (section 12).

### Round 11 (user decisions relayed by the orchestrator, reply "approve all")
- 2026-11-25 (round 11, OQ-76, "approve all", option (a)): decided (user reply: approve all). On a connection that is not from TRUSTED_PROXY_ADDR (for example `go run` on the host), the API uses the connection's own scheme and the Host header the client sent. REQ-052, REQ-056, AC-025, AC-045.
- 2026-11-25 (round 11, OQ-77, "approve all", option (a)): decided (user reply: approve all). The forwarded host header is named X-Forwarded-Host and carries the original host including the port. The scheme header stays X-Forwarded-Proto. REQ-052, REQ-056, section 2, section 11, AC-025, AC-046.
- 2026-11-25 (round 11, OQ-78, "approve all", option (a)): decided (user reply: approve all). LAN_IP, SMOKE_HTTPS_BASE_URL and SMOKE_CA_CERT are documented in `.env.example` with comments, following the pattern of the existing variables. REQ-065, REQ-066, AC-052.
- 2026-11-25 (round 11, spec-writer, consistency check and fixes):
  - Section 12: OQ-76, OQ-77 and OQ-78 removed; answers recorded above. Section 12 is empty. Status set to READY.
  - REQ-052 and REQ-056: the placeholders "OQ-76" and "OQ-77" replaced by the approved answers.
  - Section 2, section 11, REQ-052, REQ-056: "forwarded host header" replaced by X-Forwarded-Host.
  - AC-025, AC-045 and AC-046 updated to agree with OQ-74, OQ-76 and OQ-77. AC-052 added for OQ-78, so that the documentation decision can be checked.
  - REQ-065: the reason for 825 days ("the iOS limit ..., as stated by the user") removed. No user reply gives that reason. The value 825 days stays (round 8 OQ-57 (c)). See Unverified assumptions, item 7.
  - REQ-032: "(the user names Chrome, Edge and Firefox)" changed to "(round 8 OQ-62 approved answer lists Chrome, Edge and Firefox)". The user did not name the browsers separately.
  - Section 9: "no sticky sessions" was attributed to C-1. C-1 covers only "no cross-request state". The sticky-session rule is now listed under Unverified assumptions, item 3.
  - REQ-064 and REQ-065: the nginx listener port inside the container, and whether nginx waits for certgen, were not stated in the spec. Now stated as left to the planning step, and not decided by the user.
  - Variable names checked again: SMOKE_HTTPS_BASE_URL, SMOKE_CA_CERT, TRUSTED_PROXY_ADDR, LAN_IP, SMOKE_BASE_URL and SMOKE_API_URL are used the same way throughout. Repo fact: README.md lines 42-43 set SMOKE_BASE_URL and SMOKE_API_URL; README.md line 32 says every variable is documented in `.env.example`.
  - Repo facts re-checked: frontend/default.conf sets no forwarded header (section 7); compose.yaml defines no network (section 9); the old design doc at git HEAD lists the migration conventions of REQ-058 (line 79) and the rule "No bind mounts (Windows traps)" (line 91).

#### Unverified assumptions (round 11)
These items are written in the spec body but were not decided by the user. They are not decided here. Each needs a user answer or a planning-step decision before implementation.
1. "data-changing request" (REQ-056, REQ-062, AC-025, AC-037, section 5, section 7, section 8) is used but not defined: the user did not say which HTTP methods or routes count.
2. "user route" (REQ-062, AC-037, section 5) and "admin API route" (REQ-041, REQ-062) are not classified by the user. The routes themselves are left to the planning step (round 6 OQ-50 part 1).
3. "no sticky sessions" (old design doc, git HEAD line 125): no user answer. The spec does not state whether the rule is kept or dropped.
4. `.env.example` content for LAN_IP (round 11 OQ-78): REQ-065 says LAN_IP is a shell variable and is not set in `.env`, while the existing `.env.example` entries are values described as defaults (`.env.example` lines 1-2). The user did not say whether LAN_IP appears with a value, or what its comment says. Planning step.
5. Record format of the manual checks: AC-031 ("records pass or fail for each browser") and AC-044 ("the login result and whether the next request is accepted as logged in are recorded"). The user decided that the checks are manual (round 7 OQ-44 part 2, round 8 OQ-62, round 8 OQ-67), but did not state the record format.
6. REQ-065 "The key and certificate shall be written to `certs/`": the user approved a certificate in `certs/` (round 8 OQ-57 (b)). The user did not say where the key file goes.
7. Validity of 825 days: the value is approved (round 8 OQ-57 (c)). The reason given in the draft ("iOS limit") is not in any user reply and was removed; the reason is not decided.

### Round 12 (orchestrator relay of user reply "all recommended")
Source: the orchestrator relayed the user's reply "all recommended" to its recommendations on the items below. The spec-writer did not receive the user's reply directly. Items are recorded as "decided (user reply: all recommended)" on that relay. The user should confirm the relay if in doubt. No other decision is added in this round.

- 2026-11-25 (round 12, A1): decided (user reply: all recommended). A typographic apostrophe (U+2019) is accepted in name and surname; it is stored and compared as U+0027. REQ-037, REQ-010, AC-053.
- 2026-11-25 (round 12, A2): decided (user reply: all recommended). Name and surname are normalised to NFC before validation, so an accent typed as two characters is accepted and equal to the single character. REQ-037, AC-053. Scope: Unverified assumptions, round 12, items 1 and 2.
- 2026-11-25 (round 12, A3): decided (user reply: all recommended). German ß compares equal to "ss" (full case folding), as now. REQ-010, AC-053.
- 2026-11-25 (round 12, A4): decided (user reply: all recommended). Leading and trailing white space, including tabs and no-break spaces, is trimmed, not rejected. REQ-037, AC-053. Inner white space: OQ-79.
- 2026-11-25 (round 12, B): decided (user reply: all recommended). The reset check compares login, name and surname case-insensitively and accent-insensitively, as for uniqueness: the login by REQ-011, the name and surname by REQ-010. REQ-022, AC-014.
- 2026-11-25 (round 12, C): decided (user reply: all recommended). A blocking advisory-lock test is added to REQ-058: while a first migration run holds the lock, a second run waits. Source of the test: the old design doc (git HEAD docs/plans/structure-agreement.md, lines 165 and 241), which defers the blocking test to the first real migration. REQ-058, AC-054.
- 2026-11-25 (round 12, D1): decided (user reply: all recommended). The key file `tls.key` has mode 0644, because the nginx image runs as uid 101 and must read it. It is a development-only key in the git-ignored `certs/` folder. REQ-065, AC-064. Mode on Windows: Unverified assumptions, round 12, item 7.
- 2026-11-25 (round 12, D2): decided (user reply: all recommended). The certgen service uses the image `postgres:17-bookworm`. REQ-065, section 9. Rationale as relayed: Unverified assumptions, round 12, item 6.
- 2026-11-25 (round 12, D3): decided (user reply: all recommended). Renewal, and a changed LAN_IP: `docker compose down`, delete `certs/`, `docker compose up`, reinstall the certificate on the phone. nginx loads the certificate only at container start. Section 2, REQ-065, AC-065.
- 2026-11-25 (round 12, D4): decided (user reply: all recommended). If only one of `tls.crt` and `tls.key` exists, certgen exits with exit code 1 and does not succeed silently. REQ-065, AC-064.
- 2026-11-25 (round 12, D5): decided (user reply: all recommended). The README points to `docs/spec/auth.md`, not to the deleted `docs/plans/structure-agreement.md`. Section 11, AC-052. Repo fact: README.md line 14 names the deleted file at the time of this round.
- 2026-11-25 (round 12, D file names): the names `tls.crt` and `tls.key` are used in the decisions D1 and D4, and in README.md lines 54 to 58. They replace the round 9 OQ-68 part 4 wording ("left to the planning step") for these two files. Unverified assumptions, round 12, item 8.
- 2026-11-25 (round 12, E1): decided for part 1 (the admin's own row is marked "you"), REQ-067. NOT decided: the delete action on that row. E1 says "no delete action" and E8 says "disabled, with a short reason". OQ-80.
- 2026-11-25 (round 12, E2): decided (user reply: all recommended). REQ-068.
- 2026-11-25 (round 12, E3): decided (user reply: all recommended). REQ-069.
- 2026-11-25 (round 12, E4): decided (user reply: all recommended) for the page: a replaced link shows the same "link not valid" page as a cancelled or used link. REQ-070. HTTP status not decided: OQ-81.
- 2026-11-25 (round 12, E5): decided (user reply: all recommended) for the notices: one after a completed reset, and a "session ended" notice. REQ-071. Wording not decided: OQ-82.
- 2026-11-25 (round 12, E6): decided (user reply: all recommended). REQ-072. Scope: Unverified assumptions, round 12, item 3.
- 2026-11-25 (round 12, E7): decided (user reply: all recommended). No change to REQ-019. A logged-in non-admin who opens /admin sees the login screen (section 7).
- 2026-11-25 (round 12, E8): NOT decided. Conflicts with E1 on the delete action of the admin's own row. The reason text is not given. OQ-80.
- 2026-11-25 (round 12, E9): decided (user reply: all recommended) for the result: the admin view refreshes and shows status "deleted". REQ-073. The trigger is not decided: OQ-83. Scope against REQ-045: Unverified assumptions, round 12, item 4.
- 2026-11-25 (round 12, E10): decided (user reply: all recommended). Welcome text "Welcome, <name> <surname>", with a single space between name and surname. REQ-036, section 7, AC-002, AC-039. The round 8 OQ-64 part 2 deferral of the separator is closed by this answer.
- 2026-11-25 (round 12, E11): decided (user reply: all recommended). No forgotten-password helper text on the login screen. REQ-074, section 7, AC-061.
- 2026-11-25 (round 12, E12): decided (user reply: all recommended). The admin's reset link has a "Copy link" button. REQ-075, AC-061.
- 2026-11-25 (round 12, E13): decided (user reply: all recommended). The rate-limit message is shown and submit is disabled until the window ends; no countdown. REQ-076, AC-062. Scope: Unverified assumptions, round 12, item 5.
- 2026-11-25 (round 12, E14): decided (user reply: all recommended). System fonts only; no network request for fonts. REQ-077, AC-063.
- 2026-11-25 (round 12, E15): decided (user reply: all recommended). The admin list on phone widths shows one card per user. REQ-078, AC-063.
- 2026-11-25 (round 12, spec-writer, consistency fixes): REQ-010, REQ-022, REQ-036, REQ-037, REQ-058 and REQ-065 changed as listed above. New section 4.14 (REQ-067 to REQ-078). Section 2 (certificate bullet), section 5 (edge cases), section 7 (login, welcome, reset page, admin panel, non-admin, texts), section 8 (fonts), section 9 (certgen image, known risk), section 11 (README), section 12 (OQ-79 to OQ-83), section 13. AC-002, AC-014, AC-039, AC-050, AC-052 changed; AC-053 to AC-065 added. Header status and sources updated.
- 2026-11-25 (round 12, status): DRAFT. The status "READY" expected by the orchestrator is not met: E1 and E8 conflict (OQ-80), and OQ-79 and OQ-81 to OQ-83 are open.
- 2026-11-25 (round 13, OQ-80): decided by the user. Part 1 (b): the own-row delete control is shown disabled, with a reason. Part 2 ("yes"): the reason text is "You cannot delete your own account." REQ-067, AC-055, section 5.
- 2026-11-25 (round 13, OQ-83): decided by the user: "no need to refresh". The admin view is not refreshed when the viewed user is deleted by someone else; the status "deleted" shows when the view is next loaded. REQ-073, AC-060, section 5. Unverified assumption 4 below is now only about REQ-045 for admin actions.
- 2026-11-25 (round 13, status): DRAFT. OQ-79, OQ-81 and OQ-82 are open.
- 2026-11-25 (round 14, OQ-79): decided by the user ("go with recommended"). Part 1: inner tabs and inner no-break spaces are not allowed in a name or surname. Part 2: no apostrophe-like character other than U+0027 and U+2019 is accepted (U+02BC is rejected). REQ-037, AC-053. Code note: backend/internal/account/rules.go and frontend/src/auth/validation.ts still accept U+02BC through the letter rule; the code must be changed to match.
- 2026-11-25 (round 14, OQ-81): decided by the user ("go with recommended"): HTTP 404 for a replaced reset link. REQ-062, REQ-070, AC-058.
- 2026-11-25 (round 14, OQ-82): decided by the user ("go with recommended"): the notice wording is written in the UI design step. The approved wording is in docs/design/auth/handoff.md. REQ-071, AC-059.
- 2026-11-25 (round 14, status): READY. No open questions remain in section 12. Unverified assumptions (section 13) are not decided by the user and are not blockers.
- 2026-11-26 (round 15, placement of the own-account delete control): decided by the user, relayed by the orchestrator. Found during development: REQ-067 and AC-055 put the disabled delete action on the admin's own row in the user list, while the approved design (docs/design/auth/handoff.md and screens.html, style A) has no delete control in the list and shows it, disabled with its reason, in the admin's own user view; the application is built as designed. The user was asked to choose between (a) keep it in the user view as in the approved design and (b) add it to the list row as the spec says. Verbatim reply: "(a) keep it as designed, copy messages are fine". Result (a). This replaces the "own-row" placement in the round 13 OQ-80 entry; the reason text is unchanged. REQ-067, AC-055, section 5.
- 2026-11-26 (round 15, "Copy link" messages): decided by the user, relayed by the orchestrator, in the same reply ("copy messages are fine"). Approved: "Link copied." and "The link could not be copied. Select it and copy it yourself." (the second is shown when the clipboard is unavailable or refuses). REQ-075, AC-061.

#### Unverified assumptions (round 12)
These items are written in the spec body or derived for the body, and were not decided by the user. They are not decided here.
1. Scope of A1, A2 and A4: written for name and surname only, under the decision heading "Name and surname rules". The login and password rules (REQ-007 to REQ-009) are unchanged. The user did not state the scope in those words.
2. NFC normalisation is applied before the length checks of REQ-034 and REQ-037. Derived from "before validation"; not stated separately.
3. REQ-072 uses "a session ends" with no list of causes. The spec does not say whether the user's own logout (REQ-014) shows the "session ended" notice.
4. REQ-045 ("nothing shall be shown") is read as covering admin actions (reset start, cancel, delete). The view refresh that REQ-073 used to describe was removed by OQ-83 (round 13). The user did not state this reading of REQ-045.
5. REQ-076 applies to the form whose request was refused with HTTP 429; the endpoints are those of REQ-027. "Until the window ends" uses the Retry-After value of REQ-027.
6. Rationales given in the relay, not verified by the spec-writer: for D2, "the only pinned image verified to include the openssl CLI here"; for D1, the uid 101 reason; for D3, "nginx loads the certificate only at container start". The decisions themselves are recorded.
7. Windows bind mounts: whether the 0644 mode of `tls.key` set in the certgen container survives the bind mount on Windows is not verified. Noted in section 9. AC-064 checks the mode as read by the nginx container.
8. File names `tls.crt` and `tls.key`: taken from D1 and D4 of the relay and from README.md lines 54 to 58. The round 9 OQ-68 part 4 wording ("left to the planning step") is superseded for these two names. This is a reading of the relayed text, not a separate user answer.
