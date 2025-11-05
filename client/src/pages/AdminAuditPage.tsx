import { useEffect, useState } from "react";
import { fetchAuditLogs } from "../api/auth";

type AuditEvent = {
  id: string;
  event: string;
  userId: string;
  ip: string;
  location?: string;
  userAgent: string;
  timestamp: string;
  metadata?: Record<string, string>;
};

const AdminAuditPage = () => {
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const run = async () => {
      try {
        const res = await fetchAuditLogs();
        setEvents(res.events);
      } catch {
        setError("Unable to load audit events.");
      }
    };
    void run();
  }, []);

  return (
    <div className="layout">
      <div className="card" style={{ width: "min(640px, 92vw)" }}>
        <div className="badge">Security audit</div>
        <h1>Recent events</h1>
        {error && <p style={{ color: "#dc2626" }}>{error}</p>}

        <div style={{ maxHeight: 360, overflowY: "auto" }}>
          {events.map((event) => (
            <div
              key={event.id}
              style={{
                padding: "12px 0",
                borderBottom: "1px solid rgba(148, 163, 184, 0.25)"
              }}
            >
              <strong>{event.event}</strong>
              <div style={{ fontSize: 13, color: "#475569" }}>
                {new Date(event.timestamp).toLocaleString()}
              </div>
              <div style={{ fontSize: 13, color: "#475569" }}>
                User {event.userId} · IP {event.ip}
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default AdminAuditPage;
