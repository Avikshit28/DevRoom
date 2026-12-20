export default function Loading({ label }: { label: string }) {
  return (
    <div className="stack" style={{ flex: 1, placeItems: "center", justifyContent: "center", gap: 14 }}>
      <div className="spinner" />
      <p className="eyebrow">{label}</p>
    </div>
  );
}
