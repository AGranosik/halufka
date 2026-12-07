import { describe, expect, it } from 'vitest';
import type { EventParticipant, TeamDraw, TeamMember } from './api';
import { halfOf, selectAll, selectedIds, selectionStatus, teamsOf, toggleSelected } from './teamDraw';
import { ANNA_CREATOR, BEN, MIRA, PETER } from './testFixtures';

const member = (participant: EventParticipant, inEvent = true): TeamMember => ({
  userId: participant.userId,
  login: participant.login,
  name: participant.name,
  surname: participant.surname,
  inEvent,
});

/** A person who was in the event at the draw and has left since (REQ-T030). */
const LEO: TeamMember = { userId: 40, login: 'leo.g', name: 'Leo', surname: 'Grant', inEvent: false };

const draw = (teamA: TeamMember[], teamB: TeamMember[]): TeamDraw => ({
  id: 12,
  drawnAt: '2026-12-05T18:04:05Z',
  teams: [
    { team: 'A', members: teamA },
    { team: 'B', members: teamB },
  ],
});

describe('halfOf (REQ-T024, REQ-T042)', () => {
  it.each([
    [2, 1],
    [10, 5],
    [50, 25],
  ])('gives each team half of a team size of %i: %i', (teamSize, half) => {
    expect(halfOf(teamSize)).toBe(half);
  });
});

describe('teamsOf (REQ-T030, REQ-T032)', () => {
  it('keeps the members of each team in the order the server sent them', () => {
    const view = teamsOf(draw([member(MIRA), member(ANNA_CREATOR)], [member(PETER), member(BEN)]), [
      ANNA_CREATOR,
      BEN,
      MIRA,
      PETER,
    ]);
    expect(view.teamA.map((m) => m.userId)).toEqual([MIRA.userId, ANNA_CREATOR.userId]);
    expect(view.teamB.map((m) => m.userId)).toEqual([PETER.userId, BEN.userId]);
    expect(view.notInTeam).toEqual([]);
  });

  it('lists the current participants who are in neither team, in the order of the participant list', () => {
    const view = teamsOf(draw([member(ANNA_CREATOR)], [member(BEN)]), [ANNA_CREATOR, PETER, BEN, MIRA]);
    expect(view.notInTeam).toEqual([PETER, MIRA]);
  });

  it('keeps a team member who is no longer in the event in the team, with inEvent false', () => {
    const view = teamsOf(draw([member(ANNA_CREATOR)], [LEO]), [ANNA_CREATOR, BEN]);
    expect(view.teamB).toEqual([LEO]);
    expect(view.notInTeam).toEqual([BEN]);
  });

  it('shows an empty team as empty, when every member account was deleted', () => {
    const view = teamsOf(draw([], [member(BEN)]), [ANNA_CREATOR, BEN]);
    expect(view.teamA).toEqual([]);
    expect(view.notInTeam).toEqual([ANNA_CREATOR]);
  });
});

describe('the selection of the draw dialog (REQ-T021, REQ-T022, REQ-T044)', () => {
  const PARTICIPANTS = [ANNA_CREATOR, BEN, MIRA, PETER];

  it('starts with every current participant selected', () => {
    const selection = selectAll(PARTICIPANTS);
    expect([...selection].sort((a, b) => a - b)).toEqual([5, 7, 9, 11]);
  });

  it('unselects and selects again one person, and leaves the earlier selection as it was', () => {
    const start = selectAll(PARTICIPANTS);
    const without = toggleSelected(start, BEN.userId);
    expect(without.has(BEN.userId)).toBe(false);
    expect(start.has(BEN.userId)).toBe(true);
    expect(toggleSelected(without, BEN.userId).has(BEN.userId)).toBe(true);
  });

  it('sends the selected people in the order of the participant list', () => {
    const selection = toggleSelected(toggleSelected(new Set<number>(), PETER.userId), ANNA_CREATOR.userId);
    expect(selectedIds(selection, PARTICIPANTS)).toEqual([ANNA_CREATOR.userId, PETER.userId]);
  });

  it('neither counts nor sends a selected person who is no longer a participant', () => {
    const selection = selectAll(PARTICIPANTS);
    const now = [ANNA_CREATOR, MIRA, PETER];
    expect(selectedIds(selection, now)).toEqual([ANNA_CREATOR.userId, MIRA.userId, PETER.userId]);
    expect(selectionStatus(selection, now, 4)).toEqual({ count: 3, ready: false });
  });

  it('can draw only when exactly the team size is selected', () => {
    const all = selectAll(PARTICIPANTS);
    expect(selectionStatus(all, PARTICIPANTS, 4)).toEqual({ count: 4, ready: true });
    expect(selectionStatus(all, PARTICIPANTS, 2)).toEqual({ count: 4, ready: false });
    expect(selectionStatus(toggleSelected(all, BEN.userId), PARTICIPANTS, 2)).toEqual({ count: 3, ready: false });
    expect(selectionStatus(toggleSelected(toggleSelected(all, BEN.userId), MIRA.userId), PARTICIPANTS, 2)).toEqual({
      count: 2,
      ready: true,
    });
  });

  it('cannot draw while there are fewer participants than the team size', () => {
    const two = [ANNA_CREATOR, BEN];
    expect(selectionStatus(selectAll(two), two, 4)).toEqual({ count: 2, ready: false });
  });
});
