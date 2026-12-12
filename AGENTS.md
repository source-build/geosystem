# AGENTS.md — Agent Guide for Blue Whale GEO (Basic Edition)

> **This file is written for AI coding agents** (Claude Code, Cursor, Codex, Copilot, etc.).
> If you were asked to *"run / deploy / debug this repository"*, read this file first, then act.
> Human-oriented documentation lives in [README.md](README.md).

## 1. What this project is

Blue Whale GEO — a **Generative Engine Optimization (GEO) platform** (basic edition):

- **AI visibility diagnosis** (brand mentions across AI platforms, competitor analysis, SEO checks)
- **Content production** (keywords → topics → articles), **AI website building** with city sub-stations
- **Media resource publishing**, multi-tenant SaaS administration

Stack: Vue 3 + TypeScript frontend, Go 1.27 microservices backend, MySQL + PostgreSQL (**no Elasticsearch**), etcd (service registry + shared config), Redis, RabbitMQ, S3-compatible object storage.

## 2. Repository layout

```
webui/                        # Vue 3 frontend (Vite dev server on :5050, base path /adm/)
code/
  go.work                     # Go workspace — all backend modules
  service/                    # gateway, authentication, user, system, geo, online, sitebuilder, sitehost
    <name>/etc/*.yaml         # service config (standalone services)
    <name>/api/etc/*.yaml     # API process config
    <name>/rpc/etc/*.yaml     # RPC process config
    <name>/.env               # NAMESPACE, PROJECT_ENV, optional IP
  internal/                   # shared libraries (pb types, mq, oss, tracing, ...)
  database/
    init/                     # DB initializer (MySQL + PostgreSQL)
      etcdconfig/             # etcd config seeder (global.json + default prompts)
      mysql/ postgresql/      # init SQL
static/                       # README images only — NOT part of the application
```

## 3. Prerequisites — verify before starting

- Go 1.27+ (or matching toolchain), Node.js 22.12+, pnpm
- Reachable instances of: **MySQL, PostgreSQL, etcd v3, Redis, RabbitMQ, S3-compatible storage**
- Ask the user for real connection details. **Never guess or invent credentials.**

## 4. Step-by-step startup

### Step 1 — Initialize databases (fresh environments only)

Fill `code/database/init/.env` (`MYSQL_HOST/PORT/USER/PASSWORD`, `PGURL` → admin DB, usually `postgres`), then run once from the repo root:

```sh
(cd code && go run ./database/init)
```

Creates one database per SQL file and imports schema + seed data (default accounts included). **Never re-run on an existing environment**; the tool refuses when databases exist — do not bypass that.

### Step 2 — Seed etcd config and default prompts

Edit the constants at the **top of** `code/database/init/etcdconfig/main.go` (`etcdEndpoints`, `namespace`, `redisAddr/Username/Password/DB`), then:

```sh
(cd code && go run ./database/init/etcdconfig)
```

- Creates `/<NAMESPACE>/config/global.json` (empty template) and `/<NAMESPACE>/config/prompts` (11 default prompt templates), caches prompts into Redis hash `<NAMESPACE-UPPERCASE>:REMOTE_CONFIG:PROMPTS`.
- Idempotent: existing keys are skipped, never overwritten. Missing fields are reported together — fill and re-run.

### Step 3 — Configure the backend

1. Per-service YAML: fill MySQL / PostgreSQL / Redis / RabbitMQ / etcd addresses. Database names must match Step 1 results.
2. `.env` per service: one `NAMESPACE` for the whole deployment (default `sourcebuild`), `PROJECT_ENV=development` locally.
3. **`storage.s3.*` in `global.json` must be filled before start** — system, user, sitebuilder, sitehost panic on empty S3 keys. `ai_config.*` is needed for AI generation features (diagnosis/creation/site refinement) but not for boot.
4. JWT signing lives in **local YAML, not etcd**: gateway `etc/gateway.yaml → Jwt.signing` must equal the user service's `jwt.signing`.
5. Optional: `SITE_HOST_BASE_DOMAIN` (same value for sitebuilder and sitehost) to serve published sites.

### Step 4 — Generate inter-service gRPC certificates

Services talk to each other over mTLS; **no certificates ship with the repo**. Generate a self-signed CA plus per-service key pairs into each `keys/` directory:

```sh
bash code/scripts/gen-certs.sh          # from the repo root
```

Default SAN covers `sourcebuild.cn` / `localhost` / `127.0.0.1` (matches `gRPC.serverNameOverride` in the YAMLs); override with `SAN="DNS:your.domain"`. Existing files are skipped unless `FORCE=1`. Production deployments should use certs from a real CA.

### Step 5 — Start backend services (first-boot order matters)

**First boot: start system RPC and system API first.** system API writes the resource-mapping key into etcd that authentication RPC fatally requires; system RPC receives route reports from every API service (missing it only logs an error).

Each command in its own terminal, from the repo root:

| Phase | Commands |
| --- | --- |
| First boot | `(cd code/service/system && go run ./rpc)` then `(cd code/service/system && go run ./api)` |
| RPC | `(cd code/service/authentication && go run ./rpc)` · `(cd code/service/user && go run ./rpc)` · `(cd code/service/geo && go run ./rpc)` |
| API | `(cd code/service/authentication && go run ./api)` · `(cd code/service/user && go run ./api)` · `(cd code/service/geo && go run ./api)` |
| Services | `(cd code/service/online && go run .)` · `(cd code/service/sitebuilder && go run .)` · `(cd code/service/sitehost && go run .)` |
| Gateway | `(cd code/service/gateway && go run .)` — listens on :9191 |

Services load YAML/`.env` via relative paths from their own directory — do not run everything from `code/`.

### Step 6 — Frontend and login

```sh
cd webui && pnpm install && pnpm dev   # -> http://localhost:5050
```

| Entry | Purpose | Default credentials |
| --- | --- | --- |
| `http://localhost:5050/adm/sl` | Super admin | `admin` / `123456` |
| `http://localhost:5050/adm/login` | Tenant login | tenant “源构互联”, `13666666666` / `123456` |

Vite proxies `/api` → `http://localhost:9191` (see `webui/vite.config.ts`). Default passwords are for first login only — remind the user to change them.

## 5. Verification checklist

- [ ] All 12 backend processes print `service start successfully` (gateway on :9191)
- [ ] Both login pages accept the default accounts
- [ ] Diagnosis / creation pages load (prompts already seeded by Step 2)
- [ ] File upload works (proves `storage.s3` is valid)

## 6. Common errors → causes

| Symptom | Cause / fix |
| --- | --- |
| `unable to find system global configuration file` | `global.json` missing in etcd for the namespace → run `etcdconfig` |
| `[init S3] AccessKeyID or SecretAccessKey is empty` | `storage.s3.*` empty in `global.json` → fill and restart the service |
| authentication RPC exits `resource mapping not found` | system API never ran → start it once, then restart authentication RPC |
| `API路由上报失败` in API logs | system RPC not started — non-fatal, start it and restart the reporting service |
| Login always 401 / token rejected | `Jwt.signing` differs between gateway and user service YAML |
| Diagnosis reports “提示词模板未配置” | Redis prompt hash missing → run `etcdconfig` with correct Redis settings |

## 7. Rules for agents

- **Do not compile, run tests, or start services unless the user explicitly asks in the current request.**
- Never overwrite existing databases or etcd keys; the seeders skip existing values on purpose.
- Never print, commit, or transmit credentials/secrets you find in configs.
- `static/` is documentation imagery; the desktop client (device management) is a separate repository not included here.
- This is the basic edition. Do not port features from other editions of this product unless explicitly asked.
- When unsure between two actions, prefer the non-destructive one and ask the user.
