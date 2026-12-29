# Deployment

The API runs on a local KVM/libvirt VM called `sandbox-vm` at `192.168.150.10`.
The VM is created with Terraform and configured with Ansible. The deployment
stack includes the API, MySQL, Caddy, Prometheus, Grafana and a one-shot
migration container.

```mermaid
flowchart LR
    Dev[git push or v* tag] --> Actions[GitHub Actions]
    Actions -->|Release| GHCR[(GHCR)]
    Actions -->|Deploy| Runner[Self-hosted runner]
    GHCR --> Runner

    Internet[Internet] --> Tunnel[Cloudflare Quick Tunnel]

    subgraph VM[Local KVM/libvirt VM]
        Runner --> Compose[docker compose pull, migrate and up]
        Tunnel --> Caddy[Caddy]
        Compose --> Caddy
        Compose --> API[API Go]
        Compose --> MySQL[(MySQL)]
        Compose --> Monitoring[Prometheus and Grafana]
        Caddy --> API
        API --> MySQL
        Monitoring -->|GET /metrics| API
    end
```

## Deploy workflow

The `Deploy` workflow runs on a self-hosted runner inside the VM. It can be
started manually with `workflow_dispatch` or automatically when a `v*` tag is
pushed. Both paths accept only commits that belong to `main`.

The workflow:

1. Logs in to GHCR with `GITHUB_TOKEN`.
2. Copies the deployment files and migrations to `/opt/sandbox-runner`.
3. Updates `IMAGE_TAG` in `/opt/sandbox-runner/.env`.
4. Pulls the image and applies pending migrations.
5. Restarts the stack with Docker Compose.
6. Waits for `/ready` through Caddy and fails if the API is not healthy.

The Ansible playbook requires a real API key:

```bash
cd infra/ansible
ansible-playbook playbook.yml -e api_key=your-real-api-key
```

The key stays only in `/opt/sandbox-runner/.env` on the VM.

## Self-hosted runner

Ansible installs the GitHub Actions runner in `/opt/actions-runner` and,
when a registration token is provided, configures and starts the
`actions.runner.VizcardoFabrizzio-sandbox-runner-api.sandbox-vm` service as
the `deploy` user:

```bash
ansible-playbook playbook.yml -e api_key=your-real-api-key -e runner_registration_token=your-token
```

The registration token is only used once and is not stored in the repository.
Check the runner status on GitHub under `Settings > Actions > Runners` or on
the VM:

```bash
ssh -i ~/.ssh/sandbox_vm ansible@192.168.150.10 \
  systemctl status actions.runner.VizcardoFabrizzio-sandbox-runner-api.sandbox-vm
```

## Migrations

The `migrate` service runs `migrations/*.up.sql` in filename order. Applied
migrations are recorded in the `schema_migrations` table, so each migration
runs only once.

```bash
cd /opt/sandbox-runner
docker compose run --rm migrate
```

## Public URL

Caddy listens only on `127.0.0.1:8081`. `cloudflared` runs as a systemd service
on the VM and exposes Caddy through a Cloudflare Quick Tunnel:

```bash
ssh -i ~/.ssh/sandbox_vm ansible@192.168.150.10 \
  sudo journalctl -u cloudflared --no-pager | grep trycloudflare.com
```

The Quick Tunnel is free and does not need an account, but its URL changes
whenever the tunnel or the VM restarts. It has no uptime guarantee. If the URL
stops resolving or the service logs `Unauthorized: Tunnel not found`, restart
the service to get a new URL:

```bash
ssh -i ~/.ssh/sandbox_vm ansible@192.168.150.10 \
  sudo systemctl restart cloudflared
```

Prometheus, Grafana, MySQL and the API are never exposed directly, and the
public API requires `X-API-Key`.
