import { Link } from "react-router-dom";
import { useAuth } from "../auth";

export default function Home() {
  const { user } = useAuth();
  return (
    <section className="hero container">
      <h1>Ask a question. Watch the answers arrive live.</h1>
      <p className="muted">
        Create a poll, share the link, and see the results move as every vote comes in.
        No refresh needed.
      </p>
      <Link className="btn" to={user ? "/dashboard" : "/signup"}>
        {user ? "Go to my polls" : "Create your first poll"}
      </Link>
    </section>
  );
}