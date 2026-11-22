import { StrictMode } from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { App } from './App';
import { HEALTH_TIMEOUT_MS } from './api/health';
import { SLOW_AFTER_MS } from './useHealthCheck';
import { jsonResponse, okResponse, pendingFetch, stubFetch, textResponse, type Pending } from './test/fetch';

const WAKING = 'Waking the server up...';

function renderStrict() {
  return render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}

async function advance(ms: number): Promise<void> {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

const checkAgain = () => screen.getByRole('button', { name: 'Check again' });

describe('App: rendering and states', () => {
  it('renders the first frame: landmarks, empty live region, aria-disabled (not disabled) button', () => {
    stubFetch(pendingFetch([]));
    render(<App />);
    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
    expect(screen.getByText('Backend: checking...')).toBeInTheDocument();
    expect(screen.getByText('Database: checking...')).toBeInTheDocument();
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'true');
    expect(checkAgain()).not.toBeDisabled();
  });

  it('shows ok and keeps the same live-region node across transitions', async () => {
    stubFetch(() => Promise.resolve(okResponse()));
    render(<App />);
    const region = screen.getByRole('status');
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    expect(screen.getByText('Database: ok')).toBeInTheDocument();
    expect(screen.getByRole('status')).toBe(region);
    expect(region).toHaveTextContent('Backend ok, database ok.');
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'false');
  });

  it('shows the waking message at 3000 ms (not at 2999 ms) and removes it on completion', async () => {
    vi.useFakeTimers();
    const calls: Pending[] = [];
    stubFetch(pendingFetch(calls));
    render(<App />);
    const region = screen.getByRole('status');
    await advance(SLOW_AFTER_MS - 1);
    expect(screen.queryByText(WAKING)).not.toBeInTheDocument();
    await advance(1);
    expect(screen.getByText(WAKING)).toBeInTheDocument();
    expect(region).toHaveTextContent(WAKING);
    expect(screen.getByRole('status')).toBe(region);
    await act(async () => {
      calls[0]?.resolve(okResponse());
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(screen.getByText('Backend: ok')).toBeInTheDocument();
    expect(screen.queryByText(WAKING)).not.toBeInTheDocument();
  });

  it('shows Backend ok, Database unavailable and the request id for db_unavailable', async () => {
    stubFetch(() =>
      Promise.resolve(
        jsonResponse(503, { error: { code: 'db_unavailable', message: 'Database check failed.', requestId: 'req-42' } }),
      ),
    );
    render(<App />);
    expect(await screen.findByText('Database: unavailable')).toBeInTheDocument();
    expect(screen.getByText('Backend: ok')).toBeInTheDocument();
    expect(screen.getByText('Request id: req-42')).toBeInTheDocument();
    expect(screen.getByText('Database check failed.')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Backend ok, database unavailable.');
  });

  it.each([
    ['a network failure', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['a non-envelope 502', () => Promise.resolve(textResponse(502, '<html>Bad Gateway</html>'))],
  ])('shows Backend unreachable, Database unknown after %s', async (_name, impl) => {
    stubFetch(impl);
    render(<App />);
    expect(await screen.findByText('Backend: unreachable')).toBeInTheDocument();
    expect(screen.getByText('Database: unknown')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Backend unreachable.');
  });

  it('shows Backend unreachable, Database unknown after the 30 s timeout', async () => {
    vi.useFakeTimers();
    stubFetch(pendingFetch([]));
    render(<App />);
    await advance(HEALTH_TIMEOUT_MS);
    expect(screen.getByText('Backend: unreachable')).toBeInTheDocument();
    expect(screen.getByText('Database: unknown')).toBeInTheDocument();
  });

  it('shows Backend error, Database unknown and the request id for another envelope code', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(500, { error: { code: 'internal', message: 'Something broke.', requestId: 'req-7' } })),
    );
    render(<App />);
    expect(await screen.findByText('Backend: error')).toBeInTheDocument();
    expect(screen.getByText('Database: unknown')).toBeInTheDocument();
    expect(screen.getByText('Request id: req-7')).toBeInTheDocument();
    expect(screen.getByText('Something broke.')).toBeInTheDocument();
  });

  it('renders a server-sent message as text, not markup', async () => {
    stubFetch(() =>
      Promise.resolve(jsonResponse(500, { error: { code: 'internal', message: '<b>bold</b>', requestId: 'r' } })),
    );
    render(<App />);
    expect(await screen.findByText('<b>bold</b>')).toBeInTheDocument();
    expect(document.querySelector('b')).toBeNull();
  });
});

describe('App: Check again', () => {
  it('resets to loading at once, repeats the call, shows the new result and keeps focus', async () => {
    const user = userEvent.setup();
    const calls: Pending[] = [];
    const pending = pendingFetch(calls);
    let n = 0;
    const fetchMock = stubFetch((input, init) => {
      n += 1;
      return n === 1 ? Promise.reject(new TypeError('Failed to fetch')) : pending(input, init);
    });
    render(<App />);
    const region = screen.getByRole('status');
    expect(await screen.findByText('Backend: unreachable')).toBeInTheDocument();
    expect(region).toHaveTextContent('Backend unreachable.');
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'false');

    await user.click(checkAgain());
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(screen.getByText('Backend: checking...')).toBeInTheDocument();
    expect(screen.queryByText('Backend: unreachable')).not.toBeInTheDocument();
    expect(region).toBeEmptyDOMElement();
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'true');
    expect(checkAgain()).toHaveFocus();

    await act(async () => {
      calls[0]?.resolve(okResponse());
      await Promise.resolve();
    });
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    expect(screen.getByRole('status')).toBe(region);
    expect(region).toHaveTextContent('Backend ok, database ok.');
    expect(checkAgain()).toHaveFocus();
  });

  it('announces a repeated result again (the live region is emptied in between)', async () => {
    const user = userEvent.setup();
    const calls: Pending[] = [];
    const pending = pendingFetch(calls);
    let n = 0;
    stubFetch((input, init) => {
      n += 1;
      return n === 1 ? Promise.resolve(okResponse()) : pending(input, init);
    });
    render(<App />);
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    await user.click(checkAgain());
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
    await act(async () => {
      calls[0]?.resolve(okResponse());
      await Promise.resolve();
    });
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Backend ok, database ok.');
  });

  it('is reachable with the keyboard', async () => {
    const user = userEvent.setup();
    stubFetch(() => Promise.resolve(okResponse()));
    render(<App />);
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    await user.tab();
    expect(checkAgain()).toHaveFocus();
  });

  it('ignores clicks while a check is in flight', async () => {
    vi.useFakeTimers();
    const fetchMock = stubFetch(pendingFetch([]));
    render(<App />);
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'true');
    fireEvent.click(checkAgain());
    fireEvent.click(checkAgain());
    await advance(SLOW_AFTER_MS);
    expect(screen.getByText(WAKING)).toBeInTheDocument();
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'true');
    fireEvent.click(checkAgain());
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('starts only one request when clicked twice before React re-renders (ref guard)', async () => {
    vi.useFakeTimers();
    const calls: Pending[] = [];
    const pending = pendingFetch(calls);
    let n = 0;
    const fetchMock = stubFetch((input, init) => {
      n += 1;
      return n === 1 ? Promise.reject(new TypeError('Failed to fetch')) : pending(input, init);
    });
    render(<App />);
    await advance(0);
    expect(screen.getByText('Backend: unreachable')).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    act(() => {
      fireEvent.click(checkAgain());
      fireEvent.click(checkAgain());
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});

describe('App: lifecycle', () => {
  it('under StrictMode aborts the first request, uses the second and does not flash an error', async () => {
    const calls: Pending[] = [];
    const fetchMock = stubFetch(pendingFetch(calls));
    renderStrict();
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(calls[1]?.signal?.aborted).toBe(false);
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByText('Backend: checking...')).toBeInTheDocument();
    expect(screen.queryByText('Backend: unreachable')).not.toBeInTheDocument();

    await act(async () => {
      calls[1]?.resolve(okResponse());
      await Promise.resolve();
    });
    expect(await screen.findByText('Backend: ok')).toBeInTheDocument();
    expect(checkAgain()).toHaveAttribute('aria-disabled', 'false');
    fireEvent.click(checkAgain());
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it('under StrictMode the aborted first run neither releases the guard nor clears the slow timer of the second', async () => {
    vi.useFakeTimers();
    const fetchMock = stubFetch(pendingFetch([]));
    renderStrict();
    await advance(0);
    fireEvent.click(checkAgain());
    expect(fetchMock).toHaveBeenCalledTimes(2);
    await advance(SLOW_AFTER_MS);
    expect(screen.getByText(WAKING)).toBeInTheDocument();
  });

  it('aborts the request and clears the timers on unmount, without unhandled errors', async () => {
    vi.useFakeTimers();
    const calls: Pending[] = [];
    stubFetch(pendingFetch(calls));
    const { unmount } = render(<App />);
    unmount();
    await advance(0);
    expect(calls[0]?.signal?.aborted).toBe(true);
    expect(vi.getTimerCount()).toBe(0);
  });
});
