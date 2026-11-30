import { requestJson, requestNoContent, type ApiResult, type Decoder } from '../api/client';
import { isBoolean, isRecord, isString, isTimestamp } from '../api/guards';

/**
 * Typed calls for the rooms endpoints R1 to R11 (docs/spec/rooms.md, section 7.1). Errors
 * come back as the shared `ApiResult`; the callers branch on `error.code` for the spec codes.
 */

export type RoomRole = 'creator' | 'member';

/** A room as the rooms list and the create, rename and get routes show it. */
export type RoomSummary = {
  id: number;
  name: string;
  role: RoomRole;
  memberCount: number;
};

export type RoomMember = {
  userId: number;
  login: string;
  name: string;
  surname: string;
  role: RoomRole;
};

/** The creator's view of whether a link is active. The link itself is never returned (REQ-R055). */
export type InvitationStatus = {
  active: boolean;
  expiresAt: string | null;
};

/**
 * The room page (R3). Only the creator gets `invitation`; for a member the field is absent,
 * so the union is discriminated by the caller's role.
 */
export type RoomDetail =
  | { id: number; name: string; role: 'creator'; members: RoomMember[]; invitation: InvitationStatus }
  | { id: number; name: string; role: 'member'; members: RoomMember[] };

/** The answer of R8: the full link (base address, "#", token) and its expiry time. */
export type RoomInvitation = {
  url: string;
  expiresAt: string;
};

/** The answer of R10 for a link the user has opened. */
export type InvitationCheck = {
  roomId: number;
  roomName: string;
  isMember: boolean;
};

/** The answer of R11. `joined` is false when the user was already a member (REQ-R016). */
export type InvitationJoin = {
  roomId: number;
  roomName: string;
  joined: boolean;
};

/** A database id as sent in JSON: a positive integer that survives the round trip. */
function isId(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
}

/** A count such as the member count: zero or a positive integer. */
function isCount(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0;
}

function isNonEmptyString(value: unknown): value is string {
  return isString(value) && value.length > 0;
}

function decodeRole(value: unknown): RoomRole | undefined {
  return value === 'creator' || value === 'member' ? value : undefined;
}

/** Maps every item with `decode`; the whole list fails when one item does. */
function decodeList<T>(value: unknown, decode: Decoder<T>): T[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const items = value.map((item: unknown) => decode(item));
  return items.every((item): item is T => item !== undefined) ? items : undefined;
}

function decodeSummary(value: unknown): RoomSummary | undefined {
  if (!isRecord(value)) return undefined;
  const { id, name, memberCount } = value;
  const role = decodeRole(value.role);
  if (!isId(id) || !isNonEmptyString(name) || role === undefined || !isCount(memberCount)) return undefined;
  return { id, name, role, memberCount };
}

function decodeRoomList(value: unknown): RoomSummary[] | undefined {
  return isRecord(value) ? decodeList(value.rooms, decodeSummary) : undefined;
}

function decodeMember(value: unknown): RoomMember | undefined {
  if (!isRecord(value)) return undefined;
  const { userId, login, name, surname } = value;
  const role = decodeRole(value.role);
  if (!isId(userId) || !isString(login) || !isString(name) || !isString(surname) || role === undefined) {
    return undefined;
  }
  return { userId, login, name, surname, role };
}

function decodeInvitation(value: unknown): InvitationStatus | undefined {
  if (!isRecord(value)) return undefined;
  const { active, expiresAt } = value;
  if (!isBoolean(active)) return undefined;
  if (expiresAt === null) return { active, expiresAt: null };
  return isTimestamp(expiresAt) ? { active, expiresAt } : undefined;
}

function decodeRoomDetail(value: unknown): RoomDetail | undefined {
  if (!isRecord(value)) return undefined;
  const { id, name } = value;
  const role = decodeRole(value.role);
  const members = decodeList(value.members, decodeMember);
  if (!isId(id) || !isNonEmptyString(name) || role === undefined || members === undefined) return undefined;
  if (role === 'creator') {
    const invitation = decodeInvitation(value.invitation);
    return invitation === undefined ? undefined : { id, name, role, members, invitation };
  }
  return 'invitation' in value ? undefined : { id, name, role, members };
}

function decodeRoomInvitation(value: unknown): RoomInvitation | undefined {
  if (!isRecord(value)) return undefined;
  const { url, expiresAt } = value;
  if (!isNonEmptyString(url) || !isTimestamp(expiresAt)) return undefined;
  return { url, expiresAt };
}

function decodeInvitationCheck(value: unknown): InvitationCheck | undefined {
  if (!isRecord(value)) return undefined;
  const { roomId, roomName, isMember } = value;
  if (!isId(roomId) || !isNonEmptyString(roomName) || !isBoolean(isMember)) return undefined;
  return { roomId, roomName, isMember };
}

function decodeInvitationJoin(value: unknown): InvitationJoin | undefined {
  if (!isRecord(value)) return undefined;
  const { roomId, roomName, joined } = value;
  if (!isId(roomId) || !isNonEmptyString(roomName) || !isBoolean(joined)) return undefined;
  return { roomId, roomName, joined };
}

const ROOMS = '/api/v1/rooms';
const INVITATION_CHECK = '/api/v1/invitations/check';
const INVITATION_JOIN = '/api/v1/invitations/join';

function roomPath(roomId: number): string {
  return `${ROOMS}/${roomId}`;
}

/** R2: the rooms the caller is a member of, in the order the API sends them. */
export function listRooms(): Promise<ApiResult<RoomSummary[]>> {
  return requestJson('GET', ROOMS, decodeRoomList);
}

/** R1: creates the room; the caller becomes its creator and its only member. */
export function createRoom(name: string): Promise<ApiResult<RoomSummary>> {
  return requestJson('POST', ROOMS, decodeSummary, { name });
}

/** R3: the room page. The invitation status is in the answer for the creator only. */
export function getRoom(roomId: number): Promise<ApiResult<RoomDetail>> {
  return requestJson('GET', roomPath(roomId), decodeRoomDetail);
}

/** R4: the creator renames the room. The server checks and normalises the name. */
export function renameRoom(roomId: number, name: string): Promise<ApiResult<RoomSummary>> {
  return requestJson('PATCH', roomPath(roomId), decodeSummary, { name });
}

/** R5: the creator deletes the room (a soft delete). */
export function deleteRoom(roomId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', roomPath(roomId));
}

/** R6: a member who is not the creator leaves the room. */
export function leaveRoom(roomId: number): Promise<ApiResult<void>> {
  return requestNoContent('POST', `${roomPath(roomId)}/leave`);
}

/** R7: the creator removes a member. `userId` is a path value. */
export function removeMember(roomId: number, userId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', `${roomPath(roomId)}/members/${userId}`);
}

/** R8: the creator creates a link, replacing the active one if there is one (REQ-R015). */
export function createInvitation(roomId: number): Promise<ApiResult<RoomInvitation>> {
  return requestJson('PUT', `${roomPath(roomId)}/invitation`, decodeRoomInvitation);
}

/** R9: the creator revokes the active link. With no active link the answer is the same. */
export function revokeInvitation(roomId: number): Promise<ApiResult<void>> {
  return requestNoContent('DELETE', `${roomPath(roomId)}/invitation`);
}

/** R10: checks a token read from the URL fragment. The token travels in the body (REQ-R050). */
export function checkInvitation(token: string): Promise<ApiResult<InvitationCheck>> {
  return requestJson('POST', INVITATION_CHECK, decodeInvitationCheck, { token });
}

/** R11: joins the room of a token read from the URL fragment. */
export function joinInvitation(token: string): Promise<ApiResult<InvitationJoin>> {
  return requestJson('POST', INVITATION_JOIN, decodeInvitationJoin, { token });
}
