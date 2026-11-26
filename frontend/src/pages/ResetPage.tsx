import { useState, type ReactElement } from 'react';
import { useLocation } from 'react-router';
import type { ResetIdentity } from '../api/passwordReset';
import { Screen } from '../components/Screen';
import { IdentityStep } from '../reset/IdentityStep';
import { LinkNotValid } from '../reset/LinkNotValid';
import { PasswordStep } from '../reset/PasswordStep';

type Step = { name: 'identity'; mismatched: boolean } | { name: 'password' } | { name: 'link-invalid' };

const NOBODY: ResetIdentity = { login: '', name: '', surname: '' };

/** The two steps of one link. */
function ResetFlow({ token }: { token: string }): ReactElement {
  const [step, setStep] = useState<Step>({ name: 'identity', mismatched: false });
  const [identity, setIdentity] = useState(NOBODY);
  const onLinkInvalid = (): void => setStep({ name: 'link-invalid' });

  if (step.name === 'link-invalid') return <LinkNotValid />;
  if (step.name === 'password') {
    return (
      <PasswordStep
        token={token}
        identity={identity}
        onMismatch={() => setStep({ name: 'identity', mismatched: true })}
        onLinkInvalid={onLinkInvalid}
      />
    );
  }
  return (
    <IdentityStep
      token={token}
      values={identity}
      onChange={setIdentity}
      mismatched={step.mismatched}
      onConfirmed={() => setStep({ name: 'password' })}
      onLinkInvalid={onLinkInvalid}
    />
  );
}

/**
 * The public reset page (REQ-046). The token is in the URL fragment, which the browser never
 * sends to a server; it leaves the page only in a request body.
 */
export function ResetPage(): ReactElement {
  const token = useLocation().hash.slice(1);
  // The key starts the flow over when another link is opened in the same tab.
  return <Screen>{token === '' ? <LinkNotValid /> : <ResetFlow key={token} token={token} />}</Screen>;
}
