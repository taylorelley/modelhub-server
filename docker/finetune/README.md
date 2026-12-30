# ModelHub Finetune Images Building

## Base Images

- https://docs.nvidia.com/deeplearning/frameworks/support-matrix/index.html
- https://catalog.ngc.nvidia.com/orgs/nvidia/containers/pytorch/tags

## Login Container Registry

```bash
MODELHUB_REGISTRY="ghcr.io/taylorelley"
MODELHUB_REGISTRY_USERNAME=""
MODELHUB_REGISTRY_PASSWORD=""
echo "$MODELHUB_REGISTRY_PASSWORD" | docker login $MODELHUB_REGISTRY -u $MODELHUB_REGISTRY_USERNAME --password-stdin
```

## Build Images for llama-factory

```bash
#ghcr.io/taylorelley/opencsghq/llama-factory:0.9.5-main-f6355ab
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=0.9.5-main-f6355ab
docker buildx build --platform linux/amd64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/llama-factory:${IMAGE_TAG} \
  -f Dockerfile.llamafactory \
  --push .
# the latest tag is applied manually after a release is confirmed, not by regular builds
```

## Build arm64 for npu Images

```bash
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=0.9.5-npu
docker buildx build --platform linux/arm64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/llama-factory:${IMAGE_TAG} \
  -f Dockerfile.llamafactory-npu \
  --push .
# do not tag the npu build as latest: latest is a multi-arch index (amd64+arm64), and
# overwriting it with an arm64-only image breaks pulls on x86 nodes
```

## Build amd64 for npu 310P Images

```bash
#ghcr.io/taylorelley/opencsghq/llama-factory:0.9.5-npu-310p
# base image: ascendai/cann:9.0.1-310p-ubuntu22.04-py3.11-devel (Ascend 310P only,
# the 910b base in Dockerfile.llamafactory-npu does not run on 310P hardware)
# local/npu-smi and local/driver must come from an amd64 310P node (driver 26.1.1)
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=0.9.5-npu-310p
docker buildx build --platform linux/amd64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/llama-factory:${IMAGE_TAG} \
  -f Dockerfile.llamafactory-npu-310p \
  --push .
# do not tag the npu build as latest: latest is a multi-arch index (amd64+arm64), and
# overwriting it with a single-arch image breaks pulls on other nodes
```

## Build Images for swift

```bash
#ghcr.io/taylorelley/opencsghq/ms-swift:v4.6.0-cu129
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=v4.6.0-cu129
docker buildx build --platform linux/amd64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/ms-swift:${IMAGE_TAG} \
  -f Dockerfile.ms-swift \
  --push .
# the latest tag is applied manually after a release is confirmed, not by regular builds
```

## Build Images for amd llama-factory

```bash
#ghcr.io/taylorelley/opencsghq/llama-factory-amd:0.9.5-main-f6355ab
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=0.9.5-main-f6355ab
docker buildx build --platform linux/amd64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/llama-factory-amd:${IMAGE_TAG} \
  -f Dockerfile.llamafactory-amd \
  --push .
# the latest tag is applied manually after a release is confirmed, not by regular builds
```

_Note: the finetune images above are built for `linux/amd64` only (their CUDA / ROCm base images have no arm64 variant). The npu image is `linux/arm64` and the npu 310P image is `linux/amd64`._

## Finetune image name, version and cuda version

| Image Name    | Version             | CUDA Version | Fix |
| ------------- | ------------------- | ------------ | --- |
| llama-factory | 0.9.5-main-f6355ab  | 12.6         | -   |
| ms-swift      | v4.6.0              | 12.9         | -   |

## Run Finetune Image Locally

```bash
docker run -d \
  --gpus device=7 \
  -e HF_TOKEN=xxx \
  -e REPO_ID="<namespace>/<model>" \
  -e HF_ENDPOINT=https://hub.example.com/hf \
  -p 30148:8000 \
  ${MODELHUB_REGISTRY}/opencsghq/llama-factory:${IMAGE_TAG}

docker run -d \
  --gpus device=5 \
  -e HF_TOKEN=xxx \
  -e REPO_ID="<namespace>/<model>" \
  -e HF_ENDPOINT=https://hub.example.com/hf \
  -p 30147:8000 \
  ${MODELHUB_REGISTRY}/opencsghq/ms-swift:${IMAGE_TAG}
```

_Note: HF_ENDPOINT should be use the real csghub address._
