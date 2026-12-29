# Runbook

Operational guide for the local VM deployment.

## Quick checks

Connect to the VM:

```bash
ssh -i ~/.ssh/sandbox_vm ansible@192.168.150.10
```

Check the deployment stack:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose ps'
```

Check the API through Caddy:

```bash
curl -fsS http://127.0.0.1:8081/health
curl -fsS http://127.0.0.1:8081/ready
```

## API down

1. Run the quick checks.
2. Inspect the API and MySQL logs:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose logs --tail=100 api mysql'
```

3. Check disk space and memory:

```bash
df -h
free -m
```

4. Apply any pending migration:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose run --rm migrate'
```

5. Restart the stack after fixing the cause:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose up -d --remove-orphans'
```

## Alerts

Prometheus and Grafana listen only on loopback. Open a local tunnel:

```bash
ssh -i ~/.ssh/sandbox_vm \
  -L 9090:127.0.0.1:9090 \
  -L 3000:127.0.0.1:3000 \
  ansible@192.168.150.10
```

Open `http://127.0.0.1:9090/alerts` for Prometheus alerts and
`http://127.0.0.1:3000` for Grafana.

Alert rules:

- `SandboxRunnerAPIDown`: Prometheus cannot scrape the API for more than 1 minute. Check the API container, logs and `/ready`.
- `SandboxRunnerHigh5xxRate`: more than 1% of HTTP requests returned 5xx during the last 5 minutes. Check API logs and MySQL.
- `SandboxRunnerHighTimeoutRate`: more than 20% of executions timed out during the last 5 minutes. Check client timeouts and workload.

## Logs

API logs:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose logs -f --tail=100 api'
```

Caddy and monitoring logs:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose logs --tail=100 caddy prometheus grafana'
```

Tunnel logs:

```bash
sudo journalctl -u cloudflared --no-pager -n 100
```

Runner logs:

```bash
sudo journalctl -u actions.runner.VizcardoFabrizzio-sandbox-runner-api.sandbox-vm --no-pager -n 100
```

## Rollback

Use the Deploy workflow from GitHub Actions with `workflow_dispatch` and set
`image_tag` to the previous version, for example `v1.2.0`. Wait for the
workflow to finish and verify `/ready` through Caddy.

For an emergency rollback on the VM:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && sed -i "s/^IMAGE_TAG=.*/IMAGE_TAG=v1.2.0/" .env && docker compose pull && docker compose up -d --remove-orphans'
curl -fsS http://127.0.0.1:8081/ready
```

An image rollback does not revert database migrations. If a migration is not
compatible with the previous image, restore a backup or revert the schema first.

## Restore MySQL

Create a backup:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose exec -T mysql sh -c "mysqldump -uroot -p\$MYSQL_ROOT_PASSWORD --single-transaction \$MYSQL_DATABASE" > /opt/sandbox-runner/backup.sql'
ls -lh /opt/sandbox-runner/backup.sql
```

Restore a backup:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose stop api'
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose exec -T mysql sh -c "mysql -uroot -p\$MYSQL_ROOT_PASSWORD \$MYSQL_DATABASE" < /opt/sandbox-runner/backup.sql'
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose start api'
curl -fsS http://127.0.0.1:8081/ready
```

Check for pending migrations after a restore:

```bash
sudo -u deploy bash -lc 'cd /opt/sandbox-runner && docker compose run --rm migrate'
```

## Quick Tunnel recovery

If the public URL stops resolving or the tunnel logs
`Unauthorized: Tunnel not found`, restart the service and get the new URL:

```bash
sudo systemctl restart cloudflared
sudo journalctl -u cloudflared --no-pager | grep -o 'https://[-a-z0-9]*\.trycloudflare\.com' | tail -1
```

The Quick Tunnel URL changes after a restart. Update clients that use the public
URL.

## Deploy failures

Check the self-hosted runner:

```bash
sudo systemctl status actions.runner.VizcardoFabrizzio-sandbox-runner-api.sandbox-vm
```

If the runner is offline, restart the service and check the runner status in
GitHub under `Settings > Actions > Runners`. If the image is missing, check the
Release workflow. If the deploy fails during migrations or readiness, inspect
the Deploy workflow logs and the API and MySQL containers on the VM.
