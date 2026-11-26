import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { ADMIN, ANNA_DETAIL, ME, USERS, detailReply, stubApi, userReply, userRoute, usersReply } from '../test/api';
import { renderApp } from '../test/renderApp';

describe('AppRoutes', () => {
  beforeEach(() => {
    stubApi({ [ME]: userReply(ADMIN), [USERS]: usersReply(), [userRoute(42)]: detailReply(ANNA_DETAIL) });
  });

  it.each([
    ['/login', 'Log in'],
    ['/register', 'Create an account'],
    ['/welcome', 'Welcome, Peter Hall'],
    ['/reset#token', 'Confirm your identity'],
    ['/admin', 'Users'],
    ['/admin/users/42', 'Anna Kovacs'],
  ])('renders the page for %s', async (path, heading) => {
    renderApp(path);
    expect(await screen.findByRole('heading', { level: 1, name: heading })).toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
  });

  it('sends the root path to the login page', () => {
    renderApp('/');
    expect(screen.getByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument();
  });

  it('shows a not-found placeholder for an unknown path', () => {
    renderApp('/no-such-page');
    expect(screen.getByRole('heading', { level: 1, name: 'Page not found' })).toBeInTheDocument();
  });
});
