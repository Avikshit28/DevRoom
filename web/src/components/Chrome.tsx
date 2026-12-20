import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { useAuth } from "../lib/auth";

/** Site header and footer, shared by every page outside the room. */
export default function Chrome({ children }: { children: ReactNode }) {
  const { user, signOut } = useAuth();

  return (
    <>
      <header className="topbar">
        <div className="shell topbar-inner">
          <Link to={user ? "/dashboard" : "/"} className="brand">
            <span className="brand-mark" aria-hidden="true" />
            DevRoom
          </Link>
          <nav className="nav">
            {user ? (
              <>
                <span className="mono" style={{ color: "var(--text-dim)" }}>{user.name}</span>
                <button className="btn btn-ghost btn-sm" onClick={() => void signOut()}>
                  Sign out
                </button>
              </>
            ) : (
              <>
                <a href="#how">How it works</a>
                <a href="#roles">Roles</a>
              </>
            )}
          </nav>
        </div>
      </header>

      {children}

      <footer className="site">
        <div className="shell row" style={{ justifyContent: "space-between", gap: 12 }}>
          <span>DevRoom — mock interviews with a shared editor and a real runner.</span>
          <span className="mono">In development</span>
        </div>
      </footer>
    </>
  );
}
