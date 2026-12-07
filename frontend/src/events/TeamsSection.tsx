import { useId, type MouseEvent, type ReactElement } from 'react';
import { Notice } from '../components/Notice';
import type { EventParticipant, TeamDraw, TeamMember } from './api';
import { EVENTS_COPY } from './copy';
import { formatEventTime } from './eventForm';
import { teamsOf } from './teamDraw';

type TeamsSectionProps = {
  /** The latest draw, or null before the first one (REQ-T043, REQ-T052). */
  latestDraw: TeamDraw | null;
  /** The current participants, in the order of the page: who is in no team is listed in this order. */
  participants: readonly EventParticipant[];
  viewerId: number;
  /** Only the event creator sees the draw control (REQ-T043, events rule A). */
  canDraw: boolean;
  /** "Teams drawn." after a draw, at the top of this section (REQ-T045, PSC-1), or null. */
  notice: string | null;
  onDraw: (trigger: HTMLButtonElement) => void;
};

/**
 * The Teams section of a football match, the last section of the event page (REQ-T043, DT-6, DT-7):
 * "No teams yet." before any draw; after a draw, its time, Team A and Team B, and the people who are
 * in no team. Nothing here moves a person between teams (REQ-T028).
 */
export function TeamsSection({ latestDraw, participants, viewerId, canDraw, notice, onDraw }: TeamsSectionProps): ReactElement {
  const titleId = useId();
  const drawn = latestDraw !== null;

  return (
    <section className="section" aria-labelledby={titleId}>
      <div className="event-section__head">
        <h2 className="section__title" id={titleId}>
          {EVENTS_COPY.teams.heading}
        </h2>
        {canDraw && (
          // One element whose class and label change, so the focus can come back to it after a draw.
          // Never disabled: a draw is allowed at any time, and the dialog checks the selection.
          <button
            type="button"
            className={drawn ? 'btn btn--secondary' : 'btn btn--primary'}
            onClick={(event: MouseEvent<HTMLButtonElement>) => onDraw(event.currentTarget)}
          >
            {drawn ? EVENTS_COPY.teams.drawAgain : EVENTS_COPY.teams.draw}
          </button>
        )}
      </div>
      {notice !== null && <Notice kind="success">{notice}</Notice>}
      {latestDraw === null ? (
        <div className="empty">
          <p>{EVENTS_COPY.teams.empty}</p>
        </div>
      ) : (
        <DrawnTeams draw={latestDraw} participants={participants} viewerId={viewerId} />
      )}
    </section>
  );
}

type DrawnTeamsProps = { draw: TeamDraw; participants: readonly EventParticipant[]; viewerId: number };

/** The latest draw (REQ-T030, REQ-T032): the time to the minute (F10), the two teams, then who is in no team. */
function DrawnTeams({ draw, participants, viewerId }: DrawnTeamsProps): ReactElement {
  const view = teamsOf(draw, participants);
  // Everyone in no team is a current participant, so none of them carries "Not in the event".
  const notInTeam = view.notInTeam.map(({ userId, login, name, surname }) => ({ userId, login, name, surname, inEvent: true }));
  return (
    <>
      <p className="teams-drawn">{EVENTS_COPY.teams.drawnAt(formatEventTime(draw.drawnAt))}</p>
      <div className="teams">
        <TeamCard title={EVENTS_COPY.teams.teamA} members={view.teamA} viewerId={viewerId} />
        <TeamCard title={EVENTS_COPY.teams.teamB} members={view.teamB} viewerId={viewerId} />
      </div>
      {notInTeam.length > 0 && <TeamCard title={EVENTS_COPY.teams.notInTeam} members={notInTeam} viewerId={viewerId} />}
    </>
  );
}

type TeamCardProps = { title: string; members: readonly TeamMember[]; viewerId: number };

/** One card: Team A, Team B or "Not in a team", all of the same style; no colour carries meaning (REQ-T027). */
function TeamCard({ title, members, viewerId }: TeamCardProps): ReactElement {
  const titleId = useId();
  return (
    <section className="team" aria-labelledby={titleId}>
      <h3 className="team__title" id={titleId}>
        {title}
      </h3>
      {members.length === 0 ? (
        <p className="team__empty">{EVENTS_COPY.teams.noMembers}</p>
      ) : (
        <ul className="team__list" aria-labelledby={titleId}>
          {members.map((member) => (
            <TeamMemberRow key={member.userId} member={member} isViewer={member.userId === viewerId} />
          ))}
        </ul>
      )}
    </section>
  );
}

/** A member row: the participant row without actions, and no Creator label (DT-8, U8). */
function TeamMemberRow({ member, isViewer }: { member: TeamMember; isViewer: boolean }): ReactElement {
  const left = !member.inEvent;
  return (
    <li className="team-member">
      <div className="team-member__who">
        <span className="team-member__name">{`${member.name} ${member.surname}`}</span>
        <span className="team-member__login">{member.login}</span>
      </div>
      {(isViewer || left) && (
        <div className="team-member__badges">
          {isViewer && <span className="badge badge--you">{EVENTS_COPY.participants.you}</span>}
          {left && <span className="badge">{EVENTS_COPY.teams.notInEvent}</span>}
        </div>
      )}
    </li>
  );
}
