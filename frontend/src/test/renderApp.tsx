import { QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import { Link, MemoryRouter, type InitialEntry } from 'react-router';
import { createQueryClient } from '../app/queryClient';
import { AppRoutes } from '../app/routes';

/**
 * The route table with the real query client, at a given address. `links` adds plain
 * links beside the app, for moves between routes that no screen offers.
 */
export function renderApp(entry: InitialEntry, links: string[] = []) {
  const client = createQueryClient();
  const view = render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[entry]}>
        {links.map((to) => (
          <Link key={to} to={to}>
            go {to}
          </Link>
        ))}
        <AppRoutes />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return { ...view, client };
}
