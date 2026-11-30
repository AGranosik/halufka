import type { ReactElement } from 'react';
import { Route, Routes } from 'react-router';
import { LoginPage } from '../pages/LoginPage';
import { AdminUserPage } from '../pages/AdminUserPage';
import { AdminUsersPage } from '../pages/AdminUsersPage';
import { NotFoundPage } from '../pages/placeholderPages';
import { RegisterPage } from '../pages/RegisterPage';
import { ResetPage } from '../pages/ResetPage';
import { WelcomePage } from '../pages/WelcomePage';
import { CreateRoomPlaceholder, JoinPlaceholder, RoomPlaceholder, RoomsListPlaceholder } from '../rooms/placeholders';
import { RequireSession } from '../session/RequireSession';
import { PATHS } from './paths';
import { RootRoute } from './RootRoute';

/** The route table. The reset page is public (REQ-046). */
export function AppRoutes(): ReactElement {
  return (
    <Routes>
      <Route path={PATHS.root} element={<RootRoute />}>
        <Route index element={<JoinPlaceholder />} />
      </Route>
      <Route path={PATHS.login} element={<LoginPage />} />
      <Route path={PATHS.register} element={<RegisterPage />} />
      <Route path={PATHS.reset} element={<ResetPage />} />
      {/* The keys remount the guard between the two groups, so the session is checked again. */}
      <Route element={<RequireSession key="user" access="user" />}>
        <Route path={PATHS.welcome} element={<WelcomePage />} />
        <Route path={PATHS.rooms} element={<RoomsListPlaceholder />} />
        <Route path={PATHS.roomNew} element={<CreateRoomPlaceholder />} />
        <Route path={PATHS.room} element={<RoomPlaceholder />} />
      </Route>
      <Route element={<RequireSession key="admin" access="admin" />}>
        <Route path={PATHS.admin} element={<AdminUsersPage />} />
        <Route path={PATHS.adminUser} element={<AdminUserPage />} />
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}
