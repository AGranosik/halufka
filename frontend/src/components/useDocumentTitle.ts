import { useEffect } from 'react';

/** Sets the page title while the screen is shown, and puts the old one back when it leaves. */
export function useDocumentTitle(title: string): void {
  useEffect(() => {
    const previous = document.title;
    document.title = title;
    return () => {
      document.title = previous;
    };
  }, [title]);
}
