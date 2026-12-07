import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { MemoryRouter, type InitialEntry } from 'react-router';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, stubApi } from '../test/api';
import { EventsSection } from './EventsSection';
import { deletedEventState } from './eventNotice';
import { EMPTY_LIST_BODY, EVENTS_URL, LIST_BODY, LIST_SUMMARIES, ROOM_ID, footballMatch, freezeClock, reply } from './testFixtures';

function renderSection(entry: InitialEntry = '/rooms/3') {
  const client = createQueryClient();
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[entry]}>
        <EventsSection roomId={ROOM_ID} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

const rows = async () => within(await screen.findByRole('list', { name: 'Events' })).getAllByRole('listitem');

describe('events section of the room page (REQ-E040, REQ-E069, REQ-E072)', () => {
  beforeEach(() => {
    freezeClock();
  });

  it('lists the events in the order the API sends them, with the time, the seats and the status words as text', async () => {
    stubApi({ [EVENTS_URL]: reply(200, LIST_BODY) });
    renderSection();

    const items = await rows();
    expect(items).toHaveLength(3);
    expect(items[0]).toHaveTextContent('Hike to Lookout Hill');
    expect(items[0]).toHaveTextContent('28 November 2026');
    expect(items[0]).toHaveTextContent('2 of 6 seats taken');
    expect(items[0]).toHaveTextContent('Past');
    expect(items[1]).toHaveTextContent('3 of 5 seats taken');
    expect(items[1]).not.toHaveTextContent(/Full|Past/);
    expect(items[2]).toHaveTextContent('4 of 4 seats taken');
    expect(items[2]).toHaveTextContent('Full');
  });

  it('makes each event name a link to its event page, and Create event a link to the create page', async () => {
    stubApi({ [EVENTS_URL]: reply(200, LIST_BODY) });
    renderSection();

    expect(await screen.findByRole('link', { name: 'Board game night' })).toHaveAttribute(
      'href',
      '/rooms/3/events/21',
    );
    expect(screen.getByRole('link', { name: 'Create event' })).toHaveAttribute('href', '/rooms/3/events/new');
  });

  it('shows the empty text when the room has no event', async () => {
    stubApi({ [EVENTS_URL]: reply(200, EMPTY_LIST_BODY) });
    renderSection();

    expect(await screen.findByText('No events yet. Create one.')).toBeInTheDocument();
    expect(screen.queryByRole('list', { name: 'Events' })).not.toBeInTheDocument();
  });

  it('shows the loading text while the list is read', async () => {
    const held = heldReply(reply(200, LIST_BODY));
    stubApi({ [EVENTS_URL]: held.handler });
    renderSection();

    expect(await screen.findByRole('status')).toHaveTextContent('Loading events...');
    held.release();
    expect(await rows()).toHaveLength(3);
  });

  it('shows the server text when the list cannot be read, and Try again reads it again', async () => {
    const api = stubApi({ [EVENTS_URL]: [errorReply(500, 'internal'), reply(200, LIST_BODY)] });
    const user = userEvent.setup();
    renderSection();

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('The events could not be loaded.');
    expect(alert).toHaveTextContent('Something went wrong on our side. Try again.');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await rows()).toHaveLength(3);
    expect(api.count(EVENTS_URL)).toBe(2);
  });

  it('shows the no-connection text when the list cannot be reached', async () => {
    stubApi({ [EVENTS_URL]: () => Promise.reject(new TypeError('Failed to fetch')) });
    renderSection();

    expect(await screen.findByRole('alert', {}, { timeout: 5000 })).toHaveTextContent(
      'We could not reach the server. Check your connection, then try again.',
    );
  });

  it('shows the deleted notice when the room page opens after an event was deleted', async () => {
    stubApi({ [EVENTS_URL]: reply(200, LIST_BODY) });
    renderSection({ pathname: '/rooms/3', state: deletedEventState('Quiz night') });

    expect(await screen.findByRole('status')).toHaveTextContent('Event "Quiz night" was deleted.');
  });

  it('shows "Football match" after the name of a football match, outside its link, and no team size (REQ-T041)', async () => {
    const [hike, game, quiz] = LIST_SUMMARIES;
    const match = { ...game, name: 'Thursday hall ball', ...footballMatch(10) };
    stubApi({ [EVENTS_URL]: reply(200, { events: [hike, match, quiz] }) });
    renderSection();

    const items = await rows();
    const link = within(items[1] as HTMLElement).getByRole('link', { name: 'Thursday hall ball' });
    expect(link).toHaveAttribute('href', '/rooms/3/events/21');
    const type = within(items[1] as HTMLElement).getByText('Football match');
    expect(link).not.toContainElement(type);
    expect(link.compareDocumentPosition(type) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(items[1]).not.toHaveTextContent(/5 v 5|10 players|Team size/);
    expect(items[0]).not.toHaveTextContent('Football match');
    expect(items[2]).not.toHaveTextContent('Football match');
  });
});
