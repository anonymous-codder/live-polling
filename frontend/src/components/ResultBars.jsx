export default function ResultBars({ options, counts, total, myVote }) {
  return (
    <ul className="bars">
      {options.map((label, i) => {
        const count = counts?.[i] ?? 0;
        const exact = total > 0 ? (count / total) * 100 : 0;
        return (
          <li key={i} className={"bar" + (myVote === i ? " mine" : "")}>
            <div className="bar-head">
              <span>
                {label}
                {myVote === i && <span className="badge">Your vote</span>}
              </span>
              <span className="muted">
                {count} · {Math.round(exact)}%
              </span>
            </div>
            <div className="track">
              <div className="fill" style={{ width: `${exact}%` }} />
            </div>
          </li>
        );
      })}
    </ul>
  );
}