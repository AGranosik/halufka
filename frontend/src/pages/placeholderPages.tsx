import type { ReactElement } from 'react';

/** Stand-ins for the screens. The visual design step and the screen steps replace each one. */
function Placeholder({ title }: { title: string }): ReactElement {
  return (
    <main>
      <h1>{title}</h1>
      <p>This screen is not built yet.</p>
    </main>
  );
}

export function LoginPage(): ReactElement {
  return <Placeholder title="Log in" />;
}

export function RegisterPage(): ReactElement {
  return <Placeholder title="Create account" />;
}

export function WelcomePage(): ReactElement {
  return <Placeholder title="Welcome" />;
}

export function ResetPage(): ReactElement {
  return <Placeholder title="Reset password" />;
}

export function AdminUsersPage(): ReactElement {
  return <Placeholder title="Users" />;
}

export function AdminUserPage(): ReactElement {
  return <Placeholder title="User" />;
}

export function NotFoundPage(): ReactElement {
  return <Placeholder title="Page not found" />;
}
