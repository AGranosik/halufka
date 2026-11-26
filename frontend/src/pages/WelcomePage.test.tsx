import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ADMIN, ME, USER, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';

describe('welcome page (S3)', () => {
  it.each([
    ['a user', USER, 'Welcome, Anna Kovacs'],
    ['the admin', ADMIN, 'Welcome, Peter Hall'],
  ])('greets %s by name and surname', async (_name, user, title) => {
    stubApi({ [ME]: userReply(user) });
    renderApp('/welcome');
    expect(await screen.findByRole('heading', { level: 1, name: title })).toBeInTheDocument();
    expect(screen.getByText('You are logged in.')).toBeInTheDocument();
    expect(screen.getByRole('banner')).toHaveTextContent('halufka');
  });

  it('has no logout button of its own (REQ-014: it belongs to the header)', async () => {
    stubApi({ [ME]: userReply(USER) });
    renderApp('/welcome');
    await screen.findByRole('heading', { level: 1 });
    expect(screen.getByRole('main').querySelector('button')).toBeNull();
  });
});
