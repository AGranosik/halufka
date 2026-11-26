import type { ReactElement } from 'react';

type NoticeProps = { kind: 'info' | 'success'; children: string };

export function Notice({ kind, children }: NoticeProps): ReactElement {
  return (
    <div className={kind === 'success' ? 'notice notice--success' : 'notice'} role="status">
      <span className="notice__icon" aria-hidden="true">
        {kind === 'success' ? '✓' : 'i'}
      </span>
      <p>{children}</p>
    </div>
  );
}
