# ModelHub Server

*[English](README.md) ∙ [日本語](README_ja.md)*

ModelHub Server is the backend of [ModelHub](https://github.com/taylorelley/modelhub), an open source platform for managing models, datasets and other LLM assets. It offers its functions through a REST API.

Forked from [OpenCSGs/csghub-server](https://github.com/OpenCSGs/csghub-server). This fork is English only, builds from primary registries and contacts no Chinese-hosted service. [.westernise/REPORT.md](.westernise/REPORT.md) lists every difference. OpenCSG does not maintain or endorse it.

## Key features

- Create and manage users and organizations
- Tag models and datasets automatically
- Search users, organizations, models and data
- Preview dataset files online, such as `.parquet` files
- Check text against word lists you manage
- Download single files, including LFS files
- Track activity on models and datasets, such as downloads and likes

## Quick start

> Requirements: 4 CPU cores, 8 GB of memory, Docker with Compose, `openssl`, `python3` and `ssh-keygen`.

```shell
git clone https://github.com/taylorelley/modelhub-server.git
cd modelhub-server
scripts/setup-compose.sh   # creates .env with new random passwords, keys and tokens
docker compose up -d
```

The portal is then at <http://localhost:8090> and the API at <http://localhost:8080>. The setup script prints how to sign in. Keep `.env` private and backed up: stored credentials cannot be decrypted without its master key.

The API token must be at least 128 characters long, and requests to the API must send it as a Bearer token. The setup script creates one for you.

## Run services locally

Services read environment variables, or a TOML file given with `--config`:

```
go run cmd/modelhub-server/main.go start server --config local.toml
go run cmd/modelhub-server/main.go deploy runner --config local.toml
```

Copy the [example config file](common/config/config.toml.example) and change it as needed. [The configuration page](docs/en/config.md) explains the main settings, and [config.go](common/config/config.go) defines them all. TOML names are the snake_case form of the struct fields.

## Architecture

```mermaid
flowchart TD
    user([User]) -->|HTTPS| portal[ModelHub portal]
    portal --> api[API server]
    user -->|SSH clone| git[Git server: Gitaly and GitLab Shell]
    subgraph server [ModelHub Server]
        api --> component[Components: business rules]
        component --> builder[Builders: infrastructure clients]
    end
    builder --> db[(PostgreSQL)]
    builder --> cache[(Redis)]
    builder --> git
    builder --> s3[(S3-compatible storage)]
    git -->|LFS| s3
    builder --> runner[Runner] --> k8s[Kubernetes cluster]
    builder --> duckdb[DuckDB dataset reader] --> s3
    builder --> memory[MemMachine, optional]
```

- Large files are kept in local storage or in any service that supports the S3 protocol.
- Models and applications are deployed to a Kubernetes cluster through the runner.
- Content moderation is optional. Text is checked against your own word lists. No image, audio or video provider is included.

## Security

Report a vulnerability privately through [GitHub security advisories](https://github.com/taylorelley/modelhub-server/security/advisories/new), not in a public issue.

## Contributing

See the [contribution guidelines](docs/en/contributing.md). Ask questions and report problems in the [issues](https://github.com/taylorelley/modelhub-server/issues).

## License

Apache License 2.0; see [LICENSE](LICENSE).

## Acknowledgments

ModelHub Server builds on CSGHub Server by OpenCSG and on open source projects such as Gin, DuckDB, MinIO and Gitaly. Thank you to everyone who contributes to them.
