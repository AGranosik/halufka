import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, offline, stubApi } from '../test/api';
import { PointsSection } from './PointsSection';
import { ANNA, BEN, KATRIN, MIRA, PETER, POINTS_URL, VIEWER_ID, pointsRow, reply } from './testFixtures';

/**
 * The Points section of the room page (match-results REQ-M051, REQ-M052, REQ-M064, DM-10, UM2 to UM4,
 * screen 03 states 1 to 6, handoff 10.4 and 10.7). The network is stubbed at the boundary.
 */

/** The points of room 3 as the server sorts them: points, highest first, then name, surname, user ID. */
const ROWS = [pointsRow(MIRA, 5), pointsRow(BEN, 3), pointsRow(ANNA, 1), pointsRow(PETER, 0), pointsRow(KATRIN, 0)];

/** The query client of the test that runs; each test opens the section with a new one. */
let client = createQueryClient();

function section(membersKey: string) {
  return (
    <QueryClientProvider client={client}>
      <PointsSection roomId={3} viewerId={VIEWER_ID} membersKey={membersKey} />
    </QueryClientProvider>
  );
}

function renderSection(membersKey = '5,7,9,11,13') {
  client = createQueryClient();
  return render(section(membersKey));
}

const region = () => screen.getByRole('region', { name: 'Points' });
const rows = async () => within(await screen.findByRole('list', { name: 'Points' })).getAllByRole('listitem');

describe('Points section: the rows (REQ-M051, REQ-M052, DM-10, 03 states 1 to 3)', () => {
  it('lists every member in the order the server sends, with name, login and points, and "You" on the viewer row only', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: ROWS }) });
    renderSection();

    const items = await rows();
    expect(screen.getByRole('heading', { level: 2, name: 'Points' })).toBeInTheDocument();
    expect(screen.getByRole('list', { name: 'Points' }).tagName).toBe('OL');
    expect(items.map((item) => item.textContent)).toEqual([
      'Mira Patel mira.patel 5 points',
      'Ben Carter ben.carter 3 points',
      'Anna Kovacs You anna.k 1 point',
      'Peter Hall peter.h 0 points',
      'Katrin Meyer katrin.m 0 points',
    ]);
    expect(within(items[2] as HTMLElement).getByText('You')).toHaveClass('badge', 'badge--you');
    expect(within(region()).getAllByText('You')).toHaveLength(1);
    expect(within(items[0] as HTMLElement).getByText('5 points')).toHaveClass('points-row__value');
    expect(within(items[0] as HTMLElement).getByText('mira.patel')).toHaveClass('points-row__login');
  });

  it('has no links, no buttons and no rank numbers in the rows (UM3)', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: ROWS }) });
    renderSection();

    await rows();
    expect(within(region()).queryByRole('link')).not.toBeInTheDocument();
    expect(within(region()).queryByRole('button')).not.toBeInTheDocument();
    expect(within(region()).queryByText(/^\d+\.?$/)).not.toBeInTheDocument();
  });

  it('st3: lists everyone with "0 points" when no result is declared yet; the list is never empty', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: [pointsRow(ANNA, 0), pointsRow(PETER, 0)] }) });
    renderSection();

    expect((await rows()).map((item) => item.textContent)).toEqual(['Anna Kovacs You anna.k 0 points', 'Peter Hall peter.h 0 points']);
  });
});

describe('Points section: loading and failures (UM4, handoff 10.2 PT1, 03 states 4 to 6)', () => {
  it('st4: shows "Loading points..." while the points are read', async () => {
    const held = heldReply(reply(200, { points: ROWS }));
    stubApi({ [POINTS_URL]: held.handler });
    renderSection();

    const loading = await within(region()).findByRole('status');
    expect(loading).toHaveTextContent('Loading points...');
    expect(within(region()).queryByRole('list')).not.toBeInTheDocument();
    held.release();
    expect(await rows()).toHaveLength(5);
    expect(within(region()).queryByRole('status')).not.toBeInTheDocument();
  });

  it('st6: shows the server text with no rows, and Try again reads the points again', async () => {
    const api = stubApi({ [POINTS_URL]: [errorReply(500, 'internal'), reply(200, { points: ROWS })] });
    const user = userEvent.setup();
    renderSection();

    const alert = await within(region()).findByRole('alert');
    expect(alert).toHaveTextContent('The points could not be loaded.');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');
    expect(within(region()).queryByRole('list')).not.toBeInTheDocument();
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await rows()).toHaveLength(5);
    expect(api.count(POINTS_URL)).toBe(2);
  });

  it('st5: shows the no-connection text when the points cannot be reached', async () => {
    stubApi({ [POINTS_URL]: offline });
    renderSection();

    const alert = await within(region()).findByRole('alert', {}, { timeout: 5000 });
    expect(alert).toHaveTextContent('The points could not be loaded.');
    expect(alert).toHaveTextContent('We could not reach the server. Check your connection, then try again.');
  });
});

describe('Points section: read again when the members change (REQ-M051, handoff 10.7)', () => {
  it('reads the points once when it opens, again when the members change, and not when they stay the same', async () => {
    const after = ROWS.filter((row) => row.userId !== KATRIN.userId);
    const api = stubApi({ [POINTS_URL]: [reply(200, { points: ROWS }), reply(200, { points: after })] });
    const { rerender } = renderSection('5,7,9,11,13');
    expect(await rows()).toHaveLength(5);
    expect(api.count(POINTS_URL)).toBe(1);

    rerender(section('5,7,9,11,13'));
    expect(api.count(POINTS_URL)).toBe(1);

    rerender(section('5,7,9,11'));

    await waitFor(async () => expect(await rows()).toHaveLength(4));
    expect(screen.queryByText('Katrin Meyer')).not.toBeInTheDocument();
    expect(api.count(POINTS_URL)).toBe(2);
  });
});
