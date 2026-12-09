import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef, type ReactElement } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, offline, stubApi, type Handler } from '../test/api';
import { textResponse } from '../test/fetch';
import type { EventPage, MatchResult } from './api';
import { DeclareWinnerDialog } from './DeclareWinnerDialog';
import type { ResultOutcome } from './matchResult';
import { useEvent } from './queries';
import {
  ANNA_CREATOR,
  BEN,
  EVENT_URL,
  KATRIN,
  MIRA,
  PAST,
  RESULT_URL,
  drawOf,
  eventPage,
  footballMatch,
  freezeClock,
  reply,
  resultOf,
  teamMember,
} from './testFixtures';

/**
 * The "Declare winner" dialog (match-results REQ-M061, DM-7, UM8 to UM11, screen 02, handoff 10.2 and
 * 10.4 to 10.6). It is rendered as the event page renders it: from the live event query, so a read of
 * the event after a refusal reaches the dialog. The network is stubbed at the boundary.
 */

/** Draw 12: Anna (the creator) and Ben in Team A, Mira and Katrin in Team B. */
const DRAW = drawOf([teamMember(ANNA_CREATOR), teamMember(BEN)], [teamMember(MIRA), teamMember(KATRIN)]);
/** Draw 13, made meanwhile from another tab: Anna and Mira in Team A, Ben and Katrin in Team B. */
const NEW_DRAW = drawOf([teamMember(ANNA_CREATOR), teamMember(MIRA)], [teamMember(BEN), teamMember(KATRIN)], 13);

const page = (result: MatchResult | null, latestDraw = DRAW): EventPage =>
  eventPage({
    isCreator: true,
    isParticipant: true,
    participants: [ANNA_CREATOR, BEN, MIRA, KATRIN],
    maximumUsers: 6,
    kind: footballMatch(4),
    startsAt: PAST,
    latestDraw,
    result,
  });

type Callbacks = { onCancel: () => void; onSaved: (outcome: ResultOutcome) => void };

/** The dialog with the event as the page has it now (EventDetails passes the live query data). */
function LiveDialog({ onCancel, onSaved }: Callbacks): ReactElement | null {
  const event = useEvent(3, 21);
  if (event.data?.latestDraw == null) return null;
  return (
    <DeclareWinnerDialog
      roomId={3}
      eventId={21}
      latestDraw={event.data.latestDraw}
      result={event.data.result}
      returnFocusRef={createRef<HTMLElement>()}
      onCancel={onCancel}
      onSaved={onSaved}
    />
  );
}

type Options = { pages?: EventPage[]; result?: Handler | Handler[] };

async function openDialog({ pages = [page(null)], result = reply(200, { result: resultOf('B') }) }: Options = {}) {
  const api = stubApi({ [EVENT_URL]: pages.map((each) => reply(200, each)), [RESULT_URL]: result });
  const onCancel = vi.fn();
  const onSaved = vi.fn();
  render(
    <QueryClientProvider client={createQueryClient()}>
      <LiveDialog onCancel={onCancel} onSaved={onSaved} />
    </QueryClientProvider>,
  );
  await screen.findByRole('dialog', { name: 'Declare winner' });
  return { api, onCancel, onSaved, user: userEvent.setup() };
}

const dialog = () => screen.getByRole('dialog', { name: 'Declare winner' });
const group = () => within(dialog()).getByRole('group', { name: 'Declare winner' });
const choice = (name: string) => within(dialog()).getByRole('radio', { name });
const radios = () => within(dialog()).getAllByRole('radio');
const submit = () => within(dialog()).getByRole('button', { name: /^(Save result|Saving\.\.\.)$/ });
const cancel = () => within(dialog()).getByRole('button', { name: 'Cancel' });
const alert = () => within(dialog()).findByRole('alert');

const RESULT_FAILED = 'The result was not saved. Try again.';

describe('Declare winner dialog: the choices (REQ-M061, DM-7, UM8 to UM10, 02 states 1 to 4)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('st1: offers Team A and Team B with their players, nothing chosen, focus on Cancel, and Save result aria-disabled', async () => {
    await openDialog();

    expect(group()).toBeInTheDocument();
    expect(radios().map((radio) => radio.getAttribute('value'))).toEqual(['A', 'B']);
    expect(choice('Team A')).toHaveAccessibleDescription('Anna Kovacs, Ben Carter');
    expect(choice('Team B')).toHaveAccessibleDescription('Mira Patel, Katrin Meyer');
    radios().forEach((radio) => expect(radio).not.toBeChecked());
    expect(within(dialog()).queryByRole('radio', { name: 'No result' })).not.toBeInTheDocument();
    expect(cancel()).toHaveFocus();
    expect(submit()).toHaveAccessibleName('Save result');
    expect(submit()).toHaveClass('btn--primary');
    expect(submit()).toBeEnabled();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(submit()).not.toHaveAttribute('aria-describedby');
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    expect(dialog()).not.toHaveAccessibleDescription(/Anna Kovacs|Mira Patel/);
  });

  it('st1: sends nothing on a press or on Enter while nothing is chosen, and shows no text', async () => {
    const { api, onSaved, user } = await openDialog();

    await user.click(submit());
    submit().focus();
    await user.keyboard('{Enter}');

    expect(api.count(RESULT_URL)).toBe(0);
    expect(onSaved).not.toHaveBeenCalled();
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
  });

  it('st2: choosing Team A enables Save result (OQ-M16 (a))', async () => {
    const { user } = await openDialog();

    await user.click(choice('Team A'));

    expect(choice('Team A')).toBeChecked();
    expect(submit()).not.toHaveAttribute('aria-disabled');
  });

  it('st3: opened with a result, the current team is chosen and "No result" is offered, with no players line', async () => {
    await openDialog({ pages: [page(resultOf('B'))] });

    expect(radios().map((radio) => radio.getAttribute('value'))).toEqual(['A', 'B', 'none']);
    expect(choice('Team B')).toBeChecked();
    expect(choice('No result')).not.toBeChecked();
    expect(choice('No result')).not.toHaveAccessibleDescription();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toHaveFocus();
  });

  it('says "No players to show." on the players line of a team with nobody to show', async () => {
    await openDialog({ pages: [page(null, drawOf([], [teamMember(MIRA), teamMember(KATRIN)]))] });

    expect(choice('Team A')).toHaveAccessibleDescription('No players to show.');
  });

  it('keeps one Tab stop for the choices: Tab from Cancel reaches Save result, Shift+Tab the choices, and the arrows choose', async () => {
    const { user } = await openDialog({ pages: [page(resultOf('A'))] });
    expect(cancel()).toHaveFocus();

    await user.tab();
    expect(submit()).toHaveFocus();
    await user.tab();
    expect(choice('Team A')).toHaveFocus();
    await user.tab();
    expect(cancel()).toHaveFocus();
    await user.tab({ shift: true });
    expect(choice('Team A')).toHaveFocus();

    await user.keyboard('{ArrowDown}');
    expect(choice('Team B')).toHaveFocus();
    expect(choice('Team B')).toBeChecked();
    await user.tab();
    expect(cancel()).toHaveFocus();
  });
});

describe('Declare winner dialog: saving (REQ-M061, REQ-M063, REQ-M032, 02 state 5, handoff 10.6)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('sends the chosen team with the latest draw and reports "saved" after the event is read again', async () => {
    const { api, onSaved, user } = await openDialog({ pages: [page(null), page(resultOf('B'))] });

    await user.click(choice('Team B'));
    await user.click(submit());

    await waitFor(() => expect(onSaved).toHaveBeenCalledWith('saved'));
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: 'B' }]);
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('sends a change to the other team and reports "saved"', async () => {
    const changed = resultOf('A', 12, 41);
    const { api, onSaved, user } = await openDialog({
      pages: [page(resultOf('B')), page(changed)],
      result: reply(200, { result: changed }),
    });

    await user.click(choice('Team A'));
    await user.click(submit());

    await waitFor(() => expect(onSaved).toHaveBeenCalledWith('saved'));
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: 'A' }]);
  });

  it('st4: sends winningTeam null with the latest draw for "No result" and reports "cleared"', async () => {
    const { api, onSaved, user } = await openDialog({
      pages: [page(resultOf('B')), page(null)],
      result: reply(200, { result: null }),
    });

    await user.click(choice('No result'));
    expect(choice('No result')).toBeChecked();
    await user.click(submit());

    await waitFor(() => expect(onSaved).toHaveBeenCalledWith('cleared'));
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: null }]);
  });

  it('reports "unchanged" when the current team is saved again, so the page shows no notice (REQ-M032)', async () => {
    const { api, onSaved, user } = await openDialog({ pages: [page(resultOf('B'))] });

    await user.click(submit());

    await waitFor(() => expect(onSaved).toHaveBeenCalledWith('unchanged'));
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: 12, winningTeam: 'B' }]);
  });

  it('st5: shows Saving... and disables Save result, Cancel and the choices until the answer comes; Escape does nothing', async () => {
    const held = heldReply(reply(200, { result: resultOf('B') }));
    const { api, onCancel, onSaved, user } = await openDialog({ result: held.handler });
    await user.click(choice('Team B'));
    await user.click(submit());

    const busy = await within(dialog()).findByRole('button', { name: 'Saving...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(busy).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toBeDisabled();
    expect(group()).toBeDisabled();
    radios().forEach((radio) => expect(radio).toBeDisabled());
    expect(dialog()).toHaveAttribute('aria-busy', 'true');
    expect(dialog()).toHaveFocus();
    await user.keyboard('{Escape}');
    expect(onCancel).not.toHaveBeenCalled();

    held.release();
    await waitFor(() => expect(onSaved).toHaveBeenCalledWith('saved'));
    expect(api.count(RESULT_URL)).toBe(1);
  });

  it('closes with Cancel or Escape and sends nothing', async () => {
    const { api, onCancel, user } = await openDialog();

    await user.click(choice('Team A'));
    await user.click(cancel());
    await user.keyboard('{Escape}');

    expect(onCancel).toHaveBeenCalledTimes(2);
    expect(api.count(RESULT_URL)).toBe(0);
  });
});

describe('Declare winner dialog: refusals and failures (UM11, handoff 10.2 EV10, 02 states 6 to 11)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it.each([
    ['403 origin_forbidden', errorReply(403, 'origin_forbidden'), 'This request was blocked. Reload the page and try again.'],
    ['no connection (st10)', offline, 'We could not reach the server. Check your connection, then try again.'],
    ['409 not_football_match (st11)', errorReply(409, 'not_football_match'), RESULT_FAILED],
    ['400 validation_failed (st11)', errorReply(400, 'validation_failed'), RESULT_FAILED],
    ['a 500 (st11)', errorReply(500, 'internal'), RESULT_FAILED],
    ['a 502 that is not the error envelope (st11)', () => textResponse(502, '<html>Bad gateway</html>'), RESULT_FAILED],
    ['a 200 that does not decode (st11)', reply(200, { result: { winningTeam: 'C' } }), RESULT_FAILED],
  ])('after %s shows its text, keeps the dialog open with the choice, and reads nothing again', async (_case, handler, text) => {
    const { api, onCancel, onSaved, user } = await openDialog({ result: handler });
    await user.click(choice('Team B'));
    await user.click(submit());

    expect(await alert()).toHaveTextContent(text);
    expect(choice('Team B')).toBeChecked();
    expect(choice('Team A')).toBeEnabled();
    expect(submit()).toBeEnabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toHaveFocus();
    expect(onCancel).not.toHaveBeenCalled();
    expect(onSaved).not.toHaveBeenCalled();
    expect(api.count(EVENT_URL)).toBe(1);
  });

  it('st6: after 409 event_not_finished shows its text, keeps the choice and Save result enabled, and reads the event again', async () => {
    const { api, user } = await openDialog({
      pages: [page(null), page(null)],
      result: [errorReply(409, 'event_not_finished'), reply(200, { result: resultOf('B') })],
    });
    await user.click(choice('Team B'));
    await user.click(submit());

    expect(await alert()).toHaveTextContent('This match has not finished yet.');
    expect(choice('Team B')).toBeChecked();
    expect(submit()).toBeEnabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toHaveFocus();
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(2));
  });

  it('keeps the alert while the choice changes, and clears it at the next submit', async () => {
    const held = heldReply(reply(200, { result: resultOf('A') }));
    const { user } = await openDialog({ result: [offline, held.handler] });
    await user.click(choice('Team B'));
    await user.click(submit());
    await alert();

    await user.click(choice('Team A'));
    expect(within(dialog()).getByRole('alert')).toBeInTheDocument();
    await user.click(submit());

    await within(dialog()).findByRole('button', { name: 'Saving...' });
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    held.release();
  });

  it('st7: after 409 draw_not_latest reads the event again, shows the new teams, and resets the choice to the current result', async () => {
    const { api, user } = await openDialog({
      pages: [page(null), page(null, NEW_DRAW)],
      result: errorReply(409, 'draw_not_latest'),
    });
    await user.click(choice('Team B'));
    await user.click(submit());

    expect(await alert()).toHaveTextContent('The teams have changed. Check them and declare the winner again.');
    await waitFor(() => expect(choice('Team A')).toHaveAccessibleDescription('Anna Kovacs, Mira Patel'));
    expect(choice('Team B')).toHaveAccessibleDescription('Ben Carter, Katrin Meyer');
    radios().forEach((radio) => expect(radio).not.toBeChecked());
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(cancel()).toHaveFocus();
    expect(api.count(EVENT_URL)).toBe(2);
  });

  it('st7: after 409 draw_not_latest chooses the result the read shows, and the next save names the new draw', async () => {
    const { api, user } = await openDialog({
      pages: [page(null), page(resultOf('A', 13), NEW_DRAW), page(resultOf('B', 13, 41), NEW_DRAW)],
      result: [errorReply(409, 'draw_not_latest'), reply(200, { result: resultOf('B', 13, 41) })],
    });
    await user.click(choice('Team B'));
    await user.click(submit());

    await alert();
    await waitFor(() => expect(choice('Team A')).toBeChecked());
    expect(choice('No result')).not.toBeChecked();
    await user.click(choice('Team B'));
    await user.click(submit());

    await waitFor(() => expect(api.count(EVENT_URL)).toBe(3));
    expect(api.bodies(RESULT_URL)).toEqual([
      { drawId: 12, winningTeam: 'B' },
      { drawId: 13, winningTeam: 'B' },
    ]);
  });

  it.each([
    ['st8: 403 not_creator', errorReply(403, 'not_creator'), 'Only the creator of this event can do this.', 1],
    ['st9: 409 no_draw', errorReply(409, 'no_draw'), 'Draw teams before you declare a winner.', 2],
  ])('after %s disables Save result and the choices for good, and Cancel closes and reads the event again', async (_case, handler, text, reads) => {
    const { api, onCancel, user } = await openDialog({ pages: [page(null), page(null), page(null)], result: handler });
    await user.click(choice('Team B'));
    await user.click(submit());

    expect(await alert()).toHaveTextContent(text);
    expect(submit()).toBeDisabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(submit()).toHaveAccessibleName('Save result');
    expect(group()).toBeDisabled();
    radios().forEach((radio) => expect(radio).toBeDisabled());
    expect(cancel()).toBeEnabled();
    expect(cancel()).toHaveFocus();
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(reads));

    await user.click(cancel());

    expect(onCancel).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(api.count(EVENT_URL)).toBe(reads + 1));
  });

  it('closes after a 404, with no alert (F-E7)', async () => {
    const { onCancel, onSaved, user } = await openDialog({ pages: [page(null), page(null)], result: errorReply(404, 'not_found') });
    await user.click(choice('Team A'));
    await user.click(submit());

    await waitFor(() => expect(onCancel).toHaveBeenCalledTimes(1));
    expect(onSaved).not.toHaveBeenCalled();
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
  });

  it('shows no alert after a 401: the session guard opens the login page', async () => {
    const { onCancel, user } = await openDialog({ result: errorReply(401, 'unauthenticated') });
    await user.click(choice('Team A'));
    await user.click(submit());

    await waitFor(() => expect(submit()).toBeEnabled());
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    expect(onCancel).not.toHaveBeenCalled();
  });

  it('greys "No result" out of the choices when a read shows the result is gone, and Save result is aria-disabled again', async () => {
    const { user } = await openDialog({
      pages: [page(resultOf('B')), page(null)],
      result: errorReply(409, 'event_not_finished'),
    });
    await user.click(choice('No result'));
    await user.click(submit());

    await alert();
    await waitFor(() => expect(within(dialog()).queryByRole('radio', { name: 'No result' })).not.toBeInTheDocument());
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
  });
});
