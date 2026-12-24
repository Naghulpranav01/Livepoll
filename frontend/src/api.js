export const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export function getToken() {
  return localStorage.getItem('livepoll_token');
}

export function setToken(token) {
  if (token) {
    localStorage.setItem('livepoll_token', token);
  } else {
    localStorage.removeItem('livepoll_token');
  }
}

export function getVoterId() {
  let id = localStorage.getItem('livepoll_voter_id');
  if (!id) {
    id = 'v_' + Math.random().toString(36).slice(2, 12) + Date.now().toString(36);
    localStorage.setItem('livepoll_voter_id', id);
  }
  return id;
}

export async function apiRequest(path, options = {}) {
  const token = getToken();
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  };

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data;
}
