import type { ReactElement } from 'react';
import { useParams } from 'react-router';
import { UserUnavailable, UserView } from '../admin/UserView';
import { isUserId } from '../api/guards';
import { Screen } from '../components/Screen';

/** The id in the address, or null when it cannot be a user's. */
function parseUserId(text: string | undefined): number | null {
  const id = Number(text);
  return /^[1-9]\d*$/.test(text ?? '') && isUserId(id) ? id : null;
}

export function AdminUserPage(): ReactElement {
  const userId = parseUserId(useParams().userId);
  // The key keeps a link, a dialog or an error of one user from showing on another.
  return <Screen>{userId === null ? <UserUnavailable /> : <UserView key={userId} userId={userId} />}</Screen>;
}
