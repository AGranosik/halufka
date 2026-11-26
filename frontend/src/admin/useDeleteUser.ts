import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { deleteUser } from '../api/admin';
import { ApiRequestError, unwrap } from '../api/client';
import { PATHS } from '../app/paths';
import { isUserGone } from '../auth/failures';

/** The soft delete (REQ-020). On success the list shows the user as deleted. */
export function useDeleteUser(userId: number) {
  const navigate = useNavigate();
  const mutation = useMutation<void, Error>({
    mutationFn: async () => {
      const result = await deleteUser(userId);
      // REQ-045: a user that is already gone is not an error and is not mentioned.
      if (!result.ok && isUserGone(new ApiRequestError(result.error))) return;
      unwrap(result);
    },
    gcTime: 0,
  });

  return {
    remove: (): void => mutation.mutate(undefined, { onSuccess: () => void navigate(PATHS.admin) }),
    busy: mutation.isPending || mutation.isSuccess,
    failed: mutation.isError,
    reset: mutation.reset,
  };
}
