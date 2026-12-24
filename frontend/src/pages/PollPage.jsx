import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { API_BASE, apiRequest, getVoterId } from '../api';

export default function PollPage() {
  const { id } = useParams();
  const [poll, setPoll] = useState(null);
  const [selectedOption, setSelectedOption] = useState('');
  const [hasVoted, setHasVoted] = useState(() => {
    return localStorage.getItem(`livepoll_voted_${id}`) !== null;
  });
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    const es = new EventSource(`${API_BASE}/api/polls/${id}/stream`);

    es.onopen = () => {
      setConnected(true);
    };

    es.addEventListener('update', (event) => {
      try {
        const updated = JSON.parse(event.data);
        setPoll(updated);
      } catch {
        // ignore malformed event
      }
    });

    es.onerror = () => {
      setConnected(false);
    };

    return () => {
      es.close();
    };
  }, [id]);

  async function handleVote(optionId) {
    if (hasVoted || poll?.is_closed || submitting) return;
    setError('');
    setSubmitting(true);
    setSelectedOption(optionId);

    try {
      const data = await apiRequest(`/api/polls/${id}/vote`, {
        method: 'POST',
        body: JSON.stringify({
          option_id: optionId,
          voter_id: getVoterId(),
        }),
      });
      setPoll(data.poll);
      setHasVoted(true);
      localStorage.setItem(`livepoll_voted_${id}`, optionId);
    } catch (err) {
      setError(err.message);
      if (err.message.toLowerCase().includes('already voted')) {
        setHasVoted(true);
        localStorage.setItem(`livepoll_voted_${id}`, optionId);
      }
    } finally {
      setSubmitting(false);
    }
  }

  if (!poll) {
    return (
      <div className="card">
        <p className="muted" style={{ margin: 0 }}>
          Loading poll...
        </p>
      </div>
    );
  }

  const total = poll.total_votes || 0;

  return (
    <div className="card">
      <div className="row-between" style={{ marginBottom: '1rem' }}>
        <span className="live-badge">
          <span className="live-dot" />
          {connected ? 'Live' : 'Reconnecting...'}
        </span>
        <span className="muted">
          {total} {total === 1 ? 'vote' : 'votes'}
          {poll.is_closed ? ' • Closed' : ''}
        </span>
      </div>

      <h1 style={{ fontSize: '1.5rem', marginBottom: '1.25rem' }}>{poll.question}</h1>

      {error && <div className="error-box">{error}</div>}

      <div>
        {poll.options.map((opt) => {
          const pct = total > 0 ? Math.round((opt.votes / total) * 100) : 0;
          const disabled = hasVoted || poll.is_closed || submitting;
          const isSelected =
            selectedOption === opt.id || localStorage.getItem(`livepoll_voted_${id}`) === opt.id;

          return (
            <div
              key={opt.id}
              className={`poll-option ${disabled ? 'disabled' : ''} ${isSelected ? 'selected' : ''}`}
              onClick={() => !disabled && handleVote(opt.id)}
              role="button"
              tabIndex={disabled ? -1 : 0}
              onKeyDown={(e) => {
                if (!disabled && (e.key === 'Enter' || e.key === ' ')) {
                  e.preventDefault();
                  handleVote(opt.id);
                }
              }}
            >
              <div className="poll-bar" style={{ width: `${pct}%` }} />
              <div className="poll-option-content">
                <span style={{ fontWeight: isSelected ? 700 : 500 }}>{opt.text}</span>
                <span className="muted">
                  {opt.votes} ({pct}%)
                </span>
              </div>
            </div>
          );
        })}
      </div>

      <p className="muted" style={{ marginTop: '1rem', marginBottom: 0 }}>
        {poll.is_closed
          ? 'This poll is closed. Results are still updating if any final votes arrive.'
          : hasVoted
          ? 'Thanks for voting! Results update live as others vote.'
          : 'Click an option to cast your vote.'}
      </p>
    </div>
  );
}
