import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  BOOK_CLUB,
  CHECK,
  CREATE_ROOM,
  FLAT_CHORES,
  HIKING,
  INVITATION,
  JOIN,
  ME,
  ROOM_ALONE,
  ROOM_CREATOR,
  ROOM_CREATOR_NO_LINK,
  ROOM_MEMBER,
  ROOMS,
  USER,
  checkReply,
  createInvitationRoute,
  errorReply,
  joinReply,
  leaveRoute,
  noContent,
  roomReply,
  roomRoute,
  roomsReply,
  stubApi,
  userReply,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/**
 * F14: the six journeys of the rooms feature (spec section 10, smoke cases of AC-R027): each one
 * runs through the route table, from the screen a person starts on, with the API stubbed at the
 * network boundary (test/api.ts). Only what is on screen is used to move on.
 */

const TOKEN = 'Q4mZ8vL2kR9sT1wA';
const TRIP = { id: 3, name: 'Trip', role: 'creator', memberCount: 1 };
const JOINED_BOOK_CLUB = {
  id: 3,
  name: 'Book club',
  role: 'member',
  members: [
    { userId: 5, login: 'peter.h', name: 'Peter', surname: 'Hall', role: 'creator' },
    { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'member' },
  ],
};
const DEAD_LINK = errorReply(404, 'invitation_not_valid');

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const link = (name: string) => screen.findByRole('link', { name });
const button = (name: string) => screen.findByRole('button', { name });
const rows = async () => within(await screen.findByRole('list', { name: 'Your rooms' })).getAllByRole('listitem');

describe('journeys of the rooms feature (F14)', () => {
  it('AC-R001: a signed-in user creates the room "Trip" and finds it in the rooms list as the creator', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [ROOMS]: [roomsReply(), roomsReply(TRIP)],
      [CREATE_ROOM]: roomReply(TRIP, 201),
      [roomRoute(3)]: roomReply(ROOM_ALONE),
    });
    renderApp('/rooms');
    const user = userEvent.setup();

    await user.click(await link('Create room'));
    await user.type(await screen.findByRole('textbox', { name: 'Room name' }), 'Trip');
    await user.click(screen.getByRole('button', { name: 'Create room' }));

    expect(await heading('Trip')).toBeInTheDocument();
    expect(screen.getByText('Only you are in this room. Share the link to invite people.')).toBeInTheDocument();
    expect(api.bodies(CREATE_ROOM)).toEqual([{ name: 'Trip' }]);

    await user.click(screen.getByRole('link', { name: 'Back to your rooms' }));

    const items = await rows();
    expect(items).toHaveLength(1);
    expect(items[0]).toHaveTextContent('Trip');
    expect(items[0]).toHaveTextContent('Creator');
    expect(items[0]).toHaveTextContent('1 member');
  });

  it('AC-R002: the creator creates an invitation link, sees it once in the dialog, and it is not shown again', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: [roomReply(ROOM_CREATOR_NO_LINK), roomReply(ROOM_CREATOR)],
      [createInvitationRoute(3)]: roomReply(INVITATION, 201),
      [ROOMS]: roomsReply(BOOK_CLUB),
    });
    renderApp('/rooms/3', ['/rooms', '/rooms/3']);
    const user = userEvent.setup();

    await user.click(await button('Create invitation link'));
    const dialog = await screen.findByRole('dialog', { name: 'Invitation link created' });
    expect(within(dialog).getByRole('textbox', { name: 'Invitation link' })).toHaveValue(
      'https://localhost:3443#Qm4xP7sKd2VwLr9TnYb0aJfHe5UiGcZ1oXtN8vMlDqA',
    );
    expect(api.count(createInvitationRoute(3))).toBe(1);

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(await screen.findByText(/^Active\. Expires on 7 December 2026/)).toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7/);

    await user.click(screen.getByRole('link', { name: 'go /rooms' }));
    await heading('Your rooms');
    await user.click(screen.getByRole('link', { name: 'go /rooms/3' }));

    expect(await heading('Book club')).toBeInTheDocument();
    expect(screen.getByText(/^Active\. Expires on 7 December 2026/)).toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Invitation link' })).not.toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7/);
  });

  it('AC-R004: a signed-in user who opens an invitation link joins the room and lands on its page with the joined notice', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [CHECK]: checkReply(3, 'Book club', false),
      [JOIN]: joinReply(3, 'Book club', true),
      [roomRoute(3)]: roomReply(JOINED_BOOK_CLUB),
    });
    renderApp({ pathname: '/', hash: `#${TOKEN}` });

    expect(await heading('Book club')).toBeInTheDocument();
    expect(screen.getByText('You joined "Book club".')).toBeInTheDocument();
    expect(within(await screen.findByRole('list', { name: 'Members' })).getAllByRole('listitem')).toHaveLength(2);
    expect(api.bodies(CHECK)).toEqual([{ token: TOKEN }]);
    expect(api.bodies(JOIN)).toEqual([{ token: TOKEN }]);
  });

  it('AC-R006: a user in two rooms sees both in the rooms list, with name, role and count, and not a room they are not in', async () => {
    stubApi({
      [ME]: userReply(USER),
      [ROOMS]: roomsReply(BOOK_CLUB, HIKING),
      [roomRoute(12)]: roomReply(ROOM_MEMBER),
    });
    renderApp('/rooms');
    const user = userEvent.setup();

    const items = await rows();
    expect(items.map((item) => within(item).getByRole('link').textContent)).toEqual(['Book club', 'Weekend hiking']);
    expect(items[0]).toHaveTextContent('Creator');
    expect(items[0]).toHaveTextContent('12 members');
    expect(items[1]).toHaveTextContent('Member');
    expect(items[1]).toHaveTextContent('4 members');
    expect(screen.queryByRole('link', { name: FLAT_CHORES.name })).not.toBeInTheDocument();

    await user.click(screen.getByRole('link', { name: 'Weekend hiking' }));
    expect(await heading('Weekend hiking')).toBeInTheDocument();
  });

  it('AC-R008: a revoked link opens the "link not valid" page, and no membership is created', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [CHECK]: DEAD_LINK,
      [JOIN]: joinReply(3, 'Book club', true),
    });
    renderApp({ pathname: '/', hash: `#${TOKEN}` });

    expect(await heading('This link is not valid.')).toBeInTheDocument();
    expect(screen.getByText(/It may have expired or been turned off\./)).toBeInTheDocument();
    expect(screen.queryByText(/joined/)).not.toBeInTheDocument();
    expect(api.count(JOIN)).toBe(0);
  });

  it('AC-R012: a member leaves the room after the confirmation, and the rooms list no longer shows it', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [ROOMS]: [roomsReply(HIKING), roomsReply()],
      [roomRoute(12)]: roomReply(ROOM_MEMBER),
      [leaveRoute(12)]: noContent,
    });
    renderApp('/rooms');
    const user = userEvent.setup();

    await user.click(await link('Weekend hiking'));
    expect(await heading('Weekend hiking')).toBeInTheDocument();
    await user.click(await button('Leave room'));
    const confirmation = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });
    await user.click(within(confirmation).getByRole('button', { name: 'Leave room' }));

    expect(await heading('Your rooms')).toBeInTheDocument();
    expect(await screen.findByText('You are not in any room yet.', { exact: false })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Weekend hiking' })).not.toBeInTheDocument();
    expect(api.count(leaveRoute(12))).toBe(1);
  });
});
