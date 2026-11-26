import { useRef, useState, type ReactElement } from 'react';
import type { AdminUserDetail } from '../api/admin';
import { COPY } from '../auth/copy';
import { Alert } from '../components/Alert';
import { FocusedHeading } from '../components/FocusedHeading';
import { Notice } from '../components/Notice';
import type { StartResetState } from './useStartReset';

type CopyOutcome = 'none' | 'copied' | 'failed';

type ResetLinkPanelProps = {
  user: AdminUserDetail;
  state: Exclude<StartResetState, { phase: 'idle' }>;
  cancelling: boolean;
  cancelFailed: boolean;
  onCancel: () => void;
  onRetry: () => void;
  onBack: () => void;
};

function selectText(node: Node | null): void {
  const selection = window.getSelection();
  if (node === null || selection === null) return;
  const range = document.createRange();
  range.selectNodeContents(node);
  selection.removeAllRanges();
  selection.addRange(range);
}

type ReadyLinkProps = Pick<ResetLinkPanelProps, 'cancelling' | 'cancelFailed' | 'onCancel'> & { link: string };

/** The one-time link with "Copy link" (REQ-075) and "Cancel reset". */
function ReadyLink({ link, cancelling, cancelFailed, onCancel }: ReadyLinkProps): ReactElement {
  const [outcome, setOutcome] = useState<CopyOutcome>('none');
  const boxRef = useRef<HTMLDivElement>(null);

  async function copy(): Promise<void> {
    setOutcome('none');
    try {
      // Throws too where there is no clipboard API at all, for example over plain HTTP.
      await navigator.clipboard.writeText(link);
      setOutcome('copied');
    } catch {
      // Leave the person one step from copying it by hand.
      selectText(boxRef.current);
      setOutcome('failed');
    }
  }

  return (
    <>
      <Notice kind="info">{COPY.giveLink}</Notice>
      <div
        ref={boxRef}
        className="link-box"
        role="textbox"
        aria-readonly="true"
        aria-label={COPY.linkTitle}
        tabIndex={0}
      >
        {link}
      </div>
      <div className="card__section">
        {outcome === 'failed' && <Alert>{COPY.linkNotCopied}</Alert>}
        {cancelFailed && <Alert>{COPY.genericError}</Alert>}
        <div className="btn-row btn-row--start">
          <button type="button" className="btn btn--primary" onClick={() => void copy()}>
            {COPY.copyLink}
          </button>
          <button type="button" className="btn btn--secondary" disabled={cancelling} onClick={onCancel}>
            {COPY.cancelReset}
          </button>
        </div>
        {/* Always present, so a screen reader announces the text when it appears. */}
        <p className="field__hint copy-status" role="status">
          {outcome === 'copied' ? COPY.linkCopied : ''}
        </p>
      </div>
    </>
  );
}

/** S10: the link being made, the link, or the failure to make it. */
export function ResetLinkPanel(props: ResetLinkPanelProps): ReactElement {
  const { user, state, onRetry, onBack } = props;
  const forUser = COPY.forUser(`${user.name} ${user.surname}`, user.login);

  if (state.phase === 'creating') {
    return (
      <section className="card card--wide" aria-busy="true">
        <FocusedHeading key={state.phase}>{COPY.creatingLink}</FocusedHeading>
        <p className="lead">{forUser}</p>
        <div className="link-box">
          <span className="skeleton" />
        </div>
        <div className="card__section btn-row btn-row--start">
          <button type="button" className="btn btn--primary" disabled>
            {COPY.copyLink}
          </button>
          {/* Disabled: a cancel sent now could reach the server before the start does. */}
          <button type="button" className="btn btn--secondary" disabled>
            {COPY.cancelReset}
          </button>
        </div>
      </section>
    );
  }

  if (state.phase === 'failed') {
    return (
      <section className="card card--wide">
        <FocusedHeading key={state.phase}>{COPY.linkTitle}</FocusedHeading>
        <p className="lead">{forUser}</p>
        <Alert>{COPY.linkCreateError}</Alert>
        <div className="btn-row btn-row--start">
          <button type="button" className="btn btn--primary" onClick={onRetry}>
            {COPY.tryAgain}
          </button>
          <button type="button" className="btn btn--secondary" onClick={onBack}>
            {COPY.backToUser}
          </button>
        </div>
      </section>
    );
  }

  return (
    <section className="card card--wide">
      <FocusedHeading key={state.phase}>{COPY.linkReady}</FocusedHeading>
      <p className="lead">
        {forUser} {COPY.sessionsHaveEnded}
      </p>
      <ReadyLink
        key={state.resetLink}
        link={state.resetLink}
        cancelling={props.cancelling}
        cancelFailed={props.cancelFailed}
        onCancel={props.onCancel}
      />
    </section>
  );
}
