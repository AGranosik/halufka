/**
 * Event texts: the copy keys of docs/design/events/handoff.md, sections 5 and 10.2, as approved.
 * Placeholders are arguments of functions. Texts that are reused from rooms or auth are taken from
 * their own copy tables (ROOMS_COPY, COPY), not copied here.
 */
export const EVENTS_COPY = {
  room: {
    heading: 'Events',
    create: 'Create event',
    empty: 'No events yet. Create one.',
    loading: 'Loading events...',
    errorTitle: 'The events could not be loaded.',
    seats: (taken: number, maximum: number): string => `${taken} of ${maximum} seats taken`,
    full: 'Full',
    past: 'Past',
  },
  load: {
    loading: 'Loading event...',
    errorTitle: 'The event could not be loaded.',
  },
  back: (roomName: string): string => `Back to ${roomName}`,
  meta: { creator: 'Creator', joined: 'Joined' },
  form: {
    title: 'Create event',
    name: 'Name',
    startsAt: 'Date and time',
    maximum: 'Maximum users',
    nameHint: "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed.",
    startsAtHint: (zone: string): string => `In your time zone, ${zone}.`,
    maximumHint: '2 to 50 people, including you.',
    submit: 'Create event',
    submitting: 'Creating event...',
    failed: 'The event was not created. Try again.',
  },
  error: {
    nameEmpty: 'Enter an event name.',
    nameLong: (count: number): string => `Use 50 characters or fewer. This name has ${count}.`,
    nameChars:
      "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :.",
    timeMissing: 'Enter a date and time.',
    timePast: 'Choose a time in the future.',
    maximumRange: 'Enter a number from 2 to 50.',
    maximumBelow: (count: number): string => `Set the maximum to ${count} or more. ${count} people are in this event.`,
    change: 'The change was not saved. Nothing changed. Try again.',
    notCreator: 'Only the creator of this event can do this.',
    creatorCannotLeave: 'The creator cannot leave this event. Delete the event instead.',
    cannotRemoveCreator: 'The creator cannot be removed from the event.',
  },
  notAvailable: {
    title: 'This event is not available.',
    body: 'It may have been deleted, or you may no longer be in this room.',
    backToRooms: 'Back to your rooms',
  },
  seat: {
    heading: 'Your seat',
    join: 'Join event',
    joining: 'Joining...',
    leave: 'Leave event',
    leaving: 'Leaving...',
  },
  reason: {
    full: 'This event is full.',
    joinPassed: 'This event has passed. You can no longer join it.',
    leavePassed: 'This event has passed. You can no longer leave it.',
    removePassed: 'This event has passed. Participants can no longer be removed.',
  },
  removedJoin: {
    title: 'You cannot join this event again.',
    text: 'The event creator removed you from it. You can still see the event and its participants.',
  },
  manage: { heading: 'Manage event', edit: 'Edit event', delete: 'Delete event' },
  participants: {
    heading: 'Participants',
    creator: 'Creator',
    you: 'You',
    remove: 'Remove',
    removing: 'Removing...',
  },
  edit: { title: 'Edit event', submit: 'Save event', saving: 'Saving...' },
  confirm: {
    leave: {
      title: (name: string): string => `Leave "${name}"?`,
      body: 'You will no longer take part in this event. You can join it again while it has a free seat and its time has not passed.',
      submit: 'Leave event',
    },
    remove: {
      title: 'Remove participant',
      body: (name: string): string => `${name} will no longer take part in this event. They cannot join it again.`,
      submit: 'Remove participant',
    },
    delete: {
      title: (name: string): string => `Delete "${name}"?`,
      body: 'Every member will stop seeing this event, and everyone who joined it will leave it.',
      submit: 'Delete event',
    },
  },
  notice: {
    created: 'Event created.',
    saved: 'Event saved.',
    joined: (name: string): string => `You joined "${name}".`,
    left: (name: string): string => `You left "${name}".`,
    removed: (name: string): string => `${name} was removed from the event.`,
    memberGone: 'This person is no longer in the event.',
    notParticipant: 'You are no longer in this event.',
    deleted: (name: string): string => `Event "${name}" was deleted.`,
  },
} as const;
