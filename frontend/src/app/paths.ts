/** Route paths of the SPA. The reset token is never part of a path: it lives in the URL fragment. */
export const PATHS = {
  root: '/',
  login: '/login',
  register: '/register',
  welcome: '/welcome',
  reset: '/reset',
  admin: '/admin',
  adminUser: '/admin/users/:userId',
  rooms: '/rooms',
  roomNew: '/rooms/new',
  room: '/rooms/:roomId',
  eventNew: '/rooms/:roomId/events/new',
  event: '/rooms/:roomId/events/:eventId',
} as const;

export function adminUserPath(userId: number): string {
  return PATHS.adminUser.replace(':userId', String(userId));
}

export function roomPath(roomId: number): string {
  return PATHS.room.replace(':roomId', String(roomId));
}

export function eventNewPath(roomId: number): string {
  return PATHS.eventNew.replace(':roomId', String(roomId));
}

export function eventPath(roomId: number, eventId: number): string {
  return PATHS.event.replace(':roomId', String(roomId)).replace(':eventId', String(eventId));
}
