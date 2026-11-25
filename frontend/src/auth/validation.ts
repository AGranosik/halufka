/**
 * Input rules for login, password, name and surname (REQ-007 to REQ-009, REQ-034, REQ-037).
 *
 * These mirror backend/internal/account/rules.go. The server is the authority; this copy gives
 * the user the same answer before the request is sent. Failures return message KEYS, never copy:
 * the wording comes from the UI design step.
 */

export type ValidationField = 'login' | 'password' | 'name' | 'surname';
export type ValidationCode = 'length' | 'characters' | 'whitespace';
export type ValidationKey = `${ValidationField}.${ValidationCode}`;

export type Checked<T> = { ok: true; value: T } | { ok: false; key: ValidationKey };

/** Lengths are counted in code points (REQ-034). */
export const LENGTH_LIMITS = {
  login: { min: 5, max: 30 },
  password: { min: 8, max: 128 },
  personName: { min: 2, max: 50 },
} as const;

const WHITE_SPACE = /^\p{White_Space}$/u;
const LONE_SURROGATE = /\p{Cs}/u;
const LOGIN_CHARACTER = /^[A-Za-z0-9._-]$/;
/** Letters (any script, accents included), space, hyphen and the ASCII apostrophe only. U+2019 is changed to U+0027 before this check. */
const PERSON_NAME_CHARACTER = /^[\p{L} '-]$/u;
/** The typographic apostrophe, which a name may be typed with (REQ-037). */
const TYPOGRAPHIC_APOSTROPHE = /’/g;

function isLoginCharacter(ch: string): boolean {
  return LOGIN_CHARACTER.test(ch);
}

function isPasswordCharacter(ch: string): boolean {
  return !WHITE_SPACE.test(ch);
}

/** Modifier letters that look like an apostrophe. Unicode counts them as letters, so they are rejected here (REQ-037, OQ-79 part 2). */
const APOSTROPHE_LIKE_LETTERS = new Set(['ʹ', 'ʻ', 'ʼ', 'ʽ', 'ʾ', 'ʿ', 'ˈ', 'ˮ']);

function isPersonNameCharacter(ch: string): boolean {
  return !APOSTROPHE_LIKE_LETTERS.has(ch) && PERSON_NAME_CHARACTER.test(ch);
}

function codePointLength(value: string): number {
  return [...value].length;
}

/** Trims the characters that the Unicode White_Space property covers, as Go's strings.TrimSpace does. */
function trimWhiteSpace(value: string): string {
  return value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '');
}

/**
 * Prepares a typed name or surname: NFC first, so an accent typed as two characters is one letter;
 * then U+2019 becomes U+0027; then the edges are trimmed. The result is validated and sent.
 */
function normalisePersonName(raw: string): string {
  return trimWhiteSpace(raw.normalize('NFC').replace(TYPOGRAPHIC_APOSTROPHE, "'"));
}

function lengthBreak(field: ValidationField, value: string, min: number, max: number): ValidationKey | null {
  const length = codePointLength(value);
  return length < min || length > max ? `${field}.length` : null;
}

/** The first character that is not allowed decides the key: white space, or any other character. */
function characterBreak(
  field: ValidationField,
  value: string,
  isAllowed: (ch: string) => boolean,
): ValidationKey | null {
  for (const ch of value) {
    if (isAllowed(ch)) continue;
    return WHITE_SPACE.test(ch) ? `${field}.whitespace` : `${field}.characters`;
  }
  return null;
}

function outcome<T>(key: ValidationKey | null, value: T): Checked<T> {
  return key === null ? { ok: true, value } : { ok: false, key };
}

/** 5 to 30 characters: A-Z, a-z, 0-9, dot, underscore, hyphen. Not trimmed. */
export function validateLogin(login: string): Checked<string> {
  const { min, max } = LENGTH_LIMITS.login;
  const key: ValidationKey | null =
    lengthBreak('login', login, min, max) ?? characterBreak('login', login, isLoginCharacter);
  return outcome(key, login);
}

/** 8 to 128 characters, no white space. Not trimmed. */
export function validatePassword(password: string): Checked<string> {
  // Mirrors the UTF-8 check on the server, which runs before the length check.
  if (LONE_SURROGATE.test(password)) return { ok: false, key: 'password.characters' };
  const { min, max } = LENGTH_LIMITS.password;
  const key: ValidationKey | null =
    lengthBreak('password', password, min, max) ?? characterBreak('password', password, isPasswordCharacter);
  return outcome(key, password);
}

function validatePersonName(field: 'name' | 'surname', raw: string): Checked<string> {
  const value = normalisePersonName(raw);
  const { min, max } = LENGTH_LIMITS.personName;
  const key: ValidationKey | null =
    lengthBreak(field, value, min, max) ?? characterBreak(field, value, isPersonNameCharacter);
  return outcome(key, value);
}

/** 2 to 50 characters after NFC, apostrophe and trim normalisation. Returns the normalised name as the value. */
export function validateName(name: string): Checked<string> {
  return validatePersonName('name', name);
}

/** Same rules and normalisation as validateName, with the surname keys. */
export function validateSurname(surname: string): Checked<string> {
  return validatePersonName('surname', surname);
}
