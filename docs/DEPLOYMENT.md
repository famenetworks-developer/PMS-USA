# PMS release deployment

The tracked scripts are templates and a release builder. Site-specific values live only in the ignored `scripts/pms/deploy.local.env`; generated release packages and operator launchers live in ignored `release-output/`. No password or token belongs in the local settings file.

## One-time local setup

```bash
cp scripts/pms/deploy.example.env scripts/pms/deploy.local.env
```

Fill every blank setting in `deploy.local.env` for the existing PMS host, app directory, HTTPS URL, port, service, and SSH login. Keep this file local; Git ignores it. The example deliberately contains no deployment values.

## Build a release

Commit the source changes you intend to ship, including changes to tracked deployment templates. From the repository root:

```bash
bash scripts/build-pms-release.sh
```

The builder requires a clean tracked working tree and complete local settings. It archives the commit, runs Go unit tests, installs locked frontend dependencies, builds the frontend and Linux x86-64 API, then creates three ignored files in `release-output/`:

- `pms-<commit>-<UTC>.tar.gz`: release package and checksums.
- `deploy-pms-<commit>-<UTC>.sh`: one-command operator launcher with the configured host settings.
- `pms-<commit>-<UTC>-build.log`: build and test feedback.

The local Docker Compose file is for development services and is not deployed by this workflow. The builder does not run database-backed integration tests; those require a separate test database.

## Readiness and approval

Run the generated launcher from the operator's computer:

```bash
bash release-output/deploy-pms-<commit>-<UTC>.sh --preflight
```

The launcher checks the archive checksum, asks for the SSH password, stages the archive on the configured app host, and asks for the root password through `su`. It verifies the archive again as root, checks the system service and app process, tests local health, checks the bundled PostgreSQL backup tools, and runs a schema-only database authentication probe. It does not restart the service or change the database. It writes a local log in `pms-deploy-logs/` under the current directory. Staging the archive is the only server-side file change in this mode.

Review the release ID, build log, readiness log, intended changes, and rollback limits. Deploy only after explicit confirmation of that release.

## Deploy after confirmation

```bash
bash release-output/deploy-pms-<commit>-<UTC>.sh --deploy
```

The launcher requires typing `DEPLOY <release-id>`, then asks for SSH and root passwords. Before stopping the service, it backs up the current API binary, frontend, environment file, systemd unit, and a validated PostgreSQL dump in the app's `backups/release-<release-id>/` directory with root-only permissions. It then replaces the API and frontend, restarts the existing system service, and verifies local and public health. Deployment logs are saved locally in `pms-deploy-logs/` and remotely in `/var/log/hotelos-deploy/`.

On activation failure, the server script restores the previous API and frontend and restarts the service. **It does not automatically restore the database.** The Go API runs GORM migrations on startup, so a database restore could discard writes and requires a separate decision. Keep the backup until the release is accepted and the retention policy permits removal.

The scripts expect one current system service and no cron-started duplicate. They stop before replacing files if that state differs. Ordinary app releases do not change nginx.
