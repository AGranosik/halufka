import { screen, within } from '@testing-library/react';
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
  footballMatch,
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

const TEAM_SIZE = 'Team size';
const teamSize = () => screen.getByRole('spinbutton', { name: TEAM_SIZE });
const typeGroup = () => screen.getByRole('group', { name: 'Event type' });
const radio = (name: 'No type' | 'Football match') => within(typeGroup()).getByRole('radio', { name });

/** The three fields of every event, and Football match chosen with the given team size. */
async function fillMatch(user: ReturnType<typeof userEvent.setup>, size: string, maximum = '12') {
  await user.type(await screen.findByRole('textbox', { name: NAME }), 'Thursday hall ball');
  await user.type(screen.getByLabelText(DATE), '2026-12-07T14:30');
  await user.type(screen.getByRole('spinbutton', { name: MAXIMUM }), maximum);
  await user.click(radio('Football match'));
  if (size !== '') await user.type(teamSize(), size);
}

describe('create event page: event type and team size (REQ-T040, AC-T015)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows Event type as the fourth field with No type chosen, and no Team size field', async () => {
    openCreatePage();
    const maximum = await screen.findByRole('spinbutton', { name: MAXIMUM });

    expect(radio('No type')).toBeChecked();
    expect(radio('Football match')).not.toBeChecked();
    expect(maximum.compareDocumentPosition(typeGroup()) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.queryByRole('spinbutton', { name: TEAM_SIZE })).not.toBeInTheDocument();
  });

  it('shows Team size, empty, with its hint and steps of 2, when Football match is chosen; the focus stays on the radio', async () => {
    const { user } = openCreatePage();
    await screen.findByRole('textbox', { name: NAME });

    await user.click(radio('Football match'));

    expect(radio('Football match')).toBeChecked();
    expect(radio('Football match')).toHaveFocus();
    expect(teamSize()).toHaveValue(null);
    expect(teamSize()).toHaveAccessibleDescription('Players in both teams together. An even number from 2 to 50.');
    expect(teamSize()).toHaveAttribute('step', '2');
    expect(teamSize()).toHaveAttribute('min', '2');
    expect(teamSize()).toHaveAttribute('max', '50');
    expect(typeGroup()).toContainElement(teamSize());
    await user.tab();
    expect(teamSize()).toHaveFocus();
  });

  it('moves between the two choices with the arrow keys, as one group', async () => {
    const { user } = openCreatePage();
    await screen.findByRole('textbox', { name: NAME });
    await user.click(radio('No type'));

    await user.keyboard('{ArrowDown}');

    expect(radio('Football match')).toBeChecked();
    expect(teamSize()).toBeInTheDocument();
  });

  it('creates a football match with its type and team size, and opens its page', async () => {
    const { api, user } = openCreatePage(reply(201, eventRecord({ maximumUsers: 12 }, footballMatch(10))));
    await fillMatch(user, '10');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Board game night' })).toBeInTheDocument();
    expect(api.bodies(CREATE_URL)).toEqual([
      {
        name: 'Thursday hall ball',
        startsAt: utcOfLocal('2026-12-07T14:30'),
        maximumUsers: 12,
        type: 'football_match',
        teamSize: 10,
      },
    ]);
  });

  it('asks for the team size when it is empty, moves the focus to it, and sends nothing', async () => {
    const { api, user } = openCreatePage();
    await fillMatch(user, '');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(teamSize()).toHaveAccessibleDescription(/Enter the team size\./);
    expect(teamSize()).toHaveAttribute('aria-invalid', 'true');
    expect(teamSize()).toHaveFocus();
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it.each(['7', '0', '52', '2.5'])('refuses the team size %s, which is not an even number from 2 to 50', async (size) => {
    const { api, user } = openCreatePage();
    await fillMatch(user, size, '50');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(teamSize()).toHaveAccessibleDescription(/Enter an even number from 2 to 50\./);
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it('shows a team size above the maximum on Team size, and clears it when either field changes (U5)', async () => {
    const { api, user } = openCreatePage();
    await fillMatch(user, '14');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    const above = /The team size cannot be more than the maximum users\./;
    expect(teamSize()).toHaveAccessibleDescription(above);
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).not.toHaveAccessibleDescription(above);
    expect(api.count(CREATE_URL)).toBe(0);

    await user.type(screen.getByRole('spinbutton', { name: MAXIMUM }), '0');
    expect(teamSize()).not.toHaveAccessibleDescription(above);

    await user.click(screen.getByRole('button', { name: 'Create event' }));
    expect(teamSize()).not.toHaveAccessibleDescription(above);
    expect(screen.getByRole('spinbutton', { name: MAXIMUM })).toHaveAccessibleDescription(/Enter a number from 2 to 50\./);
  });

  it('clears a team size above the maximum when the team size changes', async () => {
    const { user } = openCreatePage();
    await fillMatch(user, '14');
    await user.click(screen.getByRole('button', { name: 'Create event' }));
    expect(teamSize()).toHaveAccessibleDescription(/The team size cannot be more than the maximum users\./);

    await user.clear(teamSize());

    expect(teamSize()).toHaveAccessibleDescription('Players in both teams together. An even number from 2 to 50.');
  });

  it('shows only the maximum error while the maximum is not valid, and checks the team size on its own rules (U5)', async () => {
    const { api, user } = openCreatePage();
    await fillMatch(user, '14', '60');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    const maximum = screen.getByRole('spinbutton', { name: MAXIMUM });
    expect(maximum).toHaveAccessibleDescription(/Enter a number from 2 to 50\./);
    expect(maximum).toHaveFocus();
    expect(teamSize()).not.toHaveAttribute('aria-invalid');
    expect(teamSize()).toHaveAccessibleDescription('Players in both teams together. An even number from 2 to 50.');
    expect(api.count(CREATE_URL)).toBe(0);
  });

  it('removes Team size when No type is chosen again, keeps the typed value, and sends no team size (U6)', async () => {
    const { api, user } = openCreatePage();
    await fillMatch(user, '10');

    await user.click(radio('No type'));
    expect(screen.queryByRole('spinbutton', { name: TEAM_SIZE })).not.toBeInTheDocument();
    expect(radio('No type')).toHaveFocus();

    await user.click(radio('Football match'));
    expect(teamSize()).toHaveValue(10);

    await user.click(radio('No type'));
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Board game night' })).toBeInTheDocument();
    expect(api.bodies(CREATE_URL)).toEqual([
      { name: 'Thursday hall ball', startsAt: utcOfLocal('2026-12-07T14:30'), maximumUsers: 12 },
    ]);
  });

  it('clears the team size error when No type is chosen, and shows the field again without it (U6)', async () => {
    const { user } = openCreatePage();
    await fillMatch(user, '7');
    await user.click(screen.getByRole('button', { name: 'Create event' }));
    expect(teamSize()).toHaveAccessibleDescription(/Enter an even number from 2 to 50\./);

    await user.click(radio('No type'));
    await user.click(radio('Football match'));

    expect(teamSize()).toHaveValue(7);
    expect(teamSize()).not.toHaveAttribute('aria-invalid');
    expect(teamSize()).toHaveAccessibleDescription('Players in both teams together. An even number from 2 to 50.');
  });

  it('disables both choices and Team size while the event is sent', async () => {
    const held = heldReply(reply(201, eventRecord({ maximumUsers: 12 }, footballMatch(10))));
    const { user } = openCreatePage(held.handler);
    await fillMatch(user, '10');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('button', { name: 'Creating event...' })).toBeDisabled();
    expect(radio('No type')).toBeDisabled();
    expect(radio('Football match')).toBeDisabled();
    expect(teamSize()).toBeDisabled();
    held.release();
    expect(await screen.findByRole('heading', { level: 1, name: 'Board game night' })).toBeInTheDocument();
  });

  it('keeps the type and the team size when the create fails, and a change of type clears the alert', async () => {
    const { user } = openCreatePage(errorReply(400, 'validation_failed'));
    await fillMatch(user, '10');
    await user.click(screen.getByRole('button', { name: 'Create event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('The event was not created. Try again.');
    expect(radio('Football match')).toBeChecked();
    expect(teamSize()).toHaveValue(10);

    await user.click(radio('No type'));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
