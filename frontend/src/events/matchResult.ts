import { FOOTBALL_MATCH, type EventPage, type MatchResult, type ResultRequest, type TeamDraw, type TeamName } from './api';
import { hasPassed } from './eventTiming';

/**
 * The result of a football match, as the Teams section and the "Declare winner" dialog need it
 * (docs/spec/match-results.md, sections 4.2 to 4.7). Pure functions: no texts, no requests. The
 * server is the authority; these only decide what the screen offers.
 */

/**
 * A match counts as finished when its time has passed: the clock, cut to the minute, is at or after
 * its start time, so it is finished from its start minute (REQ-M012, the events past rule).
 */
export function isFinished(startsAt: string, now: Date): boolean {
  return hasPassed(startsAt, now);
}

/** What the Teams section knows of the event: the viewer's role, the time, the latest draw and the result. */
export type MatchFacts = Pick<EventPage, 'type' | 'isCreator' | 'startsAt' | 'latestDraw' | 'result'>;

/**
 * The result control of the Teams section (REQ-M060). Only the event creator sees it, and only once
 * the match has a draw. It is "Declare winner" with no current result and "Change result" with one;
 * until the match has finished it is shown disabled with its reason (`finished` false).
 */
export type ResultControl =
  | { kind: 'hidden' }
  | { kind: 'declare'; finished: boolean }
  | { kind: 'change'; finished: boolean };

export function resultControl(event: MatchFacts, now: Date): ResultControl {
  if (event.type !== FOOTBALL_MATCH || !event.isCreator || event.latestDraw === null) return { kind: 'hidden' };
  const finished = isFinished(event.startsAt, now);
  return event.result === null ? { kind: 'declare', finished } : { kind: 'change', finished };
}

/**
 * The draw control of the Teams section (event-types REQ-T043): "Draw teams" before the first draw,
 * "Draw again" after it. While the match has a current result no new draw is made, so "Draw again"
 * is shown disabled with its reason (`blockedByResult`, REQ-M022). Only the event creator sees it.
 */
export type DrawControl = { kind: 'hidden' } | { kind: 'draw' } | { kind: 'draw_again'; blockedByResult: boolean };

export function drawControl(event: Omit<MatchFacts, 'startsAt'>): DrawControl {
  if (event.type !== FOOTBALL_MATCH || !event.isCreator) return { kind: 'hidden' };
  if (event.latestDraw === null) return { kind: 'draw' };
  return { kind: 'draw_again', blockedByResult: event.result !== null };
}

/** The team whose card shows the badge "Winner" to every viewer, or null with no current result (REQ-M062). */
export function winnerOf(result: MatchResult | null): TeamName | null {
  return result === null ? null : result.winningTeam;
}

/** A choice of the "Declare winner" dialog: a team, or 'none' ("No result"), which clears the result. */
export type ResultChoice = TeamName | 'none';

/** "Team A" and "Team B", and "No result" only when there is a current result to clear (REQ-M061). */
export function choicesOf(result: MatchResult | null): readonly ResultChoice[] {
  return result === null ? ['A', 'B'] : ['A', 'B', 'none'];
}

/** The current team is chosen when the dialog opens; with no result, nothing is (REQ-M061). */
export function initialChoice(result: MatchResult | null): ResultChoice | null {
  return winnerOf(result);
}

/**
 * Whether "Save result" can be pressed (REQ-M061, OQ-M16 (a)): only once a choice is made, and only a
 * choice the dialog offers for the result the page has now ("No result" is gone once there is none).
 * Saving the current team again is allowed: the server changes nothing (REQ-M032).
 */
export function canSave(choice: ResultChoice | null, result: MatchResult | null): boolean {
  return choice !== null && choicesOf(result).includes(choice);
}

/** The EV10 body of a choice: always the latest draw; "No result" sends winningTeam null (REQ-M071). */
export function requestOf(choice: ResultChoice, latestDraw: TeamDraw): ResultRequest {
  return { drawId: latestDraw.id, winningTeam: choice === 'none' ? null : choice };
}

/**
 * What a saved request did, for the notice of the Teams section (REQ-M063): 'saved' after a
 * declaration or a change, 'cleared' after a clear, and 'unchanged' (no notice) when the answer has
 * the result ID the page had, or no result before and after (REQ-M032). `before` is the result the
 * page showed when the dialog was submitted.
 */
export type ResultOutcome = 'saved' | 'cleared' | 'unchanged';

export function outcomeOf(before: MatchResult | null, after: MatchResult | null): ResultOutcome {
  if (after === null) return before === null ? 'unchanged' : 'cleared';
  return before !== null && before.id === after.id ? 'unchanged' : 'saved';
}
