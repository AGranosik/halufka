import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createRef } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { DeleteEventDialog, LeaveEventDialog, RemoveParticipantDialog } from './EventConfirmDialogs';
import { BEN } from './testFixtures';

type Common = { busy: boolean; failure: string | null; onCancel: () => void; onConfirm: () => void };

function common(overrides: Partial<Common> = {}): Common {
  return { busy: false, failure: null, onCancel: vi.fn(), onConfirm: vi.fn(), ...overrides };
}

const dialog = () => screen.getByRole('dialog');

describe('leave event confirmation (REQ-E042, REQ-E024)', () => {
  it('asks the question, says what leaving does, and offers Leave event and Cancel', async () => {
    const props = common();
    const user = userEvent.setup();
    render(<LeaveEventDialog eventName="Board game night" returnFocusRef={createRef()} {...props} />);

    expect(within(dialog()).getByRole('heading', { name: 'Leave "Board game night"?' })).toBeInTheDocument();
    expect(dialog()).toHaveAccessibleDescription(
      'You will no longer take part in this event. You can join it again while it has a free seat and its time has not passed.',
    );
    await user.click(within(dialog()).getByRole('button', { name: 'Leave event' }));
    expect(props.onConfirm).toHaveBeenCalledTimes(1);
    await user.click(within(dialog()).getByRole('button', { name: 'Cancel' }));
    expect(props.onCancel).toHaveBeenCalledTimes(1);
  });

  it('shows Working... and disables both actions while the leave is sent', () => {
    render(<LeaveEventDialog eventName="Board game night" returnFocusRef={createRef()} {...common({ busy: true })} />);

    expect(within(dialog()).getByRole('button', { name: 'Working...' })).toBeDisabled();
    expect(within(dialog()).getByRole('button', { name: 'Cancel' })).toBeDisabled();
  });

  it('shows the failure inside the dialog', () => {
    render(
      <LeaveEventDialog
        eventName="Board game night"
        returnFocusRef={createRef()}
        {...common({ failure: 'The change was not saved. Nothing changed. Try again.' })}
      />,
    );

    expect(within(dialog()).getByRole('alert')).toHaveTextContent('The change was not saved. Nothing changed.');
  });
});

describe('remove participant confirmation (REQ-E042, REQ-E026)', () => {
  it('names the person, says they cannot join again, and offers Remove participant as the danger action', async () => {
    const props = common();
    const user = userEvent.setup();
    render(<RemoveParticipantDialog participant={BEN} returnFocusRef={createRef()} {...props} />);

    expect(within(dialog()).getByRole('heading', { name: 'Remove participant' })).toBeInTheDocument();
    expect(dialog()).toHaveAccessibleDescription(
      'Ben Carter will no longer take part in this event. They cannot join it again.',
    );
    const confirm = within(dialog()).getByRole('button', { name: 'Remove participant' });
    expect(confirm).toHaveClass('btn--danger');
    await user.click(confirm);
    expect(props.onConfirm).toHaveBeenCalledTimes(1);
  });
});

describe('delete event confirmation (REQ-E042, REQ-E038)', () => {
  it('names the event, says what deleting does to everyone, and offers Delete event as the danger action', async () => {
    const props = common();
    const user = userEvent.setup();
    render(<DeleteEventDialog eventName="Board game night" returnFocusRef={createRef()} {...props} />);

    expect(within(dialog()).getByRole('heading', { name: 'Delete "Board game night"?' })).toBeInTheDocument();
    expect(dialog()).toHaveAccessibleDescription(
      'Every member will stop seeing this event, and everyone who joined it will leave it.',
    );
    const confirm = within(dialog()).getByRole('button', { name: 'Delete event' });
    expect(confirm).toHaveClass('btn--danger');
    await user.click(confirm);
    expect(props.onConfirm).toHaveBeenCalledTimes(1);
  });

  it('shows Working... while the delete is sent', () => {
    render(<DeleteEventDialog eventName="Board game night" returnFocusRef={createRef()} {...common({ busy: true })} />);

    expect(within(dialog()).getByRole('button', { name: 'Working...' })).toBeDisabled();
  });
});
