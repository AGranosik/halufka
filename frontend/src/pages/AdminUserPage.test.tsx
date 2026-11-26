import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import {
  ADMIN,
  ADMIN_DETAIL,
  ADMIN_ROW,
  ANNA_DETAIL,
  ANNA_ROW,
  LENA_DETAIL,
  ME,
  USERS,
  cancelResetRoute,
  deleteRoute,
  detailReply,
  errorReply,
  heldReply,
  noContent,
  noSession,
  serverError,
  startResetRoute,
  stubApi,
  userReply,
  userRoute,
  usersReply,
  type Handler,
} from '../test/api';
import { returnToWindow } from '../test/browser';
import { renderApp } from '../test/renderApp';

const LOAD_ERROR = 'This user could not be loaded. Try again.';
const RESET_OPEN = 'Reset open. The link was shown when it was started and is not shown again.';
const OWN_REASON = 'You cannot delete your own account.';
const DELETED_NOTICE = 'This account is deleted. It cannot be changed.';
const DELETE_BODY =
  'Anna Kovacs will not be able to log in, and their sessions end now. The account stays in the list as deleted. This cannot be undone.';
const DELETE_ERROR = 'The user could not be deleted. Nothing was changed. Try again.';
const GENERIC = 'Something went wrong. Check your connection and try again.';
const ENDED = 'Your session has ended. Log in again.';

const OPEN = { ...ANNA_DETAIL, resetOpen: true };
const DELETED = { ...ANNA_DETAIL, status: 'deleted' };
const notFound = errorReply(404, 'not_found');

function setup(routes: Record<string, Handler | Handler[]> = {}, path = '/admin/users/7') {
  const api = stubApi({
    [ME]: userReply(ADMIN),
    [userRoute(7)]: detailReply(ANNA_DETAIL),
    [USERS]: usersReply(ADMIN_ROW, { ...ANNA_ROW, status: 'deleted' }),
    ...routes,
  });
  const view = renderApp(path, ['/admin', '/admin/users/7']);
  return { api, user: userEvent.setup(), ...view };
}

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const anna = () => heading('Anna Kovacs');
const button = (name: string) => screen.getByRole('button', { name });
const queryButton = (name: string) => screen.queryByRole('button', { name });
const fact = (term: string) => screen.getByText(term, { selector: 'dt' }).nextElementSibling;
const dialog = () => screen.getByRole('dialog', { name: 'Delete this user?' });
const inDialog = (name: string) => within(dialog()).getByRole('button', { name });

describe('admin user view, active (S8)', () => {
  it('shows the data and the registration date, no password, and the two actions', async () => {
    setup();
    await anna();
    expect(fact('Login')).toHaveTextContent('anna.k');
    expect(fact('Name')).toHaveTextContent('Anna');
    expect(fact('Surname')).toHaveTextContent('Kovacs');
    expect(fact('Status')).toHaveTextContent('Active');
    expect(fact('Registered')).toHaveTextContent('12 Mar 2026');
    expect(screen.queryByText(/password:|hash/i)).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/password/i)).not.toBeInTheDocument();
    expect(button('Start password reset')).toBeEnabled();
    expect(button('Delete user')).toBeEnabled();
    expect(queryButton('Cancel reset')).not.toBeInTheDocument();
    expect(screen.queryByText('You')).not.toBeInTheDocument();
  });

  it('goes back to the list', async () => {
    const { user } = setup();
    await anna();
    await user.click(screen.getByRole('link', { name: 'Back to users' }));
    expect(await heading('Users')).toBeInTheDocument();
  });

  it('shows "reset open" with its buttons and never a link (AC-057)', async () => {
    setup({ [userRoute(7)]: detailReply(OPEN) });
    await anna();
    expect(screen.getByRole('status')).toHaveTextContent(RESET_OPEN);
    expect(button('Start new reset')).toBeEnabled();
    expect(button('Cancel reset')).toBeEnabled();
    expect(button('Delete user')).toBeEnabled();
    expect(queryButton('Start password reset')).not.toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
  });

  it('cancels the open reset and then loads the user again', async () => {
    const held = heldReply(noContent);
    const { api, user } = setup({
      [userRoute(7)]: [detailReply(OPEN), detailReply(ANNA_DETAIL)],
      [cancelResetRoute(7)]: held.handler,
    });
    await anna();
    await user.click(button('Cancel reset'));
    expect(button('Cancel reset')).toBeDisabled();
    expect(button('Start new reset')).toBeDisabled();

    held.release();

    expect(await screen.findByRole('button', { name: 'Start password reset' })).toBeEnabled();
    expect(screen.queryByText(RESET_OPEN)).not.toBeInTheDocument();
    expect(api.count(cancelResetRoute(7))).toBe(1);
    await vi.waitFor(() => expect(api.count(userRoute(7))).toBe(2));
  });

  it('keeps the reset open and says so when cancelling fails; the button retries', async () => {
    const { user } = setup({
      [userRoute(7)]: [detailReply(OPEN), detailReply(ANNA_DETAIL)],
      [cancelResetRoute(7)]: [serverError, noContent],
    });
    await anna();
    await user.click(button('Cancel reset'));
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    expect(screen.getByText(RESET_OPEN)).toBeInTheDocument();

    await user.click(button('Cancel reset'));

    expect(await screen.findByRole('button', { name: 'Start password reset' })).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('shows nothing but the deleted state when the user was deleted before a cancel (REQ-045)', async () => {
    const { user } = setup({
      [userRoute(7)]: [detailReply(OPEN), detailReply(DELETED)],
      [cancelResetRoute(7)]: noContent,
    });
    await anna();
    await user.click(button('Cancel reset'));
    expect(await screen.findByText(DELETED_NOTICE)).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    // The header's logout is the only button anywhere: the page offers no action.
    expect(screen.getAllByRole('button')).toEqual([screen.getByRole('button', { name: 'Log out' })]);
  });

  it('shows no error, only the new state, when a reset is started for a deleted user (REQ-045)', async () => {
    const { user } = setup({
      [userRoute(7)]: [detailReply(ANNA_DETAIL), detailReply(DELETED)],
      [startResetRoute(7)]: notFound,
    });
    await anna();
    await user.click(button('Start password reset'));

    expect(await screen.findByText(DELETED_NOTICE)).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();
  });

  it('shows the own account with a disabled delete control and the reason (REQ-067)', async () => {
    const { user } = setup({ [userRoute(1)]: detailReply(ADMIN_DETAIL) }, '/admin/users/1');
    expect(await heading('Peter Hall You')).toBeInTheDocument();
    expect(button('Delete user')).toBeDisabled();
    expect(button('Delete user')).toHaveAccessibleDescription(OWN_REASON);
    expect(screen.getByText(OWN_REASON)).toBeVisible();
    expect(button('Start password reset')).toBeEnabled();
    await user.click(button('Delete user'));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('does not refresh by itself, and shows "Deleted" on the next load (AC-060, OQ-83)', async () => {
    const { api, user } = setup({ [userRoute(7)]: [detailReply(ANNA_DETAIL), detailReply(DELETED)] });
    await anna();

    await returnToWindow();
    expect(api.count(userRoute(7))).toBe(1);
    expect(fact('Status')).toHaveTextContent('Active');

    await user.click(screen.getByRole('link', { name: 'go /admin' }));
    await heading('Users');
    await user.click(screen.getByRole('link', { name: 'go /admin/users/7' }));

    expect(await screen.findByText(DELETED_NOTICE)).toBeInTheDocument();
    expect(fact('Status')).toHaveTextContent('Deleted');
  });
});

describe('admin user view, other states', () => {
  it('shows a deleted user read only (S9)', async () => {
    setup({ [userRoute(9)]: detailReply(LENA_DETAIL) }, '/admin/users/9');
    expect(await heading('Lena Brandt')).toBeInTheDocument();
    expect(fact('Status')).toHaveTextContent('Deleted');
    expect(fact('Registered')).toHaveTextContent('21 Feb 2026');
    expect(screen.getByRole('status')).toHaveTextContent(DELETED_NOTICE);
    // The header's logout is the only button anywhere: the page offers no action.
    expect(screen.getAllByRole('button')).toEqual([screen.getByRole('button', { name: 'Log out' })]);
  });

  it('shows a busy placeholder while loading', async () => {
    const held = heldReply(detailReply(ANNA_DETAIL));
    setup({ [userRoute(7)]: held.handler });
    await screen.findByRole('link', { name: 'Back to users' });
    expect(screen.getByRole('main').querySelector('[aria-busy="true"] .skeleton')).not.toBeNull();
    held.release();
    expect(await anna()).toBeInTheDocument();
  });

  it('shows the load error, and Try again loads the user', async () => {
    const { user } = setup({ [userRoute(7)]: [serverError, detailReply(ANNA_DETAIL)] });
    expect(await screen.findByRole('alert')).toHaveTextContent(LOAD_ERROR);
    expect(screen.getByRole('link', { name: 'Back to users' })).toBeInTheDocument();
    await user.click(button('Try again'));
    expect(await anna()).toBeInTheDocument();
  });

  it.each(['/admin/users/abc', '/admin/users/0'])('shows the load error for %s without asking the API', async (path) => {
    const { api } = setup({}, path);
    expect(await screen.findByRole('alert')).toHaveTextContent(LOAD_ERROR);
    expect(screen.getByRole('link', { name: 'Back to users' })).toBeInTheDocument();
    expect(queryButton('Try again')).not.toBeInTheDocument();
    expect(api.count(userRoute(0))).toBe(0);
  });
});

describe('delete dialog (S11)', () => {
  async function openDialog(routes: Record<string, Handler | Handler[]> = {}) {
    const view = setup(routes);
    await anna();
    await view.user.click(button('Delete user'));
    return view;
  }

  it('asks for confirmation, with the focus inside and the page behind it inert', async () => {
    const { api } = await openDialog();
    expect(dialog()).toHaveAttribute('aria-modal', 'true');
    expect(dialog()).toHaveAccessibleDescription(DELETE_BODY);
    expect(inDialog('Cancel')).toHaveFocus();
    expect(screen.getByText('Registered').closest('[inert]')).not.toBeNull();
    expect(dialog().closest('[inert]')).toBeNull();
    expect(api.count(deleteRoute(7))).toBe(0);
  });

  it('keeps the header out of reach while it is open, and gives it back', async () => {
    const { user } = await openDialog();
    const headerControls = () => [
      screen.getByRole('link', { name: 'halufka' }),
      screen.getByRole('link', { name: 'Admin' }),
      screen.getByRole('button', { name: 'Log out' }),
    ];
    for (const control of headerControls()) expect(control.closest('[inert]')).not.toBeNull();

    await user.click(inDialog('Cancel'));

    for (const control of headerControls()) expect(control.closest('[inert]')).toBeNull();
  });

  it('leaves nothing inert behind when a delete leaves the page', async () => {
    const { user } = await openDialog({ [deleteRoute(7)]: noContent });
    await user.click(inDialog('Delete user'));
    expect(await heading('Users')).toBeInTheDocument();
    expect(document.querySelector('[inert]')).toBeNull();
  });

  it('keeps the keyboard inside the dialog', async () => {
    const { user } = await openDialog();
    await user.tab();
    expect(inDialog('Delete user')).toHaveFocus();
    await user.tab();
    expect(inDialog('Cancel')).toHaveFocus();
    await user.tab({ shift: true });
    expect(inDialog('Delete user')).toHaveFocus();
  });

  it.each(['Cancel', 'Escape'])('closes on %s, changes nothing and returns the focus', async (how) => {
    const { api, user } = await openDialog();
    if (how === 'Escape') await user.keyboard('{Escape}');
    else await user.click(inDialog('Cancel'));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(button('Delete user')).toHaveFocus();
    expect(screen.getByText('Registered').closest('[inert]')).toBeNull();
    expect(api.count(deleteRoute(7))).toBe(0);
  });

  it('is busy while deleting, then shows the list with the user as deleted', async () => {
    const held = heldReply(noContent);
    const { api, user } = await openDialog({ [deleteRoute(7)]: held.handler });
    await user.click(inDialog('Delete user'));

    expect(inDialog('Deleting…')).toBeDisabled();
    expect(inDialog('Cancel')).toBeDisabled();
    expect(dialog()).toHaveAttribute('aria-busy', 'true');
    expect(dialog()).toHaveFocus();
    await user.keyboard('{Escape}');
    await user.tab();
    expect(dialog()).toHaveFocus();

    held.release();

    expect(await heading('Users')).toBeInTheDocument();
    const row = (await screen.findByRole('link', { name: 'anna.k' })).closest('li');
    expect(row).toHaveTextContent('Deleted');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.count(deleteRoute(7))).toBe(1);
  });

  it('stays open with the error when the delete fails, and the retry works', async () => {
    const { api, user } = await openDialog({ [deleteRoute(7)]: [serverError, noContent] });
    await user.click(inDialog('Delete user'));

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(DELETE_ERROR);
    expect(dialog()).toHaveAccessibleDescription(DELETE_ERROR);
    expect(inDialog('Cancel')).toHaveFocus();
    expect(fact('Status')).toHaveTextContent('Active');

    await user.click(inDialog('Delete user'));
    expect(await heading('Users')).toBeInTheDocument();
    expect(api.count(deleteRoute(7))).toBe(2);
  });

  it('forgets the error when the dialog is closed and opened again', async () => {
    const { user } = await openDialog({ [deleteRoute(7)]: serverError });
    await user.click(inDialog('Delete user'));
    await within(dialog()).findByRole('alert');
    await user.click(inDialog('Cancel'));
    await user.click(button('Delete user'));
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    expect(dialog()).toHaveAccessibleDescription(DELETE_BODY);
  });

  it('shows nothing for a user that is already gone (REQ-045)', async () => {
    const { user } = await openDialog({ [deleteRoute(7)]: notFound });
    await user.click(inDialog('Delete user'));
    expect(await heading('Users')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('goes to the login page with the notice when the session is gone', async () => {
    const { user } = await openDialog({ [deleteRoute(7)]: noSession });
    await user.click(inDialog('Delete user'));
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });
});
