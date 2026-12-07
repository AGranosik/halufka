import { useRef, useState, type FormEvent, type ReactElement, type RefObject } from 'react';
import { Link, useParams } from 'react-router';
import { PATHS, roomPath } from '../app/paths';
import { Alert } from '../components/Alert';
import { Screen } from '../components/Screen';
import { FailureAlert } from '../rooms/FailureAlert';
import { ROOMS_COPY } from '../rooms/copy';
import { ResultCard } from '../rooms/ResultCard';
import { useRoom } from '../rooms/queries';
import { FOOTBALL_MATCH, type EventType } from './api';
import { EVENTS_COPY } from './copy';
import {
  MAX_TEAM_SIZE,
  MIN_TEAM_SIZE,
  checkEventForm,
  clearFieldError,
  firstErrorField,
  type EventField,
  type EventFieldErrors,
  type EventFormValues,
  type EventKindValues,
} from './eventForm';
import { createFailureText, loadFailureText, teamSizeErrorText } from './failureMessages';
import { failureOf } from './failures';
import { FormField } from './FormField';
import { parsePositiveId } from './routeIds';
import { useCreateEvent } from './useCreateEvent';
import { useNow } from './useNow';
import { zoneNameOf } from './eventTiming';
import './events.css';

/** The room is not there, or the user is not a member of it: the rooms page text (REUSED, OQ-E72). */
function RoomUnavailable(): ReactElement {
  return (
    <ResultCard
      title={ROOMS_COPY.notAvailable.title}
      body={ROOMS_COPY.notAvailable.body}
      action={{ label: ROOMS_COPY.common.goToRooms, to: PATHS.rooms }}
    />
  );
}

/** The text of the first error of the name field (REQ-E008, REQ-E075). */
function nameMessage(error: NonNullable<EventFieldErrors['name']>): string {
  if (error.error === 'empty') return EVENTS_COPY.error.nameEmpty;
  if (error.error === 'too_long') return EVENTS_COPY.error.nameLong(error.count);
  return EVENTS_COPY.error.nameChars;
}

/** The text of the start time error (REQ-E010, REQ-E014): a time in the past, or none entered. */
function startsAtMessage(error: NonNullable<EventFieldErrors['startsAt']>): string {
  return error === 'past' ? EVENTS_COPY.error.timePast : EVENTS_COPY.error.timeMissing;
}

type CreateEventFormProps = { roomId: number; roomName: string };

/**
 * The form of the create page (REQ-E041, REQ-E075, REQ-T040). The fields start empty (no default is
 * given by the spec, open item 7) and the event type starts as "No type". The checks run before
 * submit and the server checks again. A failed create keeps every value, so the same button can be
 * pressed again.
 */
function CreateEventForm({ roomId, roomName }: CreateEventFormProps): ReactElement {
  const now = useNow();
  const { create, busy, failure, reset } = useCreateEvent(roomId);
  const [values, setValues] = useState<EventFormValues>({ name: '', startsAt: '', maximumUsers: '' });
  const [type, setType] = useState<EventType | null>(null);
  // Kept while "No type" is chosen, so choosing "Football match" again shows it (U6).
  const [teamSize, setTeamSize] = useState('');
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

  if (failure === 'not_found') return <RoomUnavailable />;

  /** A change clears the field's own error, and the alert of a failed create. */
  function changed(field: EventField): void {
    setErrors((current) => clearFieldError(current, field));
    if (failure !== null) reset();
  }

  function edit(field: keyof EventFormValues, value: string): void {
    setValues((current) => ({ ...current, [field]: value }));
    changed(field);
  }

  function editTeamSize(value: string): void {
    setTeamSize(value);
    changed('teamSize');
  }

  /** Either choice removes the team size error: the field is removed, or shown again without it (U6). */
  function chooseType(next: EventType | null): void {
    setType(next);
    changed('teamSize');
  }

  function onSubmit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    const kind: EventKindValues = type === null ? { type: null } : { type, teamSize };
    const checked = checkEventForm(values, { now: new Date() }, kind);
    if (!checked.ok) {
      setErrors(checked.errors);
      const first = firstErrorField(checked.errors);
      if (first !== undefined) fieldRefs[first].current?.focus();
      return;
    }
    create(checked.draft);
  }

  const alertText = failure === null || failure === 'session' ? null : createFailureText(failure);

  return (
    <Screen>
      <section className="card">
        <Link className="back-link" to={roomPath(roomId)}>
          {EVENTS_COPY.back(roomName)}
        </Link>
        <h1>{EVENTS_COPY.form.title}</h1>
        {alertText !== null && <Alert>{alertText}</Alert>}
        <form className="form" noValidate onSubmit={onSubmit}>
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
            error={errors.startsAt ? startsAtMessage(errors.startsAt) : undefined}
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
            error={errors.maximumUsers ? EVENTS_COPY.error.maximumRange : undefined}
            disabled={busy}
          />
          <fieldset className="choice-group" disabled={busy}>
            <legend className="choice-group__legend">{EVENTS_COPY.form.type}</legend>
            <label className="choice">
              <input
                className="choice__input"
                type="radio"
                name="type"
                value=""
                checked={type === null}
                onChange={() => chooseType(null)}
              />
              {EVENTS_COPY.form.typeNone}
            </label>
            <label className="choice">
              <input
                className="choice__input"
                type="radio"
                name="type"
                value={FOOTBALL_MATCH}
                checked={type === FOOTBALL_MATCH}
                onChange={() => chooseType(FOOTBALL_MATCH)}
              />
              {EVENTS_COPY.type.footballMatch}
            </label>
            {type === FOOTBALL_MATCH && (
              <div className="choice-reveal">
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
              </div>
            )}
          </fieldset>
          <div className="actions">
            <button type="submit" className="btn btn--primary" disabled={busy} aria-busy={busy}>
              {busy ? EVENTS_COPY.form.submitting : EVENTS_COPY.form.submit}
            </button>
            {busy ? (
              <button type="button" className="btn btn--secondary" disabled>
                {ROOMS_COPY.form.cancel}
              </button>
            ) : (
              <Link className="btn btn--secondary" to={roomPath(roomId)}>
                {ROOMS_COPY.form.cancel}
              </Link>
            )}
          </div>
        </form>
      </section>
    </Screen>
  );
}

/** The room of the create page: read first, so that a non-member sees the rooms text before the form. */
function CreateEventRoute({ roomId }: { roomId: number }): ReactElement {
  const room = useRoom(roomId);

  if (room.isError) {
    const failure = failureOf(room.error);
    if (failure === 'not_found') return <RoomUnavailable />;
    return (
      <Screen>
        <section className="card">
          <FailureAlert
            title={ROOMS_COPY.room.errorTitle}
            text={loadFailureText(failure)}
            onRetry={() => void room.refetch()}
          />
        </section>
      </Screen>
    );
  }

  if (room.data === undefined) {
    return (
      <Screen>
        <section className="card">
          <p className="progress" role="status">
            <span className="spinner" aria-hidden="true" />
            {ROOMS_COPY.room.loading}
          </p>
        </section>
      </Screen>
    );
  }

  return <CreateEventForm roomId={roomId} roomName={room.data.name} />;
}

/** EV1 page: /rooms/{id}/events/new (REQ-E041, REQ-E069, REQ-E075). */
export function CreateEventPage(): ReactElement {
  const { roomId } = useParams();
  const id = parsePositiveId(roomId);
  if (id === null) return <RoomUnavailable />;
  return <CreateEventRoute roomId={id} />;
}
