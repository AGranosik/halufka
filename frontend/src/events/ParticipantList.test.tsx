import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { ParticipantList } from './ParticipantList';
import { ANNA_CREATOR, BEN, MIRA, PETER } from './testFixtures';

const VIEWER = 7;
const ROWS = [ANNA_CREATOR, BEN, MIRA];

const rows = () => within(screen.getByRole('list', { name: 'Participants' })).getAllByRole('listitem');

describe('participant list (REQ-E067, REQ-E068)', () => {
  it('shows the rows in the order given, with Creator on the creator row and You on the viewer row', () => {
    render(
      <ParticipantList
        participants={ROWS}
        viewerId={VIEWER}
        canRemove={false}
        removalPassed={false}
        removingId={null}
        onRemove={vi.fn()}
      />,
    );

    const items = rows();
    expect(items).toHaveLength(3);
    expect(items[0]).toHaveTextContent('Anna Kovacs');
    expect(items[0]).toHaveTextContent('anna.k');
    expect(items[0]).toHaveTextContent('Creator');
    expect(items[0]).toHaveTextContent('You');
    expect(items[1]).toHaveTextContent('Ben Carter');
    expect(items[1]).not.toHaveTextContent('You');
  });

  it('shows no Remove control when the viewer cannot remove anyone (rule A)', () => {
    render(
      <ParticipantList
        participants={ROWS}
        viewerId={VIEWER}
        canRemove={false}
        removalPassed={false}
        removingId={null}
        onRemove={vi.fn()}
      />,
    );

    expect(screen.queryByRole('button', { name: /^Remove/ })).not.toBeInTheDocument();
  });

  it('shows Remove on every row but the creator row, with the person name for a screen reader', () => {
    render(
      <ParticipantList
        participants={ROWS}
        viewerId={VIEWER}
        canRemove
        removalPassed={false}
        removingId={null}
        onRemove={vi.fn()}
      />,
    );

    expect(screen.getByRole('button', { name: 'Remove Ben Carter' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Remove Mira Patel' })).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Remove Anna Kovacs' })).not.toBeInTheDocument();
  });

  it('passes the participant and the button to onRemove when Remove is pressed', async () => {
    const onRemove = vi.fn();
    const user = userEvent.setup();
    render(
      <ParticipantList
        participants={[PETER, BEN]}
        viewerId={VIEWER}
        canRemove
        removalPassed={false}
        removingId={null}
        onRemove={onRemove}
      />,
    );

    await user.click(screen.getByRole('button', { name: 'Remove Ben Carter' }));

    expect(onRemove).toHaveBeenCalledWith(BEN, expect.any(HTMLButtonElement));
  });

  it('disables each Remove after the time, describes it with the one reason above the list, and does not act', async () => {
    const onRemove = vi.fn();
    const user = userEvent.setup();
    render(
      <ParticipantList
        participants={ROWS}
        viewerId={VIEWER}
        canRemove
        removalPassed
        removingId={null}
        onRemove={onRemove}
      />,
    );

    const remove = screen.getByRole('button', { name: 'Remove Ben Carter' });
    expect(remove).toHaveAttribute('aria-disabled', 'true');
    expect(remove).toHaveAccessibleDescription('This event has passed. Participants can no longer be removed.');
    expect(screen.getAllByText('This event has passed. Participants can no longer be removed.')).toHaveLength(1);
    await user.click(remove);
    expect(onRemove).not.toHaveBeenCalled();
  });

  it('shows Removing... on the row being removed, and keeps it disabled', () => {
    render(
      <ParticipantList
        participants={ROWS}
        viewerId={VIEWER}
        canRemove
        removalPassed={false}
        removingId={BEN.userId}
        onRemove={vi.fn()}
      />,
    );

    const busy = screen.getByRole('button', { name: 'Removing... Ben Carter' });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(screen.getByRole('button', { name: 'Remove Mira Patel' })).toBeEnabled();
  });
});
