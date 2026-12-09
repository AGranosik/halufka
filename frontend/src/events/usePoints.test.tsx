import { QueryClientProvider, useQueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, stubApi } from '../test/api';
import { failureOf } from './failures';
import { refreshPoints, usePoints } from './queries';
import { ANNA, BEN, PETER, POINTS_URL, pointsRow, reply } from './testFixtures';

/** The points of room 3 as the server sorts them: points, highest first, then name, surname, user ID (REQ-M052). */
const ROWS = [pointsRow(BEN, 3), pointsRow(ANNA, 1), pointsRow(PETER, 0)];
const ROWS_AFTER = [pointsRow(BEN, 3), pointsRow(ANNA, 2), pointsRow(PETER, 0)];

function makeWrapper(entry: string) {
  const client = createQueryClient();
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  };
}

function renderPoints() {
  return renderHook(() => ({ points: usePoints(3), client: useQueryClient() }), { wrapper: makeWrapper('/rooms/3') });
}

describe('usePoints (PT1)', () => {
  it('reads the points of the room once, and keeps the order the server sent, 0 points included (REQ-M051)', async () => {
    const api = stubApi({ [POINTS_URL]: reply(200, { points: ROWS }) });
    const { result } = renderPoints();

    await waitFor(() => expect(result.current.points.isSuccess).toBe(true));
    expect(result.current.points.data).toEqual(ROWS);
    expect(api.count(POINTS_URL)).toBe(1);
  });

  it('reports a refused read with its failure, for the section to say so', async () => {
    stubApi({ [POINTS_URL]: errorReply(404, 'not_found') });
    const { result } = renderPoints();

    await waitFor(() => expect(result.current.points.isError).toBe(true));
    expect(failureOf(result.current.points.error)).toBe('not_found');
  });

  it('reads the points again on refreshPoints while they are shown (a result changes them at once, REQ-M044)', async () => {
    const api = stubApi({ [POINTS_URL]: [reply(200, { points: ROWS }), reply(200, { points: ROWS_AFTER })] });
    const { result } = renderPoints();
    // Shown: the rows are read, as the section does when it renders them.
    await waitFor(() => expect(result.current.points.data).toEqual(ROWS));

    await act(() => refreshPoints(result.current.client, 3));

    expect(api.count(POINTS_URL)).toBe(2);
    await waitFor(() => expect(result.current.points.data).toEqual(ROWS_AFTER));
  });

  it('reads the points of each room on their own, so one room never shows the points of another', async () => {
    const other = [pointsRow(PETER, 5)];
    stubApi({ [POINTS_URL]: reply(200, { points: ROWS }), 'GET /api/v1/rooms/4/points': reply(200, { points: other }) });
    const { result } = renderHook(() => ({ three: usePoints(3), four: usePoints(4) }), { wrapper: makeWrapper('/rooms/3') });

    await waitFor(() => expect(result.current.three.isSuccess && result.current.four.isSuccess).toBe(true));
    expect(result.current.three.data).toEqual(ROWS);
    expect(result.current.four.data).toEqual(other);
  });
});
