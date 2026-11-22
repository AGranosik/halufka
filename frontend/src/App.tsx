import { ERROR_CODES } from './api/health';
import { useHealthCheck, type View } from './useHealthCheck';

type Summary = { backend: string; database: string; announcement: string };

function summarize(view: View): Summary {
  switch (view.phase) {
    case 'loading':
      return { backend: 'checking...', database: 'checking...', announcement: '' };
    case 'slow':
      return { backend: 'checking...', database: 'checking...', announcement: 'Waking the server up...' };
    case 'ok':
      return { backend: 'ok', database: 'ok', announcement: 'Backend ok, database ok.' };
    case 'error': {
      const { code } = view.error;
      if (code === 'db_unavailable') {
        return { backend: 'ok', database: 'unavailable', announcement: 'Backend ok, database unavailable.' };
      }
      if (code === ERROR_CODES.network || code === ERROR_CODES.timeout || code === ERROR_CODES.badResponse) {
        return { backend: 'unreachable', database: 'unknown', announcement: 'Backend unreachable.' };
      }
      return { backend: 'error', database: 'unknown', announcement: 'Backend error.' };
    }
  }
}

export function App() {
  const { view, recheck } = useHealthCheck();
  const busy = view.phase === 'loading' || view.phase === 'slow';
  const { backend, database, announcement } = summarize(view);
  const error = view.phase === 'error' ? view.error : null;

  return (
    <main>
      <h1>halufka</h1>
      <p>Backend: {backend}</p>
      <p>Database: {database}</p>
      {error ? <p>{error.message}</p> : null}
      {error?.requestId ? <p>Request id: {error.requestId}</p> : null}
      <div role="status" aria-live="polite">
        {announcement}
      </div>
      <button type="button" aria-disabled={busy} onClick={recheck}>
        Check again
      </button>
    </main>
  );
}
