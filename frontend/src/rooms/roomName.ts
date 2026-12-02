/**
 * The room name rules before submit. They mirror the server (backend/internal/rooms/names.go),
 * which checks and normalises the name again (REQ-R020 to REQ-R023, REQ-R075).
 */

export const MAX_ROOM_NAME_LENGTH = 50;

export type RoomNameError = 'empty' | 'too_long' | 'characters';

export type RoomNameCheck = { ok: true; name: string } | { ok: false; error: RoomNameError; count: number };

/** The apostrophe-like modifier letters that Unicode counts as letters (REQ-R023). */
const APOSTROPHE_LIKE = new Set([0x02b9, 0x02bb, 0x02bc, 0x02bd, 0x02be, 0x02bf, 0x02c8, 0x02ee]);
const PUNCTUATION = '.,!?-()&:';

/** NFC, the typographic apostrophe as U+0027, then the ASCII spaces trimmed and collapsed (REQ-R021, REQ-R075). */
function normaliseRoomName(raw: string): string {
  return raw
    .normalize('NFC')
    .replace(/’/g, "'")
    .split(' ')
    .filter((word) => word !== '')
    .join(' ');
}

/** One character of a name (REQ-R023): letters and digits of any script, ASCII space, apostrophe, the punctuation. */
function isNameCharacter(character: string): boolean {
  if (character === ' ' || character === "'") return true;
  if (/\p{White_Space}/u.test(character)) return false;
  if (APOSTROPHE_LIKE.has(character.codePointAt(0) ?? -1)) return false;
  if (/[\p{L}\p{Nd}]/u.test(character)) return true;
  return PUNCTUATION.includes(character);
}

/** Checks a typed name in the order of the server: empty, too long, then characters. */
export function checkRoomName(raw: string): RoomNameCheck {
  const name = normaliseRoomName(raw);
  const characters = [...name];
  const count = characters.length;
  if (count === 0) return { ok: false, error: 'empty', count };
  if (count > MAX_ROOM_NAME_LENGTH) return { ok: false, error: 'too_long', count };
  if (!characters.every(isNameCharacter)) return { ok: false, error: 'characters', count };
  return { ok: true, name };
}
