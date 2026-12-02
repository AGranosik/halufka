import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  ME,
  ROOM_CREATOR,
  ROOM_MEMBER,
  ROOMS,
  USER,
  errorReply,
  leaveRoute,
  noContent,
  offline,
  removeMemberRoute,
  roomReply,
  roomRoute,
  roomsReply,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

/** F9: the creator removes a member; a member leaves (RM-03, RM-04, C1, C2; REQ-R027, REQ-R031, REQ-R052, REQ-R072). */

const ANNA = { userId: 7, login: 'anna.k', name: 'Anna', surname: 'Kovacs', role: 'creator' };
const LENA = { userId: 9, login: 'lena.b', name: 'Lena', surname: 'Brandt', role: 'member' };
const MIRA = { userId: 11, login: 'mira.p', name: 'Mira', surname: 'Patel', role: 'member' };
const AFTER_REMOVAL = { ...ROOM_CREATOR, members: [ANNA] };
const REMOVE_LENA = removeMemberRoute(3, 9);
const LEAVE = leaveRoute(12);
const NOT_SAVED = 'The change was not saved. Nothing changed. Try again.';
const CANNOT_REMOVE = 'The creator cannot be removed from the room.';
const CREATOR_CANNOT_LEAVE = 'The creator cannot leave a room. Delete the room instead.';
const GONE = 'This person is no longer in the room.';

type Options = { room?: Handler | Handler[]; remove?: Handler | Handler[]; leave?: Handler | Handler[] };

function creatorPage(options: Options = {}) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(3)]: options.room ?? roomReply(ROOM_CREATOR),
    [REMOVE_LENA]: options.remove ?? noContent,
  });
  renderApp('/rooms/3');
  return { api, user: userEvent.setup() };
}

function memberPage(options: Options = {}) {
  const api = stubApi({
    [ME]: userReply(USER),
    [roomRoute(12)]: options.room ?? roomReply(ROOM_MEMBER),
    [LEAVE]: options.leave ?? noContent,
    [ROOMS]: roomsReply(),
  });
  renderApp('/rooms/12');
  return { api, user: userEvent.setup() };
}

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const memberRows = async () => within(await screen.findByRole('list', { name: 'Members' })).getAllByRole('listitem');
const removeLena = () => screen.findByRole('button', { name: 'Remove Lena Brandt' });
const leaveButton = () => screen.findByRole('button', { name: 'Leave room' });

describe('removing a member (creator, RM-03, C2)', () => {
  it('offers Remove on each member row but never on the creator row (REQ-R031, REQ-R072)', async () => {
    creatorPage();

    const rows = await memberRows();
    expect(within(rows[0] as HTMLElement).queryByRole('button')).not.toBeInTheDocument();
    expect(within(rows[1] as HTMLElement).getByRole('button', { name: 'Remove Lena Brandt' })).toBeEnabled();
  });

  it('shows no Remove action to a member who is not the creator', async () => {
    memberPage();

    await heading('Weekend hiking');
    expect(screen.queryByRole('button', { name: /^Remove/ })).not.toBeInTheDocument();
  });

  it('asks before removing, and Cancel sends nothing (REQ-R060)', async () => {
    const { api, user } = creatorPage();
    await user.click(await removeLena());

    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });
    expect(
      within(dialog).getByText(
        'Lena Brandt loses access at once. To join again, they need a link created after this removal.',
      ),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(REMOVE_LENA)).toBe(0);
  });

  it('removes the member after confirmation: the list drops the row and the notice names the member (REQ-R052, REQ-R059)', async () => {
    const { api, user } = creatorPage({ room: [roomReply(ROOM_CREATOR), roomReply(AFTER_REMOVAL)] });
    await user.click(await removeLena());
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });

    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    expect(await screen.findByText('Lena Brandt was removed from the room.')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(await memberRows()).toHaveLength(1);
    expect(api.count(REMOVE_LENA)).toBe(1);
    expect(api.count(roomRoute(3))).toBe(2);
  });

  it('keeps the order the API sends after a removal, with no re-sort of the members (REQ-R010)', async () => {
    const before = { ...ROOM_CREATOR, members: [ANNA, LENA, MIRA] };
    const after = { ...ROOM_CREATOR, members: [ANNA, MIRA] };
    const { user } = creatorPage({ room: [roomReply(before), roomReply(after)] });
    await user.click(await removeLena());
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });

    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    await screen.findByText('Lena Brandt was removed from the room.');
    const rows = await memberRows();
    expect(rows.map((row) => within(row).getByText(/^(anna|mira)\.[kp]$/).textContent)).toEqual(['anna.k', 'mira.p']);
  });

  it('reads the room again and says the person is gone when the target is no longer a member (REQ-R072)', async () => {
    const { api, user } = creatorPage({ remove: errorReply(404, 'not_found') });
    await user.click(await removeLena());
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });

    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    expect(await screen.findByText(GONE)).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    await waitFor(() => expect(api.count(roomRoute(3))).toBe(2));
  });

  it('shows the server refusal of the creator as a failure alert in the dialog (REQ-R072, 409)', async () => {
    const { user } = creatorPage({ remove: errorReply(409, 'cannot_remove_creator') });
    await user.click(await removeLena());
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });

    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    expect(await within(dialog).findByText(CANNOT_REMOVE)).toBeInTheDocument();
    expect(screen.queryByText(GONE)).not.toBeInTheDocument();
    expect(await memberRows()).toHaveLength(2);
  });

  it('keeps the member and the dialog when the removal fails on the network (REQ-R056)', async () => {
    const { user } = creatorPage({ remove: offline });
    await user.click(await removeLena());
    const dialog = await screen.findByRole('dialog', { name: 'Remove Lena Brandt from the room?' });

    await user.click(within(dialog).getByRole('button', { name: 'Remove member' }));

    expect(await within(dialog).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(await memberRows()).toHaveLength(2);
  });
});

describe('leaving a room (member, C1, REQ-R027, REQ-R028, REQ-R073)', () => {
  it('shows the Membership section with Leave room to a member (REQ-R027)', async () => {
    memberPage();

    expect(await screen.findByRole('heading', { level: 2, name: 'Membership' })).toBeInTheDocument();
    expect(await leaveButton()).toBeEnabled();
  });

  it('shows no leave action to the creator (REQ-R073)', async () => {
    creatorPage();

    expect(await screen.findByRole('heading', { level: 1, name: 'Book club' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Leave room' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Membership' })).not.toBeInTheDocument();
  });

  it('asks before leaving, and Cancel sends nothing (REQ-R060)', async () => {
    const { api, user } = memberPage();
    await user.click(await leaveButton());

    const dialog = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });
    expect(
      within(dialog).getByText('You will lose access to this room. The creator can invite you again with a new link.'),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(LEAVE)).toBe(0);
  });

  it('leaves after confirmation and opens the rooms list, without the room (AC-R012)', async () => {
    const { api, user } = memberPage();
    await user.click(await leaveButton());
    const dialog = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Leave room' }));

    expect(await heading('Your rooms')).toBeInTheDocument();
    expect(await screen.findByText('You are not in any room yet.', { exact: false })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Weekend hiking' })).not.toBeInTheDocument();
    expect(api.count(LEAVE)).toBe(1);
  });

  it('shows the creator refusal as the generic text inside the dialog, and stays on the room (REQ-R028)', async () => {
    const { user } = memberPage({ leave: errorReply(409, 'creator_cannot_leave') });
    await user.click(await leaveButton());
    const dialog = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Leave room' }));

    expect(await within(dialog).findByText(CREATOR_CANNOT_LEAVE)).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1, name: 'Weekend hiking' })).toBeInTheDocument();
  });

  it('shows the room not available page when the membership has already ended (F9 step 3)', async () => {
    const { user } = memberPage({
      room: [roomReply(ROOM_MEMBER), errorReply(404, 'not_found')],
      leave: errorReply(404, 'not_found'),
    });
    await user.click(await leaveButton());
    const dialog = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Leave room' }));

    expect(await heading('This room is not available.')).toBeInTheDocument();
  });

  it('keeps the membership and shows the not-saved text on a server error (REQ-R056)', async () => {
    const { api, user } = memberPage({ leave: serverError });
    await user.click(await leaveButton());
    const dialog = await screen.findByRole('dialog', { name: 'Leave "Weekend hiking"?' });

    await user.click(within(dialog).getByRole('button', { name: 'Leave room' }));

    expect(await within(dialog).findByText(NOT_SAVED)).toBeInTheDocument();
    expect(api.count(LEAVE)).toBe(1);
    expect(screen.getByRole('heading', { level: 1, name: 'Weekend hiking' })).toBeInTheDocument();
  });
});
