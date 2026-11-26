import { screen, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  ADMIN,
  ADMIN_ROW,
  ANNA_DETAIL,
  ANNA_ROW,
  LOGIN,
  LOGOUT,
  ME,
  REGISTER,
  RESET_CHECK,
  RESET_COMPLETE,
  USER,
  USERS,
  detailReply,
  linkReply,
  noContent,
  noSession,
  startResetRoute,
  stubApi,
  userReply,
  userRoute,
  usersReply,
} from '../test/api';
import { returnToWindow } from '../test/browser';
import { renderApp } from '../test/renderApp';

/** Whole journeys through the route table, using only what is on screen. */

const ENDED = 'Your session has ended. Log in again.';
const CHANGED = 'Your password has been changed. Log in with your new password.';
const LINK = 'https://localhost:3443/reset#Q4mZ8vL2kR9sT1wA';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const button = (name: string) => screen.getByRole('button', { name });
const nav = () => within(screen.getByRole('navigation', { name: 'Main' }));

async function logIn(user: UserEvent, login: string, password: string) {
  await user.type(screen.getByLabelText('Login'), login);
  await user.type(screen.getByLabelText('Password'), password);
  await user.click(button('Log in'));
}

describe('route-level flows', () => {
  it('register, then the welcome page with the logout button in the header (AC-002)', async () => {
    const api = stubApi({ [REGISTER]: userReply(USER, 201), [ME]: userReply(USER) });
    renderApp('/login');
    const user = userEvent.setup();

    await user.click(screen.getByRole('link', { name: 'Create an account' }));
    await user.type(screen.getByLabelText('Login'), 'anna.k');
    await user.type(screen.getByLabelText('Password'), 'secret123');
    await user.type(screen.getByLabelText('Name'), 'Anna');
    await user.type(screen.getByLabelText('Surname'), 'Kovacs');
    await user.click(button('Create account'));

    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
    expect(nav().getByRole('button', { name: 'Log out' })).toBeEnabled();
    expect(nav().queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    expect(api.count(REGISTER)).toBe(1);
  });

  it('admin: log in, "Admin", the list, a user, back to the list, then log out', async () => {
    stubApi({
      [LOGIN]: userReply(ADMIN),
      [ME]: userReply(ADMIN),
      [USERS]: usersReply(ADMIN_ROW, ANNA_ROW),
      [userRoute(7)]: detailReply(ANNA_DETAIL),
      [LOGOUT]: noContent,
    });
    renderApp('/login');
    const user = userEvent.setup();

    await logIn(user, 'peter.h', 'secret123');
    expect(await heading('Welcome, Peter Hall')).toBeInTheDocument();
    await user.click(nav().getByRole('link', { name: 'Admin' }));
    expect(await heading('Users')).toBeInTheDocument();
    await user.click(await screen.findByRole('link', { name: 'anna.k' }));
    expect(await heading('Anna Kovacs')).toBeInTheDocument();
    await user.click(screen.getByRole('link', { name: 'Back to users' }));
    expect(await heading('Users')).toBeInTheDocument();
    await user.click(nav().getByRole('button', { name: 'Log out' }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.queryByText(/anna\.k|Peter/)).not.toBeInTheDocument();
  });

  it('log out, then log in with another account: nothing of the first one is left', async () => {
    stubApi({
      [LOGIN]: userReply(USER),
      [ME]: [userReply(ADMIN), userReply(ADMIN), userReply(USER)],
      [USERS]: usersReply(ADMIN_ROW, ANNA_ROW),
      [LOGOUT]: noContent,
    });
    const { client } = renderApp('/welcome');
    const user = userEvent.setup();
    await heading('Welcome, Peter Hall');
    await user.click(nav().getByRole('link', { name: 'Admin' }));
    await heading('Users');
    await user.click(nav().getByRole('button', { name: 'Log out' }));
    await heading('Log in');

    await logIn(user, 'anna.k', 'secret123');

    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
    expect(nav().queryByRole('link', { name: 'Admin' })).not.toBeInTheDocument();
    expect(client.getQueryData(['admin', 'users'])).toBeUndefined();
  });

  it('a session that ends while the page is open leads to the login screen with the notice (AC-059)', async () => {
    stubApi({ [ME]: [userReply(USER), noSession] });
    renderApp('/welcome');
    await heading('Welcome, Anna Kovacs');

    await returnToWindow();

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });

  it('a session that ends is also noticed on the next action, and the next login works', async () => {
    stubApi({
      [ME]: userReply(ADMIN),
      [userRoute(7)]: detailReply(ANNA_DETAIL),
      [startResetRoute(7)]: noSession,
      [LOGIN]: userReply(ADMIN),
    });
    renderApp('/admin/users/7');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Start password reset' }));
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);

    await logIn(user, 'peter.h', 'secret123');
    expect(await heading('Welcome, Peter Hall')).toBeInTheDocument();
  });

  it('the header is the way off the reset link screen, and the link is then gone', async () => {
    stubApi({
      [ME]: userReply(ADMIN),
      [userRoute(7)]: detailReply(ANNA_DETAIL),
      [startResetRoute(7)]: linkReply(LINK),
      [USERS]: usersReply(ADMIN_ROW, ANNA_ROW),
    });
    renderApp('/admin/users/7');
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: 'Start password reset' }));
    await heading('Reset link ready');

    await user.click(nav().getByRole('link', { name: 'Admin' }));

    expect(await heading('Users')).toBeInTheDocument();
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
    await user.click(await screen.findByRole('link', { name: 'anna.k' }));
    expect(await heading('Anna Kovacs')).toBeInTheDocument();
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
  });

  it('reset link, identity, new password, login screen with its notice, then log in (AC-015)', async () => {
    const api = stubApi({
      [RESET_CHECK]: noContent,
      [RESET_COMPLETE]: noContent,
      [LOGIN]: userReply(USER),
      [ME]: userReply(USER),
    });
    renderApp('/reset#one-time-token');
    const user = userEvent.setup();

    await user.type(screen.getByLabelText('Login'), 'anna.k');
    await user.type(screen.getByLabelText('Name'), 'Anna');
    await user.type(screen.getByLabelText('Surname'), 'Kovacs');
    await user.click(button('Continue'));
    await heading('Choose a new password');
    await user.type(screen.getByLabelText('New password'), 'newsecret1');
    await user.click(button('Save new password'));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(CHANGED);
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();

    await logIn(user, 'anna.k', 'newsecret1');

    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
    expect(api.bodies(LOGIN)).toEqual([{ login: 'anna.k', password: 'newsecret1' }]);
  });
});
