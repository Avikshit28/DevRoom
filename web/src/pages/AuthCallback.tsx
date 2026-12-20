import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../lib/auth";
import Chrome from "../components/Chrome";
import Loading from "../components/Loading";

/**
 * Where the Go callback redirects after OAuth. The refresh cookie is already
 * set by then, so this page only has to turn it into a session.
 */
export default function AuthCallback() {
  const { reload } = useAuth();
  const navigate = useNavigate();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;

    void (async () => {
      try {
        await reload();
        if (!cancelled) navigate("/dashboard", { replace: true });
      } catch {
        if (!cancelled) setFailed(true);
      }
    })();

    return () => {
      cancelled = true;
    };
    // reload is stable for the provider's lifetime; re-running would rotate
    // the refresh token a second time.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (!failed) return <Loading label="Finishing sign-in" />;

  return (
    <Chrome>
      <main className="shell" style={{ paddingTop: 72, paddingBottom: 72 }}>
        <div className="stack" style={{ gap: 16, maxWidth: "40rem" }}>
          <h1 style={{ fontSize: "1.75rem" }}>Sign-in did not finish</h1>
          <p className="notice notice-bad">
            We could not start your session. The sign-in link may have expired. Try again from the
            start.
          </p>
          <a className="btn btn-primary" href="/" style={{ alignSelf: "flex-start" }}>
            Back to the start
          </a>
        </div>
      </main>
    </Chrome>
  );
}
