import type { ReactElement } from 'react';
import { Link } from 'react-router';
import { Screen } from '../components/Screen';

type ResultCardProps = {
  title: string;
  body: string;
  action: { label: string; to: string };
};

/** A page that ends a path: one heading, one line of text and one way out (RM-09, RM-10, RM-08). */
export function ResultCard({ title, body, action }: ResultCardProps): ReactElement {
  return (
    <Screen>
      <section className="card">
        <div className="result">
          <span className="result__icon result__icon--error" aria-hidden="true">
            !
          </span>
          <h1 className="result__title">{title}</h1>
          <p>{body}</p>
          <Link className="btn btn--primary" to={action.to}>
            {action.label}
          </Link>
        </div>
      </section>
    </Screen>
  );
}
