import type { ReactElement } from 'react';
import { Link } from 'react-router';
import { PATHS } from '../app/paths';
import { COPY } from '../auth/copy';
import { FocusedHeading } from '../components/FocusedHeading';

/** S6: one view for a cancelled, used, replaced or deleted-user link (REQ-070). */
export function LinkNotValid(): ReactElement {
  return (
    <section className="card">
      <FocusedHeading>{COPY.linkNotValidHeading}</FocusedHeading>
      <p className="lead">{COPY.linkNotValidLead}</p>
      <Link className="btn btn--secondary btn--block" to={PATHS.login}>
        {COPY.goToLogIn}
      </Link>
    </section>
  );
}
