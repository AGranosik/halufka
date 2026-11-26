import type { ReactElement } from 'react';
import { COPY } from '../auth/copy';
import { Alert } from './Alert';

type GenericErrorProps = {
  /** The heading of the screen the error happened on, when it has one. */
  title?: string;
  onRetry: () => void;
};

/** Network failure, timeout or an unexpected answer, with a retry. */
export function GenericError({ title, onRetry }: GenericErrorProps): ReactElement {
  return (
    <section className="card">
      {title !== undefined && <h1>{title}</h1>}
      <Alert>{COPY.genericError}</Alert>
      <div className="btn-row btn-row--start">
        {/* The control that was used is gone from the screen; keep the keyboard here. */}
        <button type="button" className="btn btn--primary" autoFocus onClick={onRetry}>
          {COPY.tryAgain}
        </button>
      </div>
    </section>
  );
}
