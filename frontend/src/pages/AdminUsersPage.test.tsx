import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  ADMIN,
  ADMIN_ROW,
  ANNA_DETAIL,
  ANNA_ROW,
  LENA_ROW,
  ME,
  USERS,
  detailReply,
  heldReply,
  serverError,
  stubApi,
  userReply,
  userRoute,
  usersReply,
  type Handler,
} from '../test/api';
import { returnToWindow } from '../test/browser';
import { renderApp } from '../test/renderApp';

const LOAD_ERROR = 'Users could not be loaded. Try again.';

function setup(...replies: Handler[]) {
  const api = stubApi({ [ME]: userReply(ADMIN), [USERS]: replies, [userRoute(7)]: detailReply(ANNA_DETAIL) });
  const view = renderApp('/admin', ['/admin']);
  return { api, user: userEvent.setup(), ...view };
}

const list = () => screen.findByRole('list', { name: 'Users' });
const row = (login: string) => {
  const item = screen.getByRole('link', { name: login }).closest('li');
  if (!item) throw new Error(`no row for ${login}`);
  return within(item);
};
const everyone = usersReply(ADMIN_ROW, ANNA_ROW, LENA_ROW);

describe('admin user list (S7)', () => {
  it('shows login, name, surname and status, deleted users included, in the order sent', async () => {
    setup(everyone);
    const items = within(await list()).getAllByRole('listitem');

    expect(screen.getByRole('heading', { level: 1, name: 'Users' })).toBeInTheDocument();
    expect(items).toHaveLength(3);
    expect(items.map((item) => within(item).getByRole('link').textContent)).toEqual(['peter.h', 'anna.k', 'lena.b']);
    expect(row('anna.k').getByText('Anna')).toBeInTheDocument();
    expect(row('anna.k').getByText('Kovacs')).toBeInTheDocument();
    expect(row('anna.k').getByText('Active')).toBeInTheDocument();
    expect(row('lena.b').getByText('Deleted')).toBeInTheDocument();
  });

  it('marks only the own row "You" and offers no action, search, sorting or paging in the list', async () => {
    setup(everyone);
    await list();
    expect(row('peter.h').getByText('You')).toBeInTheDocument();
    expect(screen.getAllByText('You')).toHaveLength(1);
    // The header's logout is the only button anywhere: the page offers no action.
    expect(screen.getAllByRole('button')).toEqual([screen.getByRole('button', { name: 'Log out' })]);
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.queryByRole('searchbox')).not.toBeInTheDocument();
  });

  it('opens the view of a user', async () => {
    const { user } = setup(everyone);
    await list();
    await user.click(screen.getByRole('link', { name: 'anna.k' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Anna Kovacs' })).toBeInTheDocument();
  });

  it('shows placeholder rows while loading', async () => {
    const held = heldReply(everyone);
    setup(held.handler);
    const loading = await screen.findByRole('list', { name: 'Loading users' });
    expect(loading.closest('[aria-busy="true"]')).not.toBeNull();
    expect(screen.getByRole('heading', { level: 1, name: 'Users' })).toBeInTheDocument();
    held.release();
    expect(await list()).toBeInTheDocument();
    expect(screen.queryByRole('list', { name: 'Loading users' })).not.toBeInTheDocument();
  });

  it('shows the load error, and Try again loads the list', async () => {
    const { user } = setup(serverError, everyone);
    expect(await screen.findByRole('alert')).toHaveTextContent(LOAD_ERROR);
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();
    const retry = screen.getByRole('button', { name: 'Try again' });
    expect(retry).toHaveFocus();

    await user.click(retry);

    expect(await list()).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('does not refresh by itself, and shows changes on the next load (OQ-83)', async () => {
    const { api, user } = setup(everyone, usersReply(ADMIN_ROW, { ...ANNA_ROW, status: 'deleted' }, LENA_ROW));
    await list();

    await returnToWindow();
    expect(api.count(USERS)).toBe(1);
    expect(row('anna.k').getByText('Active')).toBeInTheDocument();

    await user.click(screen.getByRole('link', { name: 'anna.k' }));
    await screen.findByRole('heading', { level: 1, name: 'Anna Kovacs' });
    await user.click(screen.getByRole('link', { name: 'go /admin' }));
    await list();

    expect(row('anna.k').getByText('Deleted')).toBeInTheDocument();
    expect(api.count(USERS)).toBe(2);
  });
});
