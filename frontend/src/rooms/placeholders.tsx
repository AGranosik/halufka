import type { ReactElement } from 'react';

/*
 * Stand-ins for the room screens. The screens wait for the approved designs (U2 gate), so each
 * renders an empty main and no text. The screen steps replace them: F5 (rooms list), F6 (create
 * room), F7 (room page), F12 (join page).
 */

export function RoomsListPlaceholder(): ReactElement {
  return <main />;
}

export function CreateRoomPlaceholder(): ReactElement {
  return <main />;
}

export function RoomPlaceholder(): ReactElement {
  return <main />;
}

export function JoinPlaceholder(): ReactElement {
  return <main />;
}
