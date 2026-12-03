import { useId, type MouseEvent, type ReactElement } from 'react';
import { EVENTS_COPY } from './copy';

type ManageSectionProps = {
  onEdit: (trigger: HTMLButtonElement) => void;
  onDelete: (trigger: HTMLButtonElement) => void;
};

/**
 * "Manage event": the creator's two actions (REQ-E068). Edit is secondary and Delete is danger.
 * Neither is refused by the time (REQ-E034, REQ-E037), so neither is disabled.
 */
export function ManageSection({ onEdit, onDelete }: ManageSectionProps): ReactElement {
  const titleId = useId();
  return (
    <section className="section" aria-labelledby={titleId}>
      <h2 className="section__title" id={titleId}>
        {EVENTS_COPY.manage.heading}
      </h2>
      <div className="actions">
        <button
          type="button"
          className="btn btn--secondary"
          onClick={(event: MouseEvent<HTMLButtonElement>) => onEdit(event.currentTarget)}
        >
          {EVENTS_COPY.manage.edit}
        </button>
        <button
          type="button"
          className="btn btn--danger"
          onClick={(event: MouseEvent<HTMLButtonElement>) => onDelete(event.currentTarget)}
        >
          {EVENTS_COPY.manage.delete}
        </button>
      </div>
    </section>
  );
}
