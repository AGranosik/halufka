import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ME, ROOM_CREATOR, USER, errorReply, heldReply, roomReply, roomRoute, stubApi, userReply, type Handler } from '../test/api';
import { renderApp } from '../test/renderApp';
import type { EventPage, EventSummary, MatchResult, TeamDraw } from './api';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  DRAW_URL,
  EVENT_URL,
  EVENTS_URL,
  KATRIN,
  LIST_SUMMARIES,
  MIRA,
  PAST,
  PETER,
  POINTS_URL,
  RESULT_URL,
  ROOM_AS_MEMBER,
  UPDATE_URL,
  drawOf,
  eventPage,
  eventRecord,
  footballMatch,
  freezeClock,
  localInputOf,
  pointsRow,
  reply,
  resultOf,
  teamMember,
  utcOfLocal,
} from './testFixtures';

/**
 * The journeys of the match results feature (docs/spec/match-results.md, flows F-M1 to F-M4 of
 * section 7.1 and AC-M015; docs/design/match-results/handoff.md, sections 2, 3 and 10.8 item 7). Each
 * one starts on a screen a person opens, moves on only by what is on screen, and runs on the real route
 * table with the network stubbed at the boundary (test/api.ts) and a frozen clock. The signed-in user
 * is Anna Kovacs.
 */

const MATCH_NAME = 'Thursday hall ball';

/** Draw 12: Anna (the creator) and Ben in Team A, Mira and Katrin in Team B. */
const DRAW = drawOf([teamMember(ANNA_CREATOR), teamMember(BEN)], [teamMember(MIRA), teamMember(KATRIN)]);
/** Draw 13, made from another tab while the dialog was open: Anna and Mira in Team A, Ben and Katrin in Team B. */
const NEW_DRAW = drawOf([teamMember(ANNA_CREATOR), teamMember(MIRA)], [teamMember(BEN), teamMember(KATRIN)], 13);

type PageOptions = Parameters<typeof eventPage>[0];

/** Anna's football match of team size 4, with the draw, after the match time unless given. */
function creatorMatch(result: MatchResult | null, options: PageOptions = {}): EventPage {
  return eventPage({
    name: MATCH_NAME,
    isCreator: true,
    isParticipant: true,
    participants: [ANNA_CREATOR, BEN, MIRA, KATRIN],
    maximumUsers: 6,
    kind: footballMatch(4),
    startsAt: PAST,
    latestDraw: DRAW,
    result,
    ...options,
  });
}

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const teams = () => screen.getByRole('region', { name: 'Teams' });
const control = (name: string) => within(teams()).getByRole('button', { name });
const winnerTitle = () => within(teams()).queryByRole('heading', { level: 3, name: /Winner$/ });
const dialog = (name = 'Declare winner') => screen.getByRole('dialog', { name });
const choice = (name: string) => within(dialog()).getByRole('radio', { name });
const save = () => within(dialog()).getByRole('button', { name: /^(Save result|Saving\.\.\.)$/ });
const cancel = () => within(dialog()).getByRole('button', { name: 'Cancel' });
const closed = () => waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

/** The event page of Anna's match, with the EV3 answers in order and the EV10 answers given. */
function openCreatorPage(pages: EventPage[], results: Handler | Handler[] = []) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: roomReply(ROOM_CREATOR),
    [EVENT_URL]: pages.map((page) => reply(200, page)),
    [RESULT_URL]: results,
  });
  renderApp('/rooms/3/events/21');
  return { api, user: userEvent.setup() };
}

describe('journeys of the match results feature', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('F-M1: the creator declares Team A the winner; "Result saved." shows in Teams, with the badge and Draw again disabled (AC-M015)', async () => {
    const held = heldReply(reply(200, { result: resultOf('A') }));
    const { api, user } = openCreatorPage([creatorMatch(null), creatorMatch(resultOf('A'))], held.handler);

    await heading(MATCH_NAME);
    const declare = control('Declare winner');
    expect(declare).toHaveClass('btn--primary');
    await user.click(declare);

    expect(within(dialog()).getAllByRole('radio').map((radio) => radio.getAttribute('value'))).toEqual(['A', 'B']);
    expect(choice('Team A')).toHaveAccessibleDescription('Anna Kovacs, Ben Carter');
    expect(choice('Team B')).toHaveAccessibleDescription('Mira Patel, Katrin Meyer');
    expect(choice('Team A')).not.toBeChecked();
    expect(choice('Team B')).not.toBeChecked();
    expect(cancel()).toHaveFocus();
    expect(save()).toHaveAttribute('aria-disabled', 'true');
    await user.click(save());
    save().focus();
    await user.keyboard('{Enter}');
    expect(api.count(RESULT_URL)).toBe(0);

    await user.click(choice('Team A'));
    expect(save()).not.toHaveAttribute('aria-disabled');
    await user.click(save());

    const busy = await within(dialog()).findByRole('button', { name: 'Saving...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    held.release();

    await closed();
    const notice = within(teams()).getByRole('status');
    expect(notice).toHaveTextContent('Result saved.');
    expect(screen.getAllByRole('status')).toEqual([notice]);
    expect(winnerTitle()).toHaveAccessibleName('Team A Winner');
    const change = control('Change result');
    expect(change).toBe(declare);
    expect(change).toHaveFocus();
    expect(change).toHaveClass('btn--secondary');
    const again = control('Draw again');
    expect(again).toHaveAttribute('aria-disabled', 'true');
    expect(again).toHaveAccessibleDescription('Clear the result to draw again.');
    const reason = within(teams()).getByText('Clear the result to draw again.');
    expect(notice.compareDocumentPosition(reason) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    await user.click(again);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: 'A' }]);
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('F-M2: the creator changes the result to Team B, then clears it with "No result"; draws are possible again', async () => {
    const changed = resultOf('B', 12, 41);
    const { api, user } = openCreatorPage(
      [creatorMatch(resultOf('A')), creatorMatch(changed), creatorMatch(null)],
      [reply(200, { result: changed }), reply(200, { result: null })],
    );

    await heading(MATCH_NAME);
    await user.click(control('Change result'));
    expect(within(dialog()).getAllByRole('radio').map((radio) => radio.getAttribute('value'))).toEqual(['A', 'B', 'none']);
    expect(choice('Team A')).toBeChecked();
    await user.click(choice('Team B'));
    await user.click(save());

    await closed();
    expect(within(teams()).getByRole('status')).toHaveTextContent('Result saved.');
    expect(winnerTitle()).toHaveAccessibleName('Team B Winner');
    expect(control('Change result')).toHaveFocus();

    await user.click(control('Change result'));
    expect(screen.queryByText('Result saved.')).not.toBeInTheDocument();
    expect(choice('Team B')).toBeChecked();
    await user.click(choice('No result'));
    await user.click(save());

    await closed();
    expect(within(teams()).getByRole('status')).toHaveTextContent('Result cleared.');
    expect(winnerTitle()).not.toBeInTheDocument();
    expect(within(teams()).queryByText('Winner')).not.toBeInTheDocument();
    const declare = control('Declare winner');
    expect(declare).toHaveFocus();
    expect(declare).toHaveClass('btn--primary');
    expect(control('Draw again')).not.toHaveAttribute('aria-disabled');
    expect(within(teams()).queryByText('Clear the result to draw again.')).not.toBeInTheDocument();
    expect(api.bodies(RESULT_URL)).toEqual([
      { drawId: 12, winningTeam: 'B' },
      { drawId: 12, winningTeam: null },
    ]);
  });

  it('F-M2: saving the current team again closes the dialog with no notice (REQ-M032)', async () => {
    const { api, user } = openCreatorPage([creatorMatch(resultOf('A'))], reply(200, { result: resultOf('A') }));

    await heading(MATCH_NAME);
    await user.click(control('Change result'));
    await user.click(save());

    await closed();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(control('Change result')).toHaveFocus();
    expect(winnerTitle()).toHaveAccessibleName('Team A Winner');
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: 'A' }]);
  });

  it('F-M3: a member sees Points below Events with "You" on their row; the events row shows no result, the event page shows the winner', async () => {
    const summary: EventSummary = { id: 21, name: MATCH_NAME, startsAt: PAST, maximumUsers: 6, participantCount: 4, ...footballMatch(4) };
    const memberDraw: TeamDraw = drawOf([teamMember(PETER), teamMember(ANNA)], [teamMember(BEN), teamMember(MIRA)]);
    const points = [pointsRow(PETER, 3), pointsRow(ANNA, 1), pointsRow(BEN, 0)];
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENTS_URL]: reply(200, { events: [LIST_SUMMARIES[0], summary] }),
      [POINTS_URL]: reply(200, { points }),
      [EVENT_URL]: reply(
        200,
        eventPage({
          name: MATCH_NAME,
          isParticipant: true,
          participants: [PETER, ANNA, BEN, MIRA],
          maximumUsers: 6,
          kind: footballMatch(4),
          startsAt: PAST,
          latestDraw: memberDraw,
          result: resultOf('A'),
        }),
      ),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    const rows = within(await screen.findByRole('list', { name: 'Points' })).getAllByRole('listitem');
    const titles = screen.getAllByRole('heading', { level: 2 }).map((title) => title.textContent);
    expect(titles.slice(0, 2)).toEqual(['Events', 'Points']);
    expect(rows.map((row) => row.textContent)).toEqual([
      'Peter Hall peter.h Points 3 Appearances 3 Win ratio 100%',
      'Anna Kovacs You anna.k Points 1 Appearances 1 Win ratio 100%',
      'Ben Carter ben.carter Points 0 Appearances 0 Win ratio –No appearances',
    ]);
    const head = screen.getByRole('region', { name: 'Points' }).querySelector('.points-head');
    expect(head).toHaveAttribute('aria-hidden', 'true');
    expect(Array.from(head?.children ?? [], (label) => label.textContent)).toEqual(['', 'Points', 'Appearances', 'Win ratio']);
    const link = await screen.findByRole('link', { name: MATCH_NAME });
    expect(link.closest('li')).toHaveTextContent('Football match');
    expect(link.closest('li')).not.toHaveTextContent(/Winner|Team A|point/);

    await user.click(link);
    expect(await heading(MATCH_NAME)).toBeInTheDocument();
    expect(winnerTitle()).toHaveAccessibleName('Team A Winner');
    expect(within(within(teams()).getByRole('region', { name: 'Team A Winner' })).getByText('You')).toBeInTheDocument();
    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();

    await user.click(screen.getByRole('link', { name: 'Back to Book club' }));
    expect(await screen.findByRole('list', { name: 'Points' })).toBeInTheDocument();
    expect(api.count(POINTS_URL)).toBe(2);
  });

  it('F-M4: a new time for a match with a result is refused on Date and time, and a save that keeps the time succeeds', async () => {
    const renamed = creatorMatch(resultOf('A'), { name: `${MATCH_NAME} 2` });
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, creatorMatch(resultOf('A'))), reply(200, creatorMatch(resultOf('A'))), reply(200, renamed)],
      [UPDATE_URL]: [
        errorReply(409, 'result_declared'),
        reply(200, eventRecord({ name: `${MATCH_NAME} 2`, startsAt: PAST, maximumUsers: 6, participantCount: 4 }, footballMatch(4))),
      ],
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Edit event' }));
    const edit = dialog('Edit event');
    const time = within(edit).getByLabelText('Date and time');
    await user.clear(time);
    await user.type(time, '2026-12-09T18:00');
    await user.click(within(edit).getByRole('button', { name: 'Save event' }));

    await waitFor(() =>
      expect(time).toHaveAccessibleDescription(/A winner has been declared\. Clear the result to change the time\.$/),
    );
    expect(within(edit).queryByRole('alert')).not.toBeInTheDocument();
    expect(within(edit).getByRole('button', { name: 'Save event' })).toBeEnabled();
    expect(within(edit).getByRole('button', { name: 'Cancel' })).toHaveFocus();
    expect(screen.getByRole('heading', { level: 1, name: MATCH_NAME })).toBeInTheDocument();

    await user.clear(time);
    await user.type(time, localInputOf(PAST));
    const name = within(edit).getByRole('textbox', { name: 'Name' });
    await user.clear(name);
    await user.type(name, `${MATCH_NAME} 2`);
    await user.click(within(edit).getByRole('button', { name: 'Save event' }));

    expect(await heading(`${MATCH_NAME} 2`)).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Event saved.');
    expect(winnerTitle()).toHaveAccessibleName('Team A Winner');
    expect(api.bodies(UPDATE_URL)).toEqual([
      { name: MATCH_NAME, startsAt: utcOfLocal('2026-12-09T18:00'), maximumUsers: 6, teamSize: 4 },
      { name: `${MATCH_NAME} 2`, startsAt: PAST, maximumUsers: 6, teamSize: 4 },
    ]);
  });

  it('a draw refused because a winner was declared meanwhile is final; after Cancel the page shows the result and Draw again disabled (UM13, AC-M007)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, creatorMatch(null)), reply(200, creatorMatch(resultOf('A')))],
      [DRAW_URL]: errorReply(409, 'result_declared'),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await heading(MATCH_NAME);
    const again = control('Draw again');
    await user.click(again);
    const draw = dialog('Draw teams');
    await user.click(within(draw).getByRole('button', { name: 'Draw teams' }));

    expect(await within(draw).findByRole('alert')).toHaveTextContent('A winner has been declared. Clear the result to draw again.');
    expect(within(draw).getByRole('button', { name: 'Draw teams' })).toBeDisabled();
    within(draw)
      .getAllByRole('checkbox')
      .forEach((checkbox) => expect(checkbox).toBeDisabled());
    expect(within(draw).getByRole('button', { name: 'Cancel' })).toHaveFocus();
    expect(api.count(EVENT_URL)).toBe(2);

    await user.click(within(draw).getByRole('button', { name: 'Cancel' }));

    await closed();
    expect(again).toHaveFocus();
    expect(again).toHaveAttribute('aria-disabled', 'true');
    expect(again).toHaveAccessibleDescription('Clear the result to draw again.');
    expect(winnerTitle()).toHaveAccessibleName('Team A Winner');
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(3));
    expect(api.count(DRAW_URL)).toBe(1);
  });

  it('a browser clock ahead of the server: 409 event_not_finished keeps the dialog and the choice, reads the event again, and a later save works', async () => {
    const atNow = '2026-12-03T10:00:00Z';
    const { api, user } = openCreatorPage(
      [creatorMatch(null, { startsAt: atNow }), creatorMatch(null, { startsAt: atNow }), creatorMatch(resultOf('B'), { startsAt: atNow })],
      [errorReply(409, 'event_not_finished'), reply(200, { result: resultOf('B') })],
    );

    await heading(MATCH_NAME);
    await user.click(control('Declare winner'));
    await user.click(choice('Team B'));
    await user.click(save());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent('This match has not finished yet.');
    expect(choice('Team B')).toBeChecked();
    expect(save()).toBeEnabled();
    expect(save()).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toHaveFocus();
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));

    await user.click(save());

    await closed();
    expect(within(teams()).getByRole('status')).toHaveTextContent('Result saved.');
    expect(winnerTitle()).toHaveAccessibleName('Team B Winner');
  });

  it('the teams changed meanwhile: 409 draw_not_latest shows the new teams in the dialog and resets the choice; the next save names the new draw', async () => {
    const { api, user } = openCreatorPage(
      [creatorMatch(null), creatorMatch(null, { latestDraw: NEW_DRAW }), creatorMatch(resultOf('B', 13), { latestDraw: NEW_DRAW })],
      [errorReply(409, 'draw_not_latest'), reply(200, { result: resultOf('B', 13) })],
    );

    await heading(MATCH_NAME);
    await user.click(control('Declare winner'));
    await user.click(choice('Team B'));
    await user.click(save());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(
      'The teams have changed. Check them and declare the winner again.',
    );
    await waitFor(() => expect(choice('Team B')).toHaveAccessibleDescription('Ben Carter, Katrin Meyer'));
    expect(choice('Team A')).toHaveAccessibleDescription('Anna Kovacs, Mira Patel');
    expect(choice('Team B')).not.toBeChecked();
    expect(save()).toHaveAttribute('aria-disabled', 'true');

    await user.click(choice('Team B'));
    await user.click(save());

    await closed();
    expect(within(teams()).getByRole('status')).toHaveTextContent('Result saved.');
    expect(within(teams()).getByRole('region', { name: 'Team B Winner' })).toHaveTextContent('Ben Carter');
    expect(api.bodies(RESULT_URL)).toEqual([
      { drawId: 12, winningTeam: 'B' },
      { drawId: 13, winningTeam: 'B' },
    ]);
  });

  it('after 403 not_creator the dialog is final; Cancel reads the page again, which drops the controls (handoff 10.2)', async () => {
    const asMember = creatorMatch(null, { isCreator: false, participants: [PETER, ANNA, BEN, MIRA] });
    const { api, user } = openCreatorPage([creatorMatch(null), asMember], errorReply(403, 'not_creator'));

    await heading(MATCH_NAME);
    await user.click(control('Declare winner'));
    await user.click(choice('Team A'));
    await user.click(save());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent('Only the creator of this event can do this.');
    expect(save()).toBeDisabled();
    expect(choice('Team A')).toBeDisabled();
    expect(api.count(EVENT_URL)).toBe(1);

    await user.click(cancel());

    await closed();
    await waitFor(() => expect(within(teams()).queryByRole('button')).not.toBeInTheDocument());
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('a 404 while saving closes the dialog; when the event is gone the not-available page shows (F-E7)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, creatorMatch(null)), errorReply(404, 'not_found')],
      [RESULT_URL]: errorReply(404, 'not_found'),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Declare winner' }));
    await user.click(choice('Team A'));
    await user.click(save());

    expect(await heading('This event is not available.')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(api.count(EVENT_URL)).toBe(2);
  });
});

describe('AC-M015: the result control follows the match time and the draw', () => {
  it('before the match time "Declare winner" is disabled with its reason, and it is enabled within 30 s of the start minute, with no reload', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] });
    vi.setSystemTime(new Date('2026-12-03T10:00:40Z'));
    const { api, user } = openCreatorPage([creatorMatch(null, { startsAt: '2026-12-03T10:01:00Z' })]);

    await heading(MATCH_NAME);
    const declare = control('Declare winner');
    expect(declare).toHaveAttribute('aria-disabled', 'true');
    expect(declare).toHaveAccessibleDescription('You can declare the winner after the match time has passed.');
    await user.click(declare);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(30_000);
    });

    expect(declare).not.toHaveAttribute('aria-disabled');
    expect(within(teams()).queryByText('You can declare the winner after the match time has passed.')).not.toBeInTheDocument();
    await user.click(declare);
    expect(dialog()).toBeInTheDocument();
    expect(api.count(EVENT_URL)).toBe(1);
  });

  it('a football match with no draw has no result control for its creator', async () => {
    freezeClock();
    openCreatorPage([creatorMatch(null, { latestDraw: null })]);

    await heading(MATCH_NAME);
    expect(within(teams()).getAllByRole('button').map((button) => button.textContent)).toEqual(['Draw teams']);
    expect(within(teams()).queryByText('You can declare the winner after the match time has passed.')).not.toBeInTheDocument();
  });

  it('a member who is not the creator sees no result control and no draw control, after the match time too', async () => {
    freezeClock();
    openCreatorPage([creatorMatch(null, { isCreator: false, participants: [PETER, ANNA, BEN, MIRA] })]);

    await heading(MATCH_NAME);
    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();
    expect(within(teams()).queryByText(/declare the winner|Clear the result/)).not.toBeInTheDocument();
  });
});
