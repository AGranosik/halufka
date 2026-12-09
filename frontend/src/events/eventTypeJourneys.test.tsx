import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import {
  ME,
  ROOM_CREATOR,
  USER,
  errorReply,
  heldReply,
  roomReply,
  roomRoute,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';
import type { EventPage, EventParticipant, EventSummary, TeamDraw, TeamMember } from './api';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  CREATE_URL,
  DRAW_URL,
  EVENT_URL,
  EVENTS_URL,
  FUTURE,
  KATRIN,
  LIST_SUMMARIES,
  MIRA,
  NO_POINTS_BODY,
  PETER,
  POINTS_URL,
  ROOM_AS_MEMBER,
  UPDATE_URL,
  drawOf,
  eventPage,
  eventRecord,
  footballMatch,
  freezeClock,
  reply,
  teamMember,
  utcOfLocal,
} from './testFixtures';

/**
 * The journeys of the event types feature (docs/spec/event-types.md, flows F-T1 to F-T5 of
 * docs/design/event-types/handoff.md, and the refusals of section 10.6). Each one starts on a screen a
 * person opens, moves on only by what is on screen, and has the network stubbed at the boundary
 * (test/api.ts). The signed-in user is Anna Kovacs.
 */

const MATCH_NAME = 'Thursday hall ball';
const MATCH_SUMMARY: EventSummary = {
  id: 21,
  name: MATCH_NAME,
  startsAt: FUTURE,
  maximumUsers: 5,
  participantCount: 1,
  ...footballMatch(4),
};

type PageOptions = Parameters<typeof eventPage>[0];

/** The football match of the creator, Anna, with Ben and Mira in it and a team size of 2. */
const creatorMatch = (options: PageOptions = {}) =>
  eventPage({
    name: MATCH_NAME,
    isCreator: true,
    isParticipant: true,
    participants: [ANNA_CREATOR, BEN, MIRA],
    kind: footballMatch(2),
    ...options,
  });

const DRAW_A_B = drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]);

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const teams = () => screen.getByRole('region', { name: 'Teams' });
const team = (name: string) => within(teams()).getByRole('region', { name });
const dialog = () => screen.getByRole('dialog', { name: 'Draw teams' });
const submit = () => within(dialog()).getByRole('button', { name: /^(Draw teams|Drawing\.\.\.)$/ });
const box = (person: EventParticipant) => within(dialog()).getByRole('checkbox', { name: new RegExp(`^${person.name} `) });
const checkedNames = () =>
  within(dialog())
    .getAllByRole('checkbox')
    .map((checkbox) => `${(checkbox as HTMLInputElement).checked ? '[x]' : '[ ]'} ${checkbox.closest('li')?.textContent ?? ''}`);

/** The event page of the creator, with the draw answers given. */
function openCreatorPage(pages: EventPage[], draws: Handler | Handler[]) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: roomReply(ROOM_CREATOR),
    [EVENTS_URL]: reply(200, { events: [MATCH_SUMMARY] }),
    [EVENT_URL]: pages.map((page) => reply(200, page)),
    [DRAW_URL]: draws,
  });
  renderApp('/rooms/3/events/21');
  return { api, user: userEvent.setup() };
}

/** Opens the draw dialog from the Teams section and unchecks Mira, so Anna and Ben are selected. */
async function selectAnnaAndBen(user: ReturnType<typeof userEvent.setup>): Promise<void> {
  await user.click(await screen.findByRole('button', { name: 'Draw teams' }));
  await user.click(box(MIRA));
}

describe('journeys of the event types feature', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('F-T2: a member creates a football match with its team size and finds it in the room list (AC-T001, AC-T015)', async () => {
    const created = creatorMatch({ participants: [ANNA_CREATOR], kind: footballMatch(4), maximumUsers: 5 });
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENTS_URL]: [reply(200, { events: [] }), reply(200, { events: [MATCH_SUMMARY] })],
      [CREATE_URL]: reply(201, eventRecord({ name: MATCH_NAME, maximumUsers: 5 }, footballMatch(4))),
      [EVENT_URL]: reply(200, created),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('link', { name: 'Create event' }));
    await user.type(await screen.findByRole('textbox', { name: 'Name' }), MATCH_NAME);
    await user.type(screen.getByLabelText('Date and time'), '2026-12-07T14:30');
    await user.type(screen.getByRole('spinbutton', { name: 'Maximum users' }), '5');
    expect(screen.getByRole('radio', { name: 'No type' })).toBeChecked();
    expect(screen.queryByRole('spinbutton', { name: 'Team size' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('radio', { name: 'Football match' }));
    expect(screen.getByRole('spinbutton', { name: 'Team size' })).toHaveValue(null);
    await user.type(screen.getByRole('spinbutton', { name: 'Team size' }), '4');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await heading(MATCH_NAME)).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Event created.');
    expect(screen.getByText('Football match, 2 v 2')).toBeInTheDocument();
    expect(within(teams()).getByText('No teams yet.')).toBeInTheDocument();
    expect(within(teams()).getByRole('button', { name: 'Draw teams' })).toHaveClass('btn--primary');
    expect(api.bodies(CREATE_URL)).toEqual([
      { name: MATCH_NAME, startsAt: utcOfLocal('2026-12-07T14:30'), maximumUsers: 5, type: 'football_match', teamSize: 4 },
    ]);

    await user.click(screen.getByRole('link', { name: 'Back to Book club' }));
    const link = await screen.findByRole('link', { name: MATCH_NAME });
    expect(link.closest('li')).toHaveTextContent('Football match');
    expect(link.closest('li')).not.toHaveTextContent('2 v 2');
  });

  it('F-T1 and F-T3: the creator draws the teams, sees "Teams drawn." in the Teams section, and draws again with everyone checked (AC-T015, AC-T025)', async () => {
    const held = heldReply(reply(201, DRAW_A_B));
    const { api, user } = openCreatorPage([creatorMatch(), creatorMatch({ latestDraw: DRAW_A_B })], held.handler);

    await user.click(await screen.findByRole('button', { name: 'Draw teams' }));
    expect(dialog()).toHaveAccessibleDescription('3 of 2 selected');
    expect(checkedNames()).toEqual(['[x] Anna Kovacs anna.k You', '[x] Ben Carter ben.carter', '[x] Mira Patel mira.patel']);
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(submit()).toHaveAccessibleDescription('Select exactly 2 people.');
    await user.click(submit());
    expect(api.count(DRAW_URL)).toBe(0);

    await user.click(box(MIRA));
    expect(within(dialog()).getByRole('status')).toHaveTextContent('2 of 2 selected');
    expect(submit()).not.toHaveAttribute('aria-disabled');
    await user.click(submit());

    const busy = await within(dialog()).findByRole('button', { name: 'Drawing...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    held.release();

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    const notice = within(teams()).getByRole('status');
    expect(notice).toHaveTextContent('Teams drawn.');
    expect(screen.getAllByRole('status')).toEqual([notice]);
    const drawnAt = within(teams()).getByText(/^Drawn /);
    expect(notice.compareDocumentPosition(drawnAt) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    const again = within(teams()).getByRole('button', { name: 'Draw again' });
    expect(again).toHaveFocus();
    expect(again).toHaveClass('btn--secondary');
    expect(team('Team A')).toHaveTextContent('Anna Kovacs');
    expect(team('Team A')).toHaveTextContent('You');
    expect(team('Team B')).toHaveTextContent('Ben Carter');
    expect(team('Not in a team')).toHaveTextContent('Mira Patel');
    expect(api.bodies(DRAW_URL)).toEqual([{ userIds: [ANNA_CREATOR.userId, BEN.userId] }]);
    expect(api.count(EVENT_URL)).toBe(2);

    await user.click(again);
    expect(screen.queryByText('Teams drawn.')).not.toBeInTheDocument();
    expect(checkedNames()).toEqual(['[x] Anna Kovacs anna.k You', '[x] Ben Carter ben.carter', '[x] Mira Patel mira.patel']);
    await user.click(within(dialog()).getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(within(teams()).getByRole('button', { name: 'Draw again' })).toHaveFocus();
    expect(api.count(DRAW_URL)).toBe(1);
  });

  it('F-T4: the creator changes the team size; the meta line shows it and the teams stay the earlier draw (U10, AC-T033)', async () => {
    const draw = drawOf([teamMember(ANNA_CREATOR), teamMember(BEN)], [teamMember(MIRA), teamMember(KATRIN)]);
    const before = creatorMatch({ participants: [ANNA_CREATOR, BEN, MIRA, KATRIN], kind: footballMatch(4), latestDraw: draw });
    const after = { ...before, ...footballMatch(2) };
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, before), reply(200, after)],
      [UPDATE_URL]: reply(200, eventRecord({ name: MATCH_NAME, participantCount: 4 }, footballMatch(2))),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    expect(await screen.findByText('Football match, 2 v 2')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Edit event' }));
    const size = within(screen.getByRole('dialog', { name: 'Edit event' })).getByRole('spinbutton', { name: 'Team size' });
    expect(size).toHaveValue(4);
    await user.clear(size);
    await user.type(size, '2');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(await screen.findByText('Football match, 1 v 1')).toBeInTheDocument();
    const saved = screen.getByRole('status');
    expect(saved).toHaveTextContent('Event saved.');
    expect(teams()).not.toContainElement(saved);
    expect(within(team('Team A')).getAllByRole('listitem')).toHaveLength(2);
    expect(within(team('Team B')).getAllByRole('listitem')).toHaveLength(2);
    expect(api.bodies(UPDATE_URL)).toEqual([{ name: MATCH_NAME, startsAt: FUTURE, maximumUsers: 5, teamSize: 2 }]);
  });

  it('F-T5: a member opens a football match from its row and sees the teams, read only, with their labels (AC-T013, AC-T014, AC-T023)', async () => {
    const leo: TeamMember = { userId: 40, login: 'leo.g', name: 'Leo', surname: 'Grant', inEvent: false };
    const draw: TeamDraw = drawOf([teamMember(ANNA), leo], [teamMember(MIRA), teamMember(PETER)]);
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENTS_URL]: reply(200, { events: [LIST_SUMMARIES[0], { ...MATCH_SUMMARY, participantCount: 4 }] }),
      [EVENT_URL]: reply(
        200,
        eventPage({
          name: MATCH_NAME,
          isParticipant: true,
          participants: [PETER, ANNA, MIRA, KATRIN],
          kind: footballMatch(4),
          latestDraw: draw,
        }),
      ),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    const link = await screen.findByRole('link', { name: MATCH_NAME });
    expect(link.closest('li')).toHaveTextContent('Football match');
    expect(screen.getByRole('link', { name: 'Hike to Lookout Hill' }).closest('li')).not.toHaveTextContent('Football match');
    await user.click(link);

    expect(await heading(MATCH_NAME)).toBeInTheDocument();
    expect(within(teams()).queryByRole('button')).not.toBeInTheDocument();
    const [anna, left] = within(team('Team A')).getAllByRole('listitem');
    expect(anna).toHaveTextContent('Anna Kovacs');
    expect(anna).toHaveTextContent('You');
    expect(left).toHaveTextContent('Leo Grant');
    expect(left).toHaveTextContent('Not in the event');
    expect(team('Not in a team')).toHaveTextContent('Katrin Meyer');
    expect(team('Not in a team')).not.toHaveTextContent('Mira Patel');
    expect(within(teams()).queryByText('Creator')).not.toBeInTheDocument();
  });

  it('U3: after 409 selected_not_participant the list is read again; who left is gone and not sent, a newcomer is unchecked', async () => {
    const reread = creatorMatch({ participants: [ANNA_CREATOR, MIRA, KATRIN] });
    const { api, user } = openCreatorPage(
      [creatorMatch(), reread, { ...reread, latestDraw: drawOf([teamMember(ANNA_CREATOR)], [teamMember(KATRIN)]) }],
      [errorReply(409, 'selected_not_participant'), reply(201, drawOf([teamMember(ANNA_CREATOR)], [teamMember(KATRIN)]))],
    );

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(
      'Someone you selected is no longer in the event. Check the list and draw again.',
    );
    await waitFor(() =>
      expect(checkedNames()).toEqual(['[x] Anna Kovacs anna.k You', '[ ] Mira Patel mira.patel', '[ ] Katrin Meyer katrin.m']),
    );
    expect(within(dialog()).getByRole('button', { name: 'Cancel' })).toHaveFocus();
    expect(within(dialog()).getByRole('status')).toHaveTextContent('1 of 2 selected');

    await user.click(box(KATRIN));
    await user.click(submit());

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(within(teams()).getByRole('status')).toHaveTextContent('Teams drawn.');
    expect(api.bodies(DRAW_URL)).toEqual([
      { userIds: [ANNA_CREATOR.userId, BEN.userId] },
      { userIds: [ANNA_CREATOR.userId, KATRIN.userId] },
    ]);
  });

  it('U3: someone who left and joined again comes back unchecked after the next read', async () => {
    const { user } = openCreatorPage(
      [creatorMatch(), creatorMatch({ participants: [ANNA_CREATOR, MIRA] }), creatorMatch({ participants: [ANNA_CREATOR, MIRA, BEN] })],
      errorReply(409, 'selected_not_participant'),
    );

    await selectAnnaAndBen(user);
    await user.click(submit());
    await waitFor(() => expect(checkedNames()).toEqual(['[x] Anna Kovacs anna.k You', '[ ] Mira Patel mira.patel']));

    await user.click(box(MIRA));
    await user.click(submit());

    await waitFor(() =>
      expect(checkedNames()).toEqual(['[x] Anna Kovacs anna.k You', '[x] Mira Patel mira.patel', '[ ] Ben Carter ben.carter']),
    );
    expect(within(dialog()).getByRole('status')).toHaveTextContent('2 of 2 selected');
  });

  it('U4: after a 400 the event is read again; a changed team size is said, and the count uses it with the selection kept', async () => {
    const { api, user } = openCreatorPage(
      [creatorMatch(), creatorMatch({ kind: footballMatch(4) })],
      errorReply(400, 'validation_failed'),
    );

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(
      'The team size has changed. Check the list and draw again.',
    );
    expect(within(dialog()).getByRole('status')).toHaveTextContent('2 of 4 selected');
    expect(within(dialog()).getByText('Select exactly 4 people.')).toBeInTheDocument();
    expect(
      within(dialog()).getByText('Only 3 people are in this event. To draw now, edit the event and lower the team size.'),
    ).toBeInTheDocument();
    expect(box(MIRA)).not.toBeChecked();
    expect(box(BEN)).toBeChecked();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('U4: after a 400 with the same team size on the read, the teams were not drawn', async () => {
    const { api, user } = openCreatorPage([creatorMatch(), creatorMatch()], errorReply(400, 'validation_failed'));

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent('The teams were not drawn. Try again.');
    expect(within(dialog()).getByRole('status')).toHaveTextContent('2 of 2 selected');
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('U11: after 403 not_creator the draw is disabled, and Cancel reads the page again, which drops the control', async () => {
    const { api, user } = openCreatorPage(
      [creatorMatch(), creatorMatch({ isCreator: false, participants: [ANNA, BEN, MIRA] })],
      errorReply(403, 'not_creator'),
    );

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent('Only the creator of this event can do this.');
    expect(submit()).toBeDisabled();
    expect(box(BEN)).toBeDisabled();
    expect(api.count(EVENT_URL)).toBe(1);

    await user.click(within(dialog()).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
    await waitFor(() => expect(within(teams()).queryByRole('button')).not.toBeInTheDocument());
  });

  it('F11: after 409 not_football_match the draw is disabled, and Escape reads the page again, which shows the event as it is', async () => {
    const { api, user } = openCreatorPage(
      [creatorMatch(), eventPage({ name: MATCH_NAME, isCreator: true, participants: [ANNA_CREATOR, BEN, MIRA] })],
      errorReply(409, 'not_football_match'),
    );

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent('Teams can be drawn only for a football match.');
    expect(submit()).toBeDisabled();
    expect(api.count(EVENT_URL)).toBe(1);

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(screen.queryByRole('heading', { name: 'Teams' })).not.toBeInTheDocument());
    expect(screen.queryByText(/Football match/)).not.toBeInTheDocument();
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('a 404 closes the dialog; when the event is gone the not-available page shows (F-E7, U11)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENTS_URL]: reply(200, { events: [] }),
      [EVENT_URL]: [reply(200, creatorMatch()), errorReply(404, 'not_found')],
      [DRAW_URL]: errorReply(404, 'not_found'),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await selectAnnaAndBen(user);
    await user.click(submit());

    expect(await heading('This event is not available.')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('a 404 closes the dialog; when the event still loads the page shows it as it is, with no notice', async () => {
    const { api, user } = openCreatorPage([creatorMatch(), creatorMatch()], errorReply(404, 'not_found'));

    await selectAnnaAndBen(user);
    await user.click(submit());

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(await heading(MATCH_NAME)).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(within(teams()).getByText('No teams yet.')).toBeInTheDocument();
    expect(api.count(EVENT_URL)).toBe(2);
  });
});
