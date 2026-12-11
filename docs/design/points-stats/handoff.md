# Handoff: points-stats
Status: approved-style (2026-12-11)

Gate A approval, 2026-12-11. The user's answer, verbatim: "go with recommendations". The orchestrator put the six Gate A items of section 8 to the user, each with its lettered options and the designer's recommendation, and relayed the answer to design call 2 with this reading: DS-1 (a), DS-2 (a), DS-3 (a), US-1 (a), US-2 (a), texts (a). That is the user's explicit approval of the design as drawn, with every recommended option. Nothing was overridden, so the look did not change. The approval covers:
1. DS-1 (a): the inherited match-results look. tokens.css is a byte-identical copy of docs/design/match-results/tokens.css with one class block appended. The section keeps its place below Events, its rows, "You", the server's order, the loading line and the error.
2. DS-2 (a): the heading row as drawn. Three muted labels sit on their own line between the title and the first row, right-aligned over the numbers, with nothing over the names. They are plain text with no sorting, and the row is shown only with the rows.
3. DS-3 (a): the desktop rows as drawn. Each row is one line. Points is bold; Appearances and Win ratio are regular. With 0 appearances the win ratio is a grey (muted) en dash. "0%" stays in the normal text colour.
4. US-1 (a): below 40rem of width each row takes two lines (the name, then the three numbers under their labels).
5. US-2 (a): the approved list stays. The visible heading row is aria-hidden. A visually hidden column name stands before each number.
6. Texts (a): every text as written: "Points", "Appearances", "Win ratio", the bare numbers, "{p}%", and "–" read as "No appearances". P16 "{n} points" and P17 "1 point" are no longer shown.

Not chosen, so do not build them:
- US-1 (b): one line per row on narrow screens.
- US-2 (b): a table.
- DS-2 (b): the labels on the title line (it was never drawn).
- DS-3 (b) to (d).

Design call 2 removed the drawings of US-1 (b) and US-2 (b) and their CSS. Section 5 keeps their description.

Next step: plan step P5 (react-developer, call 2) builds the section from section 10. There is no mobile-designer pass (REQ-PS041).

Design calls of plan step P2 (ui-ux-designer):
- Call 1, 2026-12-10 to 2026-12-11: drew everything for Gate A, with both answers of US-1 and US-2. Its checks are in section 9.
- Call 2, 2026-12-11: applied the user's answer and wrote section 10, the build handoff. Its record and checks are in section 11.

Sources (read, not changed):
- docs/spec/points-stats.md: Status READY, approved by the user 2026-12-10. REQ-PS001 to REQ-PS052, sections 5, 7.1, 7.3 and 8, AC-PS005, AC-PS009.
- .orchestrator/plan.md (step P2) and .orchestrator/planning-points-stats.md (this designer's planning return, steps 1 to 9).
- docs/design/match-results/: handoff.md (DM-9, DM-10, UM1 to UM4, UM15, sections 4a, 6, 7, 9, 10.2 PT1, 10.3, 10.4 Points section, 10.8), tokens.css, components.html section 9, screens/03-room-page-points.html and index.html.
- docs/spec/events.md REQ-E051 and docs/spec/auth.md section 8 (browsers: current Chrome, Edge, Firefox, Safari, Android Chrome, iOS Safari).
- The built frontend:
  - frontend/src/events/: PointsSection.tsx, PointsSection.test.tsx, copy.ts (points), copy.test.ts, events.css (the match-results block), winRatio.ts, api.ts (PointsRow), testFixtures.ts (pointsRow);
  - frontend/src/rooms/roomPage.test.tsx and frontend/src/events/matchResultJourneys.test.tsx (the Points rows);
  - frontend/src/styles/tokens.css, frontend/src/styles/rooms.css (.visually-hidden) and frontend/src/index.css (the container).

Files in this folder: tokens.css, components.html, index.html, handoff.md, screens/01-room-page-points.html and screens/02-texts.html. Not changed: docs/design/match-results/, the spec and the code.

Notation:
- PS-nn: a screen (section 4).
- DS-n: a decision of this design (section 1).
- US-n: a screen question with options (section 5).
- S n: a PROPOSAL text of spec 7.3 (section 6).
- P n, N n, R n: rows of the match-results copy table (docs/design/match-results/handoff.md section 6).
- "st n": state n of a screen.
- Pattern (a) and pattern (b): the two answers drawn for US-2 in call 1.

## 1. Decisions (proposed 2026-12-10; all approved by the user at Gate A, 2026-12-11, "go with recommendations")
- DS-1 [approved 2026-12-11, option (a)] Look and tokens: inherited.
  - The look is the approved match-results look (approved-style 2026-12-08), so there is no styles/ step and no style-direction gate.
  - tokens.css is a byte-identical copy of docs/design/match-results/tokens.css with one class block appended (section 4a). No custom property is added, removed or changed, and no approved selector is redefined.
  - Unchanged from match-results:
    - the place of the section, directly below Events (DM-9);
    - the section title "Points" (P15);
    - the ruled rows: the name in bold, "You" after the viewer's name (UM2), the login (muted) below (DM-10);
    - no rank numbers (UM3);
    - the server's order (REQ-M052, REQ-PS032);
    - the loading line and the section error (UM4, REQ-PS034).
  - What changes: a heading row and three bare-number columns. P16 "{n} points" and P17 "1 point" are no longer shown (REQ-PS033).
- DS-2 [approved 2026-12-11, option (a), as drawn] Heading row (REQ-PS033).
  - Placement: one line between the section title and the first rule. It shares a wrapper with the list, so it sits 8 px above the rule.
  - Labels: "Points", "Appearances" and "Win ratio", muted, weight 600, each right-aligned over its number column. Nothing sits over the names (an empty cell).
  - Size: 14 px from 40rem of width, 13 px below that.
  - Plain text, not buttons: no hover, focus or pressed state (sorting is out of scope, spec section 2).
  - Shown only together with the rows: not while the section loads and not after it failed.
  - Not chosen: (b), the labels on the title line (never drawn).
- DS-3 [approved 2026-12-11, option (a), as drawn] Row layout from 40rem of container width (desktop).
  - One line per row: who (name, "You", login) takes the free width, then three number columns of 6rem each, 16 px apart. 6rem holds "Appearances" (82 px measured at 14 px) and leaves room for wider system fonts.
  - Every number is right-aligned in tabular figures.
  - Points is bold (the approved .points-row__value). Appearances and Win ratio are regular weight.
  - With 0 appearances the win ratio is an en dash "–" (U+2013) in the muted colour. "0%" (played, never won) stays in the text colour.
  - Every row and the heading row use the same column widths, so they line up.
  - Not chosen: (b) all three numbers bold; (c) all three regular.
- US-1 [approved 2026-12-11, option (a)] Layout below 40rem: two lines per row (section 5).
- US-2 [approved 2026-12-11, option (a)] How a screen reader gets the column names: the list, with the column names for screen readers only (section 5).

## 2. Flows
F-M3 of match-results, extended (spec 7.1):
1. The room page (PS-01 st1).
2. The section "Points", directly below Events.
3. The heading row: "Points", "Appearances", "Win ratio".
4. Every active member with points, appearances and win ratio, "You" on the viewer's row, in the server's order.

With no result in the room yet, everyone shows 0, 0 and "–" (PS-01 st2). There is no new flow and no new action: the section has no control.

## 3. Unhappy paths and edge cases (room page, section "Points")
- Loading: the built progress line "Loading points..."; no heading row (PS-01 st3; REQ-PS033).
- No connection, 5xx or any other failure: the built section error with "The points could not be loaded.", the reason and "Try again". No heading row and no stale rows (PS-01 st4; the 5xx text as in match-results 03 st6).
- 404 and 401: unchanged (the room page's own 404; the login page) (match-results handoff 10.2, PT1).
- 0 appearances (a new member, or a room with no result yet): Points 0, Appearances 0, Win ratio "–", read as "Win ratio No appearances" (PS-01 st1 Omar Farouk, st2 everyone; components section 4).
- 0 wins with appearances: "0%" (components section 1, Diego Alvarez).
- Every match won: "100%" (PS-01 st1 Hana Sato; components section 1).
- A value exactly half way rounds up: 5 of 8 is "63%" (PS-01 st1 Jonas Berg) and 23 of 40 is "58%" (components section 1) (REQ-PS022).
- 3-digit numbers with a long name and login: components section 1 (desktop) and section 2 (360 px, two lines).
- The list is never empty (REQ-M051), so there is no empty state.
- Narrow screens: section 5, US-1 (a).

## 4. Screen and state inventory (after design call 2)
- PS-01 Room page, section "Points" (screens/01-room-page-points.html; REQ-PS030 to REQ-PS035, REQ-PS041). 4 states:
  1. member, default: the approved design (DS-1 to DS-3, US-1 (a), US-2 (a)), with the screen-reader transcript;
  2. no result declared yet in the room: everyone 0, 0 and "–";
  3. loading: no heading row;
  4. load error (no connection): no heading row.
  - A note after state 4 (#nc) records the former states 5 and 6 (US-1 (b), US-2 (b)) as not chosen. Their drawings were removed in call 2.
  - Not drawn again:
    - the room creator's page: the same section, in the creator's page order (match-results 03 st2);
    - the 5xx error: as state 4 with the server's text.
- PS-02 Texts (screens/02-texts.html): every text in place, with its tag, its final key and where it shows. Groups: A heading row; B cells; C for screen readers only; D no longer shown; E unchanged around them.
- components.html. Section numbers are kept from call 1, so the anchors stay valid:
  1. rows with the heading row at full width (every case);
  2. the 360 px two-line layout (US-1 (a));
  3. not chosen (US-1 (b)), a note only;
  4. the number cells and what a screen reader reads;
  5. pattern (a), with its structure and transcript (US-2 (a));
  6. not chosen (US-2 (b)), a note only;
  7. loading and error (no heading row);
  8. contrast.
- index.html: the gallery, with status badges and the approved answers of US-1 and US-2.

## 4a. Points-stats additions (tokens.css lines 627 to 660, appended after the match-results tokens)
Classes only. Every value is a token or a plain layout value: 6rem, 22.5rem, and the 1 : 1.25 : 1 column ratio. No custom property is declared.

Lines:
- 627 to 631: the design file's header comment. Do not copy it.
- 632: a blank line.
- 633 to 655: the approved block, which the app copies (section 10.3):
  - 633 to 640: its comment;
  - 641 to 655: its rules.
- 656: a blank line.
- 657 to 660: specimen pages only. Not product UI; do not copy it into the app.

The approved block (lines 633 to 655) uses 5 tokens: --color-text-muted, --space-2, --space-4, --text-sm and --text-xs. All 5 exist in frontend/src/styles/tokens.css (checked 2026-12-11). Its classes:
- .points-stats: the wrapper of the heading row and the list.
- .points-head: the heading row, a grid with the row's columns. Its first child is the empty cell over "who".
- .points-head__label: muted, weight 600, right-aligned; 13 px, and 14 px from 40rem. It wraps, and hyphenates where the browser can, only if a label is wider than its column.
- .points-row.points-row--stats: a modifier of the approved row.
  - Below 40rem: who spans the first line, and three columns in the ratio 1 : 1.25 : 1 hold the numbers, with 8 px gaps.
  - From 40rem: who, then 3 x 6rem, with 16 px gaps.
- .points-row__value--plain: weight 400, for Appearances and Win ratio.
- .points-row__value--none: muted, for the dash cell.
- The number cells reuse the approved .points-row__value (bold, tabular figures, right-aligned, no wrap).

Specimen block (lines 657 to 660): .specimen__frame--phone (a 360 px frame), .transcript and .transcript__role. It uses --space-1, --space-5, --text-sm and --color-text-muted.

Removed in call 2 (not chosen):
- the US-1 (b) block: .points-stats--one-line, a container query below 40rem with 3 x 3.5rem columns;
- the US-2 (b) block: .points-table (the table, thead and tbody as blocks).

No page uses either class any more (checked, section 11).

Nothing in the approved classes is redefined: the new selectors are new class names or the compound .points-row.points-row--stats. None of the 9 class names left in the block occurs in docs/design/match-results/tokens.css, and none is used as a class in frontend/src. "points-stats" appears there only in comments, as the feature name (checked 2026-12-11).

## 5. Screen questions: approved answers (Gate A, 2026-12-11, "go with recommendations")
- US-1 Layout below 40rem of width (REQ-PS041: at 360 px nothing clipped, no sideways scroll). Approved: (a).
  - (a) Two lines per row [recommended; APPROVED 2026-12-11]:
    - The name, "You" and the login are on the first line. The three numbers are on the second, under their heading labels.
    - The middle column (the longest label, "Appearances") is a quarter wider than the other two.
    - On a real 360 px screen the names keep the full 280 px of the card. "Appearances" fits from about 293 px of screen width.
    - Shown in components section 2 and PS-01 st1.
  - (b) One line per row [not chosen; drawing and CSS removed in call 2]:
    - The numbers stayed on the name line, in columns 3.5rem wide.
    - At 360 px the names got 88 px, so most names wrapped and long ones broke inside words. "Appearances" also broke inside the word (Chrome on Windows does not hyphenate it).
    - Below about 312 px of screen width, the "You" badge no longer fitted the name column.
  - Why (a): every number keeps its column and every name stays readable on a phone.
- US-2 How a screen reader reads each number with its column name (REQ-PS035; no visible text added). Approved: (a).
  - (a) The list, with the column names for screen readers only [recommended; APPROVED 2026-12-11]:
    - The approved ordered list named "Points" stays (DM-10).
    - The heading row is hidden from screen readers (aria-hidden).
    - Each number cell starts with its column name in a visually hidden span: "Points ", "Appearances " or "Win ratio ". These are the same words as the labels.
    - The dash is hidden and is followed by a visually hidden "No appearances".
    - A row is read as "Anna Kovacs anna.kovacs Points 5 Appearances 7 Win ratio 71%". With 0 appearances it ends "... Win ratio No appearances".
    - Each number cell is its own block, so read line by line it is "Points 5", "Appearances 7", "Win ratio 71%".
    - Shown in components section 5 and PS-01 st1 (transcripts).
  - (b) A table [not chosen; drawing and CSS removed in call 2]:
    - It was a table named "Points" with column headers, the name and login as each row's header, and explicit ARIA table roles.
    - Its column names were read reliably only when the user moved cell by cell with the table keys.
    - It would have replaced the approved list and its tests.
  - Why (a): the column name is part of each cell's text, so every reading mode, browser and screen reader reads it the same way. The narrow layout changes nothing for screen readers, and the approved list and its tests stay.
  - The transcripts are the accessible text and roles that the markup gives, which the frontend tests can check (section 10.5). No screen-reader test was run in this step (as in match-results, section 9).

## 6. Copy table (EVENTS_COPY keys; final, approved 2026-12-11)
Counts:
- 8 PROPOSAL texts (spec 7.3, word for word; none changed), all approved 2026-12-11;
- 0 NEW texts;
- REUSED texts as listed in 6.3;
- 2 texts no longer shown.

Screen 02 shows every row in place. The keys are final (section 10.1).

### 6.1 PROPOSAL (spec 7.3, word for word) - approved 2026-12-11
| # | Key | Text | Source | Where |
|---|---|---|---|---|
| S1 | points.columns.points | Points | spec 7.3 heading row; REQ-PS033 | heading row, first number column; also the hidden name before each points number. The same word as the section title (P15, points.heading), but deliberately a separate key |
| S2 | points.columns.appearances | Appearances | spec 7.3 heading row | heading row, second column; hidden name before each appearances number |
| S3 | points.columns.winRatio | Win ratio | spec 7.3 heading row | heading row, third column; hidden name before each win ratio |
| S4 | (no key: the number as digits) | {n} (points) | spec 7.3 cells; REQ-PS033 | Points cell, bold |
| S5 | (no key: the number as digits) | {n} (appearances) | spec 7.3 cells | Appearances cell |
| S6 | points.percent(p) | {p}% | spec 7.3 cells; REQ-PS022 | Win ratio cell |
| S7 | points.noRatio | – (en dash, U+2013) | spec 7.3 cells; REQ-PS023 | Win ratio cell with 0 appearances; hidden from screen readers |
| S8 | points.noAppearances | No appearances | spec 7.3 cells (screen-reader text); REQ-PS023, REQ-PS035 | after the dash, for screen readers only |

### 6.2 No longer shown (REQ-PS033; approved 2026-12-11)
- P16 points.value(n) "{n} points" and P17 points.value(1) "1 point" (approved 2026-12-08): the bare number under "Points" (S4) replaces them. Remove the key (section 10.1).

### 6.3 REUSED (approved 2026-12-08; unchanged)
- P15 points.heading "Points": the section title (h2) and the name of the list.
- R10 participants.you "You".
- N2 points.loading "Loading points...".
- N3 points.errorTitle "The points could not be loaded.".
- R6 ROOMS_COPY.common.network, R8 ROOMS_COPY.common.server and R9 COPY.tryAgain.

## 7. Contrast (computed 2026-12-10 from tokens.css; WCAG relative luminance; light / dark)
AA requires 4.5:1 for text. There is no new colour pair: the new parts use the text and muted colours on the card surface, as the approved rows do. 0 failures. Call 2 changed no colour.

| Pair | Light | Dark |
|---|---|---|
| Heading labels (muted, 13/14 px, 600) on surface | 7.55 | 8.27 |
| Points number (text, bold) on surface | 15.65 | 13.93 |
| Appearances and Win ratio numbers (text, regular) on surface | 15.65 | 13.93 |
| Dash for 0 appearances (muted) on surface | 7.55 | 8.27 |
| Name (text, bold) on surface (unchanged) | 15.65 | 13.93 |
| Login (muted) on surface (unchanged) | 7.55 | 8.27 |
| "You" badge text on its fill (unchanged) | 13.92 | 12.31 |
| Row rules (divider) on surface, decorative (no minimum) | 1.39 | 1.36 |

## 8. Gate A list and result
Result, 2026-12-11: the user answered "go with recommendations" (verbatim, relayed by the orchestrator). The orchestrator read it as DS-1 (a), DS-2 (a), DS-3 (a), US-1 (a), US-2 (a) and texts (a). Every item below is approved with its recommended option, and none was overridden.
1. DS-1 Inherited look: the approved match-results look (the same tokens, byte-identical; the same place below Events; the same rows, "You", order, loading line and error). Only the heading row and the numbers are new.
   - Options: (a) Approve [recommended]; (b) Change something.
   - Result: (a), approved.
2. DS-2 Heading row: three small muted labels on their own line between the title and the first row, right-aligned over the numbers, with nothing over the names. Plain text, no sorting, shown only with the rows.
   - Options: (a) Approve as drawn [recommended]; (b) the labels on the title line; (c) change something else.
   - Result: (a), approved as drawn.
3. DS-3 Desktop rows: one line per row and three right-aligned number columns of equal width. Points is bold, Appearances and Win ratio regular. 0 appearances shows a grey dash, and "0%" stays in the normal text colour.
   - Options: (a) Approve as drawn [recommended]; (b) all bold; (c) all regular; (d) change something else.
   - Result: (a), approved as drawn.
4. US-1 Narrow screens (360 px).
   - Options: (a) two lines per row [recommended]; (b) one line per row.
   - Result: (a), approved.
5. US-2 Screen readers.
   - Options: (a) keep the list, with each number carrying its column name as text for screen readers only [recommended]; (b) a table.
   - Result: (a), approved: the list, the visible heading row aria-hidden, and a visually hidden column name before each number.
6. Texts (spec 7.3, word for word): "Points", "Appearances", "Win ratio"; bare numbers and "{p}%"; "–" read as "No appearances". P16 and P17 are no longer shown.
   - Options: (a) Approve all as written [recommended]; (b) change a text.
   - Result: (a), all approved as written.

## 9. Checks run in design call 1 (2026-12-10 to 2026-12-11)
These records use call 1's numbering and the call-1 files. Components sections 3 and 6 and PS-01 states 5 and 6 were full drawings then. Call 2 replaced them (section 11).
- Tokens, prefix: from docs/design, `head -c 35948 points-stats/tokens.css | cmp - match-results/tokens.css` (35948 is the byte size of match-results/tokens.css, LF line endings): identical, exit 0. In call 1 the file was 39791 bytes and 674 lines.
- Tokens, appended block: `grep -Ec '(^|[;{[:space:]])--[A-Za-z0-9-]+[[:space:]]*:'` on the tail gave 0, so no custom property was declared.
- Contrast: a Python script computed the 8 pairs of section 7 from the token values, light and dark: 0 failures.
- Text widths, measured in headless Chrome (Segoe UI):

  | Text | Measured width |
  |---|---|
  | "Appearances", weight 600 | 81.7 px at 14 px, 75.9 px at 13 px |
  | "Win ratio", weight 600 | 58.8 px at 14 px, 54.6 px at 13 px |
  | "100%", bold | 41.5 px |

  These widths set the 6rem desktop columns and the 1 : 1.25 : 1 narrow columns.
- Layout, automated (headless Chrome with its own profile; each page in an iframe 360 or 1280 px wide):
  - components.html, screens 01 and 02 and index.html at 360 and 1280 px: no sideways scroll on any page, and no heading label of the recommended layout wrapped.
  - The overflow of the one-line alternative at about 310 px (US-1 (b)) was recorded in section 5.
  - At a true 360 px, every state of screen 01 had 0 overflow.
- Renders: read at 1280 and 360 px, light and dark, for every components section, every state of screen 01, screen 02 and index.html.
- Fixed during call 1:
  - The heading row and the list now share a wrapper.
  - The narrow columns are now 1 : 1.25 : 1.
  - The specimen cells sit in an .actions row.
- Not run: screen reader, keyboard-only and touch tests.

## 10. Handoff for the react-developer (plan step P5, react call 2, plan steps 3 to 5)
Read all of section 10 first. Then use:
- screens/01-room-page-points.html states 1 to 4 for the section. Do not build the "Not chosen" note.
- components.html sections 1, 2, 4, 5 and 7 for every case. Sections 3 and 6 are not chosen.
- screens/02-texts.html for every text with its key.

Where this section and a screen differ, this section wins; 10.7 lists the differences. Everything not named here stays as built: the section's place on the room page, the h2, the loading line, the error, the re-read when members change, and the 404 handling.

### 10.1 EVENTS_COPY.points: final keys and texts (approved 2026-12-11)
Change the `points` group of `EVENTS_COPY` in frontend/src/events/copy.ts:
- add 6 keys (S1 to S3 and S6 to S8; the nested group `columns` holds three of them);
- remove 1 key, `value` (P16 and P17);
- keep 3 keys unchanged.

The texts are exact, character for character.

| Key | Exact text | Notes |
|---|---|---|
| points.heading | Points | unchanged (P15): the h2 and the list's name |
| points.columns.points | Points | NEW key (S1): first heading label; hidden name before the points number |
| points.columns.appearances | Appearances | NEW key (S2) |
| points.columns.winRatio | Win ratio | NEW key (S3) |
| points.percent(p) | {p}% | NEW key (S6): the digits, then "%", with no space. p comes from `winRatioOf(...)` (kind 'percent'), a whole number from 0 to 100 |
| points.noRatio | – | NEW key (S7): exactly one character, U+2013 EN DASH. It is not U+002D (hyphen-minus) and not U+2014 (em dash) |
| points.noAppearances | No appearances | NEW key (S8): screen readers only |
| points.loading | Loading points... | unchanged (N2): three full stops |
| points.errorTitle | The points could not be loaded. | unchanged (N3) |
| ~~points.value(n)~~ | ~~{n} points / 1 point~~ | REMOVE (P16, P17; REQ-PS033) |

The group after the change:
```ts
  points: {
    heading: 'Points',
    columns: {
      points: 'Points',
      appearances: 'Appearances',
      winRatio: 'Win ratio',
    },
    percent: (p: number): string => `${p}%`,
    noRatio: '–',
    noAppearances: 'No appearances',
    loading: 'Loading points...',
    errorTitle: 'The points could not be loaded.',
  },
```
- The character in `noRatio` is U+2013. The repo already has non-ASCII literals in copy files, for example "…" in auth/copy.ts. In copy.test.ts assert it as `'–'`, so a hyphen cannot slip in.
- `percent` is a format, not a computation. The rounding is `winRatioOf` (frontend/src/events/winRatio.ts, already built).

### 10.2 Markup (exact; PointsSection.tsx)
The section, the h2, `aria-labelledby={titleId}`, the error branch (FailureAlert) and the loading branch (the progress line) are unchanged. Only the data branch of `PointsBody` and `PointsRowItem` change.

Data branch: the heading row and the list share one wrapper. The heading row exists only in this branch, so it never shows while the section loads or after it failed:
```tsx
<div className="points-stats">
  <div className="points-head" aria-hidden="true">
    <span />
    <span className="points-head__label">{EVENTS_COPY.points.columns.points}</span>
    <span className="points-head__label">{EVENTS_COPY.points.columns.appearances}</span>
    <span className="points-head__label">{EVENTS_COPY.points.columns.winRatio}</span>
  </div>
  <ol className="points-rows" aria-labelledby={titleId}>
    {points.data.map((row) => (
      <PointsRowItem key={row.userId} row={row} isViewer={row.userId === viewerId} />
    ))}
  </ol>
</div>
```
- The heading row and the `ol` sit in the `div`. The `div` has no role. It is the section's one grid item after the h2, so the section's 12 px gap sits above the labels. The labels sit 8 px above the first rule.
- The first `<span />` is the empty cell over the names. It must be there: the grid places the labels by position.
- `aria-hidden="true"` hides the whole heading row from screen readers. Each cell carries its column name instead (US-2 (a)).
- The `ol` keeps `aria-labelledby={titleId}`, so `getByRole('list', { name: 'Points' })` still finds it, and its listitems are the rows only.

Row (`PointsRowItem`). The who part is unchanged. `ratio` is computed in the component body with `winRatioOf`, imported from './winRatio':
```tsx
const ratio = winRatioOf(row.points, row.appearances);
<li className="points-row points-row--stats">
  <div className="points-row__who">
    <span className="points-row__name">
      <span>{`${row.name} ${row.surname}`}</span>
      {isViewer && (
        <>
          {' '}
          <span className="badge badge--you">{EVENTS_COPY.participants.you}</span>
        </>
      )}
    </span>{' '}
    <span className="points-row__login">{row.login}</span>
  </div>{' '}
  <span className="points-row__value">
    <span className="visually-hidden">{EVENTS_COPY.points.columns.points}{' '}</span>
    {row.points}
  </span>{' '}
  <span className="points-row__value points-row__value--plain">
    <span className="visually-hidden">{EVENTS_COPY.points.columns.appearances}{' '}</span>
    {row.appearances}
  </span>{' '}
  {ratio.kind === 'percent' ? (
    <span className="points-row__value points-row__value--plain">
      <span className="visually-hidden">{EVENTS_COPY.points.columns.winRatio}{' '}</span>
      {EVENTS_COPY.points.percent(ratio.percent)}
    </span>
  ) : (
    <span className="points-row__value points-row__value--plain points-row__value--none">
      <span className="visually-hidden">{EVENTS_COPY.points.columns.winRatio}{' '}</span>
      <span aria-hidden="true">{EVENTS_COPY.points.noRatio}</span>
      <span className="visually-hidden">{EVENTS_COPY.points.noAppearances}</span>
    </span>
  )}
</li>
```
Rules for the markup:
- Each hidden column name ends with one space inside its hidden span (`{' '}`). That space separates the name from the number in the text ("Points 5", not "Points5").
- Write each space as `{' '}`. A bare trailing space before `</span>` can be lost to formatting.
- The spaces between the cells (`{' '}` after `</div>` and after each value `</span>`) keep the row's text as one readable string. The grid ignores whitespace-only text, so they add no visible space.
- Class per cell:
  - Points: `points-row__value` (bold).
  - Appearances and Win ratio: `points-row__value points-row__value--plain` (regular).
  - The dash cell: also `points-row__value--none` (muted).
  - "0%" (played, never won) has no `--none` class and keeps the text colour.
- `.visually-hidden` is the built global class in frontend/src/styles/rooms.css (line 118), which main.tsx loads. Add no new class for it.
- There are no links, buttons, rank numbers or tooltips in the rows, and nothing interactive: no hover, focus, active or disabled state.

The resulting DOM. This is screens/01 state 1, with the class names and spaces exact. Ids differ: the app uses useId.
```html
<li class="points-row points-row--stats"><div class="points-row__who"><span class="points-row__name"><span>Anna Kovacs</span></span> <span class="points-row__login">anna.kovacs</span></div> <span class="points-row__value"><span class="visually-hidden">Points </span>5</span> <span class="points-row__value points-row__value--plain"><span class="visually-hidden">Appearances </span>7</span> <span class="points-row__value points-row__value--plain"><span class="visually-hidden">Win ratio </span>71%</span></li>
<li class="points-row points-row--stats"><div class="points-row__who"><span class="points-row__name"><span>Omar Farouk</span></span> <span class="points-row__login">omar.farouk</span></div> <span class="points-row__value"><span class="visually-hidden">Points </span>0</span> <span class="points-row__value points-row__value--plain"><span class="visually-hidden">Appearances </span>0</span> <span class="points-row__value points-row__value--plain points-row__value--none"><span class="visually-hidden">Win ratio </span><span aria-hidden="true">–</span><span class="visually-hidden">No appearances</span></span></li>
```

### 10.3 CSS: the block to copy into frontend/src/events/events.css
- Copy lines 633 to 655 of docs/design/points-stats/tokens.css, verbatim, to the end of frontend/src/events/events.css, after its current last line 164 (`.points-row__value { ... }`). Lines 633 to 640 are the comment "/* Points with Appearances and Win ratio (REQ-PS030 to REQ-PS035; DS-2, DS-3, US-1 (a))...". Lines 641 to 655 are the rules, from `.points-stats { min-width: 0; }` to the closing `}` of `@container (min-width: 40rem) { ... }`. That is 23 lines and 1920 bytes.
- Put a one-line header before it, for example: "/* Points-stats classes (docs/design/points-stats/handoff.md, section 4a), copied verbatim from the approved design tokens.css. */".
- Do not copy:
  - lines 627 to 632: the design file's header comment and a blank line;
  - lines 657 to 660: the specimen-only classes .specimen__frame--phone, .transcript and .transcript__role;
  - lines 1 to 626: the match-results tokens and classes, which the app has already.
- It replaces no existing rule. events.css lines 154 to 164 stay byte-identical: the Points comment, .points-rows, .points-row, .points-row__who, .points-row__name, .points-row__login and .points-row__value. They equal design tokens.css lines 616 to 626 (diffed 2026-12-11).
- The new block builds on those rules:
  - `.points-row.points-row--stats` (two classes) overrides the grid columns and the gap of the base `.points-row`;
  - the value cells keep `.points-row__value` (bold, tabular figures, right-aligned, no wrap) and add the `--plain` and `--none` modifiers.
- Tokens: the block uses 5 tokens: --color-text-muted, --space-2, --space-4, --text-sm and --text-xs. All 5 exist in frontend/src/styles/tokens.css (checked 2026-12-11):
  - --color-text-muted: line 12, and the dark value at line 61;
  - --text-xs: line 34;
  - --text-sm: line 35;
  - --space-2: line 42;
  - --space-4: line 44.
- No custom property is declared, and no token changes.
- The block has no `.is-hover` or `.is-focus` selectors.
- None of its 6 class names (points-stats, points-head, points-head__label, points-row--stats, points-row__value--plain, points-row__value--none) is used in frontend/src yet.
- events.css is already imported by PointsSection.tsx.

### 10.4 Layout
The 40rem switch is a container query.
- In the app the container is `.screen` (frontend/src/index.css, `container-type: inline-size`), so the switch is at 640 px of window width.
- In the mockups the container is `.main`, measured inside its 16 px side padding, so they switch at about 672 px of window width. Between 640 and 672 px the app already shows the one-line layout. At 640 px the card's content is 560 px wide and the who column gets 224 px (computed). This is a known mockup difference, the same as in match-results.

From 40rem (desktop; components section 1, PS-01 st1 at 1280 px):
- Each row is one line, with the grid `minmax(0, 1fr) repeat(3, 6rem)` and 16 px column gaps. Who takes the free width; the number columns are 96 px each.
- The heading row has the same grid, so the labels sit over their numbers. Its first cell is empty. The labels are 14 px (--text-sm).

Below 40rem (narrow; components section 2, PS-01 st1 at 360 px):
- Each row has two lines.
  - Line 1: who spans the full width (`grid-column: 1 / -1`).
  - Line 2: the three numbers, in columns `minmax(0, 1fr) minmax(0, 1.25fr) minmax(0, 1fr)` with 8 px gaps. The middle column (Appearances) is a quarter wider.
- The heading row uses the same three columns. Its empty first cell spans a zero-height first line. The labels are 13 px (--text-xs) and sit over the numbers of line 2.
- At a 360 px window the card content is 280 px. The names get the full 280 px, and the number columns are about 81, 102 and 81 px. "Appearances" (76 px at 13 px) fits.
- Nothing is clipped and nothing scrolls sideways (REQ-PS041; checked in the mockups, section 11).

At every width:
- Numbers are right-aligned, in tabular figures, with no wrap.
- Points is weight 700; Appearances and Win ratio are 400. The dash is muted.
- Rows are ruled (top rule on the list, bottom rule on each row) with 12 px vertical padding, as built.
- Long names and logins wrap anywhere, as built.

### 10.5 States to build, and the tests
States (PS-01):
1. Rows (st1): the heading row and the list. Each row shows the bare points, the bare appearances, and "{p}%" or the dash.
2. No result yet (st2): every row 0, 0 and the dash. The heading row is shown, because there are rows.
3. Loading (st3): the built progress line "Loading points...". No heading row and no list.
4. Error (st4): the built FailureAlert with "The points could not be loaded.", the failure text and "Try again". No heading row, no list and no stale rows.
- 404 and 401: unchanged.
- There is no empty state (REQ-M051).

The expected text of each row. The existing tests read rows with `item.textContent`. In the formats below, brackets mark a part that appears only on the viewer's row.
- With appearances: `{name} {surname}[ You] {login} Points {points} Appearances {appearances} Win ratio {p}%`
- With 0 appearances: `{name} {surname}[ You] {login} Points 0 Appearances 0 Win ratio –No appearances`
  - textContent includes the aria-hidden dash (U+2013), directly followed by "No appearances" with no space.
- What a screen reader gets is the same text without the aria-hidden parts:
  - `{name} {surname}[ You] {login} Points {points} Appearances {appearances} Win ratio {p}%`
  - with 0 appearances: `{name} {surname}[ You] {login} Points 0 Appearances 0 Win ratio No appearances`
  - A test can compute it with a small helper: clone the item, remove every `[aria-hidden="true"]` element, and read the clone's textContent.

Examples, read from the mockup DOM in headless Chrome (section 11):

| Row | textContent | Screen reader |
|---|---|---|
| 5 points, 7 appearances | "Anna Kovacs anna.kovacs Points 5 Appearances 7 Win ratio 71%" | the same |
| 5 points, 8 appearances | "Jonas Berg jonas.berg Points 5 Appearances 8 Win ratio 63%" | the same |
| the viewer, 1 point, 3 appearances | "Mira Patel You mira.patel Points 1 Appearances 3 Win ratio 33%" | the same |
| 0 points, 4 appearances | "Diego Alvarez diego.alvarez Points 0 Appearances 4 Win ratio 0%" | the same |
| 0 appearances | "Omar Farouk omar.farouk Points 0 Appearances 0 Win ratio –No appearances" | "Omar Farouk omar.farouk Points 0 Appearances 0 Win ratio No appearances" |

With the current fixtures, `pointsRow(person, points)` defaults appearances to points, so the texts would be:

| Fixture | textContent |
|---|---|
| `pointsRow(MIRA, 5)` | "Mira Patel mira.patel Points 5 Appearances 5 Win ratio 100%" |
| `pointsRow(ANNA, 1)`, the viewer | "Anna Kovacs You anna.k Points 1 Appearances 1 Win ratio 100%" |
| `pointsRow(PETER, 0)` | "Peter Hall peter.h Points 0 Appearances 0 Win ratio –No appearances" |

Give some rows appearances above their points, for example `pointsRow(MIRA, 5, 8)` for "63%", so the tests also show the rounding wiring.

Query notes for tests:
- The hidden spans normalise to the same words as the labels: getByText trims "Points " to "Points". So `getAllByText('Points')` in the region finds the h2, the heading label and one hidden span per row, and `getByText('Appearances')` throws because there are many matches.
  - For the heading row, use `{ selector: '.points-head__label' }` or the `.points-head` element.
  - A bare number can also repeat in a row (5 points and 5 appearances).
- `getByRole` skips the aria-hidden heading row, so the listitem count is the number of rows.

Tests to write (PointsSection.test.tsx; intent of plan step 4):
- The heading row is present only with the rows:
  - `.points-head` has `aria-hidden="true"`;
  - its children are an empty span, then "Points", "Appearances" and "Win ratio";
  - it comes before the `ol` and is not inside it.
- While loading and after an error, there is no `.points-head` and no "Appearances" text in the region.
- Each row's textContent and its screen-reader text (above). The rows keep the server's order, and "You" is on the viewer's row only.
- Class checks:
  - the Points cell has `points-row__value` and no `--plain`;
  - the Appearances and Win ratio cells have `points-row__value--plain`;
  - only the dash cell has `points-row__value--none`.
- 0 appearances:
  - `within(item).getByText('–')` has `aria-hidden="true"`;
  - `getByText('No appearances')` has class `visually-hidden`;
  - every hidden column name has class `visually-hidden`.
- Played, never won: "0%", not the dash.
- AC-PS005 wiring through the section: the rows (2, 3), (1, 8), (1, 2), (0, 2), (3, 3), (0, 0) and (23, 40) show "67%", "13%", "50%", "0%", "100%", "–" and "58%". The full rounding cases stay in winRatio.test.ts.
- The region has no link and no button (unchanged).

### 10.6 Existing tests the approved texts make wrong (plan decision C2 (a): rewrite and keep the intent)
- frontend/src/events/PointsSection.test.tsx:
  - "lists every member...": the expected textContent array, and `getByText('5 points')`. Use the formats in 10.5, and check the Points cell's class through the cell, not through the text "5 points".
  - "has no links, no buttons and no rank numbers in the rows (UM3)": `queryByText(/^\d+\.?$/)` now matches the bare number cells, because getByText reads an element's own text nodes and the Points cell's own text is "5". Keep the intent with a structural check:
    - every listitem has exactly 4 element children: `.points-row__who`, then three `.points-row__value`, so there is no leading rank cell;
    - the heading row's first child is empty;
    - optionally, `queryByText(/^\d+\.$/)` (a number with a full stop, the rank form) finds nothing.
  - "st3: lists everyone with "0 points"...": it becomes "Points 0 Appearances 0 Win ratio –No appearances" per row (10.5). The title of the test changes with it.
- frontend/src/events/copy.test.ts:
  - remove the `points.value(%i)` table (P16 and P17 are retired);
  - add the six new keys with their exact texts (10.1), with `points.noRatio` asserted as `'–'`;
  - `points.percent(58)` is "58%" and `points.percent(0)` is "0%".
- frontend/src/rooms/roomPage.test.tsx: lines 164, 172 and 192, the Points rows' textContent ("1 point", "0 points", "2 points").
- frontend/src/events/matchResultJourneys.test.tsx: lines 229 to 233, the F-M3 Points rows ("3 points", "1 point", "0 points").
  - Line 234 (`not.toHaveTextContent(/Winner|Team A|point/)` on the events row) is not affected.
- Not affected: usePoints.test.tsx and api.test.ts (no texts).
- Comments that describe "{n} points" become stale: the PointsRowItem doc comment in PointsSection.tsx, and the test titles. Update them.

### 10.7 Notes outside the screens, and differences from the mockups
1. The mockups draw the section error with the `alert__body` wrapper. The build keeps the built `<FailureAlert>`, unchanged (as in match-results 10.8).
2. The mockups' ids (s1-pt and so on) are fixed strings; the build uses useId, as today.
3. In the mockups `.visually-hidden` comes from the design tokens.css. In the app it comes from rooms.css. The rule is the same.
4. The 40rem switch happens at 640 px of window width in the app and at about 672 px in the mockups (10.4).
5. `hyphens: auto` on the labels works only with a language set. frontend/index.html has `lang="en"`. At the drawn widths no label wraps (section 11), so hyphenation is only a fallback for very wide system fonts.
6. Not chosen, so do not build them: US-1 (b), one line per row on narrow screens; US-2 (b), a table. Their CSS is not in the design tokens any more.
7. The 360 px check stays by eye in the app (plan step 5; no browser e2e runner in the repo).

## 11. Design call 2 record (2026-12-11)
- Input: the user's Gate A answer, verbatim "go with recommendations", relayed by the orchestrator with its reading (DS-1 to DS-3 (a), US-1 (a), US-2 (a), texts (a)). It is an explicit approval, so this call set "Status: approved-style (2026-12-11)".
- Changes, all under docs/design/points-stats/:
  - tokens.css:
    - removed the CSS of the two alternatives that were not chosen: US-1 (b), .points-stats--one-line (6 lines); US-2 (b), .points-table (7 lines); and their blank lines;
    - replaced the 4-line header comment of the appended block with a 5-line one (lines 627 to 631).
    - The approved block (now lines 633 to 655) is byte-identical to call 1's lines 632 to 654 (diffed). The specimen block is unchanged.
    - The file is 38788 bytes and 660 lines. The appended block is 2840 bytes and 34 lines (627 to 660).
  - components.html: sections 3 (US-1 (b)) and 6 (US-2 (b)) are now one-paragraph notes, "Not chosen", with no drawing; the section numbers and anchors are kept. The page title and header say approved, and sections 2 and 5 say "approved" instead of "recommended". The note in section 4 no longer refers to pattern (b).
  - screens/01-room-page-points.html: states 5 and 6 were removed, so there are 4 states ("State n of 4"). A labelled note "Not chosen at Gate A (2026-12-11): the former states 5 and 6" (#nc) records them. The header and the labels say approved.
  - screens/02-texts.html: the header, the group titles and the notes say approved, and the keys are final. References to states 5 and 6 and to pattern (b) were removed. Group D says the key points.value is removed.
  - index.html:
    - the status badge says "Status: approved-style (2026-12-11)";
    - each "For review" badge became "Approved 2026-12-11", using the gallery-only `.badge--approved` in index.html's own style block. It has the same success colours as match-results' gallery badge (6.86 / 7.98, unchanged tokens);
    - the US-1 and US-2 comparison cards became one card with the approved answers (two frames: components #c2 and #c5);
    - the links to the removed states and sections were removed, and the header text says what was approved.
  - handoff.md (this file): the status, the approval record at the top, every decision and question marked approved, the copy table final, section 8 results, section 10 and this section.
- Checks run (2026-12-11):
  - Tokens, prefix: from docs/design, `head -c 35948 points-stats/tokens.css | cmp - match-results/tokens.css`: identical, exit 0.
  - Tokens, appended block: `tail -c +35949 points-stats/tokens.css | grep -Ec '(^|[;{[:space:]])--[A-Za-z0-9-]+[[:space:]]*:'` gives 0, so no custom property is declared.
  - The approved block's var() names (lines 633 to 655) are 5 tokens, all present in frontend/src/styles/tokens.css. The whole appended block uses 7, all present.
  - New class names: none of the 9 occurs in match-results/tokens.css, and none is used as a class in frontend/src ("points-stats" occurs only in comments).
  - events.css lines 154 to 164 equal points-stats/tokens.css lines 616 to 626 (diff, identical).
  - Static HTML check (a Python script in the session scratchpad, html.parser) on index.html, components.html and screens 01 and 02 checked three things:
    - tag balance: 0 errors and 0 unclosed elements;
    - every class used is defined in tokens.css or the page's own style block: 0 undefined;
    - every `#anchor` and file link resolves: 0 missing. No page uses .points-stats--one-line or .points-table.
  - A negative test of the same script (an unclosed div, a removed class, a broken anchor) reported all three.
  - Layout, automated: headless Chrome (`--headless=new`, its own profile in the session scratchpad, `--allow-file-access-from-files`), each page in an iframe 360 or 1280 px wide, with a script reading the page. The pages were index.html, components.html and screens 01 and 02, each at 360 and 1280 px. Results:
    - no sideways scroll (scrollWidth equals clientWidth on every page);
    - 0 elements wider than their box;
    - 0 heading labels wrapped (components 10, screen 01 6, screen 02 3 at each width);
    - every heading row is aria-hidden;
    - every heading row has rows below it, except the heading-row text specimen of screen 02 group A, which is meant to stand alone.
    - The row texts of 10.5 were read from the same DOM: textContent, and the text without aria-hidden parts.
  - Renders, read (PNGs outside the repo, in the session scratchpad):
    - index.html opened directly at 1280 light, and in the frame at 1280 light and 360 dark;
    - components #c2 at 1280 light;
    - components #c3 (the not-chosen note) at 1280 dark;
    - components #c5 at 360 dark;
    - screen 01 #st4 at 1280 dark and the #nc note at 360 light;
    - screen 02 #g3 at 360 light.
    - The badges render, the notes are plain text, and nothing changed in the approved look.
  - No Chrome process of the checks was left running (checked with tasklist after the checks).
  - `git status`: only docs/design/points-stats/ changed in this call. docs/design/match-results/, the spec, frontend/ and backend/ were not edited by this call.
  - Not run: screen reader, keyboard-only and touch tests. The aria is in the markup; the frontend tests check it (10.5).

## Feedback for ui-ux-designer (mobile-designer writes; id, screen, problem, proposed change, severity, state)
None. No mobile pass is planned (spec REQ-PS041: the narrow layout is chosen in this design step).

## Responses (ui-ux-designer writes)
None.
