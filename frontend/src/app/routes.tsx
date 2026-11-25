import type { ReactElement } from 'react';
import { Navigate, Route, Routes } from 'react-router';
import {
  AdminUserPage,
  AdminUsersPage,
  LoginPage,
  NotFoundPage,
  RegisterPage,
  ResetPage,
  WelcomePage,
} from '../pages/placeholderPages';
import { PATHS } from './paths';

/** The route table. Pages are placeholders until the screen steps build them. */
export function AppRoutes(): ReactElement {
  return (
    <Routes>
      <Route path={PATHS.root} element={<Navigate to={PATHS.login} replace />} />
      <Route path={PATHS.login} element={<LoginPage />} />
      <Route path={PATHS.register} element={<RegisterPage />} />
      <Route path={PATHS.welcome} element={<WelcomePage />} />
      <Route path={PATHS.reset} element={<ResetPage />} />
      <Route path={PATHS.admin} element={<AdminUsersPage />} />
      <Route path={PATHS.adminUser} element={<AdminUserPage />} />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}
