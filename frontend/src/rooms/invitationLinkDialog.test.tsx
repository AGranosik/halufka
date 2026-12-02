import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  BOOK_CLUB,
  INVITATION,
  INVITATION_URL,
  ME,
  ROOM_CREATOR,
  ROOM_CREATOR_NO_LINK,
  ROOMS,
  USER,
  createInvitationRoute,
  noContent,
  revokeInvitationRoute,
  roomReply,
  roomRoute,
  roomsReply,
  stubApi,
  userReply,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/** F11: the invitation link dialog (RM-06; REQ-R055). The link is shown once, in this dialog only. */

const EXPIRY = /It expires on 9 December 2026/;
const WARNING =
  'You cannot see this link again after you close this dialog. To get a new link, create one. The current link then stops working.';
const SELECT_NOTE = 'Select the link and copy it.';
const COPIED = 'Link copied.';

type ClipboardWriter = (text: string) => Promise<void>;

/** A clipboard that copies. */
const acceptingCopy = (): ClipboardWriter => vi.fn<ClipboardWriter>().mockResolvedValue(undefined);

/**
 * Installs (or removes, with null) the clipboard the browser offers on a secure address. It is set
 * after userEvent.setup(), which installs its own clipboard stub on navigator.
 */
function setClipboard(writeText: ClipboardWriter | null): void {
  if (writeText === null) {
    Reflect.deleteProperty(navigator, 'clipboard');
    return;
  }
  Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
}

afterEach(() => {
  setClipboard(null);
});

/**
 * The room page of a creator with no link, then the link dialog after the first link is created.
 * The room is read as "no link" first and as "active" after the creation. `clipboard` is the
 * browser's clipboard, or null for a browser with none.
 */
async function openLinkDialog(clipboard: ClipboardWriter | null = acceptingCopy()) {
  const user = userEvent.setup();
  setClipboard(clipboard);
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: [roomReply(ROOM_CREATOR_NO_LINK), roomReply(ROOM_CREATOR)],
    [createInvitationRoute(3)]: roomReply(INVITATION, 201),
    [revokeInvitationRoute(3)]: noContent,
    [ROOMS]: roomsReply(BOOK_CLUB),
  });
  renderApp('/rooms/3', ['/rooms', '/rooms/3']);
  await user.click(await screen.findByRole('button', { name: 'Create invitation link' }));
  const dialog = await screen.findByRole('dialog', { name: 'Invitation link created' });
  return { api, user, dialog };
}

const linkBox = (dialog: HTMLElement) => within(dialog).getByRole('textbox', { name: 'Invitation link' });

describe('invitation link dialog: what it shows (RM-06, REQ-R055)', () => {
  it('shows the title, the expiry in the body, the warning, the link in a read-only box, Copy link and Close', async () => {
    const { dialog } = await openLinkDialog();

    expect(within(dialog).getByText(EXPIRY)).toBeInTheDocument();
    expect(within(dialog).getByText(WARNING)).toBeInTheDocument();
    expect(linkBox(dialog)).toHaveValue(INVITATION_URL);
    expect(linkBox(dialog)).toHaveAttribute('readonly');
    expect(within(dialog).getByRole('button', { name: 'Copy link' })).toBeEnabled();
    expect(within(dialog).getByRole('button', { name: 'Close' })).toBeEnabled();
    expect(within(dialog).queryByText(SELECT_NOTE)).not.toBeInTheDocument();
  });

  it('copies the link and says Link copied., and the link stays in the dialog', async () => {
    const writeText = vi.fn<ClipboardWriter>().mockResolvedValue(undefined);
    const { dialog, user } = await openLinkDialog(writeText);

    await user.click(within(dialog).getByRole('button', { name: 'Copy link' }));

    expect(writeText).toHaveBeenCalledWith(INVITATION_URL);
    expect(await within(dialog).findByText(COPIED)).toBeInTheDocument();
    expect(linkBox(dialog)).toHaveValue(INVITATION_URL);
  });

  it('without a clipboard, shows the note to select the link, and Copy link selects the text', async () => {
    const { dialog, user } = await openLinkDialog(null);
    expect(within(dialog).getByText(SELECT_NOTE)).toBeInTheDocument();
    expect(linkBox(dialog)).toHaveValue(INVITATION_URL);

    await user.click(within(dialog).getByRole('button', { name: 'Copy link' }));

    const box = linkBox(dialog) as HTMLTextAreaElement;
    expect(box.selectionStart).toBe(0);
    expect(box.selectionEnd).toBe(INVITATION_URL.length);
    expect(within(dialog).queryByText(COPIED)).not.toBeInTheDocument();
  });

  it('when the browser refuses the copy, shows the note and selects the link', async () => {
    const { dialog, user } = await openLinkDialog(vi.fn<ClipboardWriter>().mockRejectedValue(new Error('denied')));

    await user.click(within(dialog).getByRole('button', { name: 'Copy link' }));

    expect(await within(dialog).findByText(SELECT_NOTE)).toBeInTheDocument();
    const box = linkBox(dialog) as HTMLTextAreaElement;
    await waitFor(() => expect(box.selectionEnd).toBe(INVITATION_URL.length));
    expect(within(dialog).queryByText(COPIED)).not.toBeInTheDocument();
  });
});

describe('invitation link dialog: how it closes (REQ-R055)', () => {
  it('closes with its Close button, and the link is gone from the screen', async () => {
    const { dialog, user } = await openLinkDialog();

    await user.click(within(dialog).getByRole('button', { name: 'Close' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Invitation link' })).not.toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7/);
  });

  it('closes with the Escape key', async () => {
    const { user } = await openLinkDialog();

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('does nothing when the area outside the dialog is clicked', async () => {
    const { dialog, user } = await openLinkDialog();
    const scrim = dialog.parentElement;
    if (scrim === null) throw new Error('the dialog has no scrim');

    await user.click(scrim);

    expect(screen.getByRole('dialog', { name: 'Invitation link created' })).toBeInTheDocument();
    expect(linkBox(dialog)).toHaveValue(INVITATION_URL);
  });

  it('is not shown again after closing, not on a new visit to the room page (REQ-R055)', async () => {
    const { dialog, user } = await openLinkDialog();
    await user.click(within(dialog).getByRole('button', { name: 'Close' }));

    await user.click(screen.getByRole('link', { name: 'go /rooms' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Your rooms' })).toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'go /rooms/3' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(await screen.findByText(/^Active\. Expires on 7 December 2026/)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7/);
  });

  it('ends when the creator leaves the room page, and the link cannot be shown again (REQ-R055)', async () => {
    const { user } = await openLinkDialog();

    await user.click(screen.getByRole('link', { name: 'go /rooms' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Your rooms' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7/);
  });
});
