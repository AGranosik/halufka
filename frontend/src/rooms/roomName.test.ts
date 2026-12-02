import { describe, expect, it } from 'vitest';
import { checkRoomName } from './roomName';

/** The same rules as the server (backend/internal/rooms/names.go), checked before submit. */

describe('room name rules before submit (REQ-R020 to REQ-R023, REQ-R075)', () => {
  it('removes the ASCII spaces at both ends and collapses inner runs of them (REQ-R021)', () => {
    expect(checkRoomName('   Book   club  ')).toEqual({ ok: true, name: 'Book club' });
  });

  it('stores the typographic apostrophe as U+0027, whichever apostrophe was typed (REQ-R075)', () => {
    expect(checkRoomName('Ann’s room')).toEqual({ ok: true, name: "Ann's room" });
    expect(checkRoomName("Ann's room")).toEqual({ ok: true, name: "Ann's room" });
  });

  it('normalises to NFC, so a letter and a combining accent become one character (REQ-R075)', () => {
    expect(checkRoomName('Café')).toEqual({ ok: true, name: 'Café' });
  });

  it('accepts letters and digits of any script, accents, and the allowed punctuation (REQ-R023)', () => {
    expect(checkRoomName('Éclair 2026 - Club (A & B): what? yes! ok, fine.')).toMatchObject({ ok: true });
    expect(checkRoomName('Клуб 東京 42')).toMatchObject({ ok: true });
  });

  it('refuses an empty name, also one that is only spaces (REQ-R022)', () => {
    expect(checkRoomName('')).toEqual({ ok: false, error: 'empty', count: 0 });
    expect(checkRoomName('     ')).toEqual({ ok: false, error: 'empty', count: 0 });
  });

  it('counts characters, not bytes: 50 is the longest name (REQ-R020)', () => {
    expect(checkRoomName('a'.repeat(50))).toMatchObject({ ok: true });
    expect(checkRoomName('東'.repeat(50))).toMatchObject({ ok: true });
    expect(checkRoomName('a'.repeat(51))).toEqual({ ok: false, error: 'too_long', count: 51 });
    expect(checkRoomName('東'.repeat(51))).toEqual({ ok: false, error: 'too_long', count: 51 });
  });

  it('counts the name after the spaces are removed and the combining marks are composed', () => {
    expect(checkRoomName(`  ${'é'.repeat(50)}  `)).toMatchObject({ ok: true, name: 'é'.repeat(50) });
  });

  it.each([
    ['a tab', 'Book\tclub'],
    ['a leading tab', '\tBook club'],
    ['a line feed', 'Book\nclub'],
    ['a no-break space', 'Book club'],
    ['an em space', 'Book club'],
    ['an at sign', 'Book@club'],
    ['a slash', 'Book/club'],
    ['a quote mark', 'Book "club"'],
    ['a modifier letter apostrophe', 'Annʼs room'],
    ['an emoji', 'Book club \u{1f600}'],
  ])('refuses %s, and does not trim or replace it (REQ-R023)', (_label, name) => {
    expect(checkRoomName(name)).toMatchObject({ ok: false, error: 'characters' });
  });

  it('treats a lone tab as a character error, not as an empty name (REQ-R023)', () => {
    expect(checkRoomName('\t')).toMatchObject({ ok: false, error: 'characters' });
    expect(checkRoomName('  ')).toMatchObject({ ok: false, error: 'empty' });
  });
});
