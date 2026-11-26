import { QueryObserver, type QueryClient } from '@tanstack/react-query';
import { describe, expect, it } from 'vitest';
import { ApiRequestError } from '../api/client';
import { createQueryClient } from '../app/queryClient';
import { ADMIN, ME, USER, noSession, serverError, stubApi, userReply } from '../test/api';
import { endSession, SESSION_QUERY_KEY, sessionQueryOptions, startSession } from './session';

const OLD_DATA = ['admin', 'users'] as const;

const refusal = (status: number, code: string) =>
  new ApiRequestError({ kind: 'api', status, code, message: 'm', requestId: 'r' });

async function signedInClient(): Promise<QueryClient> {
  const client = createQueryClient();
  await startSession(client, USER);
  client.setQueryData(OLD_DATA, ['secret']);
  return client;
}

const session = (client: QueryClient): unknown => client.getQueryData(SESSION_QUERY_KEY);

describe('session query', () => {
  it('reports the signed-in user from /auth/me', async () => {
    stubApi({ [ME]: userReply(USER) });
    const client = createQueryClient();
    await expect(client.fetchQuery(sessionQueryOptions)).resolves.toEqual({ status: 'signed-in', user: USER });
  });

  it('reports a visitor (never signed in) as signed out, not ended', async () => {
    stubApi({ [ME]: noSession });
    const client = createQueryClient();
    await expect(client.fetchQuery(sessionQueryOptions)).resolves.toEqual({ status: 'signed-out', ended: false });
  });

  it('reports an ended session when a signed-in user gets 401, and drops the old data', async () => {
    stubApi({ [ME]: noSession });
    const client = await signedInClient();
    await expect(client.fetchQuery(sessionQueryOptions)).resolves.toEqual({ status: 'signed-out', ended: true });
    expect(client.getQueryData(OLD_DATA)).toBeUndefined();
  });

  it('drops the old data when another account holds the session now', async () => {
    stubApi({ [ME]: userReply(ADMIN) });
    const client = await signedInClient();
    await client.fetchQuery(sessionQueryOptions);
    expect(session(client)).toEqual({ status: 'signed-in', user: ADMIN });
    expect(client.getQueryData(OLD_DATA)).toBeUndefined();
  });

  it('keeps the data when the same account is confirmed', async () => {
    stubApi({ [ME]: userReply(USER) });
    const client = await signedInClient();
    await client.fetchQuery(sessionQueryOptions);
    expect(client.getQueryData(OLD_DATA)).toEqual(['secret']);
  });

  it('fails, without ending the session, when the check itself fails', async () => {
    stubApi({ [ME]: serverError });
    const client = await signedInClient();
    await expect(client.fetchQuery(sessionQueryOptions)).rejects.toBeInstanceOf(ApiRequestError);
    expect(session(client)).toEqual({ status: 'signed-in', user: USER });
    expect(client.getQueryData(OLD_DATA)).toEqual(['secret']);
  });
});

describe('startSession', () => {
  it('stores the user and removes data and mutations left by an earlier session', async () => {
    const client = await signedInClient();
    await client
      .getMutationCache()
      .build(client, { mutationFn: () => Promise.resolve('x') })
      .execute(undefined);

    await startSession(client, ADMIN);

    expect(session(client)).toEqual({ status: 'signed-in', user: ADMIN });
    expect(client.getQueryData(OLD_DATA)).toBeUndefined();
    expect(client.getMutationCache().getAll()).toHaveLength(0);
  });
});

describe('endSession', () => {
  it('does nothing when nobody is signed in', async () => {
    const client = createQueryClient();
    client.setQueryData(OLD_DATA, ['public']);
    await endSession(client);
    expect(session(client)).toBeUndefined();
    expect(client.getQueryData(OLD_DATA)).toEqual(['public']);
  });

  it('does not let a request of the old session write its answer back', async () => {
    const client = await signedInClient();
    let answer: (value: string) => void = () => undefined;
    const observer = new QueryObserver(client, {
      queryKey: ['admin', 'user', 1],
      queryFn: () =>
        new Promise<string>((resolve) => {
          answer = resolve;
        }),
    });
    const unsubscribe = observer.subscribe(() => undefined);

    await endSession(client);
    answer('late');
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(client.getQueryData(['admin', 'user', 1])).toBeUndefined();
    unsubscribe();
  });
});

describe('the query client ends the session on a 401 from any request', () => {
  it('on a query', async () => {
    const client = await signedInClient();
    await expect(
      client.fetchQuery({ queryKey: ['x'], queryFn: () => Promise.reject(refusal(401, 'unauthenticated')) }),
    ).rejects.toBeInstanceOf(ApiRequestError);
    await expect.poll(() => session(client)).toEqual({ status: 'signed-out', ended: true });
    expect(client.getQueryData(OLD_DATA)).toBeUndefined();
  });

  it('on a mutation', async () => {
    const client = await signedInClient();
    const mutation = client
      .getMutationCache()
      .build(client, { mutationFn: () => Promise.reject(refusal(401, 'unauthenticated')) });
    await expect(mutation.execute(undefined)).rejects.toBeInstanceOf(ApiRequestError);
    await expect.poll(() => session(client)).toEqual({ status: 'signed-out', ended: true });
    expect(client.getQueryData(OLD_DATA)).toBeUndefined();
  });

  it.each([
    ['wrong details (401 invalid_credentials)', refusal(401, 'invalid_credentials')],
    ['a forbidden answer (403)', refusal(403, 'forbidden')],
    ['a network failure', new ApiRequestError({ kind: 'network' })],
  ])('but not on %s', async (_name, error) => {
    const client = await signedInClient();
    const mutation = client.getMutationCache().build(client, { mutationFn: () => Promise.reject(error) });
    await expect(mutation.execute(undefined)).rejects.toBe(error);
    expect(session(client)).toEqual({ status: 'signed-in', user: USER });
    expect(client.getQueryData(OLD_DATA)).toEqual(['secret']);
  });
});
