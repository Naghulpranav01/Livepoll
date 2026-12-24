import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { apiRequest } from '../api';

export default function DashboardPage({ user }) {
  const [polls, setPolls] = useState([]);
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [copiedId, setCopiedId] = useState(null);

  useEffect(() => {
    loadPolls();
  }, []);

  async function loadPolls() {
    try {
      const data = await apiRequest('/api/polls');
      setPolls(data.polls || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  function updateOption(idx, value) {
    setOptions((prev) => prev.map((o, i) => (i === idx ? value : o)));
  }

  function addOption() {
    if (options.length < 10) {
      setOptions((prev) => [...prev, '']);
    }
  }

  function removeOption(idx) {
    if (options.length > 2) {
      setOptions((prev) => prev.filter((_, i) => i !== idx));
    }
  }

  async function handleCreate(e) {
    e.preventDefault();
    setError('');
    setCreating(true);
    try {
      const data = await apiRequest('/api/polls', {
        method: 'POST',
        body: JSON.stringify({ question, options }),
      });
      setPolls((prev) => [data.poll, ...prev]);
      setQuestion('');
      setOptions(['', '']);
    } catch (err) {
      setError(err.message);
    } finally {
      setCreating(false);
    }
  }

  async function handleToggle(pollId) {
    try {
      const data = await apiRequest(`/api/polls/${pollId}/toggle`, { method: 'PATCH' });
      setPolls((prev) => prev.map((p) => (p.id === pollId ? data.poll : p)));
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleDelete(pollId) {
    try {
      await apiRequest(`/api/polls/${pollId}`, { method: 'DELETE' });
      setPolls((prev) => prev.filter((p) => p.id !== pollId));
    } catch (err) {
      setError(err.message);
    }
  }

  function copyShareLink(pollId) {
    const url = `${window.location.origin}/p/${pollId}`;
    navigator.clipboard.writeText(url);
    setCopiedId(pollId);
    setTimeout(() => setCopiedId(null), 1800);
  }

  return (
    <div>
      <div className="card">
        <div className="row-between" style={{ marginBottom: '0.75rem' }}>
          <h2>Create a live poll</h2>
          <span className="muted">Signed in as {user?.name}</span>
        </div>

        {error && <div className="error-box">{error}</div>}

        <form onSubmit={handleCreate}>
          <div className="form-group">
            <label htmlFor="question">Question</label>
            <input
              id="question"
              type="text"
              required
              minLength={3}
              maxLength={200}
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="e.g. Which backend language should we use?"
            />
          </div>

          <div className="form-group">
            <label>Options</label>
            {options.map((opt, idx) => (
              <div className="option-row" key={idx}>
                <input
                  type="text"
                  required
                  value={opt}
                  onChange={(e) => updateOption(idx, e.target.value)}
                  placeholder={`Option ${idx + 1}`}
                />
                {options.length > 2 && (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => removeOption(idx)}
                  >
                    Remove
                  </button>
                )}
              </div>
            ))}
            {options.length < 10 && (
              <button type="button" className="btn btn-secondary btn-sm" onClick={addOption}>
                + Add option
              </button>
            )}
          </div>

          <button className="btn" type="submit" disabled={creating}>
            {creating ? 'Creating...' : 'Create poll'}
          </button>
        </form>
      </div>

      <h3>Your polls</h3>
      {loading ? (
        <p className="muted">Loading your polls...</p>
      ) : polls.length === 0 ? (
        <div className="card">
          <p className="muted" style={{ margin: 0 }}>
            You haven&apos;t created any polls yet.
          </p>
        </div>
      ) : (
        polls.map((poll) => (
          <div className="card" key={poll.id}>
            <div className="row-between">
              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.25rem' }}>
                  <h3 style={{ margin: 0 }}>{poll.question}</h3>
                  <span className={`status-pill ${poll.is_closed ? '' : 'open'}`}>
                    {poll.is_closed ? 'Closed' : 'Open'}
                  </span>
                </div>
                <span className="muted">
                  {poll.total_votes} {poll.total_votes === 1 ? 'vote' : 'votes'}
                </span>
              </div>
              <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
                <Link className="btn btn-secondary btn-sm" to={`/p/${poll.id}`}>
                  Open
                </Link>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => copyShareLink(poll.id)}
                >
                  {copiedId === poll.id ? 'Copied!' : 'Copy link'}
                </button>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => handleToggle(poll.id)}
                >
                  {poll.is_closed ? 'Reopen' : 'Close'}
                </button>
                <button
                  type="button"
                  className="btn btn-danger btn-sm"
                  onClick={() => handleDelete(poll.id)}
                >
                  Delete
                </button>
              </div>
            </div>
          </div>
        ))
      )}
    </div>
  );
}
