# Local security checks

These checks target the synthetic OpsPilot deployment only. Do not point browser, mutation or workload tests at a shared tenant. Use a fresh Compose project and disable external inference for regression runs.

## Checks to repeat

- Run the commands in README.md, including controls_test.py, smoke.py, the browser suites and the isolated fixture tests. The session test checks two independent sign-ins, revocation on logout and expected headers. It queries PostgreSQL grants and non-root container identities.
- Run npm audit against package-lock.json. Check installed packages inside the AI image via python -m pip check. Capture the complete package list with python -m pip freeze --all and check the pinned inventory with pip-audit --disable-pip --no-deps -r FILE. These package checks consult public advisory services. Never include environment files or customer data.
- Use Go 1.27 in a clean working directory with the application .go files, go.mod and go.sum. Run go mod verify, go test ., go vet ./... and govulncheck -scan module with no package argument. The module check matches advisory metadata. It does not assess the entire host OS or every image layer.
- Confirm runtime services still bind only to loopback. Keep the OIDC fixture separate. The fixture is deliberately synthetic, auto-signs in a test subject and has test-only credentials. Stop it after the suite with docker compose -f staging.yaml down.
- Use the main Docker Compose project's monitoring profile for operational dashboards. The metrics port is internal. Configure trusted network isolation, TLS, alert delivery and a shared limiter for a real ingress.
- Keep local secrets outside source control. A synced desktop folder can still copy ignored files. Store deployment values separately. The session table stores digests, so terminate affected sessions by subject when revoking a principal. Review logs without copying customer text, tokens or credentials into reports.

## Boundary

The review covers the application, its declared dependencies and selected runtime settings. It does not certify the laptop, the Docker daemon, the legacy demo, production ingress, independent tenant isolation at the database layer, or real third-party services. Treat discovered incidents through the deployment owner's response and rotation process.