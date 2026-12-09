import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ME, ROOM_CREATOR, USER, roomReply, roomRoute, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';
import type { EventPage, TeamMember } from './api';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  EVENT_URL,
  FUTURE,
  KATRIN,
  MIRA,
  NOW,
  PAST,
  PETER,
  ROOM_AS_MEMBER,
  VIEWER_ID,
  drawOf,
  eventPage,
  footballMatch,
  freezeClock,
  reply,
  resultOf,
  teamMember,
} from './testFixtures';
import { TeamsSection } from './TeamsSection';

type PageOptions = Parameters<typeof eventPage>[0];

/** The event page of room 3 as Anna Kovacs (the signed-in user) sees it. */
function openEvent(page: PageOptions, room: object = ROOM_AS_MEMBER) {
  stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: roomReply(room),
    [EVENT_URL]: reply(200, eventPage(page)),
  });
  renderApp('/rooms/3/events/21');
}

const heading = () => screen.findByRole('heading', { level: 1, name: 'Board game night' });
const teams = () => screen.getByRole('region', { name: 'Teams' });
const team = (name: string) => within(teams()).getByRole('region', { name });
const rowsOf = (name: string) => within(within(team(name)).getByRole('list', { name })).getAllByRole('listitem');
const names = (name: string) => rowsOf(name).map((row) => row.textContent);

/** Leo was in Team A and has left the event since (REQ-T030). */
const LEO: TeamMember = { userId: 40, login: 'leo.g', name: 'Leo', surname: 'Grant', inEvent: false };

const MEMBER_MATCH = {
  isParticipant: true,
  participants: [PETER, ANNA, BEN, MIRA, KATRIN],
  maximumUsers: 12,
  kind: footballMatch(4),
} satisfies PageOptions;

describe('event page meta line of a football match (REQ-T042, AC-T015)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows "Football match, {half} v {half}" after the Creator badge and before the time', async () => {
    openEvent({ isCreator: true, participants: [ANNA_CREATOR, BEN], kind: footballMatch(10), maximumUsers: 12 }, ROOM_CREATOR);
    await heading();

    const meta = screen.getByText('Football match, 5 v 5');
    const creator = screen.getByText('Creator', { selector: '.page-meta .badge' });
    const seats = screen.getByText('2 of 12 seats taken');
    expect(meta.parentElement).toBe(seats.parentElement);
    expect(creator.compareDocumentPosition(meta) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(meta.nextElementSibling).toHaveTextContent('7 December 2026');
  });

  it('shows no type text and no Teams section for an event with no type (REQ-T043, REQ-T012)', async () => {
    openEvent({ isCreator: true, participants: [ANNA_CREATOR, BEN] }, ROOM_CREATOR);
    await heading();

    expect(screen.queryByText(/Football match/)).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Teams' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Draw teams' })).not.toBeInTheDocument();
  });
});

describe('Teams section before a draw (REQ-T043, DT-6)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('is the last section, below Participants, and shows "No teams yet." and Draw teams (primary) to the creator', async () => {
    openEvent({ isCreator: true, participants: [ANNA_CREATOR, BEN, MIRA], kind: footballMatch(2) }, ROOM_CREATOR);
    await heading();

    const sections = screen.getAllByRole('heading', { level: 2 }).map((title) => title.textContent);
    expect(sections.at(-1)).toBe('Teams');
    expect(sections.at(-2)).toBe('Participants');
    expect(within(teams()).getByText('No teams yet.')).toBeInTheDocument();
    const draw = within(teams()).getByRole('button', { name: 'Draw teams' });
    expect(draw).toHaveClass('btn--primary');
    expect(draw).toBeEnabled();
    expect(draw).not.toHaveAttribute('aria-disabled');
  });

  it('shows no draw control to a participant who is not the creator (rule A)', async () => {
    openEvent({ isParticipant: true, participants: [PETER, ANNA, BEN], kind: footballMatch(2) });
    await heading();

    expect(within(teams()).getByText('No teams yet.')).toBeInTheDocument();
    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();
  });

  it('keeps Draw teams enabled after the event time (REQ-T023)', async () => {
    openEvent({ isCreator: true, startsAt: PAST, participants: [ANNA_CREATOR, BEN], kind: footballMatch(2) }, ROOM_CREATOR);
    await heading();

    const draw = within(teams()).getByRole('button', { name: 'Draw teams' });
    expect(draw).toBeEnabled();
    expect(draw).not.toHaveAttribute('aria-disabled');
  });
});

describe('Teams section after a draw (REQ-T030, REQ-T032, DT-7, DT-8, AC-T013, AC-T014, AC-T023)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows the draw time to the minute, then Team A and Team B with name and login in the server order', async () => {
    const draw = drawOf([teamMember(BEN), teamMember(PETER)], [teamMember(ANNA), teamMember(MIRA)]);
    openEvent({ ...MEMBER_MATCH, participants: [PETER, ANNA, BEN, MIRA], latestDraw: draw });
    await heading();

    expect(within(teams()).getByText(/^Drawn /)).toHaveTextContent(/^Drawn 5 December 2026, \d{2}:\d{2} \S+$/);
    expect(within(teams()).getByRole('heading', { level: 3, name: 'Team A' })).toBeInTheDocument();
    expect(within(teams()).getByRole('heading', { level: 3, name: 'Team B' })).toBeInTheDocument();
    expect(names('Team A')).toEqual([expect.stringContaining('Ben Carter'), expect.stringContaining('Peter Hall')]);
    expect(names('Team B')).toEqual([expect.stringContaining('Anna Kovacs'), expect.stringContaining('Mira Patel')]);
    expect(within(team('Team A')).getByText('ben.carter')).toBeInTheDocument();
    expect(within(team('Team B')).getByText('mira.patel')).toBeInTheDocument();
    expect(within(teams()).queryByRole('region', { name: 'Not in a team' })).not.toBeInTheDocument();
  });

  it('marks the viewer as You, a member who left as "Not in the event", and lists a newcomer under "Not in a team"', async () => {
    const draw = drawOf([teamMember(ANNA), { ...LEO }], [teamMember(BEN), teamMember(PETER)]);
    openEvent({ ...MEMBER_MATCH, latestDraw: draw });
    await heading();

    const [anna, leo] = rowsOf('Team A');
    expect(within(anna as HTMLElement).getByText('You', { selector: '.badge' })).toBeInTheDocument();
    expect(within(leo as HTMLElement).getByText('Not in the event', { selector: '.badge' })).toBeInTheDocument();
    expect(within(leo as HTMLElement).queryByText('You')).not.toBeInTheDocument();
    expect(names('Not in a team')).toEqual([expect.stringContaining('Mira Patel'), expect.stringContaining('Katrin Meyer')]);
    expect(within(team('Not in a team')).queryByText(/Not in the event|You/)).not.toBeInTheDocument();
    expect(within(teams()).queryByText('Creator')).not.toBeInTheDocument();
  });

  it('shows Draw again (secondary) to the creator, and no control to move a person between teams', async () => {
    const draw = drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]);
    openEvent({ isCreator: true, participants: [ANNA_CREATOR, BEN], kind: footballMatch(2), latestDraw: draw }, ROOM_CREATOR);
    await heading();

    // match-results REQ-M060: once there is a draw, the result control follows "Draw again" (DM-2).
    const buttons = within(teams()).getAllByRole('button');
    expect(buttons).toHaveLength(2);
    expect(buttons[0]).toHaveAccessibleName('Draw again');
    expect(buttons[0]).toHaveClass('btn--secondary');
    expect(buttons[0]).not.toHaveAttribute('aria-disabled');
    expect(buttons[1]).toHaveAccessibleName('Declare winner');
    expect(within(teams()).queryByText('No teams yet.')).not.toBeInTheDocument();
  });

  it('shows "No players to show." for a team with nobody to show (03 state 8)', async () => {
    const draw = drawOf([], [teamMember(ANNA), teamMember(BEN)]);
    openEvent({ ...MEMBER_MATCH, participants: [PETER, ANNA, BEN], latestDraw: draw });
    await heading();

    expect(within(team('Team A')).getByText('No players to show.')).toBeInTheDocument();
    expect(within(team('Team A')).queryByRole('list')).not.toBeInTheDocument();
    expect(rowsOf('Team B')).toHaveLength(2);
  });

  it('shows the new team size in the meta line and the earlier draw in the teams, with no extra text (U10)', async () => {
    const draw = drawOf([teamMember(ANNA), teamMember(BEN)], [teamMember(PETER), teamMember(MIRA)]);
    openEvent({ ...MEMBER_MATCH, kind: footballMatch(2), latestDraw: draw });
    await heading();

    expect(screen.getByText('Football match, 1 v 1')).toBeInTheDocument();
    expect(rowsOf('Team A')).toHaveLength(2);
    expect(rowsOf('Team B')).toHaveLength(2);
  });
});

/** The draw of the result tests: Anna (the creator) and Ben in Team A, Mira and Katrin in Team B. */
const RESULT_DRAW = drawOf([teamMember(ANNA_CREATOR), teamMember(BEN)], [teamMember(MIRA), teamMember(KATRIN)]);

/** The football match of the creator, Anna, with its draw; the match time has passed unless given. */
const CREATOR_MATCH = {
  isCreator: true,
  isParticipant: true,
  participants: [ANNA_CREATOR, BEN, MIRA, KATRIN],
  maximumUsers: 6,
  kind: footballMatch(4),
  startsAt: PAST,
  latestDraw: RESULT_DRAW,
} satisfies PageOptions;

const controls = () => within(teams()).getAllByRole('button');
const RESULT_NOT_YET = 'You can declare the winner after the match time has passed.';
const DRAW_BLOCKED = 'Clear the result to draw again.';

describe('Teams section: the result control of the creator (match-results REQ-M060, REQ-M022, DM-2 to DM-4, 01)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('st1: before the match time, Declare winner follows Draw again, aria-disabled with its reason, and a press opens nothing', async () => {
    openEvent({ ...CREATOR_MATCH, startsAt: FUTURE }, ROOM_CREATOR);
    await heading();
    const user = userEvent.setup();

    expect(controls().map((control) => control.textContent)).toEqual(['Draw again', 'Declare winner']);
    const [again, declare] = controls() as [HTMLElement, HTMLElement];
    expect(again.parentElement).toBe(declare.parentElement);
    expect(again.parentElement).toHaveClass('section-controls');
    expect(again).not.toHaveAttribute('aria-disabled');
    expect(declare).toHaveClass('btn--primary');
    expect(declare).toBeEnabled();
    expect(declare).toHaveAttribute('aria-disabled', 'true');
    expect(declare).toHaveAccessibleDescription(RESULT_NOT_YET);
    expect(within(teams()).getAllByText(RESULT_NOT_YET)).toHaveLength(1);

    await user.click(declare);
    declare.focus();
    await user.keyboard('{Enter}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(declare).toHaveFocus();
  });

  it('st2: after the match time, with no result, Declare winner is the enabled primary action, with no reason', async () => {
    openEvent(CREATOR_MATCH, ROOM_CREATOR);
    await heading();

    const declare = within(teams()).getByRole('button', { name: 'Declare winner' });
    expect(declare).toHaveClass('btn--primary');
    expect(declare).not.toHaveAttribute('aria-disabled');
    expect(declare).not.toHaveAttribute('aria-describedby');
    expect(within(teams()).getByRole('button', { name: 'Draw again' })).not.toHaveAttribute('aria-disabled');
    expect(within(teams()).queryByText(RESULT_NOT_YET)).not.toBeInTheDocument();
    expect(within(teams()).queryByText(DRAW_BLOCKED)).not.toBeInTheDocument();
  });

  it('st4: with a result, Change result is secondary, and Draw again is aria-disabled with its reason and opens nothing', async () => {
    openEvent({ ...CREATOR_MATCH, result: resultOf('B') }, ROOM_CREATOR);
    await heading();
    const user = userEvent.setup();

    expect(controls().map((control) => control.textContent)).toEqual(['Draw again', 'Change result']);
    const [again, change] = controls() as [HTMLElement, HTMLElement];
    expect(change).toHaveClass('btn--secondary');
    expect(change).not.toHaveAttribute('aria-disabled');
    expect(again).toHaveClass('btn--secondary');
    expect(again).toBeEnabled();
    expect(again).toHaveAttribute('aria-disabled', 'true');
    expect(again).toHaveAccessibleDescription(DRAW_BLOCKED);

    await user.click(again);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(within(teams()).getByRole('heading', { level: 3, name: 'Team B Winner' })).toBeInTheDocument();
  });

  it('st9: after the match time with no draw yet, there is no result control, only Draw teams', async () => {
    openEvent({ ...CREATOR_MATCH, latestDraw: null }, ROOM_CREATOR);
    await heading();

    expect(controls().map((control) => control.textContent)).toEqual(['Draw teams']);
    expect(within(teams()).getByText('No teams yet.')).toBeInTheDocument();
    expect(within(teams()).queryByText(RESULT_NOT_YET)).not.toBeInTheDocument();
  });

  it('st10: a result while the browser clock is behind: both controls aria-disabled, each with its reason, in the order of the controls', async () => {
    openEvent({ ...CREATOR_MATCH, startsAt: FUTURE, result: resultOf('A') }, ROOM_CREATOR);
    await heading();

    const [again, change] = controls() as [HTMLElement, HTMLElement];
    expect(change).toHaveAccessibleName('Change result');
    expect(again).toHaveAccessibleDescription(DRAW_BLOCKED);
    expect(change).toHaveAccessibleDescription(RESULT_NOT_YET);
    const reasons = within(teams()).getAllByText(/^(Clear the result|You can declare)/);
    expect(reasons.map((reason) => reason.textContent)).toEqual([DRAW_BLOCKED, RESULT_NOT_YET]);
    const [, last] = reasons as [HTMLElement, HTMLElement];
    const drawnAt = within(teams()).getByText(/^Drawn /);
    expect(last.compareDocumentPosition(drawnAt) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(within(teams()).getByRole('heading', { level: 3, name: 'Team A Winner' })).toBeInTheDocument();
  });

  it('shows no result control and no draw control to a member, before or after the match time (rule A)', async () => {
    openEvent({ ...MEMBER_MATCH, startsAt: PAST, latestDraw: RESULT_DRAW });
    await heading();

    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();
    expect(within(teams()).queryByText(RESULT_NOT_YET)).not.toBeInTheDocument();
  });
});

describe('Teams section: the winning team, for every viewer (match-results REQ-M062, DM-5, UM7, 01)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('st6: a member sees "Winner" in the title of the winning card, which is named with it and has the 2 px border', async () => {
    const draw = drawOf([teamMember(ANNA), teamMember(BEN)], [teamMember(PETER), teamMember(MIRA)]);
    openEvent({ ...MEMBER_MATCH, startsAt: PAST, latestDraw: draw, result: resultOf('A') });
    await heading();

    const winner = team('Team A Winner');
    expect(winner).toHaveClass('team', 'team--winner');
    const title = within(winner).getByRole('heading', { level: 3, name: 'Team A Winner' });
    expect(within(title).getByText('Winner')).toHaveClass('badge', 'badge--winner');
    expect(within(winner).getByRole('list', { name: 'Team A Winner' })).toBeInTheDocument();
    expect(within(winner).getByText('You', { selector: '.badge' })).toBeInTheDocument();
    expect(team('Team B')).not.toHaveClass('team--winner');
    expect(team('Team B')).not.toHaveTextContent('Winner');
    expect(team('Not in a team')).not.toHaveClass('team--winner');
    expect(within(teams()).getAllByText('Winner')).toHaveLength(1);
    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();
  });

  it('st7: with no result there is no badge and no text about a result', async () => {
    openEvent({ ...MEMBER_MATCH, startsAt: PAST, latestDraw: RESULT_DRAW });
    await heading();

    expect(within(teams()).queryByText('Winner')).not.toBeInTheDocument();
    expect(team('Team A')).not.toHaveClass('team--winner');
    expect(team('Team B')).not.toHaveClass('team--winner');
  });

  it('st8: a winner who left the event after the draw stays in the winning card as "Not in the event"', async () => {
    const draw = drawOf([teamMember(ANNA), { ...LEO }], [teamMember(BEN), teamMember(PETER)]);
    openEvent({ ...MEMBER_MATCH, startsAt: PAST, latestDraw: draw, result: resultOf('A') });
    await heading();

    const [, leo] = within(team('Team A Winner')).getAllByRole('listitem');
    expect(leo).toHaveTextContent('Leo Grant');
    expect(leo).toHaveTextContent('Not in the event');
  });

  it('st11: a winning team with nobody to show keeps its badge and says "No players to show."', async () => {
    const draw = drawOf([], [teamMember(ANNA), teamMember(BEN)]);
    openEvent({ ...MEMBER_MATCH, startsAt: PAST, latestDraw: draw, result: resultOf('A') });
    await heading();

    const winner = team('Team A Winner');
    expect(within(winner).getByText('No players to show.')).toBeInTheDocument();
    expect(within(winner).queryByRole('list')).not.toBeInTheDocument();
  });
});

type SectionEvent = Pick<EventPage, 'type' | 'isCreator' | 'startsAt' | 'latestDraw' | 'result' | 'participants'>;

type SectionCallbacks = { notice?: string; onDraw?: () => void; onResult?: () => void };

/** The section alone, with the clock given: the page passes its own clock, which ticks every 30 s (useNow). */
function section(event: SectionEvent, now: Date, { notice, onDraw = vi.fn(), onResult = vi.fn() }: SectionCallbacks = {}) {
  return (
    <TeamsSection event={event} now={now} viewerId={VIEWER_ID} notice={notice ?? null} onDraw={onDraw} onResult={onResult} />
  );
}

function renderSection(event: SectionEvent, now: Date) {
  const onDraw = vi.fn();
  const onResult = vi.fn();
  const view = render(section(event, now, { onDraw, onResult }));
  return { ...view, onDraw, onResult };
}

const SECTION_EVENT: SectionEvent = {
  type: 'football_match',
  isCreator: true,
  participants: [ANNA_CREATOR, BEN],
  latestDraw: drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]),
  result: null,
  startsAt: '2026-12-03T10:01:00Z',
};

describe('Teams section and the clock (match-results REQ-M012: finished from the start minute)', () => {
  it('keeps Declare winner aria-disabled in the minute before the start, and enables it at the start minute', async () => {
    const user = userEvent.setup();
    const { rerender, onResult } = renderSection(SECTION_EVENT, new Date('2026-12-03T10:00:59Z'));
    const declare = screen.getByRole('button', { name: 'Declare winner' });
    expect(declare).toHaveAttribute('aria-disabled', 'true');
    await user.click(declare);
    expect(onResult).not.toHaveBeenCalled();

    rerender(section(SECTION_EVENT, new Date('2026-12-03T10:01:00Z'), { onResult }));

    const same = screen.getByRole('button', { name: 'Declare winner' });
    expect(same).toBe(declare);
    expect(same).not.toHaveAttribute('aria-disabled');
    await user.click(same);
    expect(onResult).toHaveBeenCalledWith(same);
  });

  it('opens the draw dialog from Draw again only while there is no result', async () => {
    const user = userEvent.setup();
    const { rerender, onDraw } = renderSection(SECTION_EVENT, NOW);
    const again = screen.getByRole('button', { name: 'Draw again' });
    await user.click(again);
    expect(onDraw).toHaveBeenCalledWith(again);

    rerender(section({ ...SECTION_EVENT, result: resultOf('A') }, NOW, { onDraw }));

    expect(screen.getByRole('button', { name: 'Draw again' })).toBe(again);
    await user.click(again);
    expect(onDraw).toHaveBeenCalledTimes(1);
  });

  it('shows the notice at the top of the section, before the reasons and the draw time (DM-2, DM-6)', () => {
    render(section({ ...SECTION_EVENT, result: resultOf('A') }, NOW, { notice: 'Result saved.' }));

    const notice = screen.getByRole('status');
    expect(notice).toHaveTextContent('Result saved.');
    const reason = screen.getByText(DRAW_BLOCKED);
    expect(notice.compareDocumentPosition(reason) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(reason.compareDocumentPosition(screen.getByText(/^Drawn /)) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
