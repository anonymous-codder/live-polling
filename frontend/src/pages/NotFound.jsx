import { Link } from "react-router-dom";

export default function NotFound() {
  return (
    <div className="container center">
      <h2>Page not found</h2>
      <p className="muted">That link doesn't lead anywhere.</p>
      <Link className="btn" to="/">Back home</Link>
    </div>
  );
}