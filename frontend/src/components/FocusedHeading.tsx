import { useEffect, useRef, type ReactElement } from 'react';

/**
 * The heading of a screen that replaced another one without a page load. It takes the focus,
 * because the control that was used is gone. Give it a `key` when its text changes.
 */
export function FocusedHeading({ children }: { children: string }): ReactElement {
  const ref = useRef<HTMLHeadingElement>(null);
  useEffect(() => ref.current?.focus(), []);
  return (
    <h1 ref={ref} tabIndex={-1}>
      {children}
    </h1>
  );
}
