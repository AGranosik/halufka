import type { ReactElement } from 'react';
import type { UserStatus } from '../api/admin';
import { COPY } from '../auth/copy';

export function StatusBadge({ status }: { status: UserStatus }): ReactElement {
  return status === 'deleted' ? (
    <span className="badge badge--deleted">{COPY.deleted}</span>
  ) : (
    <span className="badge">{COPY.active}</span>
  );
}

/** Marks the admin's own account (REQ-067). */
export function YouBadge(): ReactElement {
  return <span className="badge badge--you">{COPY.you}</span>;
}
