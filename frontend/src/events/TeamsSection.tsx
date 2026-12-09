import { useId, type MouseEvent, type ReactElement } from 'react';
import { Notice } from '../components/Notice';
import type { EventPage, EventParticipant, TeamDraw, TeamMember, TeamName } from './api';
import { EVENTS_COPY } from './copy';
import { formatEventTime } from './eventForm';
import { drawControl, resultControl, winnerOf } from './matchResult';
import { teamsOf } from './teamDraw';

type TeamsSectionProps = {
  /**
   * The live event page: the viewer's role, the time, the latest draw (null before the first one,
   * REQ-T052), the current result and the current participants, in the order of the page.
   */
  event: Pick<EventPage, 'type' | 'isCreator' | 'startsAt' | 'latestDraw' | 'result' | 'participants'>;
  /** The page's clock, which ticks every 30 s (useNow), so the result control is enabled with no reload. */
  now: Date;
  viewerId: number;
  /** "Teams drawn.", "Result saved." or "Result cleared.", at the top of this section (PSC-1, DM-6), or null. */
  notice: string | null;
  onDraw: (trigger: HTMLButtonElement) => void;
  onResult: (trigger: HTMLButtonElement) => void;
};

/**
 * The Teams section of a football match, the last section of the event page (REQ-T043, DT-6, DT-7;
 * match-results DM-2 to DM-6): "No teams yet." before any draw; after a draw, its time, Team A and
 * Team B, and the people who are in no team. The event creator has the draw control and, once there is
 * a draw, the result control, both in one group in the head (rule A). A control the state refuses is
 * aria-disabled with its reason below the head, and a press does nothing (rule B, events D-E5). The
 * winning team carries the badge "Winner" for every viewer (REQ-M062). Nothing here moves a person
 * between teams (REQ-T028).
 */
export function TeamsSection({ event, now, viewerId, notice, onDraw, onResult }: TeamsSectionProps): ReactElement {
  const titleId = useId();
  const drawReasonId = useId();
  const resultReasonId = useId();
  const draw = drawControl(event);
  const result = resultControl(event, now);
  const drawBlocked = draw.kind === 'draw_again' && draw.blockedByResult;
  const resultWaiting = result.kind !== 'hidden' && !result.finished;

  return (
    <section className="section" aria-labelledby={titleId}>
      <div className="event-section__head">
        <h2 className="section__title" id={titleId}>
          {EVENTS_COPY.teams.heading}
        </h2>
        {draw.kind !== 'hidden' && (
          // The draw button is always the first child and each button is one element whose class and
          // label change, so the focus can come back to it after a dialog (DM-2).
          <div className="section-controls">
            <button
              type="button"
              className={draw.kind === 'draw' ? 'btn btn--primary' : 'btn btn--secondary'}
              aria-disabled={drawBlocked ? true : undefined}
              aria-describedby={drawBlocked ? drawReasonId : undefined}
              onClick={(click: MouseEvent<HTMLButtonElement>) => {
                if (!drawBlocked) onDraw(click.currentTarget);
              }}
            >
              {draw.kind === 'draw' ? EVENTS_COPY.teams.draw : EVENTS_COPY.teams.drawAgain}
            </button>
            {result.kind !== 'hidden' && (
              <button
                type="button"
                className={result.kind === 'declare' ? 'btn btn--primary' : 'btn btn--secondary'}
                aria-disabled={resultWaiting ? true : undefined}
                aria-describedby={resultWaiting ? resultReasonId : undefined}
                onClick={(click: MouseEvent<HTMLButtonElement>) => {
                  if (!resultWaiting) onResult(click.currentTarget);
                }}
              >
                {result.kind === 'declare' ? EVENTS_COPY.result.declare : EVENTS_COPY.result.change}
              </button>
            )}
          </div>
        )}
      </div>
      {notice !== null && <Notice kind="success">{notice}</Notice>}
      {drawBlocked && (
        <p className="reason" id={drawReasonId}>
          {EVENTS_COPY.reason.drawBlocked}
        </p>
      )}
      {resultWaiting && (
        <p className="reason" id={resultReasonId}>
          {EVENTS_COPY.reason.resultNotYet}
        </p>
      )}
      {event.latestDraw === null ? (
        <div className="empty">
          <p>{EVENTS_COPY.teams.empty}</p>
        </div>
      ) : (
        <DrawnTeams
          draw={event.latestDraw}
          participants={event.participants}
          viewerId={viewerId}
          winner={winnerOf(event.result)}
        />
      )}
    </section>
  );
}

type DrawnTeamsProps = {
  draw: TeamDraw;
  participants: readonly EventParticipant[];
  viewerId: number;
  /** The team of the current result, or null (REQ-M062). */
  winner: TeamName | null;
};

/** The latest draw (REQ-T030, REQ-T032): the time to the minute (F10), the two teams, then who is in no team. */
function DrawnTeams({ draw, participants, viewerId, winner }: DrawnTeamsProps): ReactElement {
  const view = teamsOf(draw, participants);
  // Everyone in no team is a current participant, so none of them carries "Not in the event".
  const notInTeam = view.notInTeam.map(({ userId, login, name, surname }) => ({ userId, login, name, surname, inEvent: true }));
  return (
    <>
      <p className="teams-drawn">{EVENTS_COPY.teams.drawnAt(formatEventTime(draw.drawnAt))}</p>
      <div className="teams">
        <TeamCard title={EVENTS_COPY.teams.teamA} members={view.teamA} viewerId={viewerId} winner={winner === 'A'} />
        <TeamCard title={EVENTS_COPY.teams.teamB} members={view.teamB} viewerId={viewerId} winner={winner === 'B'} />
      </div>
      {notInTeam.length > 0 && <TeamCard title={EVENTS_COPY.teams.notInTeam} members={notInTeam} viewerId={viewerId} />}
    </>
  );
}

type TeamCardProps = { title: string; members: readonly TeamMember[]; viewerId: number; winner?: boolean };

/**
 * One card: Team A, Team B or "Not in a team", all of the same style; no colour carries meaning
 * (REQ-T027). The winning card has the text badge "Winner" inside its title, so the card and its list
 * are named "Team B Winner"; its border only repeats the word (DM-5).
 */
function TeamCard({ title, members, viewerId, winner = false }: TeamCardProps): ReactElement {
  const titleId = useId();
  return (
    <section className={winner ? 'team team--winner' : 'team'} aria-labelledby={titleId}>
      <h3 className="team__title" id={titleId}>
        {title}
        {winner && (
          <>
            {' '}
            <span className="badge badge--winner">{EVENTS_COPY.teams.winner}</span>
          </>
        )}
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
