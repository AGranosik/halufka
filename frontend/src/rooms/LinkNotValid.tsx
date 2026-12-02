import type { ReactElement } from 'react';
import { PATHS } from '../app/paths';
import { useDocumentTitle } from '../components/useDocumentTitle';
import { ROOMS_COPY } from './copy';
import { ResultCard } from './ResultCard';

/**
 * The one "link not valid" page (RM-09, REQ-R032). It is the same for every dead, refused,
 * malformed or missing token, and it never says which (REQ-R008).
 */
export function LinkNotValid(): ReactElement {
  useDocumentTitle(ROOMS_COPY.invalid.pageTitle);
  return (
    <ResultCard
      title={ROOMS_COPY.invalid.heading}
      body={ROOMS_COPY.invalid.body}
      action={{ label: ROOMS_COPY.common.goToRooms, to: PATHS.rooms }}
    />
  );
}
