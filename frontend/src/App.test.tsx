import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from './App';
import { ADMIN, ANNA_DETAIL, ME, detailReply, stubApi, userReply, userRoute } from './test/api';

afterEach(() => {
  window.history.replaceState({}, '', '/');
});

describe('App', () => {
  it('opens a deep link directly, without a server round trip to a fallback', async () => {
    stubApi({ [ME]: userReply(ADMIN), [userRoute(42)]: detailReply(ANNA_DETAIL) });
    window.history.replaceState({}, '', '/admin/users/42');
    render(<App />);
    expect(await screen.findByRole('heading', { level: 1, name: 'Anna Kovacs' })).toBeInTheDocument();
    expect(window.location.pathname).toBe('/admin/users/42');
  });

  it('keeps the reset token in the URL fragment and does not strip it', () => {
    window.history.replaceState({}, '', '/reset#k3Ff9_token');
    render(<App />);
    expect(screen.getByRole('heading', { level: 1, name: 'Confirm your identity' })).toBeInTheDocument();
    expect(window.location.pathname).toBe('/reset');
    expect(window.location.hash).toBe('#k3Ff9_token');
  });

  it('redirects the root path to the login page', () => {
    window.history.replaceState({}, '', '/');
    render(<App />);
    expect(screen.getByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument();
    expect(window.location.pathname).toBe('/login');
  });
});
