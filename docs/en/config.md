# Configuration

The server reads its settings from environment variables, or from a TOML file passed with `--config`. This page lists the settings you are most likely to need. [config.go](../../common/config/config.go) defines all of them with their defaults, and [config.toml.example](../../common/config/config.toml.example) shows the TOML form.

Passwords, tokens and signing keys have no working default. A service that needs one refuses to start and names the missing variable. `scripts/setup-compose.sh` generates them for the Docker Compose installation.

| Environment variable | Default | Description |
| --- | --- | --- |
| MODELHUB_SERVER_INSTANCE_ID | none | Unique ID that identifies an instance when several are deployed |
| MODELHUB_SERVER_ENABLE_SWAGGER | false | Whether to serve the Swagger documentation |
| MODELHUB_SERVER_API_TOKEN | none, required | API token, at least 128 characters long. Clients send it as a Bearer token |
| MODELHUB_SERVER_SERVER_PORT | 8080 | Port the API server listens on |
| MODELHUB_SERVER_SERVER_EXTERNAL_HOST | localhost | External host of the API server |
| MODELHUB_SERVER_SERVER_DOCS_HOST | `http://localhost:6636` | Host of the Swagger documentation |
| MODELHUB_DATABASE_DRIVER | pg | Database type |
| MODELHUB_DATABASE_DSN | none | Database connection string, e.g. `postgresql://modelhub:<password>@localhost:5432/modelhub_server?sslmode=disable` |
| MODELHUB_DATABASE_SEARCH_CONFIGURATION | modelhub | PostgreSQL text search configuration. A database created by upstream ModelHub needs `opencsgchinese` |
| MODELHUB_CREDENTIAL_MASTER_KEY_BASE64 | none, required | Base64 of 32 random bytes; encrypts stored credentials. Keep it safe: credentials cannot be read without it |
| MODELHUB_SERVER_TIMEZONE | UTC | Time zone of the application |
| MODELHUB_SERVER_GIT_COMMIT_SESSION_SIGNING_KEY | none | Key that signs batched commit sessions |
| MODELHUB_SERVER_GIT_COMMIT_SESSION_TTL | 86400 | Lifetime of a batched commit session in seconds. Until the session expires, retrying finalize returns the SHA of the first successful publication, even if the target has moved |
| MODELHUB_SERVER_FRONTEND_URL | none | Public URL of the portal |
| MODELHUB_SERVER_S3_ACCESS_KEY_ID | none | Access key ID of the S3-compatible storage |
| MODELHUB_SERVER_S3_ACCESS_KEY_SECRET | none | Access key secret of the S3-compatible storage |
| MODELHUB_SERVER_S3_REGION | none | Storage region |
| MODELHUB_SERVER_S3_ENDPOINT | localhost:9000 | Storage address |
| MODELHUB_SERVER_S3_BUCKET | modelhub-lfs | Storage bucket |
| MODELHUB_SERVER_SENSITIVE_CHECK_ENABLE | false | Whether to check text against the word lists managed by administrators. No image, audio or video moderation provider is included |
| MODELHUB_SERVER_POSTHOG_ENABLED | false | Whether to send server-side analytics events to your own PostHog project. Off unless you turn it on |
