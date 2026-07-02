# Warehouse Item Management — Fullstack

REST API + dashboard for warehouse item management: receiving goods, tracking stock per location, transfers, adjustments (stock opname), and a global audit trail — with JWT auth and two roles (**admin** / **staff**).

- **Backend:** Go (chi + pgx + PostgreSQL + Redis), layered architecture, OpenAPI docs, Docker.
- **Frontend:** React + TypeScript (Vite, React Router, TanStack Query, Tailwind), dark-sidebar dashboard.

---

## Quick start (Docker)

```bash
docker compose up --build
```

This starts Postgres, Redis, and the backend. Migrations + demo seed run automatically on startup.

- API: <http://localhost:8080/api/v1>
- API docs (Swagger UI): <http://localhost:8080/docs>
- Health: <http://localhost:8080/health>

Then run the frontend:

```bash
cd frontend
cp .env.example .env      # VITE_API_BASE_URL=http://localhost:8080/api/v1
npm install
npm run dev               # http://localhost:5173
```

### Demo accounts
| Username | Password | Role  | Can do                                            |
|----------|----------|-------|---------------------------------------------------|
| `admin`  | `admin123` | admin | everything (item/location CRUD, adjust)          |
| `staff`  | `staff123` | staff | view all + receive/transfer stock (no master-data edits) |

Log in as both to see the RBAC difference (staff has no Locations menu and no create/edit/delete/adjust actions).

---

## Scope: brief vs extensions

The original brief asked for a focused core (entities Item/Location/Stock; item CRUD; stock receive & check). That core is fully implemented. Everything below is **deliberate nilai-tambah** (the brief explicitly welcomes extensions) — each is complete and verified, not half-built:

| Area | In original brief | Extension (beyond brief) |
|------|-------------------|--------------------------|
| Item CRUD + soft delete, filter/pagination | ✅ | |
| Stock receive + check per item | ✅ | |
| Envelope, layered arch, middleware, migrations, Docker, OpenAPI | ✅ | |
| `/locations` CRUD, `/stock/transfer` | (removed from brief, allowed as bonus) | ✅ |
| JWT auth + RBAC (admin/staff) | | ✅ |
| Stock adjust (opname), goods issue (outbound) | | ✅ |
| Requisition workflow (request → approve/reject) | | ✅ |
| Redis cache, dashboard analytics, activity audit log | | ✅ |
| **Multi-branch** (warehouses → locations → stock) | | ✅ |

Multi-branch is the largest extension: a `warehouses` (branch) table owns `locations`, so stock and every movement roll up per branch. Quantities and the audit log can be viewed/filtered per branch.

## Architecture

**Backend — layered (`handler → service → repository`):**

```
HTTP → middleware (request id · slog logger · recover · auth/RBAC)
     → handler   (decode + validate input, map errors → envelope)
     → service   (business rules, transactions, cache, audit logging)
     → repository (SQL via pgx)
     → PostgreSQL (+ Redis cache)
```

Every response uses a standard envelope:

```json
{ "success": true, "message": "...", "data": {}, "meta": { "page": 1, "limit": 10, "total": 42 } }
{ "success": false, "message": "SKU already exists", "errors": [{ "field": "sku", "reason": "Duplicate entry" }] }
```

**Entities:** `items` (soft delete + `min_stock`), `locations`, `stock` (qty ≥ 0, unique per item+location), `stock_transactions` (audit log), `users` (bcrypt + role).

**Frontend:** app shell (dark sidebar + topbar) with pages Login, Dashboard, Items, Item Detail, Item Form, Locations, Activity. Data via TanStack Query hooks; axios interceptor attaches the JWT and redirects to `/login` on 401; UI actions/menus are gated by role.

### Business rules
- SKU unique among active items → **409** on duplicate (partial unique index, so a SKU is reusable after soft delete).
- Stock never negative — validated in the service **and** enforced by a DB `CHECK` and guarded `UPDATE` (defense in depth).
- Soft delete on items (`deleted_at`); all reads filter it out.
- Receive / transfer / adjust run in a DB transaction and write a `stock_transactions` row + a structured log line.
- Adjust (stock opname) is **admin-only**.

---

## API summary

| Method | Endpoint | Access |
|--------|----------|--------|
| POST | `/auth/login` · GET `/auth/me` | public · auth |
| GET/POST | `/items` (list w/ search, category, sort, low_stock, pagination) | auth · **admin** |
| GET | `/items/stats` · GET `/items/{id}` | auth |
| PUT/DELETE | `/items/{id}` | **admin** |
| POST | `/stock/receive` · `/stock/transfer` | auth |
| POST | `/stock/adjust` | **admin** |
| GET | `/stock/{item_id}` · `/stock/{item_id}/transactions` · `/transactions` | auth |
| GET | `/locations` | auth |
| POST/PUT/DELETE | `/locations` · `/locations/{id}` | **admin** |
| GET | `/health` · `/docs` | public |

Full spec: [`backend/docs/openapi.yaml`](backend/docs/openapi.yaml) or `/docs`.

---

## Running backend without Docker

```bash
cd backend
cp .env.example .env      # point DATABASE_URL / REDIS_URL at local services
go run ./cmd/api
```

Redis is optional — leave `REDIS_URL` empty to disable caching (the app degrades gracefully).

## Tests

```bash
cd backend && go test ./...
```

Unit tests cover the service-layer business rules (input validation, non-negative stock, transfer source/dest) and the JWT auth path (valid / wrong-secret / garbage token).

---

## Key technical decisions & trade-offs

1. **pgx + hand-written SQL instead of an ORM.** Queries are explicit and transparent, transactions and the partial unique index are trivial to express, and it shows SQL intent. Trade-off: more row-scan boilerplate than GORM.
2. **Migrations + seed run at startup (plain idempotent SQL).** `docker compose up` is immediately usable with a populated dashboard — no manual migration step, the most common review blocker. Trade-off: not ideal for multi-instance production, where migrations belong in a separate CI/CD step; the SQL is idempotent so re-runs are safe.
3. **JWT access-token only (2 roles, no refresh/registration).** Auth wasn't required by the brief, but it demonstrates middleware + RBAC and makes the admin-vs-staff distinction visible. Scope was deliberately capped to avoid half-built auth stealing focus from the core. Trade-off: no token rotation — fine for a demo, not production-grade.
4. **Redis caching limited to exact keys (`stats`, `stock:<id>`) with explicit invalidation.** Avoids `SCAN`-based cache busting; a cache miss falls back to the DB, and Redis being down never fails a request. Trade-off: the paginated item list isn't cached (varying keys, low payoff).

---

## AI usage declaration

This project was built with **Claude (Claude Code)** as a pair-programming assistant. AI helped with:
- Brainstorming the architecture and iterating on design decisions.
- Scaffolding boilerplate (repository CRUD, DTOs, React component/hook skeletons).
- Debugging and reviewing edge cases.

Written and reviewed by me: the layered design, business-rule logic (stock transactions, RBAC, soft delete), the technical decisions & trade-offs above, and verification that every part compiles, passes tests, and runs under Docker. I understand and can explain every part of the codebase.
