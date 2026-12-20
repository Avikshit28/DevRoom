import Chrome from "../components/Chrome";
import AsciiComputer from "../components/AsciiComputer";
import { loginURL } from "../lib/api";

const features = [
  {
    name: "Shared editor",
    detail:
      "Monaco synced with Yjs. Updates are CRDT operations, so edits merge in any order and nobody overwrites anybody.",
  },
  {
    name: "Real code runner",
    detail:
      "Each run gets a throwaway Docker container with --network none, a read-only root filesystem and CPU, memory and PID caps.",
  },
  {
    name: "Video in the same tab",
    detail:
      "Peer-to-peer WebRTC for two or three people, with a TURN relay for the strict networks that block a direct path.",
  },
  {
    name: "Server-owned timer",
    detail:
      "The server stores timestamps, not a ticking counter, so a refresh cannot reset the clock and everyone sees the same time.",
  },
  {
    name: "Private notes",
    detail:
      "The interviewer writes markdown notes and rubric scores over role-checked endpoints. They never cross the shared room socket.",
  },
  {
    name: "Session record",
    detail:
      "When the interview ends, the final code, every submission and its verdict are saved in one transaction.",
  },
];

const roles = [
  { name: "Interviewer", can: "Creates the room, picks the problem, runs the timer, keeps private notes, ends the session." },
  { name: "Candidate", can: "Writes code, runs it against their own input, submits against the hidden tests, watches the clock." },
  { name: "Observer", can: "Watches the editor, the video and the timer. Never sees the notes." },
];

export default function Landing() {
  return (
    <Chrome>
      <main>
        {/* Hero. Vignette from the recipe, as a background wash only — never
            over text, which would cost legibility for nothing. */}
        <section
          className="shell"
          style={{
            paddingTop: 72,
            paddingBottom: 64,
            backgroundImage:
              "radial-gradient(ellipse 80% 60% at 50% -10%, rgb(216 168 106 / 10%), transparent 70%)",
          }}
        >
          <div className="hero">
            <div className="stack" style={{ gap: 22 }}>
              <span className="eyebrow">Technical mock interviews</span>
              <h1>
                A practice interview that works like
                <br />
                the real one.
              </h1>
              <p className="lede">
                One browser tab with a shared editor, a sandboxed code runner, video and a clock
                everyone can see. Create a room, send one link, and run a 45-minute interview.
              </p>

              <div className="row" style={{ gap: 10, marginTop: 6 }}>
                <a className="btn btn-primary" href={loginURL("github")}>
                  Create a room with GitHub
                </a>
                <a className="btn" href={loginURL("google")}>
                  Use Google instead
                </a>
              </div>
              <p className="field-hint">
                Signing in creates your account. No passwords — GitHub or Google only.
              </p>
            </div>

            <div className="hero-art">
              <AsciiComputer />
            </div>
          </div>
        </section>

        {/* How it works. Three steps, because the product is a flow. */}
        <section id="how" className="shell" style={{ paddingBottom: 64 }}>
          <div className="stack" style={{ gap: 20 }}>
            <h2>How a session runs</h2>
            <ol
              className="stack"
              style={{ gap: 12, margin: 0, paddingLeft: 0, listStyle: "none", counterReset: "step" }}
            >
              {[
                "Sign in and create a room for the interview. Pick the problem and the language.",
                "Send the invite link. Whoever opens it joins as the candidate, or as an observer.",
                "Run the interview: code together, run it, keep an eye on the timer, take notes.",
              ].map((step, i) => (
                <li key={i} className="row" style={{ gap: 14, alignItems: "flex-start" }}>
                  <span
                    className="mono"
                    style={{
                      color: "var(--accent)",
                      border: "1px solid var(--accent-dim)",
                      borderRadius: "var(--r-sm)",
                      padding: "1px 7px",
                      flexShrink: 0,
                    }}
                  >
                    {i + 1}
                  </span>
                  <span style={{ color: "var(--text-dim)", maxWidth: "58ch" }}>{step}</span>
                </li>
              ))}
            </ol>
          </div>
        </section>

        {/* Features. The specifics are the selling point for this audience. */}
        <section className="shell" style={{ paddingBottom: 64 }}>
          <div className="stack" style={{ gap: 20 }}>
            <h2>What is in the room</h2>
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "repeat(auto-fit, minmax(270px, 1fr))",
                gap: 12,
              }}
            >
              {features.map((f) => (
                <article key={f.name} className="card stack" style={{ gap: 8 }}>
                  <h3>{f.name}</h3>
                  <p style={{ color: "var(--text-dim)", fontSize: "0.9375rem" }}>{f.detail}</p>
                </article>
              ))}
            </div>
          </div>
        </section>

        {/* Roles: the permission model is the product's spine, so state it. */}
        <section id="roles" className="shell" style={{ paddingBottom: 72 }}>
          <div className="stack" style={{ gap: 20 }}>
            <h2>Who can do what</h2>
            <div className="panel">
              {roles.map((r, i) => (
                <div
                  key={r.name}
                  className="row"
                  style={{
                    gap: 16,
                    padding: "16px 18px",
                    borderTop: i === 0 ? "none" : "1px solid var(--line)",
                    alignItems: "flex-start",
                  }}
                >
                  <span className="mono" style={{ color: "var(--accent)", minWidth: "7.5rem" }}>
                    {r.name}
                  </span>
                  <span style={{ color: "var(--text-dim)", fontSize: "0.9375rem", maxWidth: "52ch" }}>
                    {r.can}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section className="shell" style={{ paddingBottom: 80 }}>
          <div
            className="card stack"
            style={{ gap: 14, alignItems: "flex-start", borderColor: "var(--accent-dim)" }}
          >
            <h2>Run your first interview</h2>
            <p className="lede">
              Sign in, create a room, and send the link to whoever is interviewing you.
            </p>
            <a className="btn btn-primary" href={loginURL("github")}>
              Create a room
            </a>
          </div>
        </section>
      </main>
    </Chrome>
  );
}
