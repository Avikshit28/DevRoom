import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { api, HttpError, type Role, type Room as RoomType } from "../lib/api";
import { RolePill } from "../components/StatusPill";
import Loading from "../components/Loading";

type Tab = "problem" | "output" | "notes";

/**
 * The room layout: editor, video and side panel, as Day 5 calls for. The
 * editor, video and timer are placeholders until Days 6, 15 and 19 fill them;
 * the layout, the role model and the panel structure are real.
 */
export default function Room() {
  const { id = "" } = useParams();
  const [room, setRoom] = useState<RoomType | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<Tab>("problem");

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const r = await api.getRoom(id);
        if (!cancelled) setRoom(r);
      } catch (err) {
        if (cancelled) return;
        setError(
          err instanceof HttpError && err.status === 404
            ? "This interview does not exist, or you are not a participant."
            : "Could not load this interview.",
        );
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [id]);

  if (error) {
    return (
      <main className="shell" style={{ paddingTop: 64 }}>
        <div className="stack" style={{ gap: 16, maxWidth: "36rem" }}>
          <h1 style={{ fontSize: "1.6rem" }}>Interview not available</h1>
          <p className="notice notice-bad">{error}</p>
          <Link className="btn" to="/dashboard" style={{ alignSelf: "flex-start" }}>
            Back to your interviews
          </Link>
        </div>
      </main>
    );
  }

  if (!room) return <Loading label="Opening the room" />;

  const role: Role = room.role ?? "interviewer";
  const isInterviewer = role === "interviewer";

  return (
    <>
      <header className="topbar">
        <div className="room-bar">
          <div className="row" style={{ gap: 12, minWidth: 0 }}>
            <Link to="/dashboard" className="brand">
              <span className="brand-mark" aria-hidden="true" />
            </Link>
            <span style={{ fontWeight: 500 }}>{room.title}</span>
            <RolePill role={role} />
          </div>
          <div className="row" style={{ gap: 14 }}>
            <span className="timer-readout" aria-label="Time remaining">
              45:00
            </span>
            {isInterviewer && (
              <div className="row" style={{ gap: 6 }}>
                <button className="btn btn-sm" disabled>
                  Start
                </button>
                <button className="btn btn-sm" disabled>
                  +5 min
                </button>
              </div>
            )}
          </div>
        </div>
      </header>

      <div className="room">
        <div className="stack" style={{ gap: 12, minWidth: 0 }}>
          <div className="panel placeholder" style={{ flex: 1, minHeight: 320 }}>
            Monaco + Yjs — Day 6
          </div>
          <div className="panel placeholder" style={{ height: 120 }}>
            Run output — Day 11
          </div>
        </div>

        <aside className="stack" style={{ gap: 12, minWidth: 0 }}>
          <div className="panel placeholder" style={{ height: 150 }}>
            WebRTC video — Day 15
          </div>

          <div className="panel stack" style={{ flex: 1, minHeight: 220 }}>
            <div className="tabs" role="tablist">
              <button
                className="tab"
                role="tab"
                aria-selected={tab === "problem"}
                onClick={() => setTab("problem")}
              >
                Problem
              </button>
              <button
                className="tab"
                role="tab"
                aria-selected={tab === "output"}
                onClick={() => setTab("output")}
              >
                Tests
              </button>
              {/* The notes tab is not rendered at all for other roles: the
                  server also refuses the request, but the UI should not even
                  hint that the panel exists. */}
              {isInterviewer && (
                <button
                  className="tab"
                  role="tab"
                  aria-selected={tab === "notes"}
                  onClick={() => setTab("notes")}
                >
                  Notes
                </button>
              )}
            </div>

            <div style={{ padding: 16, color: "var(--text-dim)", fontSize: "0.9375rem" }}>
              {tab === "problem" && <p>The problem statement appears here once a problem is attached.</p>}
              {tab === "output" && <p>Submission verdicts appear here after the judge runs — Day 11.</p>}
              {tab === "notes" && isInterviewer && (
                <p>Your private notes and rubric — Day 20. The candidate never sees this tab.</p>
              )}
            </div>
          </div>
        </aside>
      </div>
    </>
  );
}
