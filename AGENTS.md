# down bad agent

This repository owns the native Go agent and installer packaging. The Go API owns registration, claims and report ingestion. Coordinate protocol changes with the API before releasing clients. Preserve deployed paths, service IDs, environment names, token formats and on-disk settings. Never commit credentials, installer codes, private targets or personal samples.

Use a short-lived branch from master and a pull request. Keep master protected against direct pushes, deletion and force pushes. Update README.md, HANDOFF.md and CHANGELOG.md before each push. Record tests, release status and follow-up. Use synthetic local fixtures and keep actual monitoring off production during tests. Run go vet and race tests and cross-build supported systems. Publish immutable release assets and preserve old downloads. This repository has no Vercel or database deployment.
