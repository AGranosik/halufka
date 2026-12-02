import { useQuery } from '@tanstack/react-query';
import { unwrap } from '../api/client';
import { checkInvitation, joinInvitation } from './api';
import { failureOf, type Failure } from './failures';
import { ON_LOAD_ONLY } from './queries';

export type JoinState =
  | { kind: 'checking' }
  | { kind: 'joining' }
  | { kind: 'joined'; roomId: number; roomName: string; joined: boolean }
  | { kind: 'failed'; failure: Failure; retry: () => void };

/**
 * The join of an invitation link: R10 checks the token, then R11 joins at once, with no button
 * (REQ-R017). Both calls are queries, so a second mount of the page does not send them again.
 * A retry runs again from the step that failed.
 */
export function useInvitationJoin(token: string): JoinState {
  const check = useQuery({
    queryKey: ['rooms', 'invitation', 'check', token],
    queryFn: async () => unwrap(await checkInvitation(token)),
    enabled: token !== '',
    ...ON_LOAD_ONLY,
  });
  const join = useQuery({
    queryKey: ['rooms', 'invitation', 'join', token],
    queryFn: async () => unwrap(await joinInvitation(token)),
    enabled: check.isSuccess,
    ...ON_LOAD_ONLY,
  });

  if (check.isError || join.isError) {
    const failed = check.isError ? check : join;
    return { kind: 'failed', failure: failureOf(failed.error), retry: () => void failed.refetch() };
  }
  if (join.isSuccess) {
    const { roomId, roomName, joined } = join.data;
    return { kind: 'joined', roomId, roomName, joined };
  }
  return check.isSuccess ? { kind: 'joining' } : { kind: 'checking' };
}
