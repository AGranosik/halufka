/**
 * The win ratio of a person in a room (docs/spec/points-stats.md, REQ-PS021 to REQ-PS023): their wins,
 * the points of PT1 (REQ-PS020), divided by their appearances. A pure function: no texts; the Points
 * section formats the percent, and shows the dash for no appearances.
 */

/** No ratio with 0 appearances (REQ-PS023); otherwise a whole percent from 0 to 100 (REQ-PS022). */
export type WinRatio = { kind: 'no_appearances' } | { kind: 'percent'; percent: number };

/**
 * Rounds the exact value of 100 × wins / appearances to the nearest whole number, .5 up (REQ-PS022):
 * 2 of 3 is 67, 23 of 40 (57.5) is 58, 1 of 201 (0.497...) is 0.
 *
 * Whole-number arithmetic only: Math.round(wins / appearances * 100) gives 57 for 23 of 40, because
 * the floating-point quotient falls just below the half (spec section 4.3). The nearest with .5 up is
 * floor(100w/a + 1/2) = floor((200w + a) / 2a), and the floor of a quotient of non-negative whole
 * numbers is (n - n % d) / d, which is exact.
 *
 * `wins` and `appearances` are counts with wins <= appearances, as the PT1 decoder guarantees
 * (decodePointsRow in api.ts). The result is exact while 201 × appearances is a safe integer.
 */
export function winRatioOf(wins: number, appearances: number): WinRatio {
  if (appearances === 0) return { kind: 'no_appearances' };
  const numerator = 200 * wins + appearances;
  const denominator = 2 * appearances;
  return { kind: 'percent', percent: (numerator - (numerator % denominator)) / denominator };
}
