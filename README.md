# LivePoll

A real-time audience polling app built with **React**, **Go (Gin)**, **MongoDB**, and **Redis**.

## Project Structure

```
/frontend   React (Vite) single-page app
/backend    Go (Gin) REST + SSE API service
```

## Key Decisions

1. **Redis for real-time counts & Pub/Sub**:
   - Vote counts are stored in a Redis Hash (`poll:{id}:counts`) and incremented atomically via `HINCRBY`.
   - Duplicate voting is prevented with a Redis Set (`poll:{id}:voters`) using a client voter token (with IP fallback).
   - Every vote publishes the updated poll state to Redis Pub/Sub (`poll:{id}:updates`), which fans out to all connected browsers over Server-Sent Events (`/api/polls/:id/stream`) with no page refresh.
2. **MongoDB for durable storage**:
   - Users and poll definitions (question, options, owner, open/closed state) live in MongoDB.
   - Vote increments are also persisted to MongoDB so Redis can be re-hydrated on cache miss.
3. **Server-side validation & JWT auth**:
   - Poll creation, toggling, and deletion require a valid JWT (`Authorization: Bearer ...`).
   - All inputs (signup, login, poll options, vote option IDs) are validated on the Go backend before touching MongoDB or Redis.

## Running Locally

### Option 1: Docker Compose (fastest)

```bash
docker compose up --build
```

- Frontend: `http://localhost:3000`
- Backend: `http://localhost:8080`

### Option 2: Manual

1. Start MongoDB and Redis locally.
2. Backend:
   ```bash
   cd backend
   cp .env.example .env
   go run .
   ```
3. Frontend:
   ```bash
   cd frontend
   cp .env.example .env
   npm install
   npm run dev
   ```

## Deploying to Production

- **Database**: MongoDB Atlas (free tier) -> set `MONGO_URI`.
- **Redis**: Upstash Redis or Redis Cloud -> set `REDIS_URL`.
- **Backend**: Deploy `/backend` to Render, Railway, or Fly.io using `backend/Dockerfile`. Set `CORS_ORIGIN` to your deployed frontend URL.
- **Frontend**: Deploy `/frontend` to Vercel or Netlify with `VITE_API_URL` pointing to your deployed backend URL.
