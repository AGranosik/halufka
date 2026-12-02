import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  BOOK_CLUB,
  BOOK_CLUB_TWIN,
  FLAT_CHORES,
  HIKING,
  ME,
  ROOMS,
  USER,
  heldReply,
  offline,
  roomsReply,
  serverError,
  stubApi,
  userReply,
} from '../test/api';
import { renderApp } from '../test/renderApp';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const list = () => screen.findByRole('list', { name: 'Your rooms' });
const rows = async () => within(await list()).getAllByRole('listitem');

describe('rooms list (RM-01, REQ-R009, REQ-R061, REQ-R062)', () => {
  it('shows one row per room, in the order the API sends, with the role and the member count', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply(BOOK_CLUB, FLAT_CHORES, HIKING) });
    renderApp('/rooms');

    expect(await heading('Your rooms')).toBeInTheDocument();
    const items = await rows();
    expect(items.map((item) => within(item).getByRole('link').textContent)).toEqual([
      'Book club',
      'Flat 4B chores',
      'Weekend hiking',
    ]);
    expect(items[0]).toHaveTextContent('Creator');
    expect(items[0]).toHaveTextContent('12 members');
    expect(items[1]).toHaveTextContent('1 member');
    expect(items[2]).toHaveTextContent('Member');
    expect(items[2]).toHaveTextContent('4 members');
  });

  it('makes the whole row one link to the room page, so a row has exactly one link', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply(BOOK_CLUB, HIKING) });
    renderApp('/rooms');

    const items = await rows();
    items.forEach((item) => expect(within(item).getAllByRole('link')).toHaveLength(1));
    expect(within(items[0] as HTMLElement).getByRole('link', { name: 'Book club' })).toHaveAttribute('href', '/rooms/3');
    expect(within(items[1] as HTMLElement).getByRole('link', { name: 'Weekend hiking' })).toHaveAttribute(
      'href',
      '/rooms/12',
    );
  });

  it('shows two rooms with the same name as they are, in the order sent (REQ-R024)', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply(BOOK_CLUB, BOOK_CLUB_TWIN) });
    renderApp('/rooms');

    const links = within(await list()).getAllByRole('link', { name: 'Book club' });
    expect(links.map((link) => link.getAttribute('href'))).toEqual(['/rooms/3', '/rooms/14']);
    expect(links[1]?.closest('li')).toHaveTextContent('3 members');
  });

  it('shows the empty text with a link to the create form when the user has no room (REQ-R062)', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply() });
    renderApp('/rooms');

    expect(await screen.findByText('You are not in any room yet.', { exact: false })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Create one.' })).toHaveAttribute('href', '/rooms/new');
    expect(screen.queryByRole('list', { name: 'Your rooms' })).not.toBeInTheDocument();
  });

  it('offers Create room as the primary action, which opens the create form', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply(BOOK_CLUB) });
    renderApp('/rooms');
    await list();

    const create = screen.getByRole('link', { name: 'Create room' });
    expect(create).toHaveClass('btn--primary');
    expect(create).toHaveAttribute('href', '/rooms/new');
  });

  it('shows a loading text while the list is read', async () => {
    const held = heldReply(roomsReply(BOOK_CLUB));
    stubApi({ [ME]: userReply(USER), [ROOMS]: held.handler });
    renderApp('/rooms');

    expect(await screen.findByRole('status')).toHaveTextContent('Loading your rooms...');
    held.release();
    expect(await list()).toBeInTheDocument();
  });

  it('shows the server text for a 5xx, and Try again reads the list again', async () => {
    const api = stubApi({ [ME]: userReply(USER), [ROOMS]: [serverError, roomsReply(BOOK_CLUB)] });
    renderApp('/rooms');
    const user = userEvent.setup();

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Your rooms could not be loaded.');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');

    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await list()).toBeInTheDocument();
    expect(api.count(ROOMS)).toBe(2);
  });

  it('shows the network text when the server cannot be reached, and Try again works', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [ROOMS]: [offline, offline, offline, roomsReply(BOOK_CLUB)],
    });
    renderApp('/rooms');
    const user = userEvent.setup();

    const alert = await screen.findByRole('alert', {}, { timeout: 6000 });
    expect(alert).toHaveTextContent('We could not reach the server. Check your connection, then try again.');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    await waitFor(() => expect(api.count(ROOMS)).toBe(4));
    expect(await list()).toBeInTheDocument();
  });
});
