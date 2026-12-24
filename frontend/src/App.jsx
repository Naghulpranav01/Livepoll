import { useEffect, useState } from 'react';
import { BrowserRouter, Link, Navigate, Route, Routes } from 'react-router-dom';
import { apiRequest, getToken, setToken } from './api';
import AuthPage from './pages/AuthPage';
import DashboardPage from './pages/DashboardPage';
import PollPage from './pages/PollPage';

export default function App() {
  const [user, setUser] = useState(null);
  const [checkingAuth, setCheckingAuth] = useState(true);

  useEffect(() => {
    const token = getToken();
    if (!token) {
      setCheckingAuth(false);
      return;
    }
    apiRequest('/api/auth/me')
      .then((data) => setUser(data.user))
      .catch(() => setToken(null))
      .finally(() => setCheckingAuth(false));
  }, []);

  function handleLogout() {
    setToken(null);
    setUser(null);
  }

  return (
    <BrowserRouter>
      <header className="nav">
        <Link to="/" className="nav-brand">
          <span className="brand-mark">L</span>
          LivePoll
        </Link>
        <nav className="nav-links">
          {user ? (
            <>
              <Link to="/dashboard">Dashboard</Link>
              <button type="button" className="btn btn-secondary btn-sm" onClick={handleLogout}>
                Log out
              </button>
            </>
          ) : (
            <>
              <Link to="/login">Log in</Link>
              <Link to="/signup" className="btn btn-sm">
                Sign up
              </Link>
            </>
          )}
        </nav>
      </header>

      <main className="container">
        {checkingAuth ? (
          <p className="muted">Loading...</p>
        ) : (
          <Routes>
            <Route
              path="/"
              element={
                user ? (
                  <Navigate to="/dashboard" replace />
                ) : (
                  <>
                    <section className="hero">
                      <span className="hero-pill">
                        <span className="live-dot" />
                        Real-time Redis Pub/Sub + SSE
                      </span>
                      <h1>Live audience polling, without the refresh button.</h1>
                      <p>
                        Create a poll in seconds, share the link with your audience, and watch
                        results stream in live as every vote arrives.
                      </p>
                      <div style={{ display: 'flex', justifyContent: 'center', gap: '0.75rem' }}>
                        <Link to="/signup" className="btn">
                          Create your first poll
                        </Link>
                        <Link to="/login" className="btn btn-secondary">
                          Log in
                        </Link>
                      </div>
                    </section>

                    <div className="feature-grid">
                      <div className="feature-card">
                        <h3>Instant updates</h3>
                        <p className="muted" style={{ margin: 0 }}>
                          Powered by Redis Pub/Sub and Server-Sent Events so every viewer sees votes
                          immediately.
                        </p>
                      </div>
                      <div className="feature-card">
                        <h3>One-click sharing</h3>
                        <p className="muted" style={{ margin: 0 }}>
                          Share a clean link—your audience can vote right away with no account
                          required.
                        </p>
                      </div>
                      <div className="feature-card">
                        <h3>Creator controls</h3>
                        <p className="muted" style={{ margin: 0 }}>
                          Open, close, or delete polls anytime from your authenticated dashboard.
                        </p>
                      </div>
                    </div>
                  </>
                )
              }
            />
            <Route path="/login" element={<AuthPage mode="login" onAuth={setUser} />} />
            <Route path="/signup" element={<AuthPage mode="signup" onAuth={setUser} />} />
            <Route
              path="/dashboard"
              element={user ? <DashboardPage user={user} /> : <Navigate to="/login" replace />}
            />
            <Route path="/p/:id" element={<PollPage />} />
          </Routes>
        )}
      </main>
    </BrowserRouter>
  );
}
