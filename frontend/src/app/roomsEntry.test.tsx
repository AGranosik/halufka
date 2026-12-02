import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ADMIN, ME, ROOMS, USER, noSession, roomsReply, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';

/** The header's rooms entry (RM-11, REQ-R044). It leads to /rooms for every signed-in user, admin included (REQ-R054). */

const mainNav = () => within(within(screen.getByRole('banner')).getByRole('navigation', { name: 'Main' }));

describe('header rooms entry (RM-11)', () => {
  it('gives a signed-in user a Rooms link to the rooms list', async () => {
    stubApi({ [ME]: userReply(USER) });
    renderApp('/welcome');

    expect(await screen.findByRole('heading', { level: 1, name: 'Welcome, Anna Kovacs' })).toBeInTheDocument();
    expect(mainNav().getByRole('link', { name: 'Rooms' })).toHaveAttribute('href', '/rooms');
  });

  it('gives the admin the Rooms link too (REQ-R054)', async () => {
    stubApi({ [ME]: userReply(ADMIN) });
    renderApp('/welcome');

    expect(await screen.findByRole('heading', { level: 1, name: 'Welcome, Peter Hall' })).toBeInTheDocument();
    expect(mainNav().getByRole('link', { name: 'Rooms' })).toHaveAttribute('href', '/rooms');
  });

  it('hides the Rooms link from a visitor', async () => {
    stubApi({ [ME]: noSession });
    renderApp('/login');

    expect(await screen.findByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Rooms' })).not.toBeInTheDocument();
  });

  it('marks the Rooms link as the current page on the rooms list and below it', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: roomsReply() });
    renderApp('/rooms');

    expect(await screen.findByText('You are not in any room yet.', { exact: false })).toBeInTheDocument();
    expect(mainNav().getByRole('link', { name: 'Rooms' })).toHaveAttribute('aria-current', 'page');
  });
});
