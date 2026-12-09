import { useQueryClient } from '@tanstack/react-query';
import { useId, useState, type FormEvent, type ReactElement, type RefObject } from 'react';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';
import { ROOMS_COPY } from '../rooms/copy';
import type { EventPage, EventParticipant } from './api';
import { EVENTS_COPY } from './copy';
import { drawFailureText } from './failureMessages';
import { failureOf } from './failures';
import { eventKey, refreshEvent } from './queries';
import { selectAll, selectedIds, selectionStatus, toggleSelected, type DrawSelection } from './teamDraw';
import { useDrawTeams } from './useDrawTeams';

type DrawTeamsDialogProps = {
  roomId: number;
  eventId: number;
  /** The team size of the event as the page has it now, read again after a refusal (U4). */
  teamSize: number;
  /** The current participants, in the order of the page (U7), as the page has them now (U3). */
  participants: readonly EventParticipant[];
  viewerId: number;
  returnFocusRef: RefObject<HTMLElement | null>;
  /** Cancel, Escape, or a 404 (the event or the membership is gone, F-E7): the caller closes the dialog. */
  onCancel: () => void;
  /** Called after the draw is stored and the page is read again; the page then shows "Teams drawn.". */
  onDrawn: () => void;
};

function fullName(participant: EventParticipant): string {
  return `${participant.name} ${participant.surname}`;
}

/**
 * The "Draw teams" dialog of the event creator (REQ-T021, REQ-T022, REQ-T044, DT-9, DT-10). Every
 * current participant is checked when it opens; "Draw teams" is pressed only when exactly the team
 * size is checked. While the count is wrong the button stays focusable, aria-disabled and described
 * by the reason (U1, events D-E5); while the draw is sent it is really disabled. There is no
 * confirmation step. A refusal shows in the dialog; 403, 409 not_football_match and 409
 * result_declared (a winner was declared after the page was read, match-results UM13) are final, and
 * the page is read again when the dialog closes (U11, F11).
 */
export function DrawTeamsDialog(props: DrawTeamsDialogProps): ReactElement {
  const { roomId, eventId, teamSize, participants, viewerId, returnFocusRef, onCancel, onDrawn } = props;
  const formId = useId();
  const countId = useId();
  const checkId = useId();
  const fewId = useId();
  const client = useQueryClient();
  const draw = useDrawTeams(roomId, eventId);
  const [selection, setSelection] = useState<DrawSelection>(() => selectAll(participants));
  // The team size of the last submit: a 400 after which the page has another one is a changed size (U4).
  const [sentTeamSize, setSentTeamSize] = useState(teamSize);

  const failure = draw.isError ? failureOf(draw.error) : null;
  const busy = draw.isPending || draw.isSuccess;
  const final = failure === 'not_creator' || failure === 'not_football_match' || failure === 'result_declared';
  const { count, ready } = selectionStatus(selection, participants, teamSize);
  const tooFew = participants.length < teamSize;
  const blocked = !ready && !busy && !final;
  const reasonIds = tooFew ? `${checkId} ${fewId}` : checkId;
  const alertText = failure === null ? null : drawFailureText(failure, teamSize !== sentTeamSize);

  /** After a final refusal the page is read again, so it shows the event as the server has it now. */
  function close(): void {
    if (final) void refreshEvent(client, roomId, eventId);
    onCancel();
  }

  /**
   * After a refusal that read the page again, the people who left are dropped from the selection: a
   * newcomer, or someone who left and joined again, comes back unchecked (U3).
   */
  function keepCurrentParticipants(): void {
    const page = client.getQueryData<EventPage>(eventKey(roomId, eventId));
    if (page !== undefined) setSelection((current) => new Set(selectedIds(current, page.participants)));
  }

  function onSubmit(submitEvent: FormEvent<HTMLFormElement>): void {
    submitEvent.preventDefault();
    if (!ready || busy || final) return;
    setSentTeamSize(teamSize);
    draw.mutate(selectedIds(selection, participants), {
      onSuccess: onDrawn,
      onError: (error) => {
        const next = failureOf(error);
        if (next === 'not_found') onCancel();
        else if (next === 'selected_not_participant' || next === 'validation') keepCurrentParticipants();
      },
    });
  }

  return (
    <Dialog
      title={EVENTS_COPY.draw.title}
      busy={busy}
      failed={failure !== null}
      onDismiss={close}
      returnFocusRef={returnFocusRef}
      descriptionId={countId}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={close}>
            {ROOMS_COPY.form.cancel}
          </button>
          <button
            type="submit"
            form={formId}
            className="btn btn--primary"
            disabled={busy || final}
            aria-busy={busy}
            aria-disabled={blocked ? true : undefined}
            aria-describedby={blocked ? reasonIds : undefined}
          >
            {busy ? EVENTS_COPY.draw.drawing : EVENTS_COPY.draw.submit}
          </button>
        </>
      }
    >
      {alertText !== null && <Alert>{alertText}</Alert>}
      <form id={formId} className="form" noValidate onSubmit={onSubmit}>
        <ul className="pick-list" aria-label={EVENTS_COPY.participants.heading}>
          {participants.map((participant) => (
            <li key={participant.userId} className="pick-row">
              {/* The whole row is the label: the checkbox is named by the name, the login and "You". */}
              <label className="pick-row__label">
                <input
                  className="pick-row__input"
                  type="checkbox"
                  checked={selection.has(participant.userId)}
                  onChange={() => setSelection((current) => toggleSelected(current, participant.userId))}
                  disabled={busy || final}
                />
                <span className="pick-row__who">
                  <span className="pick-row__name">{fullName(participant)}</span>{' '}
                  <span className="pick-row__login">{participant.login}</span>
                </span>
                {participant.userId === viewerId && (
                  <>
                    {' '}
                    <span className="badge badge--you">{EVENTS_COPY.participants.you}</span>
                  </>
                )}
              </label>
            </li>
          ))}
        </ul>
        <div className="draw-status">
          <p className={ready ? 'draw-count draw-count--done' : 'draw-count'} id={countId} role="status">
            {EVENTS_COPY.draw.count(count, teamSize)}
          </p>
          {!ready && (
            <p className="reason" id={checkId}>
              {EVENTS_COPY.draw.check(teamSize)}
            </p>
          )}
          {tooFew && (
            <p className="reason" id={fewId}>
              {EVENTS_COPY.draw.tooFew(participants.length)}
            </p>
          )}
        </div>
      </form>
    </Dialog>
  );
}
