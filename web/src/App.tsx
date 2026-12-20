import { Navigate, Route, Routes } from "react-router-dom";
import { useAuth } from "./lib/auth";
import type { ReactElement } from "react";
import Landing from "./pages/Landing";
import AuthCallback from "./pages/AuthCallback";
import Dashboard from "./pages/Dashboard";
import NewRoom from "./pages/NewRoom";
import Join from "./pages/Join";
import Room from "./pages/Room";
import Loading from "./components/Loading";

/** Sends signed-out visitors to the landing page, keeping no return path. */
function Protected({ children }: { children: ReactElement }) {
  const { user, loading } = useAuth();
  if (loading) return <Loading label="Checking your session" />;
  if (!user) return <Navigate to="/" replace />;
  return children;
}

export default function App() {
  const { user, loading } = useAuth();

  return (
    <Routes>
      <Route
        path="/"
        element={
          loading ? <Loading label="Loading" /> : user ? <Navigate to="/dashboard" replace /> : <Landing />
        }
      />
      <Route path="/auth/callback" element={<AuthCallback />} />
      <Route path="/join/:token" element={<Join />} />
      <Route
        path="/dashboard"
        element={
          <Protected>
            <Dashboard />
          </Protected>
        }
      />
      <Route
        path="/rooms/new"
        element={
          <Protected>
            <NewRoom />
          </Protected>
        }
      />
      <Route
        path="/rooms/:id"
        element={
          <Protected>
            <Room />
          </Protected>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
