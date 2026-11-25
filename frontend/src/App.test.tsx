import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from './App';

afterEach(() => {
  window.history.replaceState({}, '', '/');
});

describe('App', () => {
  it('opens a deep link directly, without a server round trip to a fallback', () => {
    window.history.replaceState({}, '', '/admin/users/42');
    render(<App />);
    expect(screen.getByRole('heading', { level: 1, name: 'User' })).toBeInTheDocument();
  });

  it('keeps the reset token in the URL fragment and does not strip it', () => {
    window.history.replaceState({}, '', '/reset#k3Ff9_token');
    render(<App />);
    expect(screen.getByRole('heading', { level: 1, name: 'Reset password' })).toBeInTheDocument();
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
