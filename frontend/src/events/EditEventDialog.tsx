import { useId, useRef, useState, type FormEvent, type ReactElement, type RefObject } from 'react';
import { Alert } from '../components/Alert';
import { Dialog } from '../components/Dialog';
import { ROOMS_COPY } from '../rooms/copy';
import type { EventPage } from './api';
import { EVENTS_COPY } from './copy';
import {
  MAX_TEAM_SIZE,
  MIN_TEAM_SIZE,
  checkEventForm,
  clearFieldError,
  firstErrorField,
  toEventChanges,
  toLocalInputValue,
  type EventField,
  type EventFieldErrors,
  type EventFormValues,
  type EventKindValues,
} from './eventForm';
import { changeFailureText, teamSizeErrorText } from './failureMessages';
import { failureOf } from './failures';
import { FormField } from './FormField';
import { zoneNameOf } from './eventTiming';
import { useNow } from './useNow';
import { useUpdateEvent } from './useUpdateEvent';

type EditEventDialogProps = {
  roomId: number;
  event: EventPage;
  returnFocusRef: RefObject<HTMLElement | null>;
  onCancel: () => void;
  /** Called after the change is saved; the page then shows "Event saved." (REQ-E071). */
  onSaved: () => void;
};

function nameMessage(error: NonNullable<EventFieldErrors['name']>): string {
  if (error.error === 'empty') return EVENTS_COPY.error.nameEmpty;
  if (error.error === 'too_long') return EVENTS_COPY.error.nameLong(error.count);
  return EVENTS_COPY.error.nameChars;
}

/** The changed time: in the past (refused), or not a time at all (asked for). */
function startsAtMessage(error: NonNullable<EventFieldErrors['startsAt']>): string {
  return error === 'past' ? EVENTS_COPY.error.timePast : EVENTS_COPY.error.timeMissing;
}

/**
 * The edit dialog of the event (REQ-E070, REQ-E033 to REQ-E036). It has no confirmation step
 * (REQ-E042). The checks of the create form run before submit; the time is checked only when it
 * was changed (REQ-E034). The server's refusals show where they belong: a maximum below the
 * participants on the maximum field, a new time while the match has a result on the time field
 * (match-results REQ-M023, UM12 (a)), a refused creator and the other failures in an alert. No result
 * is shown or checked before the submit (UM14 (a)). The type is not shown and cannot change; a
 * football match has its team size as the fourth field (REQ-T046).
 */
export function EditEventDialog({ roomId, event, returnFocusRef, onCancel, onSaved }: EditEventDialogProps): ReactElement {
  const formId = useId();
  const now = useNow();
  const update = useUpdateEvent(roomId, event.id);
  const [values, setValues] = useState<EventFormValues>(() => ({
    name: event.name,
    startsAt: toLocalInputValue(event.startsAt),
    maximumUsers: String(event.maximumUsers),
  }));
  const [teamSize, setTeamSize] = useState(() => (event.type === null ? '' : String(event.teamSize)));
  const [errors, setErrors] = useState<EventFieldErrors>({});
  const nameRef = useRef<HTMLInputElement>(null);
  const startsAtRef = useRef<HTMLInputElement>(null);
  const maximumRef = useRef<HTMLInputElement>(null);
  const teamSizeRef = useRef<HTMLInputElement>(null);
  const fieldRefs: Record<EventField, RefObject<HTMLInputElement | null>> = {
    name: nameRef,
    startsAt: startsAtRef,
    maximumUsers: maximumRef,
    teamSize: teamSizeRef,
  };

  const failure = update.isError ? failureOf(update.error) : null;
  const busy = update.isPending || update.isSuccess;
  const refused = failure === 'not_creator';
  const belowParticipants = failure === 'max_below_participants';
  const resultDeclared = failure === 'result_declared';
  const fieldRefusal = belowParticipants || resultDeclared;
  const alertText = failure === null || fieldRefusal || failure === 'session' ? null : changeFailureText(failure);

  /** A change clears the field's own error (and a team size above the maximum, U5), and the alert. */
  function changed(field: EventField): void {
    setErrors((current) => clearFieldError(current, field));
    if (failure !== null) update.reset();
  }

  function edit(field: keyof EventFormValues, value: string): void {
    setValues((current) => ({ ...current, [field]: value }));
    changed(field);
  }

  function editTeamSize(value: string): void {
    setTeamSize(value);
    changed('teamSize');
  }

  function onSubmit(submitEvent: FormEvent<HTMLFormElement>): void {
    submitEvent.preventDefault();
    const kind: EventKindValues = event.type === null ? { type: null } : { type: event.type, teamSize };
    const checked = checkEventForm(values, { now: new Date(), storedStartsAt: event.startsAt }, kind);
    if (!checked.ok) {
      setErrors(checked.errors);
      const first = firstErrorField(checked.errors);
      if (first !== undefined) fieldRefs[first].current?.focus();
      return;
    }
    update.mutate(toEventChanges(checked.draft), { onSuccess: onSaved });
  }

  const startsAtError = errors.startsAt
    ? startsAtMessage(errors.startsAt)
    : resultDeclared
      ? EVENTS_COPY.error.resultDeclaredTime
      : undefined;

  const maximumError = errors.maximumUsers
    ? EVENTS_COPY.error.maximumRange
    : belowParticipants
      ? EVENTS_COPY.error.maximumBelow(event.participantCount)
      : undefined;

  return (
    <Dialog
      title={EVENTS_COPY.edit.title}
      busy={busy}
      failed={failure !== null}
      onDismiss={onCancel}
      returnFocusRef={returnFocusRef}
      actions={
        <>
          <button type="button" className="btn btn--secondary" disabled={busy} onClick={onCancel}>
            {ROOMS_COPY.form.cancel}
          </button>
          <button
            type="submit"
            form={formId}
            className="btn btn--primary"
            disabled={busy || refused}
            aria-busy={busy}
          >
            {busy ? EVENTS_COPY.edit.saving : EVENTS_COPY.edit.submit}
          </button>
        </>
      }
    >
      {alertText !== null && <Alert>{alertText}</Alert>}
      <form id={formId} className="form" noValidate onSubmit={onSubmit}>
        <FormField
          ref={nameRef}
          label={EVENTS_COPY.form.name}
          name="name"
          type="text"
          autoComplete="off"
          value={values.name}
          onChange={(value) => edit('name', value)}
          hint={EVENTS_COPY.form.nameHint}
          error={errors.name ? nameMessage(errors.name) : undefined}
          disabled={busy}
        />
        <FormField
          ref={startsAtRef}
          label={EVENTS_COPY.form.startsAt}
          name="startsAt"
          type="datetime-local"
          value={values.startsAt}
          onChange={(value) => edit('startsAt', value)}
          hint={EVENTS_COPY.form.startsAtHint(zoneNameOf(now))}
          error={startsAtError}
          disabled={busy}
        />
        <FormField
          ref={maximumRef}
          label={EVENTS_COPY.form.maximum}
          name="maximumUsers"
          type="number"
          inputMode="numeric"
          min={2}
          max={50}
          value={values.maximumUsers}
          onChange={(value) => edit('maximumUsers', value)}
          hint={EVENTS_COPY.form.maximumHint}
          error={maximumError}
          disabled={busy}
        />
        {event.type !== null && (
          <FormField
            ref={teamSizeRef}
            label={EVENTS_COPY.form.teamSize}
            name="teamSize"
            type="number"
            inputMode="numeric"
            min={MIN_TEAM_SIZE}
            max={MAX_TEAM_SIZE}
            step={2}
            value={teamSize}
            onChange={editTeamSize}
            hint={EVENTS_COPY.form.teamSizeHint}
            error={errors.teamSize ? teamSizeErrorText(errors.teamSize) : undefined}
            disabled={busy}
          />
        )}
      </form>
    </Dialog>
  );
}
