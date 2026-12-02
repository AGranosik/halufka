import type { Location, To } from 'react-router';

/**
 * The invitation link of an address (REQ-R008, REQ-R032). `hash` is the fragment with its "#"
 * (the token), or '' when there is none. `bare` is the address "/#": a "#" with nothing after it.
 */
export type InvitationLink = { hash: string; bare: boolean };

export const NO_LINK: InvitationLink = { hash: '', bare: false };
export const BARE_LINK: InvitationLink = { hash: '', bare: true };

/**
 * The mark of "/#" on the pages after it. The router takes the "#" away when it is empty, so the
 * mark is a query of the page's address instead.
 */
export const BARE_LINK_SEARCH = '?link=bare';

/**
 * Reads the invitation link of an address. A "#" with nothing after it reaches the router with an
 * empty hash, so on the first page the address bar is read as well.
 */
export function invitationLink(location: Location): InvitationLink {
  if (location.hash === '#') return BARE_LINK;
  if (location.hash !== '') return { hash: location.hash, bare: false };
  return location.search === BARE_LINK_SEARCH || window.location.href.endsWith('#') ? BARE_LINK : NO_LINK;
}

/** The address of a page that keeps the invitation link: its fragment, or the bare mark. */
export function keptLinkTo(pathname: string, link: InvitationLink): To {
  return link.bare ? { pathname, search: BARE_LINK_SEARCH } : { pathname, hash: link.hash };
}
