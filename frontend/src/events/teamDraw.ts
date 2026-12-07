import type { EventParticipant, TeamDraw, TeamMember } from './api';

/**
 * The team draw of a football match, as the event page and the draw dialog need it
 * (docs/spec/event-types.md, sections 4.3 to 4.6). Pure functions: no texts, no requests.
 */

/** The players of each team: half of the team size, which is even (REQ-T016, REQ-T024, REQ-T042). */
export function halfOf(teamSize: number): number {
  return teamSize / 2;
}

/**
 * The latest draw as the Teams section shows it (REQ-T030, REQ-T032): each team's members in the
 * order the server sorted them, a member who left still in the team (`inEvent` false), and the
 * current participants who are in neither team ('Not in a team'), in the order of the participant list.
 */
export type DrawView = { teamA: TeamMember[]; teamB: TeamMember[]; notInTeam: EventParticipant[] };

export function teamsOf(draw: TeamDraw, participants: readonly EventParticipant[]): DrawView {
  const [teamA, teamB] = draw.teams;
  const drawn = new Set([...teamA.members, ...teamB.members].map((member) => member.userId));
  return {
    teamA: teamA.members,
    teamB: teamB.members,
    notInTeam: participants.filter((participant) => !drawn.has(participant.userId)),
  };
}

/** The people checked in the draw dialog, by user ID. */
export type DrawSelection = ReadonlySet<number>;

/** When the dialog opens, every current participant is selected (REQ-T021). */
export function selectAll(participants: readonly EventParticipant[]): DrawSelection {
  return new Set(participants.map((participant) => participant.userId));
}

/** Selects or unselects one person; the given selection is not changed. */
export function toggleSelected(selection: DrawSelection, userId: number): DrawSelection {
  const next = new Set(selection);
  if (next.has(userId)) next.delete(userId);
  else next.add(userId);
  return next;
}

/**
 * The user IDs that EV9 is sent: the selected people who are current participants, in the order of
 * the participant list. A selected person who is no longer in the list is neither counted nor sent.
 */
export function selectedIds(selection: DrawSelection, participants: readonly EventParticipant[]): number[] {
  return participants.filter((participant) => selection.has(participant.userId)).map((participant) => participant.userId);
}

/**
 * The count of the dialog, '{n} of {team size} selected', and whether 'Draw teams' can be pressed:
 * only when exactly the team size is selected (REQ-T022, REQ-T044). That also covers at least 2 and
 * an even number, because the team size is even and at least 2.
 */
export type SelectionStatus = { count: number; ready: boolean };

export function selectionStatus(
  selection: DrawSelection,
  participants: readonly EventParticipant[],
  teamSize: number,
): SelectionStatus {
  const count = selectedIds(selection, participants).length;
  return { count, ready: count === teamSize };
}
