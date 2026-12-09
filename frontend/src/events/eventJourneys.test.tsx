import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { BOOK_CLUB, ME, ROOM_CREATOR, ROOMS, USER, errorReply, roomReply, roomRoute, roomsReply, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';
import {
  ANNA,
  ANNA_CREATOR,
  BEN,
  CREATE_URL,
  CREATOR_PARTICIPANTS,
  DELETE_URL,
  EMPTY_LIST_BODY,
  EVENT_URL,
  EVENTS_URL,
  JOIN_URL,
  LEAVE_URL,
  LIST_BODY,
  LIST_SUMMARIES,
  MIRA,
  NO_POINTS_BODY,
  PETER,
  POINTS_URL,
  ROOM_AS_MEMBER,
  UPDATE_URL,
  eventPage,
  eventRecord,
  freezeClock,
  removeUrl,
  reply,
} from './testFixtures';

/**
 * The journeys of the events feature (spec section 10, screens of docs/design/events): each one
 * starts on a screen a person opens, moves on only by what is on screen, and has the network
 * stubbed at the boundary (test/api.ts). The room page is the real one, with its events section.
 */

const NAME = 'Board game night';
const CREATOR_PAGE = eventPage({ isCreator: true, participants: CREATOR_PARTICIPANTS });
const MEMBER_PAGE = eventPage({ participants: [PETER, MIRA, BEN] });
const JOINED_PAGE = eventPage({ isParticipant: true, participants: [PETER, ANNA, MIRA, BEN] });

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const dialog = () => screen.getByRole('dialog');

describe('journeys of the events feature', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('creates an event from the room page and finds it in the room list (F-E1, REQ-E041, REQ-E069)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENTS_URL]: [reply(200, EMPTY_LIST_BODY), reply(200, { events: [LIST_SUMMARIES[1]] })],
      [CREATE_URL]: reply(201, eventRecord()),
      [EVENT_URL]: reply(200, CREATOR_PAGE),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    expect(await screen.findByText('No events yet. Create one.')).toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'Create event' }));
    await user.type(await screen.findByRole('textbox', { name: 'Name' }), NAME);
    await user.type(screen.getByLabelText('Date and time'), '2026-12-07T14:30');
    await user.type(screen.getByRole('spinbutton', { name: 'Maximum users' }), '5');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await heading(NAME)).toBeInTheDocument();
    expect(screen.getByText('Event created.')).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 2, name: 'Manage event' })).toBeInTheDocument();
    expect(api.count(CREATE_URL)).toBe(1);

    await user.click(screen.getByRole('link', { name: 'Back to Book club' }));
    expect(await heading('Book club')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: NAME })).toHaveAttribute('href', '/rooms/3/events/21');
  });

  it('joins an event from its row, and sees the joined notice with the name (F-E2, REQ-E017, REQ-E071)', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENTS_URL]: reply(200, LIST_BODY),
      [EVENT_URL]: [reply(200, MEMBER_PAGE), reply(200, JOINED_PAGE)],
      [JOIN_URL]: reply(200, { eventId: 21, name: NAME, joined: true }),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('link', { name: NAME }));
    expect(await heading(NAME)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Join event' }));

    expect(await screen.findByRole('status')).toHaveTextContent('You joined "Board game night".');
    expect(screen.getByRole('button', { name: 'Leave event' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Join event' })).not.toBeInTheDocument();
  });

  it('leaves an event after the confirmation, and can join it again (F-E3, REQ-E024, REQ-E042)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENT_URL]: [reply(200, JOINED_PAGE), reply(200, MEMBER_PAGE)],
      [LEAVE_URL]: reply(204, undefined),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Leave event' }));
    expect(within(dialog()).getByRole('heading', { name: 'Leave "Board game night"?' })).toBeInTheDocument();
    await user.click(within(dialog()).getByRole('button', { name: 'Leave event' }));

    expect(await screen.findByRole('status')).toHaveTextContent('You left "Board game night".');
    expect(screen.getByRole('button', { name: 'Join event' })).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Leave event' })).not.toBeInTheDocument();
    expect(api.count(LEAVE_URL)).toBe(1);
  });

  it('removes a participant after the confirmation, and the row goes (F-E5, REQ-E026, REQ-E042)', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [
        reply(200, CREATOR_PAGE),
        reply(200, eventPage({ isCreator: true, participants: [ANNA_CREATOR, MIRA] })),
      ],
      [removeUrl(BEN.userId)]: reply(204, undefined),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Remove Ben Carter' }));
    expect(within(dialog()).getByRole('heading', { name: 'Remove participant' })).toBeInTheDocument();
    await user.click(within(dialog()).getByRole('button', { name: 'Remove participant' }));

    expect(await screen.findByRole('status')).toHaveTextContent('Ben Carter was removed from the event.');
    expect(screen.queryByRole('button', { name: 'Remove Ben Carter' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Remove Mira Patel' })).toBeInTheDocument();
  });

  it('changes the event in the edit dialog, without a confirmation, and sees it saved (F-E4, REQ-E070, REQ-E042)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: [reply(200, CREATOR_PAGE), reply(200, eventPage({ name: 'Board game night 2', isCreator: true, participants: CREATOR_PARTICIPANTS }))],
      [UPDATE_URL]: reply(200, eventRecord({ name: 'Board game night 2', participantCount: 3 })),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Edit event' }));
    const name = within(dialog()).getByRole('textbox', { name: 'Name' });
    await user.clear(name);
    await user.type(name, 'Board game night 2');
    await user.click(within(dialog()).getByRole('button', { name: 'Save event' }));

    expect(await heading('Board game night 2')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Event saved.');
    expect(api.bodies(UPDATE_URL)).toEqual([{ name: 'Board game night 2', startsAt: eventRecord().startsAt, maximumUsers: 5 }]);
  });

  it('deletes the event after the confirmation, and the creator is taken back to the room (F-E6, REQ-E038)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [EVENT_URL]: reply(200, CREATOR_PAGE),
      [DELETE_URL]: reply(204, undefined),
      [EVENTS_URL]: reply(200, { events: LIST_SUMMARIES.filter((event) => event.id !== 21) }),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Delete event' }));
    expect(within(dialog()).getByRole('heading', { name: 'Delete "Board game night"?' })).toBeInTheDocument();
    await user.click(within(dialog()).getByRole('button', { name: 'Delete event' }));

    expect(await heading('Book club')).toBeInTheDocument();
    expect(await screen.findByText('Event "Board game night" was deleted.')).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Quiz night' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: NAME })).not.toBeInTheDocument();
    // The room page reads the points when it opens, so a deleted match no longer counts (match-results REQ-M043).
    expect(await screen.findByRole('list', { name: 'Points' })).toBeInTheDocument();
    expect(api.count(POINTS_URL)).toBe(1);
  });

  it('a removed participant presses Join: the event is still there, so the alert says why and Join stays on (F-E8, OQ-E54)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENT_URL]: reply(200, eventPage({ participants: [PETER, MIRA, BEN], viewerRemoved: true })),
      [JOIN_URL]: errorReply(404, 'not_found'),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Join event' }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('You cannot join this event again.');
    expect(alert).toHaveTextContent('The event creator removed you from it. You can still see the event and its participants.');
    expect(screen.getByRole('button', { name: 'Join event' })).toBeEnabled();
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('a removed participant presses Join: the event is gone when it is read again, so the not-available page shows (F-E8)', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENT_URL]: [
        reply(200, eventPage({ participants: [PETER, MIRA, BEN], viewerRemoved: true })),
        errorReply(404, 'not_found'),
      ],
      [JOIN_URL]: errorReply(404, 'not_found'),
    });
    renderApp('/rooms/3/events/21');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Join event' }));

    expect(await heading('This event is not available.')).toBeInTheDocument();
    expect(screen.queryByText('You cannot join this event again.')).not.toBeInTheDocument();
  });

  it('an event that is not found is not available, and its link goes back to the rooms list (E-09, OQ-E78)', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [ROOMS]: roomsReply(BOOK_CLUB),
      [EVENTS_URL]: reply(200, LIST_BODY),
      [EVENT_URL]: errorReply(404, 'not_found'),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('link', { name: NAME }));
    expect(await heading('This event is not available.')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Back to the room' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'Back to your rooms' }));
    expect(await heading('Your rooms')).toBeInTheDocument();
  });

  it('a member of the room is told the events list is empty, and can create the first event', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_AS_MEMBER),
      [EVENTS_URL]: reply(200, EMPTY_LIST_BODY),
      [POINTS_URL]: reply(200, NO_POINTS_BODY),
    });
    renderApp('/rooms/3');

    expect(await screen.findByText('No events yet. Create one.')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Create event' })).toHaveAttribute('href', '/rooms/3/events/new');
  });
});
