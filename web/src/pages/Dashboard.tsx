import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import Chrome from "../components/Chrome";
import { RolePill, StatusPill } from "../components/StatusPill";
import { api, HttpError, type Room } from "../lib/api";
import { useAuth } from "../lib/auth";

type Load = { state: "loading" } | { state: "ready"; rooms: Room[] } | { state: "error"; message: string; pending: boolean };

export default function Dashboard() {
  const { user } = useAuth();
  const [load, setLoad] = useState<Load>({ state: "loading" });

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const rooms = await api.listRooms();
        if (!cancelled) setLoad({ state: "ready", rooms });
      } catch (err) {
        if (cancelled) return;
        // A 404 here means the rooms API does not exist yet, which is a
        // different story from a request that failed.
        const pending = err instanceof HttpError && err.status === 404;
        setLoad({
          state: "error",
          pending,
          message: pending
            ? "Your interviews will appear here once the rooms API is built."
            : "Could not load your interviews.",
        });
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <Chrome>
      <main className="shell" style={{ paddingTop: 40, paddingBottom: 72 }}>
        <div className="stack" style={{ gap: 28 }}>
          <div className="row" style={{ justifyContent: "space-between", gap: 16 }}>
            <div className="stack" style={{ gap: 6 }}>
              <span className="eyebrow">Your interviews</span>
              <h1 style={{ fontSize: "1.9rem" }}>
                {user?.name ? `Hello, ${user.name.split(" ")[0]}` : "Interviews"}
              </h1>
            </div>
            <Link className="btn btn-primary" to="/rooms/new">
              New interview
            </Link>
          </div>

          {load.state === "loading" && (
            <div className="row" style={{ gap: 10, color: "var(--text-dim)" }}>
              <span className="spinner" />
              Loading your interviews
            </div>
          )}

          {load.state === "error" && (
            <p className={load.pending ? "notice" : "notice notice-bad"}>{load.message}</p>
          )}

          {load.state === "ready" && load.rooms.length === 0 && (
            <div className="empty stack" style={{ gap: 12, alignItems: "center" }}>
              <p style={{ fontWeight: 500, color: "var(--text)" }}>No interviews yet</p>
              <p style={{ maxWidth: "38ch", fontSize: "0.9375rem" }}>
                Create a room, then send the invite link to whoever is interviewing you.
              </p>
              <Link className="btn" to="/rooms/new">
                Create your first room
              </Link>
            </div>
          )}

          {load.state === "ready" && load.rooms.length > 0 && (
            <div className="stack" style={{ gap: 10 }}>
              {load.rooms.map((room) => (
                <Link
                  key={room.id}
                  to={`/rooms/${room.id}`}
                  className="panel row"
                  style={{
                    gap: 16,
                    padding: "16px 18px",
                    justifyContent: "space-between",
                    textDecoration: "none",
                    color: "inherit",
                  }}
                >
                  <div className="stack" style={{ gap: 5, minWidth: 0 }}>
                    <span style={{ fontWeight: 500 }}>{room.title}</span>
                    <span className="mono" style={{ color: "var(--text-faint)", fontSize: "0.8125rem" }}>
                      {room.language} · created {formatDate(room.created_at)}
                    </span>
                  </div>
                  <div className="row" style={{ gap: 8, flexShrink: 0 }}>
                    {room.role && <RolePill role={room.role} />}
                    {room.status && <StatusPill status={room.status} />}
                  </div>
                </Link>
              ))}
            </div>
          )}
        </div>
      </main>
    </Chrome>
  );
}

/** Dates arrive as RFC 3339 UTC and are shown in the viewer's own zone. */
function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "unknown";
  return d.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
}
