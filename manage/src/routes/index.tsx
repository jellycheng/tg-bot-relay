import { lazy, Suspense, type ReactNode } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { AdminLayout } from '../layouts/AdminLayout'
import { LoginPage } from '../pages/Login/LoginPage'
import { AppLoading } from './AppLoading'
import { ProtectedRoute } from './ProtectedRoute'

const DashboardPage = lazy(() =>
  import('../pages/Dashboard/DashboardPage').then((m) => ({
    default: m.DashboardPage,
  })),
)
const BotsPage = lazy(() =>
  import('../pages/Bots/BotsPage').then((m) => ({ default: m.BotsPage })),
)
const AdminsPage = lazy(() =>
  import('../pages/Admins/AdminsPage').then((m) => ({ default: m.AdminsPage })),
)
const AccountPage = lazy(() =>
  import('../pages/Account/AccountPage').then((m) => ({
    default: m.AccountPage,
  })),
)
const MessagesPage = lazy(() =>
  import('../pages/Messages/MessagesPage').then((m) => ({
    default: m.MessagesPage,
  })),
)
const AppsPage = lazy(() =>
  import('../pages/Apps/AppsPage').then((m) => ({ default: m.AppsPage })),
)

function Lazy({ children }: { children: ReactNode }) {
  return <Suspense fallback={<AppLoading />}>{children}</Suspense>
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<ProtectedRoute />}>
        <Route element={<AdminLayout />}>
          <Route
            index
            element={
              <Lazy>
                <DashboardPage />
              </Lazy>
            }
          />
          <Route
            path="bots"
            element={
              <Lazy>
                <BotsPage />
              </Lazy>
            }
          />
          <Route
            path="admins"
            element={
              <Lazy>
                <AdminsPage />
              </Lazy>
            }
          />
          <Route
            path="messages"
            element={
              <Lazy>
                <MessagesPage />
              </Lazy>
            }
          />
          <Route
            path="apps"
            element={
              <Lazy>
                <AppsPage />
              </Lazy>
            }
          />
          <Route
            path="account"
            element={
              <Lazy>
                <AccountPage />
              </Lazy>
            }
          />
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}