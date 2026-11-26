import type { ReactElement } from 'react';
import { Link } from 'react-router';
import { PATHS } from '../app/paths';
import { COPY } from '../auth/copy';

export function BackToUsers(): ReactElement {
  return (
    <p className="card__back">
      <Link className="link" to={PATHS.admin}>
        {COPY.backToUsers}
      </Link>
    </p>
  );
}
