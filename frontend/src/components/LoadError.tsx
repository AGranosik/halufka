import type { ReactElement } from 'react';
import { COPY } from '../auth/copy';
import { Alert } from './Alert';

type LoadErrorProps = {
  message: string;
  /** Left out when asking again cannot help. */
  onRetry?: () => void;
};

/** Something a screen needs could not be read. */
export function LoadError({ message, onRetry }: LoadErrorProps): ReactElement {
  return (
    <>
      <Alert>{message}</Alert>
      {onRetry && (
        <div className="btn-row btn-row--start">
          <button type="button" className="btn btn--primary" autoFocus onClick={onRetry}>
            {COPY.tryAgain}
          </button>
        </div>
      )}
    </>
  );
}
