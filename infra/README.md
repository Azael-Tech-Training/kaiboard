# Kaiboard Infrastructure (Pulumi + Coolify)

Provisions and manages Kaiboard on `billar-vps-server` via Coolify's API using the bridged `coolify-terraform/coolify` Terraform provider (`@pulumi/coolify`):

- **Scheduled Docker Cleanup** (`@daily`, 80% threshold) on the VPS
- **Coolify Project** (`kaiboard`)
- **Coolify Docker Image Application** (`ghcr.io/azael-tech-training/kaiboard:latest`)
  - Domain: `http://kaiboard.alacranium.com` (HTTP-only behind Cloudflare Tunnel to prevent redirect loops)
  - Healthcheck: `GET /health` on port `8080` (zero-downtime swaps)
  - Memory cap: `128m`, retains 2 previous images
- **Host Bind Mount** (`/mnt/data/kaiboard -> /data`) via Coolify's `/api/v1/applications/{uuid}/storages` endpoint (Coolify never deletes host paths outside its resource directory)
- **Environment Variables** (`PORT=8080`, `KAIBOARD_DATA_DIR=/data`)
- **Initial / Triggered Deployment** (`coolify.Deployment`, waits until `finished`)

## First-Time Local Setup

```bash
cd infra
pulumi package add terraform-provider coolify-terraform/coolify
npm install
pulumi login --local
pulumi stack select prod --create
```

## Applying Changes (via SSH Loopback Tunnel)

Because `coolify.alacranium.com` is protected by Cloudflare Access and IP-restricted to the VPS:

```bash
# Terminal 1: open local tunnel to Coolify on the VPS
ssh -N -L 18000:127.0.0.1:8000 -p 2222 galfan@91.99.68.112

# Terminal 2: run Pulumi
cd infra
export COOLIFY_ENDPOINT="http://127.0.0.1:18000"
export COOLIFY_TOKEN="$(cat ~/.coolify-token)"
pulumi up --stack prod
```

## GitHub Actions Auto-Deploy on Merge to `main`

`.github/workflows/deploy.yml` runs on every push to `main`:
1. Runs `go vet`, `go test`, and `go build`.
2. Builds and pushes `ghcr.io/azael-tech-training/kaiboard:latest` and `sha-<commit>`.
3. Triggers Coolify to pull the new image and perform a zero-downtime swap (keeping `/mnt/data/kaiboard` mounted untouched).

Add these **Repository Secrets** in GitHub (**Settings → Secrets and variables → Actions**):

| Secret | Value |
| :--- | :--- |
| `COOLIFY_TOKEN` | Coolify API token (`root` or `deploy` ability) |
| `COOLIFY_APP_UUID` | Output `applicationUuid` from `pulumi stack output applicationUuid` |
| **Option A (via Cloudflare Access Service Token)** | `COOLIFY_ENDPOINT=https://coolify.alacranium.com`, `CF_ACCESS_CLIENT_ID`, `CF_ACCESS_CLIENT_SECRET` (requires `allowed_ips` to allow runner IPs / `0.0.0.0`) |
| **Option B (via VPS SSH loopback — keeps `allowed_ips` locked down)** | `VPS_HOST=91.99.68.112`, `VPS_PORT=2222`, `VPS_USER=galfan`, `VPS_SSH_KEY` (private key) |
