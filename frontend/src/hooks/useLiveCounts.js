import { useCallback, useEffect, useState } from "react";
import { API_BASE } from "../api";

// Keep `next` only if it is not older than what we already show.
// Vote totals only ever go up, so a lower total means a late, stale message.
function newest(current, next) {
  return current && next.total < current.total ? current : next;
}

// Opens a live connection to the server and returns the latest counts.
// Pass null as pollId to stay disconnected.
export function useLiveCounts(pollId) {
  const [tally, setTally] = useState(null);
  const [live, setLive] = useState(false);

  useEffect(() => {
    if (!pollId) {
      setTally(null);
      setLive(false);
      return;
    }

    const source = new EventSource(`${API_BASE}/api/polls/${pollId}/live`);
    source.onopen = () => setLive(true);
    source.onerror = () => setLive(false); // the browser retries on its own
    source.addEventListener("counts", (event) => {
      const next = JSON.parse(event.data);
      setTally((current) => newest(current, next));
    });

    return () => source.close();
  }, [pollId]);

  // Lets the page feed in counts it got from a normal request (same rule applies).
  const push = useCallback((next) => {
    setTally((current) => newest(current, next));
  }, []);

  return { tally, live, push };
}