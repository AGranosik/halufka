import type { ReactElement } from 'react';
import { Route, Routes } from 'react-router';
import { LoginPage } from '../pages/LoginPage';
import { AdminUserPage } from '../pages/AdminUserPage';
import { AdminUsersPage } from '../pages/AdminUsersPage';
import { NotFoundPage } from '../pages/placeholderPages';
import { RegisterPage } from '../pages/RegisterPage';
import { ResetPage } from '../pages/ResetPage';
import { WelcomePage } from '../pages/WelcomePage';
import { CreateEventPage } from '../events/CreateEventPage';
import { EventPage } from '../events/EventPage';
import { CreateRoomPage } from '../rooms/CreateRoomPage';
import { JoinPage } from '../rooms/JoinPage';
import { RoomPage } from '../rooms/RoomPage';
import { RoomsListPage } from '../rooms/RoomsListPage';
import { RequireSession } from '../session/RequireSession';
import { PATHS } from './paths';
import { RootRoute } from './RootRoute';

/** The route table. The reset page is public (REQ-046). */
export function AppRoutes(): ReactElement {
  return (
    <Routes>
      <Route path={PATHS.root} element={<RootRoute />}>
        <Route index element={<JoinPage />} />
      </Route>
      <Route path={PATHS.login} element={<LoginPage />} />
      <Route path={PATHS.register} element={<RegisterPage />} />
      <Route path={PATHS.reset} element={<ResetPage />} />
      {/* The keys remount the guard between the two groups, so the session is checked again. */}
      <Route element={<RequireSession key="user" access="user" />}>
        <Route path={PATHS.welcome} element={<WelcomePage />} />
        <Route path={PATHS.rooms} element={<RoomsListPage />} />
        <Route path={PATHS.roomNew} element={<CreateRoomPage />} />
        <Route path={PATHS.room} element={<RoomPage />} />
        <Route path={PATHS.eventNew} element={<CreateEventPage />} />
        <Route path={PATHS.event} element={<EventPage />} />
      </Route>
      <Route element={<RequireSession key="admin" access="admin" />}>
        <Route path={PATHS.admin} element={<AdminUsersPage />} />
        <Route path={PATHS.adminUser} element={<AdminUserPage />} />
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}
