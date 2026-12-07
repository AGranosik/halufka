import { screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { ME, ROOM_CREATOR, USER, roomReply, roomRoute, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';
import type { TeamMember } from './api';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  EVENT_URL,
  KATRIN,
  MIRA,
  PAST,
  PETER,
  ROOM_AS_MEMBER,
  drawOf,
  eventPage,
  footballMatch,
  freezeClock,
  reply,
  teamMember,
} from './testFixtures';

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

    const buttons = within(teams()).getAllByRole('button');
    expect(buttons).toHaveLength(1);
    expect(buttons[0]).toHaveAccessibleName('Draw again');
    expect(buttons[0]).toHaveClass('btn--secondary');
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
