import { screen, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  CREATE_ROOM,
  ME,
  ROOM_ALONE,
  USER,
  errorReply,
  heldReply,
  offline,
  roomReply,
  roomRoute,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

const TRIP = { id: 3, name: 'Trip', role: 'creator', memberCount: 1 };
const LIMIT = 'You have reached the limit of 20 rooms.';
const NAME_EMPTY = 'Enter a room name.';
const NAME_LONG = 'Use 50 characters or fewer. This name has 51.';
const NAME_CHARS = "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :.";
const TITLE = 'Create a room';

function setup(...replies: Handler[]) {
  const api = stubApi({
    [ME]: userReply(USER),
    [CREATE_ROOM]: replies,
    [roomRoute(3)]: roomReply(ROOM_ALONE),
  });
  renderApp('/rooms/new');
  return { api, user: userEvent.setup() };
}

const nameField = () => screen.getByRole('textbox', { name: 'Room name' });
const submit = () => screen.getByRole('button', { name: 'Create room' });
const title = () => screen.findByRole('heading', { level: 1, name: TITLE });

/** Pasting keeps a tab as typed; typing would press Tab. */
async function typeName(user: UserEvent, name: string): Promise<void> {
  await user.click(nameField());
  await user.paste(name);
}

describe('create-room form (RM-02, REQ-R001, REQ-R020 to REQ-R023, REQ-R075)', () => {
  it('shows the heading, the labelled name field with its hint, Create room and Cancel to the list', async () => {
    setup();
    expect(await title()).toBeInTheDocument();
    expect(nameField()).toHaveAccessibleDescription(
      "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed.",
    );
    expect(submit()).toBeEnabled();
    expect(screen.getByRole('link', { name: 'Cancel' })).toHaveAttribute('href', '/rooms');
  });

  it('refuses an empty name before any request is sent', async () => {
    const { api, user } = setup();
    await title();

    await user.click(submit());

    expect(await screen.findByText(NAME_EMPTY)).toBeInTheDocument();
    expect(nameField()).toHaveAttribute('aria-invalid', 'true');
    expect(nameField()).toHaveFocus();
    expect(api.count(CREATE_ROOM)).toBe(0);
  });

  it('refuses a name longer than 50 characters, and says how many it has', async () => {
    const { api, user } = setup();
    await title();

    await typeName(user, 'a'.repeat(51));
    await user.click(submit());

    expect(await screen.findByText(NAME_LONG)).toBeInTheDocument();
    expect(api.count(CREATE_ROOM)).toBe(0);
  });

  it('refuses a tab inside the name: it is not trimmed or replaced, and nothing is sent', async () => {
    const { api, user } = setup();
    await title();

    await typeName(user, 'Book\tclub');
    await user.click(submit());

    expect(await screen.findByText(NAME_CHARS)).toBeInTheDocument();
    expect(api.count(CREATE_ROOM)).toBe(0);
  });

  it('refuses an @ and other characters outside the allowed set before submit', async () => {
    const { api, user } = setup();
    await title();

    await typeName(user, 'Book@club');
    await user.click(submit());

    expect(await screen.findByText(NAME_CHARS)).toBeInTheDocument();
    expect(api.count(CREATE_ROOM)).toBe(0);
  });

  it('sends the normalised name and opens the room page of the new room (REQ-R059)', async () => {
    const { api, user } = setup(roomReply(TRIP, 201));
    await title();

    await typeName(user, '  Trip  ');
    await user.click(submit());

    expect(await screen.findByRole('heading', { level: 1, name: 'Trip' })).toBeInTheDocument();
    expect(screen.getByText('Only you are in this room. Share the link to invite people.')).toBeInTheDocument();
    expect(api.bodies(CREATE_ROOM)).toEqual([{ name: 'Trip' }]);
  });

  it('shows the limit text with the hint, and keeps the typed name, on a 409 room_limit_reached', async () => {
    const { user } = setup(errorReply(409, 'room_limit_reached'));
    await title();

    await typeName(user, 'Trip');
    await user.click(submit());

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(LIMIT);
    expect(alert).toHaveTextContent('Leave a room you no longer need, then try again.');
    expect(nameField()).toHaveValue('Trip');
  });

  it('puts the server refusal of a name on the name field, and keeps the typed name (400)', async () => {
    const { user } = setup(errorReply(400, 'validation_failed'));
    await title();

    await typeName(user, 'Trip');
    await user.click(submit());

    expect(await screen.findByText('The name was not accepted. Check it and try again.')).toBeInTheDocument();
    expect(nameField()).toHaveValue('Trip');
    expect(nameField()).toHaveAttribute('aria-invalid', 'true');
  });

  it('shows the not-created alert with the network text and Try again, and keeps the name', async () => {
    const { user } = setup(offline);
    await title();

    await typeName(user, 'Trip');
    await user.click(submit());

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('The room was not created.');
    expect(alert).toHaveTextContent('We could not reach the server. Check your connection, then try again.');
    expect(within(alert).getByRole('button', { name: 'Try again' })).toBeInTheDocument();
    expect(nameField()).toHaveValue('Trip');
  });

  it('shows the server text on a 5xx', async () => {
    const { user } = setup(serverError);
    await title();

    await typeName(user, 'Trip');
    await user.click(submit());

    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong on our side. Try again.');
  });

  it('disables the submit button and the field while the room is being created (REQ-R064)', async () => {
    const held = heldReply(roomReply(TRIP, 201));
    const { user } = setup(held.handler);
    await title();

    await typeName(user, 'Trip');
    await user.click(submit());

    const busy = await screen.findByRole('button', { name: 'Creating room...' });
    expect(busy).toBeDisabled();
    expect(nameField()).toBeDisabled();
    held.release();
    expect(await screen.findByRole('heading', { level: 1, name: 'Trip' })).toBeInTheDocument();
  });
});
