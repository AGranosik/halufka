/**
 * A line above the content after an action (handoff section 4): one line, in a status region.
 * `success` for a change that worked; `info` for a message that explains what happened.
 */
export type RoomNotice = { kind: 'success' | 'info'; text: string };
