import { useRef, useState, type ReactElement } from 'react';
import type { AdminUserDetail } from '../api/admin';
import { COPY } from '../auth/copy';
import { LoadError } from '../components/LoadError';
import { useSessionUser } from '../session/useSessionUser';
import { BackToUsers } from './BackToUsers';
import { DeleteDialog } from './DeleteDialog';
import { useAdminUser, useReloadUser } from './queries';
import { ResetLinkPanel } from './ResetLinkPanel';
import { useCancelReset } from './useCancelReset';
import { useDeleteUser } from './useDeleteUser';
import { UserDetails } from './UserDetails';
import { useStartReset } from './useStartReset';

/** A loaded user: the view, the link panel in its place, and the delete dialog over it. */
function LoadedUser({ user }: { user: AdminUserDetail }): ReactElement {
  const own = useSessionUser().id === user.id;
  const reload = useReloadUser(user.id);
  const reset = useStartReset(user.id, own);
  const [focusRequest, setFocusRequest] = useState(0);
  const showUser = (): void => {
    reset.close();
    setFocusRequest((count) => count + 1);
  };
  const cancellation = useCancelReset(user.id, showUser);
  const removal = useDeleteUser(user.id);
  const [confirming, setConfirming] = useState(false);
  const deleteRef = useRef<HTMLButtonElement>(null);

  function startReset(): void {
    cancellation.reset();
    reset.start();
  }

  function closeDialog(): void {
    setConfirming(false);
    removal.reset();
  }

  if (reset.state.phase !== 'idle') {
    return (
      <ResetLinkPanel
        user={user}
        state={reset.state}
        cancelling={cancellation.busy}
        cancelFailed={cancellation.failed}
        onCancel={cancellation.cancel}
        onRetry={startReset}
        onBack={() => {
          showUser();
          reload();
        }}
      />
    );
  }

  return (
    <>
      <UserDetails
        user={user}
        own={own}
        focusRequest={focusRequest}
        cancelling={cancellation.busy}
        cancelFailed={cancellation.failed}
        onStartReset={startReset}
        onCancelReset={cancellation.cancel}
        onDelete={() => setConfirming(true)}
        deleteRef={deleteRef}
      />
      {confirming && (
        <DeleteDialog
          fullName={`${user.name} ${user.surname}`}
          busy={removal.busy}
          failed={removal.failed}
          onCancel={closeDialog}
          onConfirm={removal.remove}
          returnFocusRef={deleteRef}
        />
      )}
    </>
  );
}

/** The card shown while there is no user to show: loading, or the load failed. */
export function UserUnavailable({ loading, onRetry }: { loading?: boolean; onRetry?: () => void }): ReactElement {
  return (
    <section className="card card--wide" aria-busy={loading}>
      <BackToUsers />
      {loading ? (
        <>
          <h1>
            <span className="skeleton skeleton--title" />
          </h1>
          <div className="card__section">
            <span className="skeleton skeleton--wide" />
            <span className="skeleton skeleton--narrow" />
          </div>
        </>
      ) : (
        <LoadError message={COPY.userLoadError} onRetry={onRetry} />
      )}
    </section>
  );
}

export function UserView({ userId }: { userId: number }): ReactElement {
  const { data, isError, refetch } = useAdminUser(userId);

  if (data === undefined) return <UserUnavailable loading={!isError} onRetry={() => void refetch()} />;
  return <LoadedUser user={data} />;
}
