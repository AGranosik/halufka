import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from '../App';
import { CHECK, JOIN, LOGIN, ME, REGISTER, USER, noSession, stubApi, userReply } from '../test/api';

/**
 * The join address "/#" has a "#" and nothing after it. The browser reports its hash as empty, so
 * the route must read the address bar too. The visitor still logs in first, and then sees the
 * "link not valid" page, with no check sent (REQ-R032 part (a), REQ-R008). It is not sent to the
 * welcome page or to the root path.
 */

const INVALID = 'This link is not valid.';
const TOKEN = 'a'.repeat(43);

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });

function openAddress(address: string): void {
  window.history.replaceState({}, '', address);
}

async function logIn(user: ReturnType<typeof userEvent.setup>): Promise<void> {
  await user.type(screen.getByLabelText('Login'), 'anna.k');
  await user.type(screen.getByLabelText('Password'), 'secret123');
  await user.click(screen.getByRole('button', { name: 'Log in' }));
}

afterEach(() => {
  window.history.replaceState({}, '', '/');
});

describe('the join address "/#" with nothing after the "#" (REQ-R032)', () => {
  it('sends a visitor to the login screen first, and sends no check (REQ-R008)', async () => {
    const api = stubApi({ [ME]: noSession });
    openAddress('/#');
    render(<App />);

    expect(await heading('Log in')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/login');
    expect(screen.queryByText(INVALID)).not.toBeInTheDocument();
    expect(api.count(CHECK)).toBe(0);
  });

  it('shows the link not valid page after login, not the welcome page and not the root path', async () => {
    const api = stubApi({ [ME]: [noSession, userReply(USER)], [LOGIN]: userReply(USER) });
    openAddress('/#');
    render(<App />);
    const user = userEvent.setup();
    await heading('Log in');

    await logIn(user);

    expect(await heading(INVALID)).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: /^Welcome/ })).not.toBeInTheDocument();
    expect(window.location.pathname).toBe('/');
    expect(api.count(LOGIN)).toBe(1);
    expect(api.count(CHECK)).toBe(0);
    expect(api.count(JOIN)).toBe(0);
  });

  it('keeps the bare link through registration, and then shows the same page', async () => {
    const api = stubApi({ [ME]: [noSession, userReply(USER)], [REGISTER]: userReply(USER, 201) });
    openAddress('/#');
    render(<App />);
    const user = userEvent.setup();
    await heading('Log in');

    await user.click(screen.getByRole('link', { name: 'Create an account' }));
    expect(await heading('Create an account')).toBeInTheDocument();
    await user.type(screen.getByLabelText('Login'), 'anna.k');
    await user.type(screen.getByLabelText('Password'), 'secret123');
    await user.type(screen.getByLabelText('Name'), 'Anna');
    await user.type(screen.getByLabelText('Surname'), 'Kovacs');
    await user.click(screen.getByRole('button', { name: 'Create account' }));

    expect(await heading(INVALID)).toBeInTheDocument();
    expect(window.location.pathname).toBe('/');
    expect(api.count(CHECK)).toBe(0);
  });

  it('shows the link not valid page at once to a user who is already signed in', async () => {
    const api = stubApi({ [ME]: userReply(USER) });
    openAddress('/#');
    render(<App />);

    expect(await heading(INVALID)).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Log in' })).not.toBeInTheDocument();
    expect(api.count(CHECK)).toBe(0);
  });

  it('gives the link not valid page the page title "link not valid"', async () => {
    stubApi({ [ME]: userReply(USER) });
    openAddress('/#');
    render(<App />);

    await heading(INVALID);
    await waitFor(() => expect(document.title).toBe('link not valid'));
  });
});

describe('the login screen of an invitation link (RM-13, REQ-R008)', () => {
  it('shows the context line for a visitor who opened a link with a token, and no room name', async () => {
    stubApi({ [ME]: noSession });
    openAddress(`/#${TOKEN}`);
    render(<App />);

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByText('Log in to open this invitation.')).toBeInTheDocument();
  });

  it('shows the context line for the bare link too, since it came from an invitation', async () => {
    stubApi({ [ME]: noSession });
    openAddress('/#');
    render(<App />);

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByText('Log in to open this invitation.')).toBeInTheDocument();
  });

  it('shows no context line for a normal visit to the login screen', async () => {
    stubApi({ [ME]: noSession });
    openAddress('/login');
    render(<App />);

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByText('Log in to open this invitation.')).not.toBeInTheDocument();
  });
});
