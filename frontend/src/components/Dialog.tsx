import { useEffect, useId, useRef, type KeyboardEvent, type MouseEvent, type ReactElement, type ReactNode, type RefObject } from 'react';
import { createPortal } from 'react-dom';

export type DialogProps = {
  title: string;
  /** The body. Its text is the dialog's description for assistive technology. */
  children: ReactNode;
  /** The buttons, in Tab order. The first enabled control is the safe choice and takes the focus. */
  actions: ReactNode;
  /** True while an action runs. The focus stays on the dialog and Escape does nothing. The caller disables its actions. */
  busy: boolean;
  /** True after a failed action. The focus goes back to the safe choice. */
  failed: boolean;
  /** Escape, when not busy. The caller closes the dialog. */
  onDismiss: () => void;
  /** Takes the focus back when the dialog closes. */
  returnFocusRef: RefObject<HTMLElement | null>;
  /**
   * The id of the element in the body that describes the dialog, for a body that is too long to be
   * read out on opening (a list of people). Without it, the whole body describes the dialog.
   */
  descriptionId?: string;
};

/** What Tab can reach inside the dialog. The dialog itself (tabIndex -1) is not a stop. */
const TAB_STOPS =
  'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])';

const ENABLED_BUTTON = 'button:not([disabled])';

/** A radio button with a name, which belongs to the group of the radios with that name in its form. */
function isGroupedRadio(element: Element | null): element is HTMLInputElement {
  return element instanceof HTMLInputElement && element.type === 'radio' && element.name !== '';
}

/**
 * The one stop of the radio group of `radio` among `candidates`: its checked radio, or its first one
 * when none is checked, as in the browser (the arrow keys move between the radios, natively).
 */
function groupStop(candidates: readonly HTMLElement[], radio: HTMLInputElement): HTMLElement {
  const group = candidates.filter(
    (candidate) => isGroupedRadio(candidate) && candidate.name === radio.name && candidate.form === radio.form,
  );
  return group.find((candidate) => isGroupedRadio(candidate) && candidate.checked) ?? group[0] ?? radio;
}

/**
 * The Tab stops of the dialog in document order. A radio group is one stop (match-results handoff
 * 10.8, item 1); a radio with no name is its own group. Nothing else differs from TAB_STOPS.
 */
function tabStops(dialog: HTMLElement): HTMLElement[] {
  const candidates = [...dialog.querySelectorAll<HTMLElement>(TAB_STOPS)];
  return candidates.filter((candidate) => !isGroupedRadio(candidate) || groupStop(candidates, candidate) === candidate);
}

/**
 * The stop that the focus is on. A radio that is not the stop of its group (focused by a click or a
 * script) counts as its group's stop, so Tab leaves the group from there.
 */
function currentStop(dialog: HTMLElement): Element | null {
  const active = document.activeElement;
  if (!isGroupedRadio(active)) return active;
  return groupStop([...dialog.querySelectorAll<HTMLElement>(TAB_STOPS)], active);
}

/** Where Tab goes next, wrapping around; `from` is -1 when the focus is on no stop. */
function nextIndex(from: number, step: 1 | -1, count: number): number {
  if (from < 0) return step === 1 ? 0 : count - 1;
  return (from + step + count) % count;
}

/**
 * Puts everything beside `layer` in the body (the app, header included) out of reach.
 * Returns the way back, which leaves alone what was inert already.
 */
function makeRestInert(layer: Element | null): () => void {
  const rest = [...document.body.children].filter((element) => element !== layer && !element.hasAttribute('inert'));
  rest.forEach((element) => element.setAttribute('inert', ''));
  return () => rest.forEach((element) => element.removeAttribute('inert'));
}

/**
 * A modal dialog. The focus moves in, stays in, and returns to the trigger; Escape dismisses
 * it. The page behind it is inert. A click outside does nothing.
 */
export function Dialog(props: DialogProps): ReactElement {
  const { title, children, actions, busy, failed, onDismiss, returnFocusRef, descriptionId } = props;
  const scrimRef = useRef<HTMLDivElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);
  const actionsRef = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const textId = useId();

  useEffect(() => {
    const trigger = returnFocusRef.current;
    const restore = makeRestInert(scrimRef.current);
    return () => {
      // In this order: an inert element cannot take the focus.
      restore();
      trigger?.focus();
    };
  }, [returnFocusRef]);

  // The safe choice (the first enabled action) has the focus, on opening and after a failure.
  // While busy, or with no enabled action, the focus goes to the dialog itself. (A fast failure
  // may never render as busy, so `failed` is a dependency too.)
  useEffect(() => {
    const safeChoice = busy ? undefined : actionsRef.current?.querySelector<HTMLElement>(ENABLED_BUTTON);
    (safeChoice ?? dialogRef.current)?.focus();
  }, [busy, failed]);

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>): void {
    if (event.key === 'Escape' && !busy) onDismiss();
    if (event.key !== 'Tab') return;
    event.preventDefault();
    const stops = tabStops(event.currentTarget);
    const current = currentStop(event.currentTarget);
    const from = stops.findIndex((stop) => stop === current);
    stops[nextIndex(from, event.shiftKey ? -1 : 1, stops.length)]?.focus();
  }

  /** A click beside the dialog must not drop the focus out of it. */
  function onScrimMouseDown(event: MouseEvent): void {
    if (event.target === event.currentTarget) event.preventDefault();
  }

  return createPortal(
    <div ref={scrimRef} className="scrim scrim--modal" onMouseDown={onScrimMouseDown}>
      <div
        ref={dialogRef}
        className="dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={descriptionId ?? textId}
        aria-busy={busy}
        tabIndex={-1}
        onKeyDown={onKeyDown}
      >
        <h2 id={titleId}>{title}</h2>
        <div id={textId}>{children}</div>
        <div ref={actionsRef} className="btn-row">
          {actions}
        </div>
      </div>
    </div>,
    document.body,
  );
}
