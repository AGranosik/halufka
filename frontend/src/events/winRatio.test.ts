import { describe, expect, it } from 'vitest';
import { winRatioOf } from './winRatio';

describe('winRatioOf (points-stats REQ-PS021 to REQ-PS023)', () => {
  it.each([
    [2, 3, 67],
    [1, 8, 13],
    [1, 2, 50],
    [0, 2, 0],
    [3, 3, 100],
  ])('gives %i wins of %i appearances as %i percent (AC-PS005)', (wins, appearances, percent) => {
    expect(winRatioOf(wins, appearances)).toEqual({ kind: 'percent', percent });
  });

  it('gives no percent with 0 appearances, so the screen shows the dash (REQ-PS023, AC-PS005)', () => {
    expect(winRatioOf(0, 0)).toEqual({ kind: 'no_appearances' });
  });

  it.each([
    [23, 40, 58],
    [29, 200, 15],
    [199, 200, 100],
    [1, 201, 0],
  ])(
    'rounds the exact value of 100 x wins / appearances, .5 up: %i of %i is %i percent (AC-PS005, R1 check)',
    (wins, appearances, percent) => {
      expect(winRatioOf(wins, appearances)).toEqual({ kind: 'percent', percent });
    },
  );

  /**
   * The 8 ratios with appearances from 1 to 200 whose exact value is half way, but for which
   * Math.round(wins / appearances * 100) rounds down, because the floating-point quotient falls just
   * below the half (spec section 4.3, R1 check).
   */
  it.each([
    [23, 40, 58],
    [46, 80, 58],
    [69, 120, 58],
    [92, 160, 58],
    [29, 200, 15],
    [57, 200, 29],
    [113, 200, 57],
    [115, 200, 58],
  ])('rounds %i of %i up to %i percent, where floating-point division falls just below the half (REQ-PS022)', (wins, appearances, percent) => {
    expect(winRatioOf(wins, appearances)).toEqual({ kind: 'percent', percent });
  });

  it('gives the nearest whole percent, .5 up, for every count of wins of every count of appearances from 1 to 200', () => {
    const wrong: string[] = [];
    for (let appearances = 1; appearances <= 200; appearances += 1) {
      for (let wins = 0; wins <= appearances; wins += 1) {
        const ratio = winRatioOf(wins, appearances);
        // p is 100w/a rounded to the nearest, .5 up, exactly when p - 1/2 <= 100w/a < p + 1/2, that is
        // (2p - 1)a <= 200w < (2p + 1)a: whole numbers on both sides, so the check itself is exact.
        const nearest =
          ratio.kind === 'percent' &&
          Number.isInteger(ratio.percent) &&
          (2 * ratio.percent - 1) * appearances <= 200 * wins &&
          200 * wins < (2 * ratio.percent + 1) * appearances;
        if (!nearest) wrong.push(`${wins} of ${appearances}: ${JSON.stringify(ratio)}`);
      }
    }
    expect(wrong).toEqual([]);
  });
});
