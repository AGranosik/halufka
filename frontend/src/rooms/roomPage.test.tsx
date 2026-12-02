import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  ME,
  ROOM_CREATOR,
  ROOM_CREATOR_NO_LINK,
  ROOM_ALONE,
  ROOM_MEMBER,
  USER,
  errorReply,
  heldReply,
  roomReply,
  roomRoute,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

const ONLY_YOU = 'Only you are in this room. Share the link to invite people.';
const NO_LINK = 'No invitation link. Create one.';
const NOT_AVAILABLE = 'This room is not available.';

function setup(...replies: Handler[]) {
  const api = stubApi({ [ME]: userReply(USER), [roomRoute(3)]: replies, [roomRoute(12)]: roomReply(ROOM_MEMBER) });
  return { api, ...renderApp('/rooms/3') };
}

const members = async () => within(await screen.findByRole('list', { name: 'Members' })).getAllByRole('listitem');

describe('room page for the creator (RM-03, REQ-R010, REQ-R055, REQ-R062)', () => {
  it('shows the room name, the role Creator, and the members in the order the API sends', async () => {
    setup(roomReply(ROOM_CREATOR));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(screen.getByText('Creator', { selector: '.page-meta *' })).toBeInTheDocument();
    const items = await members();
    expect(items.map((item) => within(item).getByText(/^anna\.k|^lena\.b/).textContent)).toEqual([
      'anna.k',
      'lena.b',
    ]);
    expect(items[0]).toHaveTextContent('Anna Kovacs');
    expect(items[0]).toHaveTextContent('Creator');
    expect(items[0]).toHaveTextContent('You');
    expect(items[1]).not.toHaveTextContent('You');
  });

  it('shows whether the link is active and when it expires, and never the link itself (REQ-R055)', async () => {
    setup(roomReply(ROOM_CREATOR));
    await screen.findByRole('heading', { level: 1, name: 'Book club' });

    expect(screen.getByRole('heading', { level: 2, name: 'Invitation link' })).toBeInTheDocument();
    expect(screen.getByText(/^Active\. Expires on 7 December 2026/)).toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/https?:\/\/|#/);
  });

  it('shows the text for no active link when the room has none', async () => {
    setup(roomReply(ROOM_CREATOR_NO_LINK));

    expect(await screen.findByText(NO_LINK)).toBeInTheDocument();
  });

  it('shows the only-you text when the creator is the only member', async () => {
    setup(roomReply(ROOM_ALONE));

    expect(await screen.findByText(ONLY_YOU)).toBeInTheDocument();
    expect(await members()).toHaveLength(1);
  });

  it('shows the loading text while the room is read', async () => {
    const held = heldReply(roomReply(ROOM_CREATOR));
    setup(held.handler);

    expect(await screen.findByText('Loading room...')).toBeInTheDocument();
    held.release();
    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
  });
});

describe('room page for a member (RM-04, REQ-R010, REQ-R055)', () => {
  it('shows the role Member and the members, with no invitation block at all (ACCEPT-F6)', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(12)]: roomReply(ROOM_MEMBER) });
    renderApp('/rooms/12');

    expect(await screen.findByRole('heading', { level: 1, name: 'Weekend hiking' })).toBeInTheDocument();
    expect(screen.getByText('Member', { selector: '.page-meta *' })).toBeInTheDocument();
    expect(await members()).toHaveLength(2);
    expect(screen.queryByRole('heading', { name: 'Invitation link' })).not.toBeInTheDocument();
    expect(screen.queryByText(/Expires on/)).not.toBeInTheDocument();
    expect(screen.queryByText(NO_LINK)).not.toBeInTheDocument();
  });

  it('shows the joined notice after a join, with the room name (RM-04 state 2)', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: roomReply(ROOM_CREATOR) });
    renderApp({ pathname: '/rooms/3', state: { joinedRoom: 'Book club' } });

    expect(await screen.findByText('You joined "Book club".')).toBeInTheDocument();
  });
});

describe('room page failures', () => {
  it('shows the room-not-available page for a 404 not_found, with a way to the rooms list (section 5.10)', async () => {
    setup(errorReply(404, 'not_found'));

    expect(await screen.findByRole('heading', { level: 1, name: NOT_AVAILABLE })).toBeInTheDocument();
    expect(screen.getByText(/It may have been deleted, or you may no longer be a member\./)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Go to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(screen.queryByText(/Members/)).not.toBeInTheDocument();
  });

  it('treats a room id that is not a number as not available, without a request', async () => {
    const api = stubApi({ [ME]: userReply(USER) });
    renderApp('/rooms/abc');

    expect(await screen.findByRole('heading', { level: 1, name: NOT_AVAILABLE })).toBeInTheDocument();
    expect(api.count('GET /api/v1/rooms/abc')).toBe(0);
  });

  it('shows the room load error with the server text, and Try again reads the room again', async () => {
    const { api } = setup(serverError, roomReply(ROOM_CREATOR));
    const user = userEvent.setup();

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('This room could not be loaded.');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    await waitFor(() => expect(api.count(roomRoute(3))).toBe(2));
  });
});
