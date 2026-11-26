import { useEffect, useId, useRef, type ReactElement, type Ref } from 'react';
import type { AdminUserDetail } from '../api/admin';
import { COPY } from '../auth/copy';
import { Alert } from '../components/Alert';
import { Notice } from '../components/Notice';
import { BackToUsers } from './BackToUsers';
import { StatusBadge, YouBadge } from './StatusBadge';

// "12 Mar 2026", in the time zone of the browser.
const REGISTERED = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });

type UserDetailsProps = {
  user: AdminUserDetail;
  own: boolean;
  /** Raised each time the heading should take the focus; 0 leaves it alone. */
  focusRequest: number;
  cancelling: boolean;
  cancelFailed: boolean;
  onStartReset: () => void;
  onCancelReset: () => void;
  onDelete: () => void;
  deleteRef: Ref<HTMLButtonElement>;
};

/** S8 (active user) and S9 (deleted user, read only). No password is shown or set (REQ-043). */
export function UserDetails(props: UserDetailsProps): ReactElement {
  const { user, own, focusRequest, cancelling, cancelFailed } = props;
  const { onStartReset, onCancelReset, onDelete, deleteRef } = props;
  const headingRef = useRef<HTMLHeadingElement>(null);
  const reasonId = useId();
  const open = user.resetOpen === true;

  useEffect(() => {
    if (focusRequest > 0) headingRef.current?.focus();
  }, [focusRequest]);

  return (
    <section className="card card--wide">
      <BackToUsers />
      <h1 ref={headingRef} tabIndex={-1}>
        {user.name} {user.surname}
        {own && (
          <>
            {' '}
            <YouBadge />
          </>
        )}
      </h1>
      <p className="lead">{user.login}</p>
      <dl className="facts">
        <dt>{COPY.loginLabel}</dt>
        <dd>{user.login}</dd>
        <dt>{COPY.nameLabel}</dt>
        <dd>{user.name}</dd>
        <dt>{COPY.surnameLabel}</dt>
        <dd>{user.surname}</dd>
        <dt>{COPY.statusLabel}</dt>
        <dd>
          <StatusBadge status={user.status} />
        </dd>
        <dt>{COPY.registeredLabel}</dt>
        <dd>
          <time dateTime={user.registeredAt}>{REGISTERED.format(new Date(user.registeredAt))}</time>
        </dd>
      </dl>
      {user.status === 'deleted' ? (
        <div className="card__section">
          <Notice kind="info">{COPY.deletedAccount}</Notice>
        </div>
      ) : (
        <div className="card__section">
          {cancelFailed && <Alert>{COPY.genericError}</Alert>}
          {open && <Notice kind="info">{COPY.resetOpen}</Notice>}
          <div className="btn-row btn-row--start">
            <button type="button" className="btn btn--secondary" disabled={cancelling} onClick={onStartReset}>
              {open ? COPY.startNewReset : COPY.startReset}
            </button>
            {open && (
              <button type="button" className="btn btn--secondary" disabled={cancelling} onClick={onCancelReset}>
                {COPY.cancelReset}
              </button>
            )}
            <button
              ref={deleteRef}
              type="button"
              className="btn btn--danger"
              disabled={own || cancelling}
              aria-describedby={own ? reasonId : undefined}
              onClick={onDelete}
            >
              {COPY.deleteUser}
            </button>
          </div>
          {own && (
            <p className="field__hint own-reason" id={reasonId}>
              {COPY.ownDeleteReason}
            </p>
          )}
        </div>
      )}
    </section>
  );
}
