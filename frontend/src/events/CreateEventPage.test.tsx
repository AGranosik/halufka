import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { ME, ROOM_CREATOR, USER, errorReply, heldReply, roomReply, roomRoute, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';
import {
  CREATE_URL,
  CREATOR_PARTICIPANTS,
  EVENT_URL,
  eventPage,
  eventRecord,
  freezeClock,
  reply,
  utcOfLocal,
} from './testFixtures';

const NAME = 'Name';
const DATE = 'Date and time';
const MAXIMUM = 'Maximum users';

/** The create page, with the room read and the create answer stubbed. */
function openCreatePage(createHandler = reply(201, eventRecord())) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: roomReply(ROOM_CREATOR),
    [CREATE_URL]: createHandler,
    [EVENT_URL]: reply(200, eventPage({ isCreator: true, isParticipant: true, participants: CREATOR_PARTICIPANTS })),
  });
  const view = renderApp('/rooms/3/events/new');
  return { api, ...view, user: userEvent.setup() };
}

async function fillValid(user: ReturnType<typeof userEvent.setup>, name = 'Board game night') {
  await user.type(await screen.findByRole('textbox', { name: NAME }), name);
  await user.type(screen.getByLabelText(DATE), '2026-12-07T14:30');
  await user.type(screen.getByRole('spinbutton', { name: MAXIMUM }), '5');
}

describe('create event page (REQ-E041, REQ-E075)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows the three labelled fields with their hints, and no default values', async () => {
    openCreatePage();

    expect(await screen.findByRole('heading', { level: 1, name: 'Create event' })).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: NAME })).toHaveValue('');
    expect(screen.getByRole('textbox', { name: NAME })).toHaveAccessibleDescription(
      "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed.",
    );
    expect(screen.getByLabelText(DATE)).toHaveValue('');
    expect(screen.getByLabelText(DATE)).toHaveAccessibleDescription(/^In your time zone, .+\.$/);
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveValue(null);
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveAccessibleDescription(
      '2 to 50 people, including you.',
    );
  });

  it('shows every missing field at once, and sends nothing', async () => {
    const { api, user } = openCreatePage();
    await user.click(await screen.findByRole('button', { name: 'Create event' }));

    expect(screen.getByRole('textbox', { name: NAME })).toHaveAccessibleDescription(/Enter an event name\./);
    expect(screen.getByLabelText(DATE)).toHaveAccessibleDescription(/Enter a date and time\./);
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveAccessibleDescription(
      /Enter a number from 2 to 50\./,
    );
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it('refuses a name longer than 50 characters and gives the count', async () => {
    const { user } = openCreatePage();
    await fillValid(user, 'x'.repeat(51));
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(screen.getByRole('textbox', { name: NAME })).toHaveAccessibleDescription(
      /Use 50 characters or fewer\. This name has 51\./,
    );
  });

  it('refuses a name with a character that is not allowed', async () => {
    const { user } = openCreatePage();
    await fillValid(user, 'Board game # night');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(screen.getByRole('textbox', { name: NAME })).toHaveAccessibleDescription(
      /Remove the characters that are not allowed\./,
    );
  });

  it('refuses a time in the past, and sends nothing', async () => {
    const { api, user } = openCreatePage();
    await user.type(await screen.findByRole('textbox', { name: NAME }), 'Board game night');
    await user.type(screen.getByLabelText(DATE), '2026-12-01T10:00');
    await user.type(screen.getByRole('spinbutton', { name: MAXIMUM }), '5');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(screen.getByLabelText(DATE)).toHaveAccessibleDescription(/Choose a time in the future\./);
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it('refuses a maximum out of range', async () => {
    const { user } = openCreatePage();
    await user.type(await screen.findByRole('textbox', { name: NAME }), 'Board game night');
    await user.type(screen.getByLabelText(DATE), '2026-12-07T14:30');
    await user.type(screen.getByRole('spinbutton', { name: MAXIMUM }), '60');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveAccessibleDescription(
      /Enter a number from 2 to 50\./,
    );
  });

  it('creates the event with its time in UTC, and opens the event page', async () => {
    const { api, user } = openCreatePage();
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Board game night' })).toBeInTheDocument();
    expect(api.bodies(CREATE_URL)).toEqual([
      { name: 'Board game night', startsAt: utcOfLocal('2026-12-07T14:30'), maximumUsers: 5 },
    ]);
  });

  it('keeps the values and shows the no-connection text when the event cannot be sent', async () => {
    const { user } = openCreatePage(() => Promise.reject(new TypeError('Failed to fetch')));
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'We could not reach the server. Check your connection, then try again.',
    );
    expect(screen.getByRole('textbox', { name: NAME })).toHaveValue('Board game night');
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveValue(5);
  });

  it('shows the server text on a 5xx and keeps the values', async () => {
    const { user } = openCreatePage(errorReply(500, 'internal'));
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong on our side. Try again.');
    expect(screen.getByRole('textbox', { name: NAME })).toHaveValue('Board game night');
  });

  it('shows the create failure when the server refuses the values', async () => {
    const { user } = openCreatePage(errorReply(400, 'validation_failed'));
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('The event was not created. Try again.');
  });

  it('disables the fields and the submit while the event is sent, so it cannot be sent twice', async () => {
    const held = heldReply(reply(201, eventRecord()));
    const { api, user } = openCreatePage(held.handler);
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    const submit = await screen.findByRole('button', { name: 'Creating event...' });
    expect(submit).toBeDisabled();
    expect(submit).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByRole('textbox', { name: NAME })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled();

    held.release();
    expect(await screen.findByRole('heading', { level: 1, name: 'Board game night' })).toBeInTheDocument();
    expect(api.count(CREATE_URL)).toBe(1);
  });

  it('shows the room not available page when the create is refused as not found (a non-member)', async () => {
    const { user } = openCreatePage(errorReply(404, 'not_found'));
    await fillValid(user);
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'This room is not available.' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Go to your rooms' })).toHaveAttribute('href', '/rooms');
  });

  it('shows the room not available page when the room cannot be found', async () => {
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: errorReply(404, 'not_found') });
    renderApp('/rooms/3/events/new');

    expect(await screen.findByRole('heading', { level: 1, name: 'This room is not available.' })).toBeInTheDocument();
  });

  it('shows the loading text while the room is read', async () => {
    const held = heldReply(roomReply(ROOM_CREATOR));
    stubApi({ [ME]: userReply(USER), [roomRoute(3)]: held.handler });
    renderApp('/rooms/3/events/new');

    expect(await screen.findByText('Loading room...')).toBeInTheDocument();
    held.release();
    expect(await screen.findByRole('textbox', { name: NAME })).toBeInTheDocument();
  });

  it('links back to the room, and Cancel goes to the room page without a request', async () => {
    const { api, user } = openCreatePage();
    const back = await screen.findByRole('link', { name: 'Back to Book club' });
    expect(back).toHaveAttribute('href', '/rooms/3');

    await user.click(screen.getByRole('link', { name: 'Cancel' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it('shows the room not available page, without a request, when the room id is not a number', async () => {
    const api = stubApi({ [ME]: userReply(USER) });
    renderApp('/rooms/abc/events/new');

    expect(await screen.findByRole('heading', { level: 1, name: 'This room is not available.' })).toBeInTheDocument();
    expect(api.count('GET /api/v1/rooms/abc')).toBe(0);
  });
});
