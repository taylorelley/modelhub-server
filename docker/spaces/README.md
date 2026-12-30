# ModelHub Nginx Images Building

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
export IMAGE_TAG=1.2
docker buildx build --platform linux/amd64,linux/arm64 \
  -t ${MODELHUB_REGISTRY}/opencsghq/csg-nginx:${IMAGE_TAG} \
  -t ${MODELHUB_REGISTRY}/opencsghq/csg-nginx:latest \
  -f Dockerfile.nginx \
  --push .
```
*The above command will create `linux/amd64` and `linux/arm64` images with the tags `${IMAGE_TAG}` and `latest` at the same time.*

