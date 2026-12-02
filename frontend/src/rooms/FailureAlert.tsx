import type { ReactElement } from 'react';
import { COPY } from '../auth/copy';

type FailureAlertProps = {
  /** The first line, for a screen that failed to load. Left out for a failed action. */
  title?: string;
  text: string;
  /** The retry is the secondary action; the screen's primary action stays where it is (U2 gate item 7). */
  onRetry?: () => void;
};

/** An error with its text, announced at once, and a Try again (icon and text, never colour alone). */
export function FailureAlert({ title, text, onRetry }: FailureAlertProps): ReactElement {
  return (
    <div className="alert" role="alert">
      <span className="alert__icon" aria-hidden="true">
        !
      </span>
      <div className="alert__body">
        {title !== undefined && <p className="alert__title">{title}</p>}
        <p className="alert__text">{text}</p>
        {onRetry && (
          <button type="button" className="btn btn--secondary" onClick={onRetry}>
            {COPY.tryAgain}
          </button>
        )}
      </div>
    </div>
  );
}
