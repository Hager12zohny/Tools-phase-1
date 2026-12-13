# Bosta Lite: Package Tracking App (SLB 423)

A small package-tracking app: customers create orders, an admin assigns them to couriers,
and couriers update delivery status.

| Part | Tech | Folder |
|---|---|---|
| Frontend | React 18 + Vite (served by nginx, or by Node on the S2I path) | `frontend/` |
| Backend | Go 1.22 REST API, JWT auth, runs its own DB migrations on start | `backend/` |
| Database | PostgreSQL 16 | `database/` (Phase 2 image) |
| Phase 2 | Containerfiles + `compose.yaml` (Podman) | root |
| Phase 3 | OpenShift / Kubernetes YAML | `openshift/` |

```
Browser ──HTTPS──▶ Route ──▶ frontend Service ──▶ frontend Pod (nginx: static files, /api proxy)
                                                        │
                                                        ▼
                                       backend Service ──▶ backend Pod (Go API :8080)
                                                        │
                                                        ▼
                                      database Service ──▶ database Pod (PostgreSQL) ──▶ PVC
```

---

## Required tools

| Tool | Used for | Get it |
|---|---|---|
| Git | clone the repo | https://git-scm.com |
| Go 1.22+ | Phase 1: run the backend locally | https://go.dev/dl |
| Node.js 20+ / npm | Phase 1: run the frontend locally | https://nodejs.org |
| PostgreSQL 16 | Phase 1: local database | https://www.postgresql.org/download |
| Podman + podman-compose | Phase 2: containers | https://podman.io |
| OpenShift CLI `oc` | Phase 3: deploy to OpenShift | https://mirror.openshift.com/pub/openshift-v4/clients/ocp/latest/ (or the `?` menu > *Command line tools* in the web console) |
| An OpenShift cluster | Phase 3 | free [Red Hat Developer Sandbox](https://developers.redhat.com/developer-sandbox) |

---

## Phase 1: run locally

```bash
# backend: reads backend/.env (DATABASE_URL, JWT_SECRET, ADMIN_EMAIL, ADMIN_PASSWORD, ...)
cd backend
go run ./cmd/server          # http://localhost:8080, creates the DB and tables if missing

# frontend (second terminal)
cd frontend
npm install
npm run dev                  # http://localhost:5173, /api is proxied to :8080
```

## Phase 2: run with Podman

```bash
printf 'my-db-pass'    | podman secret create db_password -
printf 'my-jwt-secret' | podman secret create jwt_secret -
printf 'my-admin-pass' | podman secret create admin_password -
podman compose up -d --build   # UI on http://localhost:5173, API on http://localhost:8080
```

---

## Phase 3: deploy on OpenShift

### Files

```
openshift/
├── secret.example.yaml            # template only; create the real Secret with `oc create secret`
├── app/                           # the application itself
│   ├── 00-imagestreams.yaml       # ImageStreams backend, frontend (internal registry)
│   ├── 01-configmap.yaml          # non-secret settings
│   ├── 10-database.yaml           # PVC + Deployment + Service for PostgreSQL
│   ├── 20-backend.yaml            # Deployment + Service for the Go API
│   └── 30-frontend.yaml           # Deployment + Service + Route (public URL)
├── builds/
│   ├── docker/buildconfigs.yaml   # build images from the Phase 2 Containerfiles
│   └── s2i/buildconfigs.yaml      # BONUS 1: Source-to-Image builds (no Containerfile)
└── pipeline/
    ├── pipeline.yaml              # BONUS 2: Tekton pipeline (clone > apply > build > verify)
    └── pipelinerun.yaml           # starts one run of the pipeline
```

> **Repository and branch.** The BuildConfigs and the PipelineRun build from
> `https://github.com/Hager12zohny/Tools-phase-1.git`, branch **`phase-3`**. All OpenShift work
> lives on this branch; `main` holds Phases 1 and 2. The repo must stay public, or the
> BuildConfigs need a source secret.

### Step by step with the `oc` CLI

```bash
# 1. Log in. In the web console: your name (top right) > "Copy login command"
oc login --token=<token> --server=https://api.<cluster>:6443
oc project <your-project>            # the Developer Sandbox gives you <username>-dev

# 2. Secrets: DB password, JWT signing key, admin password
oc create secret generic bosta-lite-secrets \
  --from-literal=db-password='<db-password>' \
  --from-literal=jwt-secret='<long-random-string>' \
  --from-literal=admin-password='<admin-password>'

# 3. The app: ImageStreams, ConfigMap, PVC, Deployments, Services, Route
oc apply -f openshift/app/

# 4. Build the images inside OpenShift from the GitHub repo (starts automatically)
oc apply -f openshift/builds/docker/
oc logs -f bc/backend-docker         # watch a build (same for bc/frontend-docker)

# 5. When a build pushes to its ImageStream, the Deployment rolls out by itself
oc get pods -w
oc rollout status deployment/backend
oc rollout status deployment/frontend

# 6. The public URL
oc get route frontend -o jsonpath='https://{.spec.host}{"\n"}'
```

Log in at that URL with `admin@gmail.com` and the admin password from step 2. Register a
customer and a courier, create an order, assign it, then update its status as the courier.

Useful commands: `oc get all -l app.kubernetes.io/part-of=bosta-lite`, `oc logs deploy/backend`,
`oc describe pod <name>`, `oc start-build backend-docker` (rebuild after a push),
`oc scale deploy/frontend --replicas=2`.

To remove everything:
```bash
oc delete all,cm,pvc,secret,route,is,bc -l app.kubernetes.io/part-of=bosta-lite
oc delete secret bosta-lite-secrets
```

### The same deployment from the web console (GUI)

| Web console (Developer view) | Equivalent CLI |
|---|---|
| *Secrets > Create > Key/value secret* | `oc create secret generic bosta-lite-secrets --from-literal=...` |
| *+Add > Import YAML*, paste each file in `openshift/app/` | `oc apply -f openshift/app/` |
| *+Add > Import from Git*, Dockerfile strategy, context dir `backend` / `frontend` | `oc apply -f openshift/builds/docker/` (or `oc new-build <repo> --context-dir=backend --strategy=docker`) |
| *+Add > Container images* (`quay.io/sclorg/postgresql-16-c9s`) | the Deployment in `10-database.yaml` |
| *Builds > BuildConfig > Start build* | `oc start-build backend-docker --follow` |
| *Topology*, select a node, *Resources* | `oc get pods`, `oc logs`, `oc describe` |
| Tick *Create a route* (or *Networking > Routes > Create*) | the Route in `30-frontend.yaml`, or `oc expose svc/frontend` |
| *Pipelines > Create* / *Start* | `oc apply -f openshift/pipeline/pipeline.yaml`, `oc create -f openshift/pipeline/pipelinerun.yaml` |

### Kubernetes / OpenShift objects used

| Object | Where | Why |
|---|---|---|
| **Secret** | `bosta-lite-secrets` | DB password, JWT key and admin password. Injected as env vars with `secretKeyRef`, never stored in Git |
| **ConfigMap** | `bosta-lite-config` | DB host/port/name/user, admin email, port. Loaded with `envFrom` / `configMapKeyRef` |
| **PersistentVolumeClaim** | `database-data` (1Gi, RWO) | Postgres data survives pod restarts and rescheduling |
| **Deployment** | `database`, `backend`, `frontend` | Keeps the requested number of pods running, does rolling updates, restarts crashed containers. The database uses the `Recreate` strategy so two pods never share its volume |
| **Pod / ReplicaSet** | created by the Deployments | the running containers |
| **Service** (ClusterIP) | `database:5432`, `backend:8080`, `frontend:8080` | Stable internal DNS name and load balancing in front of pods with changing IPs |
| **Route** (OpenShift) | `frontend` | The public HTTPS URL; edge TLS at the OpenShift router, HTTP redirected to HTTPS |
| **ImageStream** (OpenShift) | `backend`, `frontend` | Tracks images in the internal registry. The `image.openshift.io/triggers` annotation rolls a Deployment out when a new image arrives |
| **BuildConfig** (OpenShift) | `*-docker`, `*-s2i` | Builds images inside the cluster from the GitHub repo |
| **Pipeline / PipelineRun** (Tekton) | `bosta-lite-deploy` | CI/CD: the whole deployment as a repeatable pipeline |

Other details:

- **Probes:** readiness and liveness probes (`/healthz` for the API, `/` for the UI,
  `pg_isready` for Postgres). Pods only get traffic once they are ready, and they are
  restarted if they hang.
- **Resource requests/limits** on every container, so it fits the Sandbox quota.
- **Security:** OpenShift runs every container with a random non-root UID. All three
  images support this: distroless `nonroot` Go binary, `nginx-unprivileged` on port 8080,
  and the sclorg PostgreSQL image.
- **Frontend to backend:** the browser calls `/api/...` on the Route host (same origin, so no
  CORS). nginx forwards it to `backend.<namespace>.svc.cluster.local:8080`. The fully qualified
  name is built with the Downward API (`metadata.namespace`), because nginx's resolver does not
  use DNS search domains.
- **Database image:** the backend creates the schema itself (embedded migrations), so on
  OpenShift we use the stock `quay.io/sclorg/postgresql-16-c9s` image, which is built for
  arbitrary UIDs. The Phase 2 `database/` image is still used by `compose.yaml`.

---

## Bonus 1: Source-to-Image (S2I)

S2I builds an image without a Containerfile. OpenShift starts a *builder image*, copies the
source into it, runs the builder's `assemble` script, and saves the result as the app image.

| Component | Builder image | Custom scripts |
|---|---|---|
| backend | `registry.access.redhat.com/ubi9/go-toolset` | `backend/.s2i/bin/assemble` builds `./cmd/server`; `run` starts it |
| frontend | `registry.access.redhat.com/ubi9/nodejs-20` | `frontend/.s2i/bin/assemble` runs `npm ci`, `npm run build`, `npm prune`; `run` starts `server.js` (serves `dist/`, proxies `/api`) |

```bash
oc apply -f openshift/app/          # if not done already
oc apply -f openshift/builds/s2i/   # creates and starts backend-s2i and frontend-s2i
oc logs -f bc/backend-s2i
oc logs -f bc/frontend-s2i
```

The S2I builds push to the same `backend:latest` / `frontend:latest` ImageStreams, so the
Deployments roll out the S2I images automatically, with no YAML change. Rebuild with
`oc start-build backend-s2i`.

CLI equivalent without YAML:
`oc new-build registry.access.redhat.com/ubi9/go-toolset~<repo> --context-dir=backend --name=backend-s2i --to=backend:latest`

## Bonus 2: OpenShift Pipelines (Tekton)

Requires the OpenShift Pipelines operator (already installed on the Developer Sandbox).
It provides the `pipeline` ServiceAccount used for the run.

```
fetch-source ──▶ apply-manifests ──┬──▶ build-backend  ──┬──▶ verify-rollout (prints the URL)
                                   └──▶ build-frontend ──┘
```

```bash
oc create secret generic bosta-lite-secrets ...   # step 2 above, once
oc apply  -f openshift/pipeline/pipeline.yaml
oc create -f openshift/pipeline/pipelinerun.yaml  # edit git-url / build-mode (docker | s2i) first
tkn pipelinerun logs -f --last                    # or watch it in Pipelines in the web console
```

The pipeline clones the repo, applies `openshift/app/` and the BuildConfigs for the chosen
`build-mode`, builds both images in parallel, waits for all three Deployments to roll out,
and prints the Route URL. To start it from the console: *Pipelines > bosta-lite-deploy >
Actions > Start*, with a *VolumeClaimTemplate* for the `source` workspace.

---

## Troubleshooting

| Symptom | Check |
|---|---|
| `backend` pods restart at first | Normal until Postgres is ready. The API exits if it can't reach the DB, and Kubernetes restarts it |
| `ImagePullBackOff` on backend/frontend | The image isn't built yet: `oc get builds`, `oc logs -f bc/backend-docker` |
| Build fails on `git clone` | Wrong repo URL in the BuildConfig, or the repo is private |
| Build fails with `toomanyrequests` | Docker Hub rate limit on base images. Retry `oc start-build ...`, or use the S2I builds (Red Hat registry) |
| UI loads but login fails with 502 | `oc logs deploy/frontend` and `oc logs deploy/backend`; make sure `backend` Service has endpoints: `oc get endpoints backend` |
| Developer Sandbox scaled everything to 0 | Sandbox idles apps after a while: `oc scale deploy --all --replicas=1` |
