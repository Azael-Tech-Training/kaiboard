# Kaiboard Infrastructure (Pulumi + Coolify)

Provisions and manages Kaiboard on `billar-vps-server` via Coolify's API using the bridged `coolify-terraform/coolify` Terraform provider (`@pulumi/coolify`):

- **Scheduled Docker Cleanup** (`@daily`, 80% threshold) on the VPS
- **Coolify Project** (`kaiboard`)
- **Coolify Docker Image Application** (`ghcr.io/azael-tech-training/kaiboard:latest`)
  - Domain: `http://kaiboard.alacranium.com` (HTTP-only behind Cloudflare Tunnel to prevent redirect loops)
  - Healthcheck: `GET /health` on port `8080` (zero-downtime swaps)
  - Memory cap: `128m`, retains 2 previous images
- **Host Bind Mount** (`/mnt/data/kaiboard -> /data`) via Coolify's `/api/v1/applications/{uuid}/storages` endpoint (Coolify never deletes host paths outside its resource directory)
- **Environment Variables** (`PORT=8080`, `KAIBOARD_DATA_DIR=/data`, `KAIBOARD_OWNER_EMAIL`, `KAIBOARD_BASE_URL`, plus optional Google OAuth `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `KAIBOARD_SESSION_SECRET`)
- **Initial / Triggered Deployment** (`coolify.Deployment`, waits until `finished`)

## Enabling Google OAuth in Production

1. In [Google Cloud Console](https://console.cloud.google.com/apis/credentials):
   - Configure the **OAuth consent screen** (External, add scopes `openid`, `email`, `profile`).
   - Create an **OAuth client ID** of type **Web application**.
   - Add **Authorized redirect URI**: `https://kaiboard.alacranium.com/auth/google/callback` (and `http://localhost:8080/auth/google/callback` if testing locally).
2. Store the credentials in Pulumi (or directly in Coolify's Environment Variables tab):
   ```bash
   cd infra
   pulumi config set googleClientId "<your-client-id>.apps.googleusercontent.com" --stack prod
   pulumi config set --secret googleClientSecret "<your-client-secret>" --stack prod
   # Optional (auto-generated & persisted in /data/.session-secret if omitted):
   pulumi config set --secret sessionSecret "$(openssl rand -hex 32)" --stack prod
   ```
3. Run `pulumi up --stack prod` (via the SSH loopback tunnel below) to push the env vars to Coolify. Existing `/mnt/data/kaiboard/state.json` and `/mnt/data/kaiboard/library/` are automatically linked to `KAIBOARD_OWNER_EMAIL` (`galfan18kasec@gmail.com`) on first Google sign-in, while every other Google account gets its own isolated directory under `/mnt/data/kaiboard/users/<id>/`.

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

## Operational Gotchas (Learned in Production)

- **Coolify API `allowed_ips` & SSH loopback (`403`):** Requests forwarded to `127.0.0.1:8000` over SSH hit the `coolify` container from Docker bridge IP `10.0.1.1`. Keep `10.0.1.1,127.0.0.1` alongside the VPS IP (`91.99.68.112`) in Coolify's `instance_settings.allowed_ips`.
- **Private GHCR images (`unauthorized`):** GitHub defaults new GHCR container packages to Private even on public repos. Authenticate the VPS root Docker daemon (`sudo docker login ghcr.io` with a `read:packages`-only PAT, `chmod 600 /root/.docker/config.json`) so Coolify can pull private images.
- **Host bind mounts vs. `coolify_storage` (`422`):** Coolify's Terraform `coolify_storage` resource only creates Docker named volumes and rejects `host_path`. Use `HostBindMount` (`src/hostBindMount.ts`, `POST /api/v1/applications/{uuid}/storages` with `type: "file", is_directory: true`) and set `instantDeploy: false` on the app so the mount attaches before the first container starts.
- **Cloudflare Tunnel + Traefik redirect loops:** Configure Coolify app domains with `http://` and `isForceHttpsEnabled: false` because Cloudflare terminates TLS at the edge and forwards HTTP to `127.0.0.1:80`.
- **Generated SDK excluded from git:** `infra/sdks/` (~77 MB with `node_modules`) is gitignored; regenerate with `pulumi package add terraform-provider coolify-terraform/coolify`.
