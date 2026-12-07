import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useRef, useState, type RefObject } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { Dialog } from './Dialog';

type HarnessProps = {
  initialOpen?: boolean;
  busy?: boolean;
  failed?: boolean;
  onDismiss?: () => void;
  onConfirm?: () => void;
};

/** A page with a trigger and the dialog opened from it, the way the app uses the dialog. */
function Harness({
  initialOpen = false,
  busy = false,
  failed = false,
  onDismiss = () => undefined,
  onConfirm = () => undefined,
}: HarnessProps) {
  const triggerRef = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(initialOpen);
  const dismiss = (): void => {
    onDismiss();
    setOpen(false);
  };
  return (
    <>
      <button ref={triggerRef} type="button" onClick={() => setOpen(true)}>
        Open page dialog
      </button>
      <p>Page text</p>
      {open ? (
        <Dialog
          title="Remove the room?"
          busy={busy}
          failed={failed}
          onDismiss={dismiss}
          returnFocusRef={triggerRef}
          actions={
            <>
              <button type="button" disabled={busy} onClick={dismiss}>
                Keep it
              </button>
              <button type="button" disabled={busy} onClick={onConfirm}>
                Remove
              </button>
            </>
          }
        >
          <p>This cannot be undone.</p>
          <label>
            Reason <input type="text" disabled={busy} />
          </label>
        </Dialog>
      ) : null}
    </>
  );
}

const dialog = () => screen.getByRole('dialog', { name: 'Remove the room?' });
const button = (name: string) => screen.getByRole('button', { name });
const trigger = () => button('Open page dialog');
const textbox = () => screen.getByRole('textbox', { name: 'Reason' });

/** The scrim is the element the dialog sits in: the area around it that a click can reach. */
function scrim(): HTMLElement {
  const parent = dialog().parentElement;
  if (parent === null) throw new Error('the dialog has no scrim');
  return parent;
}

describe('Dialog: the modal', () => {
  it('is a modal dialog named by its title and described by its body', () => {
    render(<Harness initialOpen />);
    expect(dialog()).toHaveAttribute('aria-modal', 'true');
    expect(dialog()).toHaveAccessibleDescription(/This cannot be undone\./);
    expect(dialog()).toHaveAttribute('aria-busy', 'false');
  });

  it('puts the focus on the first enabled button when it opens, the safe choice', () => {
    render(<Harness initialOpen />);
    expect(button('Keep it')).toHaveFocus();
  });

  it('closes on Escape, calls onDismiss, and returns the focus to the trigger', async () => {
    const user = userEvent.setup();
    const onDismiss = vi.fn();
    render(<Harness onDismiss={onDismiss} />);
    await user.click(trigger());
    expect(dialog()).toBeInTheDocument();

    await user.keyboard('{Escape}');

    expect(onDismiss).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(trigger()).toHaveFocus();
  });

  it('ignores Escape while busy', async () => {
    const user = userEvent.setup();
    const onDismiss = vi.fn();
    render(<Harness initialOpen busy onDismiss={onDismiss} />);
    await user.keyboard('{Escape}');
    expect(onDismiss).not.toHaveBeenCalled();
    expect(dialog()).toBeInTheDocument();
  });

  it('does nothing when the scrim is clicked, and keeps the focus where it was', async () => {
    const user = userEvent.setup();
    const onDismiss = vi.fn();
    render(<Harness initialOpen onDismiss={onDismiss} />);
    await user.click(scrim());
    expect(onDismiss).not.toHaveBeenCalled();
    expect(dialog()).toBeInTheDocument();
    expect(button('Keep it')).toHaveFocus();
  });

  it('is described by the chosen element only, when the caller names one', () => {
    const noTrigger: RefObject<HTMLElement | null> = { current: null };
    render(
      <Dialog
        title="Pick people"
        busy={false}
        failed={false}
        onDismiss={() => undefined}
        returnFocusRef={noTrigger}
        actions={null}
        descriptionId="pick-count"
      >
        <ul aria-label="People">
          <li>Ben Carter</li>
          <li>Mira Patel</li>
        </ul>
        <p id="pick-count">2 of 2 selected</p>
      </Dialog>,
    );
    const named = screen.getByRole('dialog', { name: 'Pick people' });
    expect(named).toHaveAccessibleDescription('2 of 2 selected');
    expect(named).toHaveAttribute('aria-describedby', 'pick-count');
  });

  it('keeps the whole body as the description when no element is named', () => {
    render(<Harness initialOpen />);
    const bodyId = screen.getByText('This cannot be undone.').parentElement?.id ?? '';
    expect(bodyId).not.toBe('');
    expect(dialog()).toHaveAttribute('aria-describedby', bodyId);
  });

  it('focuses the dialog itself when it has nothing to focus inside', () => {
    const noTrigger: RefObject<HTMLElement | null> = { current: null };
    render(
      <Dialog title="Notice" busy={false} failed={false} onDismiss={() => undefined} returnFocusRef={noTrigger} actions={null}>
        <p>Only text.</p>
      </Dialog>,
    );
    expect(screen.getByRole('dialog', { name: 'Notice' })).toHaveFocus();
  });
});

describe('Dialog: busy and failed', () => {
  it('moves the focus to the dialog while busy, disables the actions, and marks it busy', () => {
    const { rerender } = render(<Harness initialOpen />);
    rerender(<Harness initialOpen busy />);
    expect(dialog()).toHaveAttribute('aria-busy', 'true');
    expect(dialog()).toHaveFocus();
    expect(button('Keep it')).toBeDisabled();
    expect(button('Remove')).toBeDisabled();
  });

  it('gives the focus back to the safe choice when the busy action ends', () => {
    const { rerender } = render(<Harness initialOpen busy />);
    rerender(<Harness initialOpen />);
    expect(dialog()).toHaveAttribute('aria-busy', 'false');
    expect(button('Keep it')).toHaveFocus();
  });

  it('moves the focus back to the safe choice when the action fails, even if it never showed busy', async () => {
    const user = userEvent.setup();
    const { rerender } = render(<Harness initialOpen />);
    await user.click(textbox());
    expect(textbox()).toHaveFocus();

    rerender(<Harness initialOpen failed />);

    expect(button('Keep it')).toHaveFocus();
  });
});

describe('Dialog: keyboard focus', () => {
  it('keeps Tab and Shift+Tab inside the dialog, wrapping at both ends', async () => {
    const user = userEvent.setup();
    render(<Harness initialOpen />);
    expect(button('Keep it')).toHaveFocus();

    await user.tab();
    expect(button('Remove')).toHaveFocus();
    await user.tab();
    expect(textbox()).toHaveFocus();
    await user.tab({ shift: true });
    expect(button('Remove')).toHaveFocus();
    await user.tab({ shift: true });
    expect(button('Keep it')).toHaveFocus();
  });

  it('moves the focus from the dialog itself to the first control on Tab and to the last on Shift+Tab', async () => {
    const user = userEvent.setup();
    render(<Harness initialOpen />);
    await user.click(screen.getByRole('heading', { name: 'Remove the room?' }));
    expect(dialog()).toHaveFocus();

    await user.tab();
    expect(textbox()).toHaveFocus();

    await user.click(screen.getByRole('heading', { name: 'Remove the room?' }));
    await user.tab({ shift: true });
    expect(button('Remove')).toHaveFocus();
  });

  it('keeps the focus on the dialog when there is no enabled control to move to', async () => {
    const user = userEvent.setup();
    render(<Harness initialOpen busy />);
    expect(dialog()).toHaveFocus();
    await user.tab();
    expect(dialog()).toHaveFocus();
    await user.tab({ shift: true });
    expect(dialog()).toHaveFocus();
  });
});

describe('Dialog: the page behind it', () => {
  it('makes the page inert while it is open, and gives it back when it closes', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    await user.click(trigger());
    expect(trigger().closest('[inert]')).not.toBeNull();
    expect(screen.getByText('Page text').closest('[inert]')).not.toBeNull();
    expect(dialog().closest('[inert]')).toBeNull();

    await user.keyboard('{Escape}');

    expect(trigger().closest('[inert]')).toBeNull();
    expect(screen.getByText('Page text').closest('[inert]')).toBeNull();
  });

  it('leaves alone what was inert before the dialog opened', async () => {
    const user = userEvent.setup();
    const already = document.createElement('div');
    already.setAttribute('inert', '');
    document.body.append(already);
    try {
      render(<Harness />);
      await user.click(trigger());
      await user.keyboard('{Escape}');
      expect(already).toHaveAttribute('inert');
    } finally {
      already.remove();
    }
  });

  it('closes without error when there was no trigger to return the focus to', () => {
    const noTrigger: RefObject<HTMLElement | null> = { current: null };
    const { unmount } = render(
      <Dialog title="Notice" busy={false} failed={false} onDismiss={() => undefined} returnFocusRef={noTrigger} actions={null}>
        <p>Only text.</p>
      </Dialog>,
    );
    expect(() => {
      unmount();
    }).not.toThrow();
    expect(document.querySelector('[inert]')).toBeNull();
  });
});
