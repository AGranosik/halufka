import { screen, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  BOOK_CLUB,
  INVITATION,
  INVITATION_URL,
  ME,
  NEW_INVITATION,
  NEW_INVITATION_URL,
  ROOM_CREATOR,
  ROOM_CREATOR_NO_LINK,
  ROOMS,
  USER,
  createInvitationRoute,
  errorReply,
  noContent,
  revokeInvitationRoute,
  roomReply,
  roomRoute,
  roomsReply,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/** F10: the creator creates, replaces and turns off the invitation link (R8, R9; REQ-R013 to REQ-R015, REQ-R055). */

const CREATE = createInvitationRoute(3);
const REVOKE = revokeInvitationRoute(3);
const NO_LINK = 'No invitation link. Create one.';
const ACTIVE = /^Active\. Expires on 7 December 2026/;
const NOT_SAVED = 'The change was not saved. Nothing changed. Try again.';
const NOT_CREATOR = 'Only the creator of this room can do this.';
const LINK_DIALOG = 'Invitation link created';

type Options = { room?: Handler | Handler[]; create?: Handler | Handler[]; revoke?: Handler | Handler[] };

function setup(options: Options = {}) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: options.room ?? roomReply(ROOM_CREATOR_NO_LINK),
    [CREATE]: options.create ?? roomReply(INVITATION, 201),
    [REVOKE]: options.revoke ?? noContent,
    [ROOMS]: roomsReply(BOOK_CLUB),
  });
  renderApp('/rooms/3', ['/rooms']);
  return { api, user: userEvent.setup() };
}

const button = (name: string) => screen.findByRole('button', { name });
const dialog = (name: string) => screen.findByRole('dialog', { name });
const linkBox = (container: HTMLElement) => within(container).getByRole('textbox', { name: 'Invitation link' });

/** The page never shows the link itself: neither its address nor its token (REQ-R055). */
const pageShowsNoLink = () => expect(document.body.textContent).not.toMatch(/localhost|Qm4xP7|Zr8kT2/);

describe('invitation link section for the creator (RM-03, REQ-R013, REQ-R055)', () => {
  it('with no active link, shows the no-link text and Create invitation link, and no Turn off link', async () => {
    setup();

    expect(await screen.findByText(NO_LINK)).toBeInTheDocument();
    const create = screen.getByRole('button', { name: 'Create invitation link' });
    expect(create).toBeEnabled();
    expect(create).toHaveClass('btn--secondary');
    expect(create).not.toHaveClass('btn--primary');
    expect(screen.queryByRole('button', { name: 'Turn off link' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Create new link' })).not.toBeInTheDocument();
  });

  it('with an active link, shows its expiry, Create new link and Turn off link, and never the link', async () => {
    setup({ room: roomReply(ROOM_CREATOR) });

    expect(await screen.findByText(ACTIVE)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Create new link' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Turn off link' })).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Create invitation link' })).not.toBeInTheDocument();
    pageShowsNoLink();
  });
});

describe('creating the first link (R8, REQ-R014, REQ-R055, REQ-R059)', () => {
  it('creates the link and shows it in the link dialog; the page then shows only the expiry', async () => {
    const { api, user } = setup({ room: [roomReply(ROOM_CREATOR_NO_LINK), roomReply(ROOM_CREATOR)] });
    await user.click(await button('Create invitation link'));

    const linkDialog = await dialog(LINK_DIALOG);
    expect(linkBox(linkDialog)).toHaveValue(INVITATION_URL);
    expect(api.count(CREATE)).toBe(1);

    await user.click(within(linkDialog).getByRole('button', { name: 'Close' }));

    expect(await screen.findByText(ACTIVE)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Invitation link' })).not.toBeInTheDocument();
    pageShowsNoLink();
  });

  it('shows the not-saved alert on the page when the link cannot be created, and Try again creates it', async () => {
    const { api, user } = setup({ create: [serverError, roomReply(INVITATION, 201)] });
    await user.click(await button('Create invitation link'));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(NOT_SAVED);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await dialog(LINK_DIALOG)).toBeInTheDocument();
    expect(api.count(CREATE)).toBe(2);
  });

  it('shows the creator-only text when the server refuses the link with not_creator (AC-R003)', async () => {
    setup({ create: errorReply(403, 'not_creator') });
    const user = userEvent.setup();
    await user.click(await button('Create invitation link'));

    expect(await screen.findByRole('alert')).toHaveTextContent(NOT_CREATOR);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

/** Opens the page of a room with an active link, and the confirmation of a new link. */
async function openNewLinkConfirmation(user: UserEvent) {
  await user.click(await button('Create new link'));
  return dialog('Create a new invitation link?');
}

describe('a room that is gone while the link is changed (REQ-R048)', () => {
  it('shows the room not available page when the room is gone at the creation (404)', async () => {
    setup({ room: [roomReply(ROOM_CREATOR_NO_LINK), errorReply(404, 'not_found')], create: errorReply(404, 'not_found') });
    const user = userEvent.setup();
    await user.click(await button('Create invitation link'));

    expect(await screen.findByRole('heading', { level: 1, name: 'This room is not available.' })).toBeInTheDocument();
  });

  it('shows the room not available page when the room is gone at the turn off (404)', async () => {
    const { user } = setup({
      room: [roomReply(ROOM_CREATOR), errorReply(404, 'not_found')],
      revoke: errorReply(404, 'not_found'),
    });
    await user.click(await button('Turn off link'));
    const confirmation = await dialog('Turn off this invitation link?');

    await user.click(within(confirmation).getByRole('button', { name: 'Turn off link' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'This room is not available.' })).toBeInTheDocument();
  });
});

describe('creating a new link while one is active (C5, REQ-R015, REQ-R060)', () => {
  it('asks first, and says the current link will stop working; Cancel sends nothing', async () => {
    const { api, user } = setup({ room: roomReply(ROOM_CREATOR) });
    const confirmation = await openNewLinkConfirmation(user);

    expect(within(confirmation).getByText('The current link will stop working. Share the new link instead.')).toBeInTheDocument();
    await user.click(within(confirmation).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(CREATE)).toBe(0);
  });

  it('after confirmation, shows the new link in the link dialog (the old link is replaced, REQ-R015)', async () => {
    const { api, user } = setup({
      room: roomReply(ROOM_CREATOR),
      create: roomReply(NEW_INVITATION, 201),
    });
    const confirmation = await openNewLinkConfirmation(user);

    await user.click(within(confirmation).getByRole('button', { name: 'Create new link' }));

    expect(linkBox(await dialog(LINK_DIALOG))).toHaveValue(NEW_INVITATION_URL);
    expect(linkBox(screen.getByRole('dialog'))).not.toHaveValue(INVITATION_URL);
    expect(api.count(CREATE)).toBe(1);
  });

  it('keeps the old link and shows the not-saved text in the confirmation when the new link fails', async () => {
    const { user } = setup({ room: roomReply(ROOM_CREATOR), create: serverError });
    const confirmation = await openNewLinkConfirmation(user);

    await user.click(within(confirmation).getByRole('button', { name: 'Create new link' }));

    expect(await within(confirmation).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(screen.queryByRole('textbox', { name: 'Invitation link' })).not.toBeInTheDocument();
    expect(screen.getByText(ACTIVE)).toBeInTheDocument();
  });
});

describe('turning off the link (R9, REQ-R013, REQ-R058, REQ-R059, REQ-R060)', () => {
  it('asks first, and Cancel sends nothing', async () => {
    const { api, user } = setup({ room: roomReply(ROOM_CREATOR) });
    await user.click(await button('Turn off link'));

    const confirmation = await dialog('Turn off this invitation link?');
    expect(
      within(confirmation).getByText('The link stops working at once. Anyone who opens it will see that the link is not valid.'),
    ).toBeInTheDocument();
    await user.click(within(confirmation).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(REVOKE)).toBe(0);
  });

  it('turns the link off after confirmation: the page shows no link and says so in a notice', async () => {
    const { api, user } = setup({ room: [roomReply(ROOM_CREATOR), roomReply(ROOM_CREATOR_NO_LINK)] });
    await user.click(await button('Turn off link'));
    const confirmation = await dialog('Turn off this invitation link?');

    await user.click(within(confirmation).getByRole('button', { name: 'Turn off link' }));

    expect(await screen.findByText('The invitation link is turned off.')).toBeInTheDocument();
    expect(screen.getByText(NO_LINK)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(REVOKE)).toBe(1);
  });

  it('keeps the link active and shows the not-saved text in the confirmation when turning off fails', async () => {
    const { user } = setup({ room: roomReply(ROOM_CREATOR), revoke: serverError });
    await user.click(await button('Turn off link'));
    const confirmation = await dialog('Turn off this invitation link?');

    await user.click(within(confirmation).getByRole('button', { name: 'Turn off link' }));

    expect(await within(confirmation).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(screen.getByText(ACTIVE)).toBeInTheDocument();
  });
});
