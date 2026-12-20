import type { Role, SessionStatus } from "../lib/api";

const statusClass: Record<SessionStatus, string> = {
  live: "pill pill-live",
  scheduled: "pill pill-scheduled",
  ended: "pill pill-ended",
};

const statusLabel: Record<SessionStatus, string> = {
  live: "Live",
  scheduled: "Scheduled",
  ended: "Ended",
};

export function StatusPill({ status }: { status: SessionStatus }) {
  return (
    <span className={statusClass[status]}>
      <span className="pill-dot" aria-hidden="true" />
      {statusLabel[status]}
    </span>
  );
}

export function RolePill({ role }: { role: Role }) {
  return <span className="pill">{role}</span>;
}
