# Westernisation report: ModelHub Server

- **Upstream:** https://github.com/OpenCSGs/csghub-server at `fcf29ca` (2026-12-21)
- **Converted:** 2026-12-30, together with the [portal](https://github.com/taylorelley/modelhub)
- **Settings:** see [config.yml](config.yml). English only, services in China removed, USD, UTC, everything renamed to ModelHub.

## Read this before upgrading an existing install

New installs need none of this. Back up the database first.

1. **Rename settings.** Every `STARHUB_*`, `OPENCSG_*` and `CSGHUB_*` setting the server reads is now `MODELHUB_*`. The binary is `modelhub-server` in `/modelhub-bin`.
2. **Set your own secrets.** The server no longer has working default secrets. If you relied on the old default credential master key, set `MODELHUB_CREDENTIAL_MASTER_KEY_BASE64` to that old value first, or stored credentials cannot be read. Then plan to replace it, because it is public.
3. **Keep old names where data already uses them.** Set these to your current values, because the defaults changed: database name, storage buckets, Casdoor organization and application, and the runner namespace. Set `MODELHUB_DATABASE_SEARCH_CONFIGURATION=opencsgchinese`.
4. **Money.** The default currency is USD. Stored amounts are **not** converted and old rows still say CNY. New rows would say USD at the same number. Do not use an existing CNY database without converting the amounts or setting prices again.
5. **Time zone.** The default is UTC. To keep the old one, set `MODELHUB_SERVER_TIMEZONE=Asia/Shanghai`. Daily jobs and monthly totals follow this setting.
6. **LLM prompts.** The code now uses the `en` column of `prompt_prefixes`. On older databases that column holds placeholder text for some rows, including `tool_poison` and the summaries. Copy the English text from the `*prompt*` files in `builder/store/database/migrations`.
7. **Organization types.** Run the SQL in the [portal report](https://github.com/taylorelley/modelhub/blob/main/.westernise/REPORT.md).
8. **Users must sign in again**, because the token issuer and the session cookie changed.
9. **Dashboards and alerts.** Metrics named `csghub_*` are now `modelhub_*`.

Seed tags, roles and prices in an existing database stay in Chinese until you edit them.

## Result

| Scan | Category | Before | After: open | After: excepted |
|---|---|---:|---:|---:|
| Language and services | cn-host | 22 | 0 | 4 |
| Language and services | fallback | 23 | 0 | 2 |
| Language and services | han | 7351 | 0 | 993 |
| Language and services | han-escaped | 4 | 0 | 0 |
| Language and services | integrity | 3 | 0 | 0 |
| Language and services | punctuation | 1462 | 0 | 87 |
| Language and services | regional | 1430 | 0 | 161 |
| Language and services | service | 7080 | 0 | 6075 |
| Language and services | source | 322 | 0 | 5 |
| Security | ci-permissions | 1 | 0 | 0 |
| Security | ci-secrets | 1 | 0 | 0 |
| Security | container-privilege | 67 | 0 | 65 |
| Security | credential | 11 | 0 | 0 |
| Security | default-secret | 50 | 0 | 5 |
| Security | private-key | 2 | 0 | 1 |
| Security | raw-ip | 1 | 0 | 1 |
| Security | remote-control | 6 | 0 | 6 |
| Security | remote-exec | 4 | 0 | 0 |
| Security | tls-off | 4 | 0 | 0 |
| Security | unpinned-action | 16 | 0 | 13 |
| Security | unpinned-image | 103 | 0 | 75 |
| Security | weak-crypto | 1 | 0 | 0 |

Both scans pass. 11 Parquet files used as test data are the only binary files left; there were 13 before. Most `service` exceptions are names of AI models such as Qwen and DeepSeek. Most `han` exceptions are test input that checks Chinese text is handled correctly.

## Supply chain changes

- Go, Python, Debian and Docker downloads come from the primary registries. Chinese mirrors, private registries and Aliyun storage are gone.
- There is one compose file, `docker-compose.yml`. `scripts/setup-compose.sh` creates random secrets for it.
- `.github/workflows/docker-image.yml` builds the server image and pushes it to GitHub's registry.
- The evaluation and fine-tuning images build on Python and PyTorch images from Docker Hub instead of Alibaba's.
- Space base images are no longer downloaded from OpenCSG's registry. Build them yourself.
- Evaluation images can no longer reach modelscope.cn. A dataset missing from your server causes an error instead of a download.
- `river` (a job queue) is still replaced by a fork that upstream depends on, `monkey92t/river`. Review it, or move to the original.

## Services replaced or removed

| Removed | Effect |
|---|---|
| Telemetry to OpenCSG | None |
| Model sync from OpenCSG's hub | Import models with mirrors instead |
| Aliyun moderation | **Images, audio and video are not moderated.** Text is checked against word lists only |
| SMS (all providers), Aliyun Direct Mail | Phone codes are unavailable. E-mail uses SMTP |
| Feishu messages, WeChat and Paraview login | Use Casdoor with another login provider |
| Alipay and WeChat Pay settings and channel names | The payment service itself is private upstream code and was never in this repository, so **no payment provider works out of the box** |
| Amap and GeoIP location lookup | No location lookup |
| DashScope real-time speech, CTyun video | Other providers remain |
| DeepSeek issue bots | None |

These remain because you must configure them before they are used: the MiniMax and Seedance (BytePlus) video adapters, the API that lets ModelScope clients use this server, and PostHog, which is off.

## Security

This was a check for common problems, not an audit.

**Fixed**
- Default passwords, API keys, tokens and the bundled login private key were removed.
- TLS certificates are checked. Remote install scripts are no longer piped into a shell.
- Dependencies with known vulnerabilities were updated, including an authorization bypass in OpenFGA.

**Not fixed**
- Argo Workflows 3.7.15 has 4 advisories with no fixed version: GO-2026-5148, GO-2026-5235, GO-2026-5527 and GO-2026-5751.
- 65 images run as root, including the server image. Changing this needs testing on a cluster.
- 75 image references and 13 GitHub Actions use version tags, not digests or commit hashes.

## Kept on purpose

Each exception and its reason is in [allow.txt](allow.txt) and [security-allow.txt](security-allow.txt). These old names stay, because stored data or other software depends on them:

- Database columns and values such as `csg_path`, `csghub_model_id`, `starhub_synced`, `csghub://` and the sources `csghub` and `opencsg`.
- Kubernetes labels, `X-CSGHub-*` and `X-OPENCSG-*` headers, NATS consumer names, the OpenFGA store name and the salts used for encryption.
- `csghub-sdk` and `pycsghub`, and images published by `opencsghq` on Docker Hub, including the PostgreSQL image in the compose file.
- The licence and copyright lines, and support for searching and counting Chinese text.

## Dependencies of Chinese origin still used

| Package | Source | Purpose |
|---|---|---|
| gin-gonic/gin | Go proxy | Web framework |
| casdoor-go-sdk, Casdoor image | Go proxy, Docker Hub | Login |
| bytedance/sonic, cloudwego | Go proxy | JSON, used by gin |
| Yiling-J/theine-go, huandu/xstrings | Go proxy | Cache and text helpers |
| modelscope, evalscope, ms-swift, opencompass | PyPI | Evaluation and fine-tuning images |
| paddlepaddle-gpu | Paddle's own site, the only source of current GPU builds | One optional image |
| Ascend (`ascendai/cann`) and MetaX images | Docker Hub, MetaX registry | Only for those accelerators |
| opencsghq images | Docker Hub | PostgreSQL with search extensions, one guard model image |

## Checks

- 129 packages pass their tests. One test fails, `TestInviterGiftIsAtomicAndIdempotent`. It fails in upstream too, at the end of December.
- `go vet` and `golangci-lint` report nothing. `make swag` works; its output is not committed.
- All 523 database migrations ran on PostgreSQL 16, and the result contains no Chinese text.
- The API, user and accounting services ran with PostgreSQL, Redis, NATS and Temporal, and the portal worked against them.
- `docker compose config` accepts the compose file with generated secrets.

## Not verified, or needs a person

- **Revoke exposed credentials.** 11 possible credentials and 2 private keys were found upstream. They remain in the git history. One of the keys is only test data.
- **No Docker image was built and the compose stack was not started**, because no Docker daemon was available. Test the PyTorch-based evaluation and fine-tuning images first: their base images changed.
- **Evaluation datasets:** the block on modelscope.cn was not tested in a real evaluation.
- **LLM prompts** were translated but not compared on a real model.
- **`ee` and `saas` builds** fail in upstream too, because their private code is not public. Only the community edition was checked.
- Git over SSH, LFS and deployments to Kubernetes were not tested.
- Translations were done by an AI and a sample was reviewed. No person has reviewed them.
- Network traffic during install was not recorded. `gitleaks` and `osv-scanner` were not run.
