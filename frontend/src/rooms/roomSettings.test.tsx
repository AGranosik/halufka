import { screen, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  BOOK_CLUB,
  ME,
  ROOM_CREATOR,
  ROOMS,
  USER,
  deleteRoomRoute,
  errorReply,
  heldReply,
  noContent,
  renameRoute,
  roomReply,
  roomRoute,
  roomsReply,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/** F8: the creator renames and deletes the room (RM-05, C3; REQ-R029, REQ-R030, REQ-R051, REQ-R059). */

const RENAME = renameRoute(3);
const DELETE = deleteRoomRoute(3);
const NAME_EMPTY = 'Enter a room name.';
const NAME_CHARS = "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :.";
const NAME_REFUSED = 'The name was not accepted. Check it and try again.';
const NOT_SAVED = 'The change was not saved. Nothing changed. Try again.';
const NOT_CREATOR = 'Only the creator of this room can do this.';
const RENAMED = { id: 3, name: 'Reading club', role: 'creator', memberCount: 2 };
/** The room page after the rename: the full room, as R3 sends it. */
const RENAMED_ROOM = { ...ROOM_CREATOR, name: 'Reading club' };

type Options = { room?: Handler | Handler[]; rename?: Handler | Handler[]; remove?: Handler | Handler[]; delete?: Handler };

/** The room page of the creator, with a plain link to the room for a visit after a delete. */
function setup(options: Options = {}) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: options.room ?? roomReply(ROOM_CREATOR),
    [RENAME]: options.rename ?? roomReply(RENAMED),
    [DELETE]: options.delete ?? noContent,
    [ROOMS]: roomsReply(BOOK_CLUB),
  });
  const view = renderApp('/rooms/3', ['/rooms/3']);
  return { api, user: userEvent.setup(), ...view };
}

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const settingsButton = (name: string) => screen.findByRole('button', { name });
const renameDialog = () => screen.findByRole('dialog', { name: 'Rename room' });
const nameField = (dialog: HTMLElement) => within(dialog).getByRole('textbox', { name: 'Room name' });

/** Pasting keeps a tab as typed; typing would press Tab. */
async function replaceName(user: UserEvent, dialog: HTMLElement, name: string): Promise<void> {
  await user.clear(nameField(dialog));
  await user.click(nameField(dialog));
  await user.paste(name);
}

describe('room settings for the creator (REQ-R029, REQ-R030)', () => {
  it('shows Room settings with Rename room and Delete room, and no leave action for the creator (REQ-R073)', async () => {
    setup();

    expect(await screen.findByRole('heading', { level: 2, name: 'Room settings' })).toBeInTheDocument();
    expect(await settingsButton('Rename room')).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Delete room' })).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Leave room' })).not.toBeInTheDocument();
  });
});

describe('renaming the room (RM-05)', () => {
  it('opens the rename dialog with the current name in the field, and Cancel sends nothing', async () => {
    const { api, user } = setup();
    await user.click(await settingsButton('Rename room'));

    const dialog = await renameDialog();
    expect(nameField(dialog)).toHaveValue('Book club');
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(RENAME)).toBe(0);
  });

  it('refuses an empty name before any request, on the field, with focus on the field', async () => {
    const { api, user } = setup();
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await user.clear(nameField(dialog));
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByText(NAME_EMPTY)).toBeInTheDocument();
    expect(nameField(dialog)).toHaveAttribute('aria-invalid', 'true');
    expect(nameField(dialog)).toHaveFocus();
    expect(api.count(RENAME)).toBe(0);
  });

  it('refuses a tab inside the name before any request, the same check as the create form (REQ-R023)', async () => {
    const { api, user } = setup();
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await replaceName(user, dialog, 'Reading\tclub');
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByText(NAME_CHARS)).toBeInTheDocument();
    expect(api.count(RENAME)).toBe(0);
  });

  it('refuses a name longer than 50 characters before any request, and says how many it has (REQ-R020)', async () => {
    const { api, user } = setup();
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await replaceName(user, dialog, 'a'.repeat(51));
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByText('Use 50 characters or fewer. This name has 51.')).toBeInTheDocument();
    expect(api.count(RENAME)).toBe(0);
  });

  it('clears the server refusal of the name as soon as the name is typed again', async () => {
    const { user } = setup({ rename: errorReply(400, 'validation_failed') });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();
    await replaceName(user, dialog, 'Reading club');
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));
    expect(await within(dialog).findByText(NAME_REFUSED)).toBeInTheDocument();

    await user.type(nameField(dialog), '!');

    expect(within(dialog).queryByText(NAME_REFUSED)).not.toBeInTheDocument();
    expect(nameField(dialog)).not.toHaveAttribute('aria-invalid');
  });

  it('shows the room not available page when the room is gone during the rename (404)', async () => {
    const { user } = setup({ room: [roomReply(ROOM_CREATOR), errorReply(404, 'not_found')], rename: errorReply(404, 'not_found') });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();
    await replaceName(user, dialog, 'Reading club');

    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await heading('This room is not available.')).toBeInTheDocument();
  });

  it('saves the normalised name, closes the dialog, shows the notice and the new name (REQ-R029, REQ-R059)', async () => {
    const { api, user } = setup({ room: [roomReply(ROOM_CREATOR), roomReply(RENAMED_ROOM)] });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await replaceName(user, dialog, '  Reading   club  ');
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await heading('Reading club')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByText('Room renamed.')).toBeInTheDocument();
    expect(api.bodies(RENAME)).toEqual([{ name: 'Reading club' }]);
  });

  it('keeps the dialog open with the typed name when the server refuses the name (400)', async () => {
    const { user } = setup({ rename: errorReply(400, 'validation_failed') });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await replaceName(user, dialog, 'Reading club');
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByText(NAME_REFUSED)).toBeInTheDocument();
    expect(nameField(dialog)).toHaveValue('Reading club');
    expect(nameField(dialog)).toHaveAttribute('aria-invalid', 'true');
  });

  it('shows the not-saved text inside the dialog on a server error, and keeps the typed name', async () => {
    const { user } = setup({ rename: serverError });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();

    await replaceName(user, dialog, 'Reading club');
    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(screen.getByRole('dialog', { name: 'Rename room' })).toBeInTheDocument();
    expect(nameField(dialog)).toHaveValue('Reading club');
  });

  it('says Saving... with the actions disabled while the name is being saved', async () => {
    const held = heldReply(roomReply(RENAMED));
    const { user } = setup({ rename: held.handler, room: [roomReply(ROOM_CREATOR), roomReply(RENAMED_ROOM)] });
    await user.click(await settingsButton('Rename room'));
    const dialog = await renameDialog();
    await replaceName(user, dialog, 'Reading club');

    await user.click(within(dialog).getByRole('button', { name: 'Save name' }));

    expect(await within(dialog).findByRole('button', { name: 'Saving...' })).toBeDisabled();
    expect(within(dialog).getByRole('button', { name: 'Cancel' })).toBeDisabled();
    held.release();
    expect(await heading('Reading club')).toBeInTheDocument();
  });
});

describe('deleting the room (C3, REQ-R030, REQ-R051, REQ-R059)', () => {
  it('asks before deleting, and Cancel sends nothing (REQ-R060)', async () => {
    const { api, user } = setup();
    await user.click(await settingsButton('Delete room'));

    const dialog = await screen.findByRole('dialog', { name: 'Delete "Book club"?' });
    expect(within(dialog).getByText(/Every member loses access to this room, and its invitation link stops working\./)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(DELETE)).toBe(0);
  });

  it('deletes after confirmation, opens the rooms list, and the room is then not available (REQ-R051)', async () => {
    const { api, user } = setup({ room: [roomReply(ROOM_CREATOR), errorReply(404, 'not_found')] });
    await user.click(await settingsButton('Delete room'));
    const dialog = await screen.findByRole('dialog', { name: 'Delete "Book club"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Delete room' }));

    expect(await heading('Your rooms')).toBeInTheDocument();
    expect(api.count(DELETE)).toBe(1);

    await user.click(screen.getByRole('link', { name: 'go /rooms/3' }));
    expect(await heading('This room is not available.')).toBeInTheDocument();
  });

  it('shows the room not available page when the room is already gone at the delete (404)', async () => {
    const { user } = setup({ room: [roomReply(ROOM_CREATOR), errorReply(404, 'not_found')], delete: errorReply(404, 'not_found') });
    await user.click(await settingsButton('Delete room'));
    const dialog = await screen.findByRole('dialog', { name: 'Delete "Book club"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Delete room' }));

    expect(await heading('This room is not available.')).toBeInTheDocument();
  });

  it('shows the creator-only text inside the dialog when the server refuses with not_creator', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [DELETE]: errorReply(403, 'not_creator'),
    });
    const user = userEvent.setup();
    renderApp('/rooms/3');
    await user.click(await settingsButton('Delete room'));
    const dialog = await screen.findByRole('dialog', { name: 'Delete "Book club"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Delete room' }));

    expect(await within(dialog).findByText(NOT_CREATOR)).toBeInTheDocument();
    expect(api.count(DELETE)).toBe(1);
    expect(screen.getByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
  });

  it('keeps the room page and the dialog on a server error; nothing is deleted (REQ-R056)', async () => {
    const api = stubApi({
      [ME]: userReply(USER),
      [roomRoute(3)]: roomReply(ROOM_CREATOR),
      [DELETE]: serverError,
    });
    const user = userEvent.setup();
    renderApp('/rooms/3');
    await user.click(await settingsButton('Delete room'));
    const dialog = await screen.findByRole('dialog', { name: 'Delete "Book club"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Delete room' }));

    expect(await within(dialog).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(api.count(DELETE)).toBe(1);
  });
});
