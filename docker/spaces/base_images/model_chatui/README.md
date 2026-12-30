# CSGHUB ChatUI Base Images Building

## Login Container Registry
```bash
MODELHUB_REGISTRY="ghcr.io/taylorelley"
MODELHUB_REGISTRY_USERNAME=""
MODELHUB_REGISTRY_PASSWORD=""
echo "$MODELHUB_REGISTRY_PASSWORD" | docker login $MODELHUB_REGISTRY -u $MODELHUB_REGISTRY_USERNAME --password-stdin
```

## Build Multi-Platform Images
```bash
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
export IMAGE_TAG=1.0
docker buildx build --platform linux/amd64,linux/arm64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/vllm-cpu-chatui-base:${IMAGE_TAG} \
  -t ${MODELHUB_REGISTRY}/opencsghq/vllm-cpu-chatui-base:latest \
  -f Dockerfile.vllm-cpu.base \
  --push .
```
*The above command will create `linux/amd64` and `linux/arm64` images with the tags `${IMAGE_TAG}` and `latest` at the same time.*

