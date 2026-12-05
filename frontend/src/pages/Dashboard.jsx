import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api";
import CopyButton from "../components/CopyButton";

export default function Dashboard() {
  const [polls, setPolls] = useState(null); // null means "still loading"
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    api("/my/polls", { auth: true })
      .then((data) => !cancelled && setPolls(data))
      .catch((err) => !cancelled && setError(err.message));
    return () => {
      cancelled = true;
    };
  }, []);

  async function closePoll(id) {
    setError("");
    try {
      await api(`/polls/${id}/close`, { method: "PATCH", auth: true });
      setPolls((list) => list.map((p) => (p.id === id ? { ...p, closed: true } : p)));
    } catch (err) {
      setError(err.message);
    }
  }

  async function deletePoll(id) {
    if (!window.confirm("Delete this poll and its results? This cannot be undone.")) return;
    setError("");
    try {
      await api(`/polls/${id}`, { method: "DELETE", auth: true });
      setPolls((list) => list.filter((p) => p.id !== id));
    } catch (err) {
      setError(err.message);
    }
  }

  return (
    <div className="container">
      <div className="page-head">
        <h2>My polls</h2>
        <Link className="btn" to="/create">+ New poll</Link>
      </div>

      {error && <div className="error" role="alert">{error}</div>}

      {polls === null && !error && <p className="muted">Loading your polls…</p>}

      {polls && polls.length === 0 && (
        <div className="card center">
          <p className="muted">You haven't created any polls yet.</p>
          <Link className="btn" to="/create">Create your first poll</Link>
        </div>
      )}

      {polls && polls.length > 0 && (
        <ul className="poll-list">
          {polls.map((poll) => (
            <li key={poll.id} className="card poll-item">
              <div className="poll-info">
                <Link to={`/p/${poll.id}`} className="poll-title">{poll.question}</Link>
                <div className="muted small">
                  {poll.options.length} options ·{" "}
                  {new Date(poll.createdAt).toLocaleDateString(undefined, {
                    day: "numeric",
                    month: "short",
                    year: "numeric",
                  })}
                  {poll.closed && <span className="badge closed">Closed</span>}
                </div>
              </div>
              <div className="poll-actions">
                <CopyButton text={`${window.location.origin}/p/${poll.id}`} />
                {!poll.closed && (
                  <button className="btn ghost small-btn" onClick={() => closePoll(poll.id)}>
                    Close
                  </button>
                )}
                <button className="btn ghost small-btn danger" onClick={() => deletePoll(poll.id)}>
                  Delete
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}