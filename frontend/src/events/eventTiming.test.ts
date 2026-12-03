import { describe, expect, it } from 'vitest';
import { hasPassed, isFull, zoneNameOf } from './eventTiming';
import { FUTURE, NOW, PAST } from './testFixtures';

describe('hasPassed (REQ-E014, REQ-E020)', () => {
  it('counts a time before now as passed, and a time after now as not passed', () => {
    expect(hasPassed(PAST, NOW)).toBe(true);
    expect(hasPassed(FUTURE, NOW)).toBe(false);
  });

  it('counts a time equal to now, to the minute, as passed', () => {
    expect(hasPassed('2026-12-03T10:00:00Z', new Date('2026-12-03T10:00:45Z'))).toBe(true);
  });

  it('does not count a time later in the current minute as passed', () => {
    expect(hasPassed('2026-12-03T10:01:00Z', new Date('2026-12-03T10:00:59Z'))).toBe(false);
  });
});

describe('isFull (REQ-E018)', () => {
  it('is full when the participants reach the maximum, and not before', () => {
    expect(isFull({ participantCount: 5, maximumUsers: 5 })).toBe(true);
    expect(isFull({ participantCount: 4, maximumUsers: 5 })).toBe(false);
  });
});

describe('zoneNameOf', () => {
  it('names the viewer time zone, for the time hint of the form', () => {
    expect(zoneNameOf(NOW)).toMatch(/\S/);
  });
});
