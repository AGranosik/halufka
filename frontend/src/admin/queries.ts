import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback } from 'react';
import { getUser, listUsers } from '../api/admin';
import { unwrap } from '../api/client';

export const ADMIN_USERS_KEY = ['admin', 'users'] as const;
export const adminUserKey = (userId: number) => ['admin', 'user', userId] as const;

/**
 * No automatic refresh (OQ-83): a view is read when it is opened, not on window focus or when
 * the network returns. `gcTime: 0` drops it on leaving, so the next opening reads again.
 */
const ON_LOAD_ONLY = {
  staleTime: Infinity,
  gcTime: 0,
  refetchOnWindowFocus: false,
  refetchOnReconnect: false,
} as const;

export function useAdminUsers() {
  return useQuery({ queryKey: ADMIN_USERS_KEY, queryFn: async () => unwrap(await listUsers()), ...ON_LOAD_ONLY });
}

export function useAdminUser(userId: number) {
  return useQuery({
    queryKey: adminUserKey(userId),
    queryFn: async () => unwrap(await getUser(userId)),
    ...ON_LOAD_ONLY,
  });
}

/** Reads the open view again, after an admin action. */
export function useReloadUser(userId: number): () => void {
  const client = useQueryClient();
  return useCallback(() => void client.invalidateQueries({ queryKey: adminUserKey(userId) }), [client, userId]);
}
