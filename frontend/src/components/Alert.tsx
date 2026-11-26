import type { ReactElement } from 'react';

/** An error for the whole form or screen: icon and text, never colour alone. */
export function Alert({ children }: { children: string }): ReactElement {
  return (
    <div className="alert" role="alert">
      <span className="alert__icon" aria-hidden="true">
        !
      </span>
      <p className="alert__text">{children}</p>
    </div>
  );
}
