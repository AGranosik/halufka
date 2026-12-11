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
 * screen 03 states 1 to 6, handoff 10.4 and 10.7), with the heading row and the Appearances and Win
 * ratio columns (points-stats REQ-PS030 to REQ-PS035, AC-PS005, AC-PS009; docs/design/points-stats/
 * handoff.md, sections 10.2 and 10.5, screen PS-01 states 1 to 4). The network is stubbed at the boundary.
 */

/** The points of room 3 as the server sorts them: points, highest first, then name, surname, user ID. */
const ROWS = [pointsRow(MIRA, 5), pointsRow(BEN, 3), pointsRow(ANNA, 1), pointsRow(PETER, 0), pointsRow(KATRIN, 0)];

/**
 * The same members with appearances above their points, still in the server's order. Ben, below Mira,
 * has the higher win ratio; Peter played and never won; Katrin never played.
 */
const STATS_ROWS = [
  pointsRow(MIRA, 5, 8),
  pointsRow(BEN, 3, 3),
  pointsRow(ANNA, 1, 3),
  pointsRow(PETER, 0, 4),
  pointsRow(KATRIN, 0, 0),
];

/** The column names, as the heading row shows them and each number cell carries them hidden. */
const COLUMNS = ['Points', 'Appearances', 'Win ratio'] as const;
type Column = (typeof COLUMNS)[number];
const COLUMN_NAME = /^(Points|Appearances|Win ratio)$/;

/** What a screen reader gets from an element: its text without the parts hidden with aria-hidden. */
function spokenText(element: Element): string {
  const clone = element.cloneNode(true) as Element;
  clone.querySelectorAll('[aria-hidden="true"]').forEach((hidden) => hidden.remove());
  return clone.textContent ?? '';
}

/** What is shown on screen in an element: its text without the parts for screen readers only. */
function shownText(element: Element): string {
  const clone = element.cloneNode(true) as Element;
  clone.querySelectorAll('.visually-hidden').forEach((hidden) => hidden.remove());
  return clone.textContent ?? '';
}

/** The number cell of a row under a column: the cell that holds that column's hidden name. */
function cellOf(item: HTMLElement, column: Column): HTMLElement {
  const cell = within(item).getByText(column, { selector: '.visually-hidden' }).parentElement;
  if (cell === null) throw new Error(`no ${column} cell`);
  return cell;
}

/** The heading row of the section: hidden from screen readers, so it is found by its class. */
const headingRow = () => region().querySelector('.points-head');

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
  it('lists every member in the order the server sends, with name, login, points, appearances and win ratio, and "You" on the viewer row only', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: ROWS }) });
    renderSection();

    const items = await rows();
    expect(screen.getByRole('heading', { level: 2, name: 'Points' })).toBeInTheDocument();
    expect(screen.getByRole('list', { name: 'Points' }).tagName).toBe('OL');
    expect(items.map((item) => item.textContent)).toEqual([
      'Mira Patel mira.patel Points 5 Appearances 5 Win ratio 100%',
      'Ben Carter ben.carter Points 3 Appearances 3 Win ratio 100%',
      'Anna Kovacs You anna.k Points 1 Appearances 1 Win ratio 100%',
      'Peter Hall peter.h Points 0 Appearances 0 Win ratio –No appearances',
      'Katrin Meyer katrin.m Points 0 Appearances 0 Win ratio –No appearances',
    ]);
    expect(within(items[2] as HTMLElement).getByText('You')).toHaveClass('badge', 'badge--you');
    expect(within(region()).getAllByText('You')).toHaveLength(1);
    expect(cellOf(items[0] as HTMLElement, 'Points')).toHaveTextContent(/^Points 5$/);
    expect(cellOf(items[0] as HTMLElement, 'Points')).toHaveClass('points-row__value');
    expect(within(items[0] as HTMLElement).getByText('mira.patel')).toHaveClass('points-row__login');
  });

  it('has no links, no buttons and no rank numbers in the rows (UM3): each row is who, then the three numbers', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: ROWS }) });
    renderSection();

    const items = await rows();
    expect(within(region()).queryByRole('link')).not.toBeInTheDocument();
    expect(within(region()).queryByRole('button')).not.toBeInTheDocument();
    items.forEach((item) => {
      const cells = Array.from(item.children);
      expect(cells).toHaveLength(4);
      expect(cells[0]).toHaveClass('points-row__who');
      cells.slice(1).forEach((cell) => expect(cell).toHaveClass('points-row__value'));
    });
    expect(headingRow()?.firstElementChild).toBeEmptyDOMElement();
    expect(within(region()).queryByText(/^\d+\.$/)).not.toBeInTheDocument();
  });

  it('st3: lists everyone with 0 points, 0 appearances and the dash when no result is declared yet; the list is never empty', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: [pointsRow(ANNA, 0), pointsRow(PETER, 0)] }) });
    renderSection();

    expect((await rows()).map((item) => item.textContent)).toEqual([
      'Anna Kovacs You anna.k Points 0 Appearances 0 Win ratio –No appearances',
      'Peter Hall peter.h Points 0 Appearances 0 Win ratio –No appearances',
    ]);
  });
});

describe('Points section: the heading row and the Appearances and Win ratio columns (points-stats REQ-PS030 to REQ-PS035, PS-01)', () => {
  it('st1: shows the heading row Points, Appearances, Win ratio over the list, hidden from screen readers (REQ-PS033, US-2 (a))', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: STATS_ROWS }) });
    renderSection();

    const list = await screen.findByRole('list', { name: 'Points' });
    const head = headingRow();
    expect(head).toHaveAttribute('aria-hidden', 'true');
    expect(Array.from(head?.children ?? [], (cell) => cell.textContent)).toEqual(['', 'Points', 'Appearances', 'Win ratio']);
    expect(head?.firstElementChild).toBeEmptyDOMElement();
    expect(within(region()).getAllByText(COLUMN_NAME, { selector: '.points-head__label' })).toHaveLength(3);
    expect(head?.nextElementSibling).toBe(list);
    expect(head?.parentElement).toHaveClass('points-stats');
    expect(list).not.toContainElement(head as HTMLElement);
    expect(within(list).getAllByRole('listitem')).toHaveLength(STATS_ROWS.length);
  });

  it('st2: shows the heading row also when no result is declared yet, because there are rows', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: [pointsRow(ANNA, 0), pointsRow(PETER, 0)] }) });
    renderSection();

    await rows();
    expect(headingRow()).toHaveAttribute('aria-hidden', 'true');
  });

  it('shows the bare numbers and the win ratio in the server order, also when a lower row has the higher ratio (REQ-PS022, REQ-PS032, REQ-PS033)', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: STATS_ROWS }) });
    renderSection();

    const items = await rows();
    expect(items.map((item) => item.textContent)).toEqual([
      'Mira Patel mira.patel Points 5 Appearances 8 Win ratio 63%',
      'Ben Carter ben.carter Points 3 Appearances 3 Win ratio 100%',
      'Anna Kovacs You anna.k Points 1 Appearances 3 Win ratio 33%',
      'Peter Hall peter.h Points 0 Appearances 4 Win ratio 0%',
      'Katrin Meyer katrin.m Points 0 Appearances 0 Win ratio –No appearances',
    ]);
    expect(items.map((item) => COLUMNS.map((column) => shownText(cellOf(item, column))))).toEqual([
      ['5', '8', '63%'],
      ['3', '3', '100%'],
      ['1', '3', '33%'],
      ['0', '4', '0%'],
      ['0', '0', '–'],
    ]);
    expect(items.map((item) => within(item).queryByText('You') !== null)).toEqual([false, false, true, false, false]);
  });

  it('reads each number with its column name before it, and the dash as "No appearances" (REQ-PS023, REQ-PS035, US-2 (a))', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: STATS_ROWS }) });
    renderSection();

    const items = await rows();
    expect(items.map(spokenText)).toEqual([
      'Mira Patel mira.patel Points 5 Appearances 8 Win ratio 63%',
      'Ben Carter ben.carter Points 3 Appearances 3 Win ratio 100%',
      'Anna Kovacs You anna.k Points 1 Appearances 3 Win ratio 33%',
      'Peter Hall peter.h Points 0 Appearances 4 Win ratio 0%',
      'Katrin Meyer katrin.m Points 0 Appearances 0 Win ratio No appearances',
    ]);
    const mira = items[0] as HTMLElement;
    expect(Array.from(mira.children, (cell) => cell.textContent).slice(1)).toEqual(['Points 5', 'Appearances 8', 'Win ratio 63%']);
    COLUMNS.forEach((column) => {
      const name = cellOf(mira, column).firstElementChild;
      expect(name).toHaveClass('visually-hidden');
      expect(name?.textContent).toBe(`${column} `);
    });
    expect(within(mira).queryByText('–')).not.toBeInTheDocument();
    expect(within(mira).queryByText('No appearances')).not.toBeInTheDocument();

    const katrin = items[4] as HTMLElement;
    const none = cellOf(katrin, 'Win ratio');
    expect(Array.from(none.children, (part) => part.textContent)).toEqual(['Win ratio ', '–', 'No appearances']);
    expect(within(katrin).getByText('–')).toHaveAttribute('aria-hidden', 'true');
    expect(within(katrin).getByText('No appearances')).toHaveClass('visually-hidden');
    const names = within(katrin).getAllByText(COLUMN_NAME);
    expect(names).toHaveLength(3);
    names.forEach((name) => expect(name).toHaveClass('visually-hidden'));
  });

  it('shows Points bold and Appearances and Win ratio plain; only the dash is muted, "0%" is not (DS-3)', async () => {
    stubApi({ [POINTS_URL]: reply(200, { points: STATS_ROWS }) });
    renderSection();

    const items = await rows();
    items.forEach((item) => {
      expect(cellOf(item, 'Points')).toHaveClass('points-row__value');
      expect(cellOf(item, 'Points')).not.toHaveClass('points-row__value--plain');
      expect(cellOf(item, 'Appearances')).toHaveClass('points-row__value', 'points-row__value--plain');
      expect(cellOf(item, 'Win ratio')).toHaveClass('points-row__value', 'points-row__value--plain');
    });
    const muted = region().querySelectorAll('.points-row__value--none');
    expect(muted).toHaveLength(1);
    expect(items[4]).toContainElement(muted[0] as HTMLElement);
    const neverWon = cellOf(items[3] as HTMLElement, 'Win ratio');
    expect(shownText(neverWon)).toBe('0%');
    expect(neverWon).not.toHaveClass('points-row__value--none');
    expect(within(items[3] as HTMLElement).queryByText('No appearances')).not.toBeInTheDocument();
  });

  it('shows the win ratio of AC-PS005 for each row, rounded with .5 up (REQ-PS022, REQ-PS023)', async () => {
    const person = (userId: number) => ({ userId, login: `player.${userId}`, name: 'Player', surname: `${userId}` });
    const cases: [points: number, appearances: number, shown: string][] = [
      [23, 40, '58%'],
      [3, 3, '100%'],
      [2, 3, '67%'],
      [1, 8, '13%'],
      [1, 2, '50%'],
      [0, 2, '0%'],
      [0, 0, '–'],
    ];
    const points = cases.map(([wins, appearances], index) => pointsRow(person(21 + index), wins, appearances));
    stubApi({ [POINTS_URL]: reply(200, { points }) });
    renderSection();

    const items = await rows();
    expect(items.map((item) => shownText(cellOf(item, 'Win ratio')))).toEqual(cases.map(([, , shown]) => shown));
    expect(items.map((item) => spokenText(cellOf(item, 'Win ratio')))).toEqual(
      cases.map(([, , shown]) => `Win ratio ${shown === '–' ? 'No appearances' : shown}`),
    );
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

  it('PS-01 st3: shows no heading row while the points are read, and shows it with the rows (points-stats REQ-PS033)', async () => {
    const held = heldReply(reply(200, { points: STATS_ROWS }));
    stubApi({ [POINTS_URL]: held.handler });
    renderSection();

    await within(region()).findByRole('status');
    expect(headingRow()).not.toBeInTheDocument();
    expect(within(region()).queryByText('Appearances')).not.toBeInTheDocument();
    expect(within(region()).queryByText('Win ratio')).not.toBeInTheDocument();
    held.release();
    expect(await rows()).toHaveLength(5);
    expect(headingRow()).toBeInTheDocument();
  });

  it('PS-01 st4: shows no heading row after a failure, and shows it with the rows after Try again (points-stats REQ-PS033, REQ-PS034)', async () => {
    stubApi({ [POINTS_URL]: [errorReply(500, 'internal'), reply(200, { points: STATS_ROWS })] });
    const user = userEvent.setup();
    renderSection();

    const alert = await within(region()).findByRole('alert');
    expect(headingRow()).not.toBeInTheDocument();
    expect(within(region()).queryByText('Appearances')).not.toBeInTheDocument();
    expect(within(region()).queryByText('Win ratio')).not.toBeInTheDocument();
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await rows()).toHaveLength(5);
    expect(headingRow()).toBeInTheDocument();
    expect(within(region()).queryByRole('alert')).not.toBeInTheDocument();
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
