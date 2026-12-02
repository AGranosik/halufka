import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  ADMIN,
  ADMIN_ROW,
  ANNA_DETAIL,
  ME,
  USER,
  USERS,
  detailReply,
  heldReply,
  noSession,
  stubApi,
  userReply,
  userRoute,
  usersReply,
} from '../test/api';
import { renderApp } from '../test/renderApp';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const banner = () => within(screen.getByRole('banner'));
const mainNav = () => within(banner().getByRole('navigation', { name: 'Main' }));
const adminLink = () => screen.queryByRole('link', { name: 'Admin' });
const logOutButton = () => screen.queryByRole('button', { name: 'Log out' });

function adminRoutes() {
  return stubApi({ [ME]: userReply(ADMIN), [USERS]: usersReply(ADMIN_ROW), [userRoute(7)]: detailReply(ANNA_DETAIL) });
}

describe('header', () => {
  it('gives a user "Log out" and no "Admin" link (AC-039)', async () => {
    stubApi({ [ME]: userReply(USER) });
    renderApp('/welcome');
    await heading('Welcome, Anna Kovacs');
    expect(mainNav().getByRole('button', { name: 'Log out' })).toBeEnabled();
    expect(adminLink()).not.toBeInTheDocument();
  });

  it('gives the admin the "Admin" link and "Log out" (REQ-063)', async () => {
    adminRoutes();
    renderApp('/welcome');
    await heading('Welcome, Peter Hall');
    const link = mainNav().getByRole('link', { name: 'Admin' });
    expect(link).toHaveAttribute('href', '/admin');
    expect(link).not.toHaveAttribute('aria-current');
    expect(mainNav().getByRole('button', { name: 'Log out' })).toBeEnabled();
  });

  it.each([
    ['/admin', 'Users'],
    ['/admin/users/7', 'Anna Kovacs'],
  ])('marks "Admin" as the current section on %s', async (path, title) => {
    adminRoutes();
    renderApp(path);
    await heading(title);
    expect(mainNav().getByRole('link', { name: 'Admin' })).toHaveAttribute('aria-current', 'page');
    expect(mainNav().getByRole('button', { name: 'Log out' })).toBeInTheDocument();
  });

  it('is reached and used with the keyboard', async () => {
    adminRoutes();
    renderApp('/welcome');
    await heading('Welcome, Peter Hall');
    const user = userEvent.setup();
    await user.tab();
    expect(banner().getByRole('link', { name: 'halufka' })).toHaveFocus();
    await user.tab();
    expect(banner().getByRole('link', { name: 'Rooms' })).toHaveFocus();
    await user.tab();
    expect(banner().getByRole('link', { name: 'Admin' })).toHaveFocus();
    await user.tab();
    expect(banner().getByRole('button', { name: 'Log out' })).toHaveFocus();
    await user.tab({ shift: true });
    await user.keyboard('{Enter}');
    expect(await heading('Users')).toBeInTheDocument();
  });

  it.each(['/login', '/register', '/reset#token', '/reset', '/no-such-page'])(
    'has only the brand on the public screen %s',
    (path) => {
      renderApp(path);
      expect(banner().getByRole('link', { name: 'halufka' })).toHaveAttribute('href', '/login');
      expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
      expect(adminLink()).not.toBeInTheDocument();
      expect(logOutButton()).not.toBeInTheDocument();
    },
  );

  it('has only the brand while the session is still being checked', async () => {
    const held = heldReply(userReply(USER));
    stubApi({ [ME]: held.handler });
    renderApp('/welcome');
    expect(banner().getByRole('link', { name: 'halufka' })).toBeInTheDocument();
    expect(logOutButton()).not.toBeInTheDocument();
    held.release();
    await heading('Welcome, Anna Kovacs');
    expect(logOutButton()).toBeInTheDocument();
  });

  it('links the brand to the welcome page for a signed-in user', async () => {
    adminRoutes();
    renderApp('/admin');
    await heading('Users');
    await userEvent.click(banner().getByRole('link', { name: 'halufka' }));
    expect(await heading('Welcome, Peter Hall')).toBeInTheDocument();
  });

  it('shows a non-admin who opens /admin the login screen with no "Admin" link (REQ-019)', async () => {
    stubApi({ [ME]: userReply(USER) });
    renderApp('/admin');
    await heading('Log in');
    expect(adminLink()).not.toBeInTheDocument();
    expect(logOutButton()).not.toBeInTheDocument();
  });

  it('loses "Admin" and "Log out" with the session', async () => {
    stubApi({ [ME]: noSession });
    renderApp('/admin');
    await heading('Log in');
    expect(adminLink()).not.toBeInTheDocument();
    expect(logOutButton()).not.toBeInTheDocument();
  });
});
