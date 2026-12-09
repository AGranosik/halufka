import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, stubApi } from '../test/api';
import { EditEventDialog } from './EditEventDialog';
import {
  PAST,
  PETER,
  BEN,
  MIRA,
  FUTURE,
  UPDATE_URL,
  drawOf,
  eventPage,
  eventRecord,
  footballMatch,
  freezeClock,
  localInputOf,
  reply,
  resultOf,
  teamMember,
  utcOfLocal,
} from './testFixtures';

type Callbacks = { onCancel: () => void; onSaved: () => void };

function renderDialog(page = eventPage({ participants: [PETER, MIRA, BEN] }), callbacks: Partial<Callbacks> = {}) {
  const client = createQueryClient();
  const handlers = { onCancel: vi.fn(), onSaved: vi.fn(), ...callbacks };
  render(
    <QueryClientProvider client={client}>
      <EditEventDialog roomId={3} event={page} returnFocusRef={createRef<HTMLElement>()} {...handlers} />
    </QueryClientProvider>,
  );
  return { ...handlers, user: userEvent.setup() };
}

const dialog = () => screen.getByRole('dialog', { name: 'Edit event' });

describe('edit event dialog (REQ-E070, REQ-E033 to REQ-E035, REQ-E075)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('opens with the current values in the fields, and Cancel and Save event as the actions', () => {
    renderDialog();

    expect(dialog()).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('Board game night');
    expect(screen.getByLabelText('Date and time')).toHaveValue(localInputOf(FUTURE));
    expect(screen.getByRole('spinbutton', { name: 'Maximum users' })).toHaveValue(5);
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Save event' })).toBeEnabled();
  });

  it('saves the changed name and tells the caller, with the stored time unchanged', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord({ name: 'Board game night 2', participantCount: 3 })) });
    const { user, onSaved } = renderDialog();

    const name = screen.getByRole('textbox', { name: 'Name' });
    await user.clear(name);
    await user.type(name, 'Board game night 2');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(api.bodies(UPDATE_URL)).toEqual([
      { name: 'Board game night 2', startsAt: FUTURE, maximumUsers: 5 },
    ]);
  });

  it('refuses an empty name and sends nothing', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog();

    await user.clear(screen.getByRole('textbox', { name: 'Name' }));
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveAccessibleDescription(/Enter an event name\./);
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('refuses a new time in the past and sends nothing', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog();

    const time = screen.getByLabelText('Date and time');
    await user.clear(time);
    await user.type(time, '2026-12-01T10:00');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(screen.getByLabelText('Date and time')).toHaveAccessibleDescription(/Choose a time in the future\./);
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('keeps a time that has passed when the time is not changed (REQ-E034)', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord({ startsAt: PAST })) });
    const { user, onSaved } = renderDialog(eventPage({ startsAt: PAST, participants: [PETER] }));

    await user.click(screen.getByRole('button', { name: 'Save event' }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(api.bodies(UPDATE_URL)).toEqual([{ name: 'Board game night', startsAt: PAST, maximumUsers: 5 }]);
  });

  it('refuses a maximum out of range and sends nothing', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog();

    const maximum = screen.getByRole('spinbutton', { name: 'Maximum users' });
    await user.clear(maximum);
    await user.type(maximum, '1');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(screen.getByRole('spinbutton', { name: 'Maximum users' })).toHaveAccessibleDescription(
      /Enter a number from 2 to 50\./,
    );
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('shows the count on the maximum when the server refuses a maximum below the participants', async () => {
    stubApi({ [UPDATE_URL]: errorReply(409, 'max_below_participants') });
    const { user, onSaved } = renderDialog(eventPage({ participants: [PETER, MIRA, BEN] }));

    const maximum = screen.getByRole('spinbutton', { name: 'Maximum users' });
    await user.clear(maximum);
    await user.type(maximum, '2');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(await screen.findByRole('spinbutton', { name: 'Maximum users' })).toHaveAccessibleDescription(
      /Set the maximum to 3 or more\. 3 people are in this event\./,
    );
    expect(onSaved).not.toHaveBeenCalled();
  });

  it('shows the creator-only refusal and disables Save event', async () => {
    stubApi({ [UPDATE_URL]: errorReply(403, 'not_creator') });
    const { user, onSaved } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('Only the creator of this event can do this.');
    expect(screen.getByRole('button', { name: 'Save event' })).toBeDisabled();
    expect(onSaved).not.toHaveBeenCalled();
  });

  it('shows the change text on a server failure and keeps the values', async () => {
    stubApi({ [UPDATE_URL]: errorReply(500, 'internal') });
    const { user } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The change was not saved. Nothing changed. Try again.',
    );
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('Board game night');
  });

  it('shows the no-connection text when the change cannot be sent', async () => {
    stubApi({ [UPDATE_URL]: () => Promise.reject(new TypeError('Failed to fetch')) });
    const { user } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Save event' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'We could not reach the server. Check your connection, then try again.',
    );
  });

  it('shows Saving... and disables the fields and both actions while the change is sent', async () => {
    const held = heldReply(reply(200, eventRecord()));
    stubApi({ [UPDATE_URL]: held.handler });
    const { user } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Save event' }));

    const busy = await screen.findByRole('button', { name: 'Saving...' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled();
    expect(screen.getByRole('textbox', { name: 'Name' })).toBeDisabled();
    held.release();
  });

  it('closes with Cancel and makes no request', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user, onCancel } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Cancel' }));

    expect(onCancel).toHaveBeenCalledTimes(1);
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('uses the local time of the input for the saved time, in UTC', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user, onSaved } = renderDialog();

    const time = screen.getByLabelText('Date and time');
    await user.clear(time);
    await user.type(time, '2026-12-09T18:45');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(api.bodies(UPDATE_URL)).toEqual([
      { name: 'Board game night', startsAt: utcOfLocal('2026-12-09T18:45'), maximumUsers: 5 },
    ]);
  });
});

const TEAM_SIZE_HINT = 'Players in both teams together. An even number from 2 to 50.';
const teamSize = () => screen.getByRole('spinbutton', { name: 'Team size' });
const maximum = () => screen.getByRole('spinbutton', { name: 'Maximum users' });
const save = () => screen.getByRole('button', { name: 'Save event' });

/** A football match with maximum 12 and team size 10, as screen 05 draws it. */
const MATCH = eventPage({ participants: [PETER, MIRA, BEN], maximumUsers: 12, kind: footballMatch(10) });

describe('edit event dialog: team size (REQ-T046, REQ-T019, AC-T015, AC-T033)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('shows Team size as the fourth field of a football match, filled with the stored size, and no type control', () => {
    renderDialog(MATCH);

    expect(teamSize()).toHaveValue(10);
    expect(teamSize()).toHaveAccessibleDescription(TEAM_SIZE_HINT);
    expect(teamSize()).toHaveAttribute('step', '2');
    expect(maximum().compareDocumentPosition(teamSize()) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.queryByRole('group', { name: 'Event type' })).not.toBeInTheDocument();
    expect(screen.queryByRole('radio')).not.toBeInTheDocument();
  });

  it('shows no Team size and no type control for an event with no type', () => {
    renderDialog();

    expect(screen.queryByRole('spinbutton', { name: 'Team size' })).not.toBeInTheDocument();
    expect(screen.queryByRole('radio')).not.toBeInTheDocument();
  });

  it('saves a changed team size with the other fields, and never a type', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord({ maximumUsers: 12 }, footballMatch(8))) });
    const { user, onSaved } = renderDialog(MATCH);

    await user.clear(teamSize());
    await user.type(teamSize(), '8');
    await user.click(save());

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(api.bodies(UPDATE_URL)).toEqual([{ name: 'Board game night', startsAt: FUTURE, maximumUsers: 12, teamSize: 8 }]);
  });

  it('asks for the team size when it is emptied, moves the focus to it, and sends nothing', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog(MATCH);

    await user.clear(teamSize());
    await user.click(save());

    expect(teamSize()).toHaveAccessibleDescription(/Enter the team size\./);
    expect(teamSize()).toHaveFocus();
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('refuses a team size that is not an even number from 2 to 50', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog(MATCH);

    await user.clear(teamSize());
    await user.type(teamSize(), '9');
    await user.click(save());

    expect(teamSize()).toHaveAccessibleDescription(/Enter an even number from 2 to 50\./);
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('shows a maximum lowered below the team size on Team size, and clears it when the maximum changes (U5)', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog(MATCH);
    const above = /The team size cannot be more than the maximum users\./;

    await user.clear(maximum());
    await user.type(maximum(), '8');
    await user.click(save());

    expect(teamSize()).toHaveAccessibleDescription(above);
    expect(teamSize()).toHaveFocus();
    expect(maximum()).not.toHaveAccessibleDescription(above);
    expect(api.count(UPDATE_URL)).toBe(0);

    await user.type(maximum(), '0');
    expect(teamSize()).toHaveAccessibleDescription(TEAM_SIZE_HINT);
  });

  it('saves a lower maximum and a lower team size together (spec section 5)', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord({ maximumUsers: 8 }, footballMatch(8))) });
    const { user, onSaved } = renderDialog(MATCH);

    await user.clear(maximum());
    await user.type(maximum(), '8');
    await user.click(save());
    await user.clear(teamSize());
    await user.type(teamSize(), '8');
    await user.click(save());

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(api.bodies(UPDATE_URL)).toEqual([{ name: 'Board game night', startsAt: FUTURE, maximumUsers: 8, teamSize: 8 }]);
  });

  it('shows only the maximum error while the maximum is not valid (U5)', async () => {
    const api = stubApi({ [UPDATE_URL]: reply(200, eventRecord()) });
    const { user } = renderDialog(MATCH);

    await user.clear(maximum());
    await user.type(maximum(), '1');
    await user.click(save());

    expect(maximum()).toHaveAccessibleDescription(/Enter a number from 2 to 50\./);
    expect(maximum()).toHaveFocus();
    expect(teamSize()).not.toHaveAttribute('aria-invalid');
    expect(api.count(UPDATE_URL)).toBe(0);
  });

  it('keeps the count on the maximum when the server refuses a maximum below the participants (unchanged)', async () => {
    stubApi({ [UPDATE_URL]: errorReply(409, 'max_below_participants') });
    const { user } = renderDialog(MATCH);

    await user.click(save());

    expect(await screen.findByRole('spinbutton', { name: 'Maximum users' })).toHaveAccessibleDescription(
      /Set the maximum to 3 or more\. 3 people are in this event\./,
    );
    expect(teamSize()).not.toHaveAttribute('aria-invalid');
  });

  it('disables Team size while the change is sent', async () => {
    const held = heldReply(reply(200, eventRecord({ maximumUsers: 12 }, footballMatch(10))));
    stubApi({ [UPDATE_URL]: held.handler });
    const { user } = renderDialog(MATCH);

    await user.click(save());

    expect(await screen.findByRole('button', { name: 'Saving...' })).toBeDisabled();
    expect(teamSize()).toBeDisabled();
    held.release();
  });
});

describe('edit event dialog: a match with a result (match-results REQ-M023, REQ-M065, UM12 (a), 04 state 2)', () => {
  beforeEach(() => {
    freezeClock();
  });

  const RESULT_DECLARED = 'A winner has been declared. Clear the result to change the time.';
  const matchWithResult = () =>
    eventPage({
      isCreator: true,
      startsAt: PAST,
      participants: [PETER, MIRA, BEN],
      kind: footballMatch(2),
      latestDraw: drawOf([teamMember(PETER)], [teamMember(MIRA)]),
      result: resultOf('A'),
    });

  it('shows 409 result_declared as the error of Date and time, with no alert, and keeps the values and Save event', async () => {
    const api = stubApi({ [UPDATE_URL]: errorReply(409, 'result_declared') });
    const { user, onSaved, onCancel } = renderDialog(matchWithResult());

    const time = screen.getByLabelText('Date and time');
    await user.clear(time);
    await user.type(time, '2026-12-09T18:00');
    await user.click(screen.getByRole('button', { name: 'Save event' }));

    const field = await screen.findByLabelText('Date and time');
    await vi.waitFor(() =>
      expect(field).toHaveAccessibleDescription(/A winner has been declared\. Clear the result to change the time\.$/),
    );
    expect(field).toHaveAttribute('aria-invalid', 'true');
    expect(field).toHaveValue('2026-12-09T18:00');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Save event' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Cancel' })).toHaveFocus();
    expect(onSaved).not.toHaveBeenCalled();
    expect(onCancel).not.toHaveBeenCalled();
    expect(api.bodies(UPDATE_URL)).toEqual([
      { name: 'Board game night', startsAt: utcOfLocal('2026-12-09T18:00'), maximumUsers: 5, teamSize: 2 },
    ]);
  });

  it('clears the error of Date and time when a field changes', async () => {
    stubApi({ [UPDATE_URL]: errorReply(409, 'result_declared') });
    const { user } = renderDialog(matchWithResult());
    const time = screen.getByLabelText('Date and time');
    await user.clear(time);
    await user.type(time, '2026-12-09T18:00');
    await user.click(screen.getByRole('button', { name: 'Save event' }));
    await screen.findByText(RESULT_DECLARED);

    await user.type(screen.getByRole('textbox', { name: 'Name' }), '!');

    expect(screen.queryByText(RESULT_DECLARED)).not.toBeInTheDocument();
    expect(screen.getByLabelText('Date and time')).not.toHaveAttribute('aria-invalid');
  });
});
