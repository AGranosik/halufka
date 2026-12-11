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
  noContent,
  removeMemberRoute,
  roomReply,
  roomRoute,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';
import { pointsRow, reply } from '../events/testFixtures';

const ONLY_YOU = 'Only you are in this room. Share the link to invite people.';
const NO_LINK = 'No invitation link. Create one.';
const NOT_AVAILABLE = 'This room is not available.';

/** PT1: the points of a room, read by the Points section of the room page (match-results REQ-M076). */
const pointsRoute = (id: number): string => `GET /api/v1/rooms/${id}/points`;

/** The members of the room fixtures, with their points as the server sorts them (REQ-M052). */
const ANNA = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs' };
const LENA = { userId: 9, login: 'lena.b', name: 'Lena', surname: 'Brandt' };
const PETER = { userId: 5, login: 'peter.h', name: 'Peter', surname: 'Hall' };
const BOOK_CLUB_POINTS = reply(200, { points: [pointsRow(LENA, 2), pointsRow(ANNA, 1)] });
const HIKING_POINTS = reply(200, { points: [pointsRow(PETER, 1), pointsRow(ANNA, 0)] });

function setup(...replies: Handler[]) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: replies,
    [roomRoute(12)]: roomReply(ROOM_MEMBER),
    [pointsRoute(3)]: BOOK_CLUB_POINTS,
    [pointsRoute(12)]: HIKING_POINTS,
  });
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
    stubApi({ [ME]: userReply(USER), [roomRoute(12)]: roomReply(ROOM_MEMBER), [pointsRoute(12)]: HIKING_POINTS });
    renderApp('/rooms/12');

    expect(await screen.findByRole('heading', { level: 1, name: 'Weekend hiking' })).toBeInTheDocument();
    expect(screen.getByText('Member', { selector: '.page-meta *' })).toBeInTheDocument();
    expect(await members()).toHaveLength(2);
    expect(screen.queryByRole('heading', { name: 'Invitation link' })).not.toBeInTheDocument();
    expect(screen.queryByText(/Expires on/)).not.toBeInTheDocument();
    expect(screen.queryByText(NO_LINK)).not.toBeInTheDocument();
  });

  it('shows the joined notice after a join, with the room name (RM-04 state 2)', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: roomReply(ROOM_CREATOR), [pointsRoute(3)]: BOOK_CLUB_POINTS });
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

const sectionTitles = () => screen.getAllByRole('heading', { level: 2 }).map((title) => title.textContent);
const pointsRows = async () => within(await screen.findByRole('list', { name: 'Points' })).getAllByRole('listitem');

describe('room page: the Points section (match-results REQ-M064, DM-9, UM1 (a), screen 03)', () => {
  it('sits directly below Events on the page of a member: Events, Points, Members, Membership', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(12)]: roomReply(ROOM_MEMBER), [pointsRoute(12)]: HIKING_POINTS });
    renderApp('/rooms/12');

    const rows = await pointsRows();
    expect(sectionTitles()).toEqual(['Events', 'Points', 'Members', 'Membership']);
    expect(rows.map((row) => row.textContent)).toEqual([
      'Peter Hall peter.h Points 1 Appearances 1 Win ratio 100%',
      'Anna Kovacs You anna.k Points 0 Appearances 0 Win ratio –No appearances',
    ]);
  });

  it('sits directly below Events on the page of the room creator: Events, Points, Invitation link, Members, Room settings', async () => {
    setup(roomReply(ROOM_CREATOR));

    const rows = await pointsRows();
    expect(sectionTitles()).toEqual(['Events', 'Points', 'Invitation link', 'Members', 'Room settings']);
    expect(rows.map((row) => row.textContent)).toEqual([
      'Lena Brandt lena.b Points 2 Appearances 2 Win ratio 100%',
      'Anna Kovacs You anna.k Points 1 Appearances 1 Win ratio 100%',
    ]);
  });

  it('reads the points again after the creator removes a member, so Points drops the member (REQ-M051, handoff 10.7)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: [roomReply(ROOM_CREATOR), roomReply({ ...ROOM_CREATOR, members: ROOM_CREATOR.members.slice(0, 1) })],
      [removeMemberRoute(3, 9)]: noContent,
      [pointsRoute(3)]: [BOOK_CLUB_POINTS, reply(200, { points: [pointsRow(ANNA, 1)] })],
    });
    renderApp('/rooms/3');
    const user = userEvent.setup();
    expect(await pointsRows()).toHaveLength(2);
    expect(api.count(pointsRoute(3))).toBe(1);

    await user.click(await screen.findByRole('button', { name: 'Remove Lena Brandt' }));
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });
    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    await screen.findByText('Lena Brandt was removed from the room.');
    await waitFor(async () =>
      expect((await pointsRows()).map((row) => row.textContent)).toEqual(['Anna Kovacs You anna.k Points 1 Appearances 1 Win ratio 100%']),
    );
    expect(api.count(pointsRoute(3))).toBe(2);
  });

  it('keeps the rest of the page usable when the points cannot be loaded (UM4)', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(12)]: roomReply(ROOM_MEMBER), [pointsRoute(12)]: serverError });
    renderApp('/rooms/12');

    const points = await screen.findByRole('region', { name: 'Points' });
    expect(await within(points).findByRole('alert')).toHaveTextContent('The points could not be loaded.');
    expect(within(points).queryByRole('list')).not.toBeInTheDocument();
    expect(await members()).toHaveLength(2);
    expect(screen.getByRole('link', { name: 'Create event' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Leave room' })).toBeInTheDocument();
  });

  it('reads the room again after a points 404; when the room is gone, the room page shows that it is not available', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: [roomReply(ROOM_CREATOR), errorReply(404, 'not_found')],
      [pointsRoute(3)]: errorReply(404, 'not_found'),
    });
    renderApp('/rooms/3');

    expect(await screen.findByRole('heading', { level: 1, name: NOT_AVAILABLE })).toBeInTheDocument();
    expect(api.count(roomRoute(3))).toBe(2);
    expect(screen.queryByRole('region', { name: 'Points' })).not.toBeInTheDocument();
  });
});

/** What a screen reader gets from an element: its text without the parts hidden with aria-hidden. */
function spokenText(element: Element): string {
  const clone = element.cloneNode(true) as Element;
  clone.querySelectorAll('[aria-hidden="true"]').forEach((hidden) => hidden.remove());
  return clone.textContent ?? '';
}

/** The heading row of the Points section: hidden from screen readers, so it is found by its class. */
const pointsHead = (points: HTMLElement) => points.querySelector('.points-head');

describe('room page: the Points columns Appearances and Win ratio (points-stats AC-PS009, REQ-PS030 to REQ-PS035)', () => {
  it('shows the heading row over the rows, and each row with its points, appearances and win ratio, read with their column names', async () => {
    stubApi({
      [ME]: userReply(USER),
      [roomRoute(12)]: roomReply(ROOM_MEMBER),
      [pointsRoute(12)]: reply(200, { points: [pointsRow(PETER, 23, 40), pointsRow(ANNA, 0, 0)] }),
    });
    renderApp('/rooms/12');

    const rows = await pointsRows();
    const head = pointsHead(screen.getByRole('region', { name: 'Points' }));
    expect(sectionTitles()).toEqual(['Events', 'Points', 'Members', 'Membership']);
    expect(head).toHaveAttribute('aria-hidden', 'true');
    expect(Array.from(head?.children ?? [], (cell) => cell.textContent)).toEqual(['', 'Points', 'Appearances', 'Win ratio']);
    expect(rows.map((row) => row.textContent)).toEqual([
      'Peter Hall peter.h Points 23 Appearances 40 Win ratio 58%',
      'Anna Kovacs You anna.k Points 0 Appearances 0 Win ratio –No appearances',
    ]);
    expect(rows.map(spokenText)).toEqual([
      'Peter Hall peter.h Points 23 Appearances 40 Win ratio 58%',
      'Anna Kovacs You anna.k Points 0 Appearances 0 Win ratio No appearances',
    ]);
  });

  it('shows no heading row while the points load nor after they failed, and shows it with the rows after Try again (REQ-PS033)', async () => {
    const held = heldReply(serverError);
    stubApi({ [ME]: userReply(USER), [roomRoute(12)]: roomReply(ROOM_MEMBER), [pointsRoute(12)]: [held.handler, HIKING_POINTS] });
    renderApp('/rooms/12');
    const user = userEvent.setup();

    const points = await screen.findByRole('region', { name: 'Points' });
    expect(await within(points).findByRole('status')).toHaveTextContent('Loading points...');
    expect(pointsHead(points)).not.toBeInTheDocument();
    expect(within(points).queryByText('Appearances')).not.toBeInTheDocument();
    held.release();

    const alert = await within(points).findByRole('alert');
    expect(alert).toHaveTextContent('The points could not be loaded.');
    expect(pointsHead(points)).not.toBeInTheDocument();
    expect(within(points).queryByText('Appearances')).not.toBeInTheDocument();
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await pointsRows()).toHaveLength(2);
    expect(pointsHead(points)).toHaveAttribute('aria-hidden', 'true');
  });
});
