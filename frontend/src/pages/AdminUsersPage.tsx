import type { ReactElement } from 'react';
import { Link } from 'react-router';
import { useAdminUsers } from '../admin/queries';
import { StatusBadge, YouBadge } from '../admin/StatusBadge';
import type { AdminUserSummary } from '../api/admin';
import { adminUserPath } from '../app/paths';
import { COPY } from '../auth/copy';
import { LoadError } from '../components/LoadError';
import { Screen } from '../components/Screen';
import { useSessionUser } from '../session/useSessionUser';

/** One row when wide, one card on a phone (REQ-078); the layout is in the styles. */
function UserList({ users, ownId }: { users: AdminUserSummary[]; ownId: number }): ReactElement {
  return (
    <ul className="user-list card__section" aria-label={COPY.users}>
      {users.map((user) => (
        <li key={user.id} className="user-item">
          <Link className="user-item__link" to={adminUserPath(user.id)}>
            {user.login}
          </Link>
          <span className="user-item__meta">{user.name}</span>
          <span className="user-item__meta">{user.surname}</span>
          <span className="user-item__status">
            <StatusBadge status={user.status} />
            {user.id === ownId && <YouBadge />}
          </span>
        </li>
      ))}
    </ul>
  );
}

function UserListPlaceholder(): ReactElement {
  return (
    <ul className="user-list card__section" aria-label={COPY.loadingUsers}>
      <li className="user-item user-item--skeleton" />
      <li className="user-item user-item--skeleton" />
      <li className="user-item user-item--skeleton" />
    </ul>
  );
}

/** S7. No search, sorting or paging; deleted users are included (REQ-042). */
export function AdminUsersPage(): ReactElement {
  const ownId = useSessionUser().id;
  const { data, isError, refetch } = useAdminUsers();
  const loading = data === undefined && !isError;

  function content(): ReactElement {
    if (data !== undefined) return <UserList users={data} ownId={ownId} />;
    if (isError) return <LoadError message={COPY.usersLoadError} onRetry={() => void refetch()} />;
    return <UserListPlaceholder />;
  }

  return (
    <Screen>
      <section className="card card--wide" aria-busy={loading}>
        <h1>{COPY.users}</h1>
        {content()}
      </section>
    </Screen>
  );
}
