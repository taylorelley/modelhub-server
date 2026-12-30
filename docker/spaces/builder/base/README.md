# Space base images

## About

The Dockerfiles that are generated for users' spaces build on these images. Which one is used depends on the type of space.

Push the images to the registry that your runner uses (`MODELHUB_SERVER_DOCKER_REG_BASE`), in the `opencsghq` namespace. The examples use `ghcr.io/taylorelley`.

Base images are named:

`ghcr.io/taylorelley/opencsghq/space-base:[python_version]-[cuda_version]`

For example:
- `ghcr.io/taylorelley/opencsghq/space-base:python3.10`
- `ghcr.io/taylorelley/opencsghq/space-base:python3.10-cuda11.8.0`

## Building

### MacOS/Linux

```shell
# Install QEMU (Linux Only/MacOS Support Default)
docker run --privileged --rm tonistiigi/binfmt --install all

# Create builder with driver docker-container
DOCKER_CONTAINERS=$(docker buildx ls | grep docker-container)
if [[ ! -z "$DOCKER_CONTAINERS" ]]; then
BUILDER=$(echo "$DOCKER_CONTAINERS" | awk 'NR==1{gsub(/\*$/, "", $1); print $1}')
docker buildx use ${BUILDER}
else
docker buildx create --name container-builder --driver docker-container --use --bootstrap
fi

# Build base images
## Python only
export DOCKER_BUILDKIT=1
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
docker buildx build \
  --provenance false \
  --platform linux/amd64,linux/arm64 \
  -f docker/spaces/builder/base/Dockerfile-python3.10-base \
  -t ghcr.io/taylorelley/opencsghq/space-base:python3.10-1.0.4 \
  --push .

## Python with cuda
export DOCKER_BUILDKIT=1
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
docker buildx build \
  --provenance false \
  --platform linux/amd64,linux/arm64 \
  -f docker/spaces/builder/base/Dockerfile-python3.10-cuda11.8.0-base \
  -t ghcr.io/taylorelley/opencsghq/space-base:python3.10-cuda11.8.0-1.0.4 \
  --push .

export DOCKER_BUILDKIT=1
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
docker buildx build \
  --provenance false \
  --platform linux/amd64,linux/arm64 \
  -f docker/spaces/builder/base/Dockerfile-python3.10-cuda12.1.0-base \
  -t ghcr.io/taylorelley/opencsghq/space-base:python3.10-cuda12.1.0-1.0.4 \
  --push .
```