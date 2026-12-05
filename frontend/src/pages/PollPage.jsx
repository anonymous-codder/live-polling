import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { api } from "../api";
import CopyButton from "../components/CopyButton";
import ResultBars from "../components/ResultBars";
import { useLiveCounts } from "../hooks/useLiveCounts";

export default function PollPage() {
  const { id } = useParams();

  const [poll, setPoll] = useState(null);
  const [loadError, setLoadError] = useState("");
  const [myVote, setMyVote] = useState(null); // the option this browser voted for
  const [selected, setSelected] = useState(null); // the option picked but not yet submitted
  const [showResults, setShowResults] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  // Live counts. Stay disconnected until the poll has loaded.
  const { tally, live, push } = useLiveCounts(poll ? id : null);

  // Load the poll and the current results (including this voter's choice).
  useEffect(() => {
    let cancelled = false;
    setPoll(null);
    setLoadError("");
    setMyVote(null);
    setSelected(null);
    setShowResults(false);
    setError("");

    (async () => {
      try {
        const loaded = await api(`/polls/${id}`);
        const results = await api(`/polls/${id}/results`, { voter: true });
        if (cancelled) return;
        setPoll(loaded);
        setMyVote(results.myVote);
        push({ counts: results.counts, total: results.total });
      } catch (err) {
        if (!cancelled) {
          setLoadError(
            err.status === 404 ? "This poll doesn't exist or was deleted." : err.message
          );
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [id, push]);

  async function castVote() {
    if (selected === null) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api(`/polls/${id}/vote`, {
        method: "POST",
        voter: true,
        body: { option: selected },
      });
      push(updated);
      setMyVote(selected);
    } catch (err) {
      if (err.status === 409 && /already voted/i.test(err.message)) {
        // The server knows we voted before; show our earlier choice.
        const results = await api(`/polls/${id}/results`, { voter: true }).catch(() => null);
        if (results) {
          setMyVote(results.myVote);
          push({ counts: results.counts, total: results.total });
        }
        setError("You have already voted on this poll.");
      } else if (err.status === 409) {
        setPoll((p) => ({ ...p, closed: true }));
        setError(err.message);
      } else {
        setError(err.message);
      }
    } finally {
      setBusy(false);
    }
  }

  if (loadError) {
    return (
      <div className="container center">
        <h2>Poll not available</h2>
        <p className="muted">{loadError}</p>
        <Link className="btn" to="/">Back home</Link>
      </div>
    );
  }
  if (!poll) {
    return (
      <div className="container">
        <p className="muted">Loading poll…</p>
      </div>
    );
  }

  const hasVoted = myVote !== null;
  const showingResults = hasVoted || poll.closed || showResults;
  const total = tally?.total ?? 0;
  const link = `${window.location.origin}/p/${poll.id}`;

  return (
    <div className="container">
      <div className="card">
        <div className="poll-head">
          <h2>{poll.question}</h2>
          {poll.closed && <span className="badge closed">Closed</span>}
        </div>

        {error && <div className="error" role="alert">{error}</div>}

        {showingResults ? (
          <>
            <ResultBars
              options={poll.options}
              counts={tally?.counts}
              total={total}
              myVote={myVote}
            />
            <div className="poll-foot">
              <span className="muted">
                {total} {total === 1 ? "vote" : "votes"}
              </span>
              <span className={"live" + (live ? " on" : "")}>
                {live ? "Live" : "Connecting…"}
              </span>
            </div>
            {!hasVoted && !poll.closed && (
              <button className="btn ghost" onClick={() => setShowResults(false)}>
                Back to voting
              </button>
            )}
          </>
        ) : (
          <>
            <div className="options" role="radiogroup" aria-label="Choose an option">
              {poll.options.map((label, i) => (
                <button
                  key={i}
                  type="button"
                  role="radio"
                  aria-checked={selected === i}
                  className={"option" + (selected === i ? " selected" : "")}
                  onClick={() => setSelected(i)}
                >
                  {label}
                </button>
              ))}
            </div>
            <div className="row">
              <button className="btn" disabled={selected === null || busy} onClick={castVote}>
                {busy ? "Voting…" : "Vote"}
              </button>
              <button className="btn ghost" onClick={() => setShowResults(true)}>
                See results
              </button>
            </div>
          </>
        )}
      </div>

      <div className="card share">
        <div>
          <strong>Share this poll</strong>
          <div className="muted small link">{link}</div>
        </div>
        <CopyButton text={link} />
      </div>
    </div>
  );
}