/**
 * Rooms texts: the approved copy of docs/design/rooms/handoff.md, section 5 (approved at the U2
 * gate, D-10, and the design approval, D-13). Placeholders are arguments of a function.
 */
export const ROOMS_COPY = {
  header: 'Rooms',
  common: {
    network: 'We could not reach the server. Check your connection, then try again.',
    server: 'Something went wrong on our side. Try again.',
    origin: 'This request was blocked. Reload the page and try again.',
    notCreator: 'Only the creator of this room can do this.',
    creatorCannotLeave: 'The creator cannot leave a room. Delete the room instead.',
    cannotRemoveCreator: 'The creator cannot be removed from the room.',
    multiStep: 'The change was not saved. Nothing changed. Try again.',
    goToRooms: 'Go to your rooms',
    limit: 'You have reached the limit of 20 rooms.',
    working: 'Working...',
  },
  roles: { creator: 'Creator', member: 'Member' },
  list: {
    title: 'Your rooms',
    create: 'Create room',
    loading: 'Loading your rooms...',
    errorTitle: 'Your rooms could not be loaded.',
    empty: 'You are not in any room yet.',
    emptyLink: 'Create one.',
    members: (count: number): string => (count === 1 ? '1 member' : `${count} members`),
  },
  form: {
    title: 'Create a room',
    name: 'Room name',
    hint: "1 to 50 characters. Letters, digits, spaces and . , ! ? ' - ( ) & : are allowed.",
    errorEmpty: 'Enter a room name.',
    errorTooLong: (count: number): string => `Use 50 characters or fewer. This name has ${count}.`,
    errorChars:
      "Remove the characters that are not allowed. Use letters, digits, spaces and . , ! ? ' - ( ) & :.",
    errorServer: 'The name was not accepted. Check it and try again.',
    submit: 'Create room',
    submitting: 'Creating room...',
    limitHint: 'Leave a room you no longer need, then try again.',
    notCreated: 'The room was not created.',
    cancel: 'Cancel',
  },
  rename: {
    title: 'Rename room',
    submit: 'Save name',
    submitting: 'Saving...',
  },
  room: {
    back: 'Back to your rooms',
    members: 'Members',
    settings: 'Room settings',
    membership: 'Membership',
    remove: 'Remove',
    invite: 'Invitation link',
    active: (date: string): string => `Active. Expires on ${date}.`,
    noLink: 'No invitation link. Create one.',
    createLink: 'Create invitation link',
    createNewLink: 'Create new link',
    turnOffLink: 'Turn off link',
    onlyYou: 'Only you are in this room. Share the link to invite people.',
    loading: 'Loading room...',
    errorTitle: 'This room could not be loaded.',
    joined: (room: string): string => `You joined "${room}".`,
    you: 'You',
    actions: {
      rename: 'Rename room',
      delete: 'Delete room',
      leave: 'Leave room',
    },
    notice: {
      renamed: 'Room renamed.',
      memberRemoved: (name: string): string => `${name} was removed from the room.`,
      memberGone: 'This person is no longer in the room.',
      linkTurnedOff: 'The invitation link is turned off.',
    },
  },
  linkDialog: {
    title: 'Invitation link created',
    body: (date: string): string =>
      `Share this link. Anyone who is signed in and opens it can join the room. It expires on ${date}.`,
    warning:
      'You cannot see this link again after you close this dialog. To get a new link, create one. The current link then stops working.',
    textbox: 'Invitation link',
    copy: 'Copy link',
    copied: 'Link copied.',
    note: 'Select the link and copy it.',
    close: 'Close',
  },
  confirm: {
    leave: {
      title: (room: string): string => `Leave "${room}"?`,
      body: 'You will lose access to this room. The creator can invite you again with a new link.',
      submit: 'Leave room',
    },
    remove: {
      title: (name: string): string => `Remove ${name} from the room?`,
      body: (name: string): string =>
        `${name} loses access at once. To join again, they need a link created after this removal.`,
      submit: 'Remove member',
    },
    delete: {
      title: (room: string): string => `Delete "${room}"?`,
      body: 'Every member loses access to this room, and its invitation link stops working.',
      submit: 'Delete room',
    },
    turnOff: {
      title: 'Turn off this invitation link?',
      body: 'The link stops working at once. Anyone who opens it will see that the link is not valid.',
      submit: 'Turn off link',
    },
    newLink: {
      title: 'Create a new invitation link?',
      body: 'The current link will stop working. Share the new link instead.',
      submit: 'Create new link',
    },
  },
  notAvailable: {
    title: 'This room is not available.',
    body: 'It may have been deleted, or you may no longer be a member. Check your rooms list.',
  },
  join: {
    checking: 'Checking the invitation link...',
    joining: 'Joining the room...',
    loginContext: 'Log in to open this invitation.',
    full: {
      title: 'This room is full.',
      body: 'The room already has 50 members. Ask the creator to remove a member, then open the link again.',
    },
    limit: {
      title: 'You have reached the limit of 20 rooms.',
      body: 'Leave a room to make space, then open the link again.',
    },
    rate: {
      title: 'Too many attempts. Try again later.',
      body: 'Wait a few minutes, then open the link again.',
    },
  },
  invalid: {
    pageTitle: 'link not valid',
    heading: 'This link is not valid.',
    body: 'It may have expired or been turned off. Ask the person who sent it for a new link.',
  },
} as const;
