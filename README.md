# LivePoll

Create a poll, share the link, and watch the votes arrive live. No refresh needed.

**Live demo:** https://live-polling-seven.vercel.app
**API:** https://live-polling-1c8b.onrender.com (Render free tier, so the first request after idle can take about 50 seconds)

Flow: **Create poll → Share link → Audience votes → Live results**

## Tech stack

| Layer | Technology | What it does here |
|---|---|---|
| Frontend | React (Vite) | Poll creation, voting UI, live results view |
| Backend | Go (Gin) | REST API, auth, validation, live stream endpoint |
| Database | MongoDB | Stores users and polls (durable data) |
| Realtime | Redis | Holds live vote counts and drives live updates to viewers |

## Project structure

```
/frontend            React app
/backend             Go service
  cmd/server         entry point
  internal/          handlers, services, middleware
  Dockerfile         multi-stage build (Go build stage, small Alpine runtime)
docker-compose.yml   local MongoDB + Redis
```

## Running locally

### Prerequisites
- Go (version in `backend/go.mod`)
- Node.js 18+
- Docker (used to run MongoDB and Redis locally)

### 1. Start MongoDB and Redis
```bash
docker-compose up -d
```
`docker-compose.yml` runs only the two databases (MongoDB 7 on port 27017 with a persistent volume, Redis 7 on port 6379). The backend and frontend run directly on your machine.

### 2. Backend
```bash
cd backend
cp .env.example .env     # then fill in the values
go run ./cmd/server      # listens on :8080
```

For local development use:
```
MONGO_URI=mongodb://localhost:27017
REDIS_URL=redis://localhost:6379
```

Environment variables:

| Variable | Purpose |
|---|---|
| `MONGO_URI` | MongoDB connection string |
| `REDIS_URL` | Redis connection URL |
| `JWT_SECRET` | Secret used to sign auth tokens |
| `CLIENT_ORIGIN` | Frontend origin allowed by CORS (for example `http://localhost:5173`) |
| `PORT` | Optional, defaults to `8080` |

### 3. Frontend
```bash
cd frontend
npm install
npm run dev
```

Set `VITE_API_URL` to the backend address (for example `http://localhost:8080`). If unset it defaults to `http://localhost:8080`. Do not include a trailing slash or `/api`, because the client adds `/api` itself.

### Backend image
The backend also has a `Dockerfile` (multi-stage build) that is used for the Render deployment. To try it locally:
```bash
cd backend
docker build -t live-polling-backend .
docker run --env-file .env -p 8080:8080 live-polling-backend
```

### Tests
```bash
cd backend
go test ./...
```

## API overview

Public (no login):

| Method | Route | Purpose |
|---|---|---|
| POST | `/api/auth/signup` | Create an account (rate limited) |
| POST | `/api/auth/login` | Log in and receive a token (rate limited) |
| GET | `/api/polls/:id` | Fetch a poll |
| GET | `/api/polls/:id/results` | Current results |
| GET | `/api/polls/:id/live` | Live results stream |
| POST | `/api/polls/:id/vote` | Cast a vote (rate limited) |
| GET | `/health` | Health check |

Requires login (`RequireAuth` middleware):

| Method | Route | Purpose |
|---|---|---|
| GET | `/api/auth/me` | Current user |
| POST | `/api/polls` | Create a poll |
| GET | `/api/my/polls` | List my polls |
| PATCH | `/api/polls/:id/close` | Close a poll |
| DELETE | `/api/polls/:id` | Delete a poll |

## Security

- Poll creation, closing, and deletion sit behind auth middleware. Anyone with the URL cannot manage polls.
- Rate limiting on signup, login, and voting.
- Request bodies are capped at 16 KB.
- Security headers are applied to every response.
- CORS only allows the configured `CLIENT_ORIGIN`.
- All input is validated on the server before it reaches MongoDB.

## Deployment

- **Backend:** Render Web Service (Docker runtime, root directory `backend`). The secrets above are set as Render environment variables.
- **Frontend:** Vercel (root directory `frontend`, `VITE_API_URL` pointing to the Render URL). `vercel.json` rewrites all routes to `index.html` so shared poll links work on refresh.
- **Database / cache:** MongoDB Atlas and a hosted Redis.

## Key decisions

- **MongoDB is the source of truth, Redis makes it live.** Every vote is first written to MongoDB. Then Redis does the real-time work:
  - Live counts are kept in a Redis hash (`poll:<id>:counts`) and incremented atomically with a small Lua script (`HINCRBY` only if the key exists), so reads never need to scan the votes collection.
  - After each vote, the new counts are published to a per-poll Redis channel (`poll:<id>:updates`).
  - A single `Hub` in the Go service holds one pattern subscription (`poll:*:updates`) and fans each message out in memory to every browser watching that poll. Redis connections stay constant no matter how many viewers there are, and several backend instances could share the same updates.
- **Redis can be lost without losing votes.** If the counts key is missing (restart, eviction, a Redis error), the counts are rebuilt from MongoDB with an aggregation and written back to Redis.
- **One vote per voter, enforced by the database.** Voting needs no account, so each voter is identified by an anonymous ID the frontend sends in the `X-Voter-ID` header. The server rejects requests whose ID doesn't match the expected format. A unique index on `(pollId, voterKey)` makes MongoDB reject a second vote with the same ID even if two requests race, and the API returns "you have already voted". Closed polls and out-of-range options are rejected on the server before anything is written.
- **No missed votes on connect.** The live handler subscribes to the hub first and only then reads the current tally, so a vote arriving in between can't be lost. The viewer gets the current counts immediately, then live updates.
- **Connection hygiene.** The stream sends a heartbeat comment every 25 seconds to keep proxies from closing idle connections, disables proxy buffering, and unsubscribes when the browser disconnects.
- **Slow clients can't block others.** Each watcher has a small buffered channel. If one is too slow, the hub skips it, and the next message carries the full counts anyway.
- **Server-Sent Events instead of polling.** Viewers connect once to `GET /api/polls/:id/live`. The server keeps the connection open (`text/event-stream`) and pushes the counts whenever they change, so nobody has to refresh. SSE fits because updates only flow from server to client.
- **Auth required to create or manage polls.** Signup and login issue a signed JWT. Poll creation routes reject requests without a valid token. Voting stays open to the audience through the shared link.
- **Server-side validation.** The backend checks all input (poll question and options, vote option, signup fields) before anything reaches the database. The client is never trusted.
- **Separation of concerns.** Handlers parse and respond, services hold business logic, and storage code talks to Mongo and Redis. The frontend and backend are fully separate folders.
- **Small production image.** The Dockerfile builds the Go binary in one stage and runs it as a non-root user on Alpine.

## Known limitations

- **Anonymous voting can be bypassed.** The voter ID is created on the client, so someone who clears their browser data or sends a new ID can vote again. Rate limiting on the vote endpoint slows this down, but it does not stop it. Stronger options would be requiring login to vote, or combining the ID with server-side signals such as IP address. I chose anonymous voting so that an audience can vote with one click.
- The free Render instance sleeps when idle, so the first request can be slow.
