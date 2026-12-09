import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, offline, stubApi } from '../test/api';
import type { EventParticipant } from './api';
import { DrawTeamsDialog } from './DrawTeamsDialog';
import { ANNA_CREATOR, BEN, DRAW_URL, KATRIN, MIRA, drawOf, freezeClock, reply, teamMember } from './testFixtures';

type Options = { teamSize?: number; participants?: EventParticipant[] };

/** The dialog as the creator (Anna Kovacs) opens it on the event page of event 21 in room 3. */
function renderDialog({ teamSize = 2, participants = [ANNA_CREATOR, BEN, MIRA] }: Options = {}) {
  const client = createQueryClient();
  const onCancel = vi.fn();
  const onDrawn = vi.fn();
  render(
    <QueryClientProvider client={client}>
      <DrawTeamsDialog
        roomId={3}
        eventId={21}
        teamSize={teamSize}
        participants={participants}
        viewerId={ANNA_CREATOR.userId}
        returnFocusRef={createRef<HTMLElement>()}
        onCancel={onCancel}
        onDrawn={onDrawn}
      />
    </QueryClientProvider>,
  );
  return { onCancel, onDrawn, user: userEvent.setup() };
}

const DRAWN = reply(201, drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]));
const dialog = () => screen.getByRole('dialog', { name: 'Draw teams' });
const submit = () => within(dialog()).getByRole('button', { name: /^(Draw teams|Drawing\.\.\.)$/ });
const cancel = () => within(dialog()).getByRole('button', { name: 'Cancel' });
const box = (name: RegExp) => within(dialog()).getByRole('checkbox', { name });
const boxes = () => within(dialog()).getAllByRole('checkbox');
const count = () => within(dialog()).getByText(/ selected$/);

describe('draw teams dialog: the selection (REQ-T021, REQ-T044, DT-9, U1, U2, U7)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('lists every participant in the order given, all checked, with You on the viewer row, and focuses Cancel', () => {
    renderDialog();

    const list = within(dialog()).getByRole('list', { name: 'Participants' });
    const rows = within(list).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      expect.stringContaining('Anna Kovacs'),
      expect.stringContaining('Ben Carter'),
      expect.stringContaining('Mira Patel'),
    ]);
    expect(boxes()).toHaveLength(3);
    boxes().forEach((checkbox) => expect(checkbox).toBeChecked());
    expect(box(/^Anna Kovacs anna\.k You$/)).toBeInTheDocument();
    expect(box(/^Ben Carter ben\.carter$/)).toBeInTheDocument();
    expect(cancel()).toHaveFocus();
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
  });

  it('is described by its count line only, not by the list of names', () => {
    renderDialog();

    expect(dialog()).toHaveAccessibleDescription('3 of 2 selected');
  });

  it('keeps Draw teams aria-disabled with the check text while the count is not the team size, and sends nothing', async () => {
    const api = stubApi({ [DRAW_URL]: DRAWN });
    const { onDrawn, user } = renderDialog();

    expect(count()).toHaveTextContent('3 of 2 selected');
    expect(count()).toHaveAttribute('role', 'status');
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(submit()).toBeEnabled();
    expect(submit()).toHaveAccessibleDescription('Select exactly 2 people.');

    await user.click(submit());
    submit().focus();
    await user.keyboard('{Enter}');

    expect(api.count(DRAW_URL)).toBe(0);
    expect(onDrawn).not.toHaveBeenCalled();
    expect(dialog()).toBeInTheDocument();
  });

  it('enables Draw teams, with no reason, when exactly the team size is selected', async () => {
    const { user } = renderDialog();

    await user.click(box(/^Mira Patel/));

    expect(box(/^Mira Patel/)).not.toBeChecked();
    expect(count()).toHaveTextContent('2 of 2 selected');
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(submit()).not.toHaveAttribute('aria-describedby');
    expect(within(dialog()).queryByText('Select exactly 2 people.')).not.toBeInTheDocument();
  });

  it('says how to draw now when only 1 person is in the event, and both texts describe Draw teams (U2)', () => {
    renderDialog({ teamSize: 2, participants: [ANNA_CREATOR] });

    const tooFew = 'Only 1 person is in this event. To draw now, edit the event and lower the team size.';
    expect(count()).toHaveTextContent('1 of 2 selected');
    expect(within(dialog()).getByText(tooFew)).toBeInTheDocument();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    expect(submit()).toHaveAccessibleDescription(`Select exactly 2 people. ${tooFew}`);
  });

  it('says how to draw now when fewer people than the team size are in the event (U2, AC-T034)', () => {
    renderDialog({ teamSize: 4, participants: [ANNA_CREATOR, BEN, MIRA] });

    expect(count()).toHaveTextContent('3 of 4 selected');
    expect(
      within(dialog()).getByText('Only 3 people are in this event. To draw now, edit the event and lower the team size.'),
    ).toBeInTheDocument();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
  });

  it('shows no too-few line when enough people are in the event', () => {
    renderDialog({ teamSize: 2, participants: [ANNA_CREATOR, BEN, MIRA] });

    expect(within(dialog()).queryByText(/^Only /)).not.toBeInTheDocument();
  });

  it('moves the focus with Tab through the checkboxes, Cancel and Draw teams, and back to the first checkbox (10.4)', async () => {
    const { user } = renderDialog();
    expect(cancel()).toHaveFocus();

    await user.tab();
    expect(submit()).toHaveFocus();
    await user.tab();
    expect(box(/^Anna Kovacs/)).toHaveFocus();
    await user.tab();
    expect(box(/^Ben Carter/)).toHaveFocus();
    await user.keyboard(' ');
    expect(box(/^Ben Carter/)).not.toBeChecked();
    expect(count()).toHaveTextContent('2 of 2 selected');
  });
});

describe('draw teams dialog: the draw (REQ-T044, REQ-T045, AC-T025, U3, U4, U11, F11)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('sends the checked people in the participant order and tells the caller after the draw', async () => {
    const api = stubApi({ [DRAW_URL]: DRAWN });
    const { onDrawn, user } = renderDialog({ participants: [ANNA_CREATOR, BEN, MIRA, KATRIN], teamSize: 2 });

    await user.click(box(/^Ben Carter/));
    await user.click(box(/^Anna Kovacs/));
    await user.click(submit());

    await vi.waitFor(() => expect(onDrawn).toHaveBeenCalledTimes(1));
    expect(api.bodies(DRAW_URL)).toEqual([{ userIds: [MIRA.userId, KATRIN.userId] }]);
  });

  it('shows Drawing... and disables Draw teams, Cancel and every checkbox until the answer comes; Escape does nothing', async () => {
    const held = heldReply(DRAWN);
    const api = stubApi({ [DRAW_URL]: held.handler });
    const { onCancel, onDrawn, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    const busy = await within(dialog()).findByRole('button', { name: 'Drawing...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(busy).not.toHaveAttribute('aria-disabled');
    expect(cancel()).toBeDisabled();
    boxes().forEach((checkbox) => expect(checkbox).toBeDisabled());
    expect(dialog()).toHaveAttribute('aria-busy', 'true');
    await user.keyboard('{Escape}');
    expect(onCancel).not.toHaveBeenCalled();

    held.release();
    await vi.waitFor(() => expect(onDrawn).toHaveBeenCalledTimes(1));
    expect(api.count(DRAW_URL)).toBe(1);
  });

  it('keeps the dialog open and the selection with the no-connection text; the alert stays until the next draw', async () => {
    const api = stubApi({ [DRAW_URL]: [offline, DRAWN] });
    const { onDrawn, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    const alert = await within(dialog()).findByRole('alert');
    expect(alert).toHaveTextContent('We could not reach the server. Check your connection, then try again.');
    expect(cancel()).toHaveFocus();
    expect(box(/^Mira Patel/)).not.toBeChecked();
    expect(submit()).toBeEnabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');

    await user.click(box(/^Ben Carter/));
    expect(within(dialog()).getByRole('alert')).toBeInTheDocument();
    expect(submit()).toHaveAttribute('aria-disabled', 'true');
    await user.click(box(/^Ben Carter/));

    await user.click(submit());
    await vi.waitFor(() => expect(onDrawn).toHaveBeenCalledTimes(1));
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
    expect(api.count(DRAW_URL)).toBe(2);
  });

  it.each([
    ['an Origin refusal', errorReply(403, 'origin_forbidden'), 'This request was blocked. Reload the page and try again.'],
    ['a server failure', errorReply(500, 'internal'), 'The teams were not drawn. Try again.'],
    ['a 400 with the same team size after the read', errorReply(400, 'validation_failed'), 'The teams were not drawn. Try again.'],
    [
      'a 409 selected_not_participant',
      errorReply(409, 'selected_not_participant'),
      'Someone you selected is no longer in the event. Check the list and draw again.',
    ],
  ])('keeps the dialog open after %s, with its text, and lets the creator draw again', async (_case, handler, text) => {
    stubApi({ [DRAW_URL]: handler });
    const { onCancel, onDrawn, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(text);
    expect(submit()).toBeEnabled();
    expect(box(/^Ben Carter/)).toBeEnabled();
    expect(onCancel).not.toHaveBeenCalled();
    expect(onDrawn).not.toHaveBeenCalled();
  });

  it.each([
    ['403 not_creator', errorReply(403, 'not_creator'), 'Only the creator of this event can do this.'],
    ['409 not_football_match', errorReply(409, 'not_football_match'), 'Teams can be drawn only for a football match.'],
  ])('after %s disables Draw teams and every checkbox for good, and Cancel closes the dialog (U11, F11)', async (_case, handler, text) => {
    stubApi({ [DRAW_URL]: handler });
    const { onCancel, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(text);
    expect(submit()).toBeDisabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(submit()).toHaveAccessibleName('Draw teams');
    boxes().forEach((checkbox) => expect(checkbox).toBeDisabled());
    expect(cancel()).toBeEnabled();
    expect(cancel()).toHaveFocus();

    await user.click(cancel());
    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it('closes after a 404, with no alert (F-E7)', async () => {
    stubApi({ [DRAW_URL]: errorReply(404, 'not_found') });
    const { onCancel, onDrawn, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    await vi.waitFor(() => expect(onCancel).toHaveBeenCalledTimes(1));
    expect(onDrawn).not.toHaveBeenCalled();
    expect(within(dialog()).queryByRole('alert')).not.toBeInTheDocument();
  });

  it('closes with Cancel or Escape and sends nothing', async () => {
    const api = stubApi({ [DRAW_URL]: DRAWN });
    const { onCancel, user } = renderDialog();

    await user.click(cancel());
    await user.keyboard('{Escape}');

    expect(onCancel).toHaveBeenCalledTimes(2);
    expect(api.count(DRAW_URL)).toBe(0);
  });
});

describe('draw teams dialog: a winner was declared meanwhile (match-results REQ-M022, REQ-M065, UM13, 05 state 1)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('after 409 result_declared shows its text, disables Draw teams and every checkbox for good, and Cancel closes the dialog', async () => {
    stubApi({ [DRAW_URL]: errorReply(409, 'result_declared') });
    const { onCancel, onDrawn, user } = renderDialog();
    await user.click(box(/^Mira Patel/));
    await user.click(submit());

    expect(await within(dialog()).findByRole('alert')).toHaveTextContent(
      'A winner has been declared. Clear the result to draw again.',
    );
    expect(submit()).toBeDisabled();
    expect(submit()).not.toHaveAttribute('aria-disabled');
    expect(submit()).toHaveAccessibleName('Draw teams');
    boxes().forEach((checkbox) => expect(checkbox).toBeDisabled());
    expect(cancel()).toBeEnabled();
    expect(cancel()).toHaveFocus();
    expect(onDrawn).not.toHaveBeenCalled();

    await user.keyboard('{Escape}');
    expect(onCancel).toHaveBeenCalledTimes(1);
  });
});
