import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import Chrome from "../components/Chrome";
import { api, HttpError, loginURL } from "../lib/api";
import { useAuth } from "../lib/auth";
import Loading from "../components/Loading";

/**
 * The invite landing page. It is the one route a signed-out person reaches
 * directly, so it has to explain itself before asking them to sign in.
 */
export default function Join() {
  const { token = "" } = useParams();
  const { user, loading } = useAuth();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (loading) return <Loading label="Checking your session" />;

  const accept = async () => {
    setBusy(true);
    setError(null);
    try {
      const { room_id } = await api.acceptInvite(token);
      navigate(`/rooms/${room_id}`, { replace: true });
    } catch (err) {
      setError(
        err instanceof HttpError && err.status === 404
          ? "This invite link is not valid. It may have been used already or expired."
          : "Could not join the interview. Try again.",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <Chrome>
      <main className="shell" style={{ paddingTop: 64, paddingBottom: 72 }}>
        <div className="stack" style={{ gap: 20, maxWidth: "34rem" }}>
          <span className="eyebrow">Interview invite</span>
          <h1 style={{ fontSize: "1.9rem" }}>You have been invited to an interview</h1>
          <p style={{ color: "var(--text-dim)" }}>
            Invite links work once and expire after 24 hours. Joining adds you to the room as a
            candidate or an observer, whichever the interviewer chose.
          </p>

          {error && <p className="notice notice-bad">{error}</p>}

          {user ? (
            <button
              className="btn btn-primary"
              style={{ alignSelf: "flex-start" }}
              onClick={() => void accept()}
              disabled={busy}
            >
              {busy && <span className="spinner" />}
              {busy ? "Joining" : "Join the interview"}
            </button>
          ) : (
            <div className="stack" style={{ gap: 10 }}>
              <p className="field-hint">Sign in first so the room knows who you are.</p>
              <div className="row" style={{ gap: 10 }}>
                <a className="btn btn-primary" href={loginURL("github")}>
                  Continue with GitHub
                </a>
                <a className="btn" href={loginURL("google")}>
                  Continue with Google
                </a>
              </div>
            </div>
          )}
        </div>
      </main>
    </Chrome>
  );
}
