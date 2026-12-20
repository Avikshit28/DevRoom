import { useState } from "react";
import { useNavigate } from "react-router-dom";
import Chrome from "../components/Chrome";
import { api, HttpError } from "../lib/api";

const languages = ["python", "javascript", "go", "java", "cpp"];

export default function NewRoom() {
  const navigate = useNavigate();
  const [title, setTitle] = useState("");
  const [language, setLanguage] = useState("python");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const room = await api.createRoom(title.trim(), language);
      navigate(`/rooms/${room.id}`, { replace: true });
    } catch (err) {
      setError(
        err instanceof HttpError && err.status === 404
          ? "Creating rooms is not available yet — the rooms API is still being built."
          : "Could not create the room. Try again.",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <Chrome>
      <main className="shell" style={{ paddingTop: 48, paddingBottom: 72 }}>
        <div className="stack" style={{ gap: 24, maxWidth: "34rem" }}>
          <div className="stack" style={{ gap: 8 }}>
            <span className="eyebrow">New interview</span>
            <h1 style={{ fontSize: "1.9rem" }}>Create a room</h1>
            <p style={{ color: "var(--text-dim)" }}>
              One room holds one interview. You will be the interviewer and can invite a candidate
              once it exists.
            </p>
          </div>

          <form className="card stack" style={{ gap: 18 }} onSubmit={submit}>
            <div>
              <label htmlFor="room-title">What is this interview for?</label>
              <input
                id="room-title"
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Backend screen — graph traversal"
                required
                maxLength={120}
                autoFocus
              />
              <p className="field-hint">Both of you will see this at the top of the room.</p>
            </div>

            <div>
              <label htmlFor="room-language">Starting language</label>
              <select
                id="room-language"
                value={language}
                onChange={(e) => setLanguage(e.target.value)}
              >
                {languages.map((l) => (
                  <option key={l} value={l}>
                    {l}
                  </option>
                ))}
              </select>
              <p className="field-hint">The candidate can change this during the interview.</p>
            </div>

            {error && <p className="notice notice-bad">{error}</p>}

            <div className="row" style={{ gap: 10 }}>
              <button className="btn btn-primary" type="submit" disabled={busy || !title.trim()}>
                {busy && <span className="spinner" />}
                {busy ? "Creating" : "Create room"}
              </button>
              <button className="btn btn-ghost" type="button" onClick={() => navigate("/dashboard")}>
                Cancel
              </button>
            </div>
          </form>
        </div>
      </main>
    </Chrome>
  );
}
