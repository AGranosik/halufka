import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  CHECK,
  JOIN,
  ME,
  ROOM_CREATOR,
  USER,
  checkReply,
  errorReply,
  heldReply,
  joinReply,
  offline,
  roomReply,
  roomRoute,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/** The join page at "/" with the token in the fragment (REQ-R050). Outcomes of R10 and R11 (section 7.1). */

const TOKEN = 'a'.repeat(43);
const LINK_NOT_VALID = 'This link is not valid.';
const CHECKING = 'Checking the invitation link...';
const JOINING = 'Joining the room...';
const NETWORK = 'We could not reach the server. Check your connection, then try again.';

function setup(check: Handler | Handler[], join: Handler | Handler[] = roomReply(ROOM_CREATOR)) {
  const api = stubApi({
    [ME]: userReply(USER),
    [CHECK]: check,
    [JOIN]: join,
    [roomRoute(3)]: roomReply(ROOM_CREATOR),
  });
  renderApp(`/#${TOKEN}`);
  return { api, user: userEvent.setup() };
}

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });

describe('joining by a valid link (REQ-R002, REQ-R007, REQ-R017, REQ-R018)', () => {
  it('checks the link, joins at once with no button, and opens the room with the joined notice', async () => {
    const { api } = setup(checkReply(3, 'Book club'), joinReply(3, 'Book club', true));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('You joined "Book club".');
    expect(screen.queryByRole('button', { name: /join/i })).not.toBeInTheDocument();
    expect(api.bodies(CHECK)).toEqual([{ token: TOKEN }]);
    expect(api.bodies(JOIN)).toEqual([{ token: TOKEN }]);
  });

  it('shows the checking text while the link is checked, then the joining text while the join runs', async () => {
    const check = heldReply(checkReply(3, 'Book club'));
    const join = heldReply(joinReply(3, 'Book club', true));
    const { api } = setup(check.handler, join.handler);

    expect(await heading(CHECKING)).toBeInTheDocument();
    check.release();
    expect(await heading(JOINING)).toBeInTheDocument();
    expect(api.count(JOIN)).toBe(1);
    join.release();
    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
  });

  it('opens the room with no notice when the user was already a member (REQ-R016)', async () => {
    setup(checkReply(3, 'Book club', true), joinReply(3, 'Book club', false));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(screen.queryByText(/You joined/)).not.toBeInTheDocument();
  });
});

describe('a link that cannot be used shows the link not valid page (REQ-R032, REQ-R076)', () => {
  it.each([
    ['a dead, expired, revoked or refused link (404 invitation_not_valid)', errorReply(404, 'invitation_not_valid')],
    ['a malformed token (400 validation_failed)', errorReply(400, 'validation_failed')],
  ])('shows the page for %s, and does not join', async (_label, check) => {
    const { api } = setup(check);

    expect(await heading(LINK_NOT_VALID)).toBeInTheDocument();
    expect(screen.getByText(/It may have expired or been turned off/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Go to your rooms' })).toHaveAttribute('href', '/rooms');
    expect(api.count(JOIN)).toBe(0);
  });

  it('shows the same page when the join itself answers 404 (for example a removed member, REQ-R031)', async () => {
    const { api } = setup(checkReply(3, 'Book club'), errorReply(404, 'invitation_not_valid'));

    expect(await heading(LINK_NOT_VALID)).toBeInTheDocument();
    expect(api.count(JOIN)).toBe(1);
  });
});

describe('a join that the room or the limits refuse', () => {
  it('shows "This room is full." with the reason (409 room_full, REQ-R025)', async () => {
    setup(checkReply(3, 'Book club'), errorReply(409, 'room_full'));

    expect(await heading('This room is full.')).toBeInTheDocument();
    expect(screen.getByText('The room already has 50 members. Ask the creator to remove a member, then open the link again.')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Go to your rooms' })).toBeInTheDocument();
  });

  it('shows the room-limit heading with the way out (409 room_limit_reached, REQ-R026)', async () => {
    setup(checkReply(3, 'Book club'), errorReply(409, 'room_limit_reached'));

    expect(await heading('You have reached the limit of 20 rooms.')).toBeInTheDocument();
    expect(screen.getByText('Leave a room to make space, then open the link again.')).toBeInTheDocument();
  });

  it('shows the rate-limit heading with no retry button and no countdown (429, REQ-R034)', async () => {
    setup(errorReply(429, 'rate_limited', { 'Retry-After': '600' }));

    const title = await heading('Too many attempts. Try again later.');
    expect(title).toBeInTheDocument();
    expect(screen.getByText('Wait a few minutes, then open the link again.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument();
  });
});

describe('failures that a retry can help', () => {
  it('shows the network text and Try again, which checks the link again', async () => {
    const { api } = setup([offline, offline, offline, checkReply(3, 'Book club')], joinReply(3, 'Book club', true));

    const alert = await screen.findByRole('alert', {}, { timeout: 6000 });
    expect(alert).toHaveTextContent(NETWORK);
    const user = userEvent.setup();
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' }, { timeout: 3000 })).toBeInTheDocument();
    expect(api.count(CHECK)).toBe(4);
  });

  it('shows the server text on a 5xx, and Try again', async () => {
    const { api } = setup([serverError, checkReply(3, 'Book club')], joinReply(3, 'Book club', true));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');
    await userEvent.setup().click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(api.count(CHECK)).toBe(2);
  });
});

describe('a join address with no token after "#"', () => {
  it('shows the link not valid page at once, with no call to the API (REQ-R032)', async () => {
    const api = stubApi({ [ME]: userReply(USER), [CHECK]: checkReply(3, 'Book club') });
    renderApp('/#');

    expect(await heading(LINK_NOT_VALID)).toBeInTheDocument();
    expect(api.count(CHECK)).toBe(0);
    expect(api.count(JOIN)).toBe(0);
  });
});
