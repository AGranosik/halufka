import { useQueryClient } from '@tanstack/react-query';
import { useId, useState, type FormEvent, type ReactElement, type RefObject } from 'react';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';
import { ROOMS_COPY } from '../rooms/copy';
import type { EventPage, MatchResult, TeamDraw, TeamMember, TeamName } from './api';
import { EVENTS_COPY } from './copy';
import { resultFailureText } from './failureMessages';
import { failureOf } from './failures';
import { canSave, choicesOf, initialChoice, outcomeOf, requestOf, type ResultChoice, type ResultOutcome } from './matchResult';
import { eventKey, refreshEvent } from './queries';
import { useDeclareResult } from './useDeclareResult';

type DeclareWinnerDialogProps = {
  roomId: number;
  eventId: number;
  /** The latest draw as the page has it now: a read after a refusal shows its teams here (handoff 10.6). */
  latestDraw: TeamDraw;
  /** The current result as the page has it now, or null; "No result" is offered only with one. */
  result: MatchResult | null;
  returnFocusRef: RefObject<HTMLElement | null>;
  /** Cancel, Escape, or a 404 (the event or the membership is gone, F-E7): the caller closes the dialog. */
  onCancel: () => void;
  /**
   * Called after the result is stored and the page is read again, with what the request did: the page
   * then shows "Result saved." or "Result cleared.", or no notice when nothing changed (REQ-M063).
   */
  onSaved: (outcome: ResultOutcome) => void;
};

/** The players line of a team: its members in the order of the team card (UM8 (b)). */
function playersOf(members: readonly TeamMember[]): string {
  if (members.length === 0) return EVENTS_COPY.teams.noMembers;
  return members.map((member) => `${member.name} ${member.surname}`).join(', ');
}

type TeamOptionProps = {
  team: TeamName;
  label: string;
  members: readonly TeamMember[];
  groupName: string;
  chosen: boolean;
  disabled: boolean;
  onChoose: (team: TeamName) => void;
};

/**
 * "Team A" or "Team B" with its players on a second line. The line is hidden from the radio's name
 * and is its description instead, so the radio is named "Team A" (DM-7, handoff 10.8 item 3).
 */
function TeamOption({ team, label, members, groupName, chosen, disabled, onChoose }: TeamOptionProps): ReactElement {
  const descId = useId();
  return (
    <label className="choice choice--described">
      <input
        className="choice__input"
        type="radio"
        name={groupName}
        value={team}
        checked={chosen}
        onChange={() => onChoose(team)}
        disabled={disabled}
        aria-describedby={descId}
      />
      <span className="choice__text">
        <span>{label}</span>
        <span className="choice__desc" id={descId} aria-hidden="true">
          {playersOf(members)}
        </span>
      </span>
    </label>
  );
}

/**
 * The "Declare winner" dialog of the event creator (match-results REQ-M061, DM-7, UM8 to UM11). The
 * choices are Team A and Team B of the latest draw, and "No result" while the match has a result. The
 * current result is chosen when it opens; with none, nothing is, and "Save result" stays focusable,
 * aria-disabled and without a reason until a team is chosen (OQ-M16 (a), UM9). There is no
 * confirmation step. A refusal shows in the dialog; 403 not_creator and 409 no_draw are final, and the
 * page is read again when the dialog closes (handoff 10.2).
 */
export function DeclareWinnerDialog(props: DeclareWinnerDialogProps): ReactElement {
  const { roomId, eventId, latestDraw, result, returnFocusRef, onCancel, onSaved } = props;
  const formId = useId();
  const groupName = useId();
  const client = useQueryClient();
  const declare = useDeclareResult(roomId, eventId);
  const [choice, setChoice] = useState<ResultChoice | null>(() => initialChoice(result));

  const failure = declare.isError ? failureOf(declare.error) : null;
  const busy = declare.isPending || declare.isSuccess;
  const final = failure === 'not_creator' || failure === 'no_draw';
  const ready = canSave(choice, result);
  const blocked = !ready && !busy && !final;
  const alertText = failure === null ? null : resultFailureText(failure);
  const locked = busy || final;
  const [teamA, teamB] = latestDraw.teams;

  /** After a final refusal the page is read again, so it shows the event as the server has it now. */
  function close(): void {
    if (final) void refreshEvent(client, roomId, eventId);
    onCancel();
  }

  /** After 409 draw_not_latest the event was read again: the choice starts again from its result. */
  function chooseCurrentResult(): void {
    const page = client.getQueryData<EventPage>(eventKey(roomId, eventId));
    if (page !== undefined) setChoice(initialChoice(page.result));
  }

  function onSubmit(submitEvent: FormEvent<HTMLFormElement>): void {
    submitEvent.preventDefault();
    if (choice === null || !ready || busy || final) return;
    const before = result;
    declare.mutate(requestOf(choice, latestDraw), {
      onSuccess: (after) => onSaved(outcomeOf(before, after)),
      onError: (error) => {
        const next = failureOf(error);
        if (next === 'not_found') onCancel();
        else if (next === 'draw_not_latest') chooseCurrentResult();
      },
    });
  }

  return (
    <Dialog
      title={EVENTS_COPY.resultDialog.title}
      busy={busy}
      failed={failure !== null}
      onDismiss={close}
      returnFocusRef={returnFocusRef}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={close}>
            {ROOMS_COPY.form.cancel}
          </button>
          <button
            type="submit"
            form={formId}
            className="btn btn--primary"
            disabled={locked}
            aria-busy={busy}
            aria-disabled={blocked ? true : undefined}
          >
            {busy ? EVENTS_COPY.edit.saving : EVENTS_COPY.resultDialog.submit}
          </button>
        </>
      }
    >
      {alertText !== null && <Alert>{alertText}</Alert>}
      <form id={formId} className="form" noValidate onSubmit={onSubmit}>
        {/* No legend, so no new text: the group is named by the dialog title (handoff 10.8 item 2). */}
        <fieldset className="choice-group" aria-label={EVENTS_COPY.resultDialog.title} disabled={locked}>
          <TeamOption
            team="A"
            label={EVENTS_COPY.teams.teamA}
            members={teamA.members}
            groupName={groupName}
            chosen={choice === 'A'}
            disabled={locked}
            onChoose={setChoice}
          />
          <TeamOption
            team="B"
            label={EVENTS_COPY.teams.teamB}
            members={teamB.members}
            groupName={groupName}
            chosen={choice === 'B'}
            disabled={locked}
            onChoose={setChoice}
          />
          {choicesOf(result).includes('none') && (
            <label className="choice">
              <input
                className="choice__input"
                type="radio"
                name={groupName}
                value="none"
                checked={choice === 'none'}
                onChange={() => setChoice('none')}
                disabled={locked}
              />
              {EVENTS_COPY.resultDialog.none}
            </label>
          )}
        </fieldset>
      </form>
    </Dialog>
  );
}
