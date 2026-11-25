import { describe, expect, it } from 'vitest';
import { validateLogin, validateName, validatePassword, validateSurname } from './validation';

describe('validateLogin (REQ-007, REQ-009, REQ-034)', () => {
  it.each([
    ['5 characters (minimum)', 'abcde'],
    ['30 characters (maximum)', 'a'.repeat(30)],
    ['dot, underscore and hyphen', 'a.b_c-d'],
    ['upper and lower case with digits', 'Ab12C'],
  ])('accepts %s', (_name, login) => {
    expect(validateLogin(login)).toEqual({ ok: true, value: login });
  });

  it.each([
    ['4 characters', 'abcd'],
    ['31 characters', 'a'.repeat(31)],
  ])('rejects %s with login.length', (_name, login) => {
    expect(validateLogin(login)).toEqual({ ok: false, key: 'login.length' });
  });

  it('rejects an accented letter with login.characters', () => {
    expect(validateLogin('jöhnny')).toEqual({ ok: false, key: 'login.characters' });
  });

  it.each([
    ['a space', 'ab cde'],
    ['a tab', 'ab\tcde'],
    ['a no-break space', 'ab cde'],
  ])('rejects %s with login.whitespace', (_name, login) => {
    expect(validateLogin(login)).toEqual({ ok: false, key: 'login.whitespace' });
  });

  it('rejects other symbols with login.characters', () => {
    expect(validateLogin('user@x')).toEqual({ ok: false, key: 'login.characters' });
  });

  it('does not trim: a leading space is white space, not a trimmed value', () => {
    expect(validateLogin(' abcde')).toEqual({ ok: false, key: 'login.whitespace' });
  });

  it('checks the length before the characters', () => {
    expect(validateLogin('a b')).toEqual({ ok: false, key: 'login.length' });
  });
});

describe('validatePassword (REQ-008, REQ-009, REQ-034)', () => {
  it.each([
    ['8 characters (minimum)', 'abcdefgh'],
    ['128 characters (maximum)', 'a'.repeat(128)],
    ['punctuation and accents', 'pässwörd!'],
  ])('accepts %s', (_name, password) => {
    expect(validatePassword(password)).toEqual({ ok: true, value: password });
  });

  it.each([
    ['7 characters', 'abcdefg'],
    ['129 characters', 'a'.repeat(129)],
  ])('rejects %s with password.length', (_name, password) => {
    expect(validatePassword(password)).toEqual({ ok: false, key: 'password.length' });
  });

  it.each([
    ['a space', 'pass word'],
    ['a tab', 'pass\tword!'],
    ['a no-break space', 'pass word'],
    ['a trailing space', 'password '],
  ])('rejects %s with password.whitespace', (_name, password) => {
    expect(validatePassword(password)).toEqual({ ok: false, key: 'password.whitespace' });
  });

  it('counts code points, not UTF-16 units: 8 emoji are 8 characters', () => {
    const eightEmoji = '\u{1F600}'.repeat(8);
    expect(eightEmoji.length).toBe(16);
    expect(validatePassword(eightEmoji)).toEqual({ ok: true, value: eightEmoji });
  });

  it('counts code points at the maximum: 128 emoji pass, 129 fail', () => {
    expect(validatePassword('\u{1F600}'.repeat(128))).toMatchObject({ ok: true });
    expect(validatePassword('\u{1F600}'.repeat(129))).toEqual({ ok: false, key: 'password.length' });
  });

  it('rejects a lone surrogate with password.characters before the length check', () => {
    expect(validatePassword('\uD800')).toEqual({ ok: false, key: 'password.characters' });
  });
});

describe('validateName and validateSurname (REQ-037, REQ-034)', () => {
  it.each([
    ['2 characters (minimum)', 'Jo'],
    ['50 characters (maximum)', 'a'.repeat(50)],
    ['accented letters', 'José'],
    ['a letter with stroke', 'Łukasz'],
    ['an apostrophe', "O'Neil"],
    ['a hyphen', 'Anne-Marie'],
    ['a space inside', 'Mary Ann'],
  ])('accepts %s', (_name, value) => {
    expect(validateName(value)).toEqual({ ok: true, value });
  });

  it.each([
    ['1 character', 'J'],
    ['51 characters', 'a'.repeat(51)],
  ])('rejects %s with name.length', (_name, value) => {
    expect(validateName(value)).toEqual({ ok: false, key: 'name.length' });
  });

  it('trims leading and trailing spaces before the checks', () => {
    expect(validateName('  Ann  ')).toEqual({ ok: true, value: 'Ann' });
  });

  it('measures the length after trimming', () => {
    expect(validateName(' A ')).toEqual({ ok: false, key: 'name.length' });
    expect(validateName('   ')).toEqual({ ok: false, key: 'name.length' });
  });

  it('counts astral letters as one character each', () => {
    const fiftyAstral = '\u{1D400}'.repeat(50);
    expect(validateName(fiftyAstral)).toEqual({ ok: true, value: fiftyAstral });
    expect(validateName('\u{1D400}'.repeat(51))).toEqual({ ok: false, key: 'name.length' });
  });

  it.each([
    ['a digit', '4nna'],
    ['a period', 'Jr.'],
    ['a stray combining accent with no letter before it', '́a'],
  ])('rejects %s with name.characters', (_name, value) => {
    expect(validateName(value)).toEqual({ ok: false, key: 'name.characters' });
  });

  it('rejects an inner tab with name.whitespace', () => {
    expect(validateName('Mary\tAnn')).toEqual({ ok: false, key: 'name.whitespace' });
  });

  it('uses the surname keys for the surname', () => {
    expect(validateSurname('')).toEqual({ ok: false, key: 'surname.length' });
    expect(validateSurname('Smith3')).toEqual({ ok: false, key: 'surname.characters' });
    expect(validateSurname('  Smith  ')).toEqual({ ok: true, value: 'Smith' });
  });

  describe('typographic apostrophe (U+2019) is sent as U+0027', () => {
    it.each([
      ['in the middle', 'O’Neil', "O'Neil"],
      ['at the start', '’Ann', "'Ann"],
      ['with spaces around it', '  D’Arcy  ', "D'Arcy"],
    ])('accepts a typographic apostrophe %s for the name', (_name, typed, sent) => {
      expect(validateName(typed)).toEqual({ ok: true, value: sent });
    });

    it.each([
      ['in the middle', 'O’Neil', "O'Neil"],
      ['with spaces around it', '  D’Arcy  ', "D'Arcy"],
    ])('accepts a typographic apostrophe %s for the surname', (_name, typed, sent) => {
      expect(validateSurname(typed)).toEqual({ ok: true, value: sent });
    });

    it('counts the normalised apostrophe toward the 50 character limit', () => {
      // 49 letters and one U+2019 is 50 characters: accepted, and sent with U+0027.
      expect(validateName('a'.repeat(49) + '’')).toEqual({ ok: true, value: 'a'.repeat(49) + "'" });
      expect(validateName('a'.repeat(50) + '’')).toEqual({ ok: false, key: 'name.length' });
    });

    it('still rejects a typographic opening quote (U+2018) with name.characters', () => {
      expect(validateName('O‘Neil')).toEqual({ ok: false, key: 'name.characters' });
    });

    it('rejects a modifier letter apostrophe (U+02BC) with name.characters (OQ-79 part 2)', () => {
      expect(validateName('DʼArcy')).toEqual({ ok: false, key: 'name.characters' });
      expect(validateSurname('DʻArcy')).toEqual({ ok: false, key: 'surname.characters' });
    });
  });

  describe('NFC normalisation before validation', () => {
    it.each([
      ['an accent typed as e plus a combining acute', 'José', 'José'],
      ['an umlaut typed as u plus a combining diaeresis', 'Müller', 'Müller'],
      ['an accent already composed', 'José', 'José'],
    ])('accepts %s and sends the NFC form for the name', (_name, typed, sent) => {
      expect(validateName(typed)).toEqual({ ok: true, value: sent });
    });

    it.each([
      ['an accent typed as e plus a combining acute', 'José', 'José'],
      ['an accent already composed', 'José', 'José'],
    ])('accepts %s and sends the NFC form for the surname', (_name, typed, sent) => {
      expect(validateSurname(typed)).toEqual({ ok: true, value: sent });
    });

    it('applies the 50 character limit to the NFC form', () => {
      // 49 letters and one 'e' plus a combining acute: 50 characters after NFC.
      expect(validateName('e'.repeat(49) + 'é')).toEqual({ ok: true, value: 'e'.repeat(49) + 'é' });
      expect(validateName('e'.repeat(50) + 'é')).toEqual({ ok: false, key: 'name.length' });
    });
  });

  it('normalises only name and surname: login and password values are not changed', () => {
    // A Kelvin sign becomes ASCII K under NFC, so for login it must stay a rejected character.
    expect(validateLogin('Kabcde')).toEqual({ ok: false, key: 'login.characters' });
    expect(validateLogin('ab’cde')).toEqual({ ok: false, key: 'login.characters' });
    // The password is sent as typed: no NFC change and no apostrophe change.
    expect(validatePassword('pãssword’')).toEqual({ ok: true, value: 'pãssword’' });
  });
});
