import { describe, expect, it } from 'vitest';
import { createdEventState, deletedEventState, readCreatedEvent, readDeletedEvent } from './eventNotice';

describe('the notice state of a navigation', () => {
  it('reads the created flag that a create leaves in the history state', () => {
    expect(readCreatedEvent(createdEventState())).toBe(true);
  });

  it('reads no created flag from any other history state', () => {
    expect(readCreatedEvent(null)).toBe(false);
    expect(readCreatedEvent({ joinedRoom: 'Book club' })).toBe(false);
    expect(readCreatedEvent('created')).toBe(false);
  });

  it('reads the name of a deleted event from the history state', () => {
    expect(readDeletedEvent(deletedEventState('Quiz night'))).toBe('Quiz night');
  });

  it('ignores a deleted name that is not a text', () => {
    expect(readDeletedEvent({ deletedEvent: 7 })).toBeNull();
    expect(readDeletedEvent(undefined)).toBeNull();
  });
});
