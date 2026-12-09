import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import {
  BOOK_CLUB,
  ME,
  ROOM_CREATOR,
  ROOMS,
  USER,
  errorReply,
  heldReply,
  roomReply,
  roomRoute,
  roomsReply,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';
import { createdEventState } from './eventNotice';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  CREATOR_PARTICIPANTS,
  EVENT_URL,
  JOIN_URL,
  LEAVE_URL,
  MIRA,
  PAST,
  PETER,
  RESULT_URL,
  ROOM_AS_MEMBER,
  drawOf,
  eventPage,
  footballMatch,
  freezeClock,
  reply,
  resultOf,
  teamMember,
} from './testFixtures';

const JOINED = 'You joined "Board game night".';

type PageOptions = Parameters<typeof eventPage>[0];

type Stubs = {
  page?: PageOptions;
  /** The event answer is a 404 instead of a page. */
  missing?: boolean;
  room?: typeof ROOM_AS_MEMBER;
  /** The answer of the event page, for a test that holds or changes it. */
  event?: Handler;
  join?: Handler;
  leave?: Handler;
};

/** The event page of room 3 as the signed-in user sees it, with the network answers stubbed. */
function openEvent(stubs: Stubs = {}) {
  const event = stubs.missing ? errorReply(404, 'not_found') : reply(200, eventPage(stubs.page ?? {}));
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: roomReply(stubs.room ?? ROOM_AS_MEMBER),
    [ROOMS]: roomsReply(BOOK_CLUB),
    [EVENT_URL]: stubs.event ?? event,
    [JOIN_URL]: stubs.join ?? reply(200, { eventId: 21, name: 'Board game night', joined: true }),
    [LEAVE_URL]: stubs.leave ?? reply(204, undefined),
  });
  const view = renderApp('/rooms/3/events/21');
  return { api, ...view, user: userEvent.setup() };
}

const heading = () => screen.findByRole('heading', { level: 1, name: 'Board game night' });
const button = (name: string) => screen.getByRole('button', { name });

describe('event page for a member who has not joined (REQ-E067, REQ-E068)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows the event, its seats, Join event as the primary action, and the participants', async () => {
    openEvent({ page: { participants: [PETER, MIRA, BEN] } });

    expect(await heading()).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to Book club' })).toHaveAttribute('href', '/rooms/3');
    expect(screen.getByText('3 of 5 seats taken')).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 2, name: 'Your seat' })).toBeInTheDocument();
    expect(button('Join event')).toHaveClass('btn--primary');
    expect(button('Join event')).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Leave event' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Manage event' })).not.toBeInTheDocument();
    const rows = within(screen.getByRole('list', { name: 'Participants' })).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      expect.stringContaining('Peter Hall'),
      expect.stringContaining('Mira Patel'),
      expect.stringContaining('Ben Carter'),
    ]);
  });

  it('shows Join event disabled with the reason when the event is full, and sends nothing when pressed', async () => {
    const { api, user } = openEvent({ page: { maximumUsers: 3, participants: [PETER, MIRA, BEN] } });
    await heading();

    const join = button('Join event');
    expect(join).toHaveAttribute('aria-disabled', 'true');
    expect(join).toHaveAccessibleDescription('This event is full.');
    expect(screen.getByText('Full', { selector: '.badge' })).toBeInTheDocument();
    await user.click(join);
    expect(api.count(JOIN_URL)).toBe(0);
  });

  it('shows Join event disabled with the passed reason when the time has passed', async () => {
    const { api, user } = openEvent({ page: { startsAt: PAST, participants: [PETER] } });
    await heading();

    const join = button('Join event');
    expect(join).toHaveAttribute('aria-disabled', 'true');
    expect(join).toHaveAccessibleDescription('This event has passed. You can no longer join it.');
    expect(screen.getByText('Past', { selector: '.badge' })).toBeInTheDocument();
    await user.click(join);
    expect(api.count(JOIN_URL)).toBe(0);
  });

  it('shows Join event disabled with the reason on a full event for a viewer who was not removed (viewerRemoved false)', async () => {
    const { api, user } = openEvent({
      page: { maximumUsers: 3, participants: [PETER, MIRA, BEN], viewerRemoved: false },
    });
    await heading();

    const join = button('Join event');
    expect(join).toHaveAttribute('aria-disabled', 'true');
    expect(join).toHaveAccessibleDescription('This event is full.');
    await user.click(join);
    expect(api.count(JOIN_URL)).toBe(0);
  });

  it.each([
    ['full', { maximumUsers: 3, participants: [PETER, MIRA, BEN] }],
    ['passed', { startsAt: PAST, participants: [PETER] }],
  ])(
    'keeps Join event enabled on a %s event for a removed viewer, and shows the removed alert after the re-read loads (REQ-E021)',
    async (_state, state) => {
      const { api, user } = openEvent({
        page: { ...state, viewerRemoved: true },
        join: errorReply(404, 'not_found'),
      });
      await heading();

      const join = button('Join event');
      expect(join).toBeEnabled();
      expect(join).not.toHaveAttribute('aria-disabled', 'true');
      expect(screen.queryByText('This event is full.')).not.toBeInTheDocument();
      expect(screen.queryByText('This event has passed. You can no longer join it.')).not.toBeInTheDocument();

      await user.click(join);

      const alert = await screen.findByRole('alert');
      expect(alert).toHaveTextContent('You cannot join this event again.');
      expect(alert).toHaveTextContent('The event creator removed you from it. You can still see the event and its participants.');
      expect(api.count(JOIN_URL)).toBe(1);
      expect(api.count(EVENT_URL)).toBe(2);
      expect(button('Join event')).toBeEnabled();
    },
  );

  it('shows Joining... and sends no second join while the join is sent', async () => {
    const held = heldReply(reply(200, { eventId: 21, name: 'Board game night', joined: true }));
    const { api, user } = openEvent({ page: { participants: [PETER] }, join: held.handler });
    await heading();
    await user.click(button('Join event'));

    const busy = await screen.findByRole('button', { name: 'Joining...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    held.release();
    expect(await screen.findByRole('status')).toHaveTextContent(JOINED);
    expect(api.count(JOIN_URL)).toBe(1);
  });

  it('shows the joined notice with the event name after a join that adds a seat', async () => {
    const { user } = openEvent({ page: { participants: [PETER] } });
    await heading();
    await user.click(button('Join event'));

    expect(await screen.findByRole('status')).toHaveTextContent(JOINED);
  });

  it('shows no notice after a join that changes nothing (REQ-E063)', async () => {
    const { user } = openEvent({
      page: { participants: [PETER] },
      join: reply(200, { eventId: 21, name: 'Board game night', joined: false }),
    });
    await heading();
    await user.click(button('Join event'));

    expect(await screen.findByRole('button', { name: 'Join event' })).toBeEnabled();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});

describe('event page for a participant who is not the creator (REQ-E068)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows Joined on the meta line, Leave event as a secondary action, and no Join event', async () => {
    openEvent({ page: { isParticipant: true, participants: [PETER, ANNA, BEN] } });
    await heading();

    expect(screen.getByText('Joined', { selector: '.badge' })).toBeInTheDocument();
    expect(button('Leave event')).toHaveClass('btn--secondary');
    expect(screen.queryByRole('button', { name: 'Join event' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Edit event' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^Remove / })).not.toBeInTheDocument();
  });

  it('marks the viewer row as You', async () => {
    openEvent({ page: { isParticipant: true, participants: [PETER, ANNA, BEN] } });
    await heading();

    const you = screen.getByText('You', { selector: '.badge--you' });
    expect(you.closest('li')).toHaveTextContent('Anna Kovacs');
  });

  it('shows Leave event disabled with the passed reason after the time, and sends nothing', async () => {
    const { api, user } = openEvent({ page: { isParticipant: true, startsAt: PAST, participants: [PETER, ANNA] } });
    await heading();

    const leave = button('Leave event');
    expect(leave).toHaveAttribute('aria-disabled', 'true');
    expect(leave).toHaveAccessibleDescription('This event has passed. You can no longer leave it.');
    await user.click(leave);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(LEAVE_URL)).toBe(0);
  });

  it('shows the not-a-participant alert and reads the page again when the leave is refused as not found (D-E12)', async () => {
    const { user } = openEvent({
      page: { isParticipant: true, participants: [PETER, ANNA] },
      leave: errorReply(404, 'not_found'),
    });
    await heading();
    await user.click(button('Leave event'));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Leave event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('You are no longer in this event.');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

describe('event page for the creator (REQ-E068, REQ-E034, REQ-E037)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows Edit event and Delete event, Remove on each other participant, and no seat or leave control', async () => {
    openEvent({ page: { isCreator: true, participants: CREATOR_PARTICIPANTS }, room: ROOM_CREATOR });
    await heading();

    expect(screen.getByRole('heading', { level: 2, name: 'Manage event' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Your seat' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Join event' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Leave event' })).not.toBeInTheDocument();
    expect(button('Edit event')).toHaveClass('btn--secondary');
    expect(button('Delete event')).toHaveClass('btn--danger');
    expect(screen.getByRole('button', { name: 'Remove Ben Carter' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Remove Mira Patel' })).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Remove Anna Kovacs' })).not.toBeInTheDocument();
    expect(screen.getByText('Creator', { selector: '.page-meta .badge' })).toBeInTheDocument();
  });

  it('keeps Edit and Delete enabled after the time, and disables each Remove with one reason above the list', async () => {
    openEvent({ page: { isCreator: true, startsAt: PAST, participants: CREATOR_PARTICIPANTS }, room: ROOM_CREATOR });
    await heading();

    expect(button('Edit event')).toBeEnabled();
    expect(button('Delete event')).toBeEnabled();
    const remove = screen.getByRole('button', { name: 'Remove Ben Carter' });
    expect(remove).toHaveAttribute('aria-disabled', 'true');
    expect(remove).toHaveAccessibleDescription('This event has passed. Participants can no longer be removed.');
    expect(screen.getAllByText('This event has passed. Participants can no longer be removed.')).toHaveLength(1);
  });
});

describe('event page states of loading and failure (F-E9, E-09)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows the loading text while the event is read', async () => {
    const held = heldReply(reply(200, eventPage({ participants: [PETER] })));
    openEvent({ event: held.handler });

    expect(await screen.findByText('Loading event...')).toBeInTheDocument();
    held.release();
    expect(await heading()).toBeInTheDocument();
  });

  it('shows the server text when the event cannot be loaded, and Try again reads it again', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENT_URL]: [serverError, reply(200, eventPage({ participants: [PETER] }))],
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('The event could not be loaded.');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await heading()).toBeInTheDocument();
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('shows the event not available page, with a way back to the rooms list, when the event is not found', async () => {
    const { user } = openEvent({ missing: true });

    expect(await screen.findByRole('heading', { level: 1, name: 'This event is not available.' })).toBeInTheDocument();
    expect(screen.getByText('It may have been deleted, or you may no longer be in this room.')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(screen.queryByRole('link', { name: 'Back to the room' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'Back to your rooms' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Your rooms' })).toBeInTheDocument();
  });

  it('shows the event not available page, with the same way back, when the room is not found', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: errorReply(404, 'not_found'), [EVENT_URL]: reply(200, eventPage()) });
    renderApp('/rooms/3/events/21');

    expect(await screen.findByRole('heading', { level: 1, name: 'This event is not available.' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to your rooms' })).toHaveAttribute('href', '/rooms');
  });

  it('shows the event not available page, without a request, when an id is not a number', async () => {
    const api = stubApi({ [ME]: userReply(USER) });
    renderApp('/rooms/3/events/abc');

    expect(await screen.findByRole('heading', { level: 1, name: 'This event is not available.' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(api.count('GET /api/v1/rooms/3/events/abc')).toBe(0);
  });

  it('shows the created notice when the page opens after a create', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: roomReply(ROOM_AS_MEMBER), [EVENT_URL]: reply(200, eventPage({ participants: [PETER] })) });
    renderApp({ pathname: '/rooms/3/events/21', state: createdEventState() });

    await heading();
    expect(screen.getByRole('status')).toHaveTextContent('Event created.');
  });
});

describe('event page: the notice of a result (match-results REQ-M063, DM-6)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows "Result saved." at the top of Teams only, and opening another dialog clears it', async () => {
    const match = (result: ReturnType<typeof resultOf> | null) =>
      eventPage({
        isCreator: true,
        isParticipant: true,
        participants: [ANNA_CREATOR, BEN],
        kind: footballMatch(2),
        startsAt: PAST,
        latestDraw: drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]),
        result,
      });
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, match(null)), reply(200, match(resultOf('B')))],
      [RESULT_URL]: reply(200, { result: resultOf('B') }),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Declare winner' }));
    const dialog = screen.getByRole('dialog', { name: 'Declare winner' });
    await user.click(within(dialog).getByRole('radio', { name: 'Team B' }));
    await user.click(within(dialog).getByRole('button', { name: 'Save result' }));

    const teams = screen.getByRole('region', { name: 'Teams' });
    const notice = await within(teams).findByRole('status');
    expect(notice).toHaveTextContent('Result saved.');
    expect(screen.getAllByRole('status')).toEqual([notice]);

    await user.click(button('Edit event'));
    expect(screen.getByRole('dialog', { name: 'Edit event' })).toBeInTheDocument();
    expect(screen.queryByText('Result saved.')).not.toBeInTheDocument();
    await user.click(button('Cancel'));
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});
