import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api";

const MIN_OPTIONS = 2;
const MAX_OPTIONS = 10;

export default function CreatePoll() {
  const navigate = useNavigate();
  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  function setOption(index, value) {
    setOptions((list) => list.map((o, i) => (i === index ? value : o)));
  }
  function addOption() {
    setOptions((list) => (list.length < MAX_OPTIONS ? [...list, ""] : list));
  }
  function removeOption(index) {
    setOptions((list) => (list.length > MIN_OPTIONS ? list.filter((_, i) => i !== index) : list));
  }

  async function onSubmit(e) {
    e.preventDefault();
    setError("");

    // Friendly checks here; the server checks everything again.
    const cleaned = options.map((o) => o.trim()).filter(Boolean);
    if (question.trim().length < 3) {
      setError("Please write a question (at least 3 characters).");
      return;
    }
    if (cleaned.length < MIN_OPTIONS) {
      setError("Add at least 2 options.");
      return;
    }
    if (new Set(cleaned.map((o) => o.toLowerCase())).size !== cleaned.length) {
      setError("Options must be different from each other.");
      return;
    }

    setBusy(true);
    try {
      const poll = await api("/polls", {
        method: "POST",
        auth: true,
        body: { question: question.trim(), options: cleaned },
      });
      navigate(`/p/${poll.id}`);
    } catch (err) {
      setError(err.message);
      setBusy(false);
    }
  }

  return (
    <div className="container">
      <form className="card" onSubmit={onSubmit}>
        <h2>Create a poll</h2>

        {error && <div className="error" role="alert">{error}</div>}

        <div className="field">
          <label htmlFor="question">Your question</label>
          <input
            id="question"
            type="text"
            maxLength={200}
            placeholder="What should we have for lunch?"
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            required
          />
        </div>

        <div className="field">
          <label>Options</label>
          {options.map((value, i) => (
            <div className="option-row" key={i}>
              <input
                type="text"
                maxLength={100}
                placeholder={`Option ${i + 1}`}
                aria-label={`Option ${i + 1}`}
                value={value}
                onChange={(e) => setOption(i, e.target.value)}
              />
              <button
                type="button"
                className="btn ghost small-btn"
                onClick={() => removeOption(i)}
                disabled={options.length <= MIN_OPTIONS}
                aria-label={`Remove option ${i + 1}`}
              >
                ✕
              </button>
            </div>
          ))}
          <button
            type="button"
            className="btn ghost small-btn add-btn"
            onClick={addOption}
            disabled={options.length >= MAX_OPTIONS}
          >
            + Add option
          </button>
        </div>

        <button className="btn wide" disabled={busy}>
          {busy ? "Creating..." : "Create poll"}
        </button>
      </form>
    </div>
  );
}