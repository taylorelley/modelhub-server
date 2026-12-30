#!/usr/bin/env bash

if [ -z "$1" ] || [ -z "$2" ] || [ -z "$3" ]; then
    echo "Usage: $0 <MODELHUB_REGISTRY_USERNAME> <MODELHUB_REGISTRY_PASSWORD> <IMAGE_TAG>"
    echo "Tag example: 1.22-cuda12.1-devel-ubuntu22.04-py310-torch2.1.2"
    exit 1
fi

OS=$(uname -s)
echo "Enable docker buildx with QEMU for ${OS}"
if [ "$OS" = "Darwin" ]; then
    echo "QEMU enabled default..."
elif [ "$OS" = "Linux" ]; then
    echo "Install QEMU support..."
    docker run --privileged --rm tonistiigi/binfmt --install all
else
    echo "Unknown OS: $OS"
fi

export DOCKER_BUILDKIT=1
export BUILDX_NO_DEFAULT_ATTESTATIONS=1
DOCKER_CONTAINERS=$(docker buildx ls | grep docker-container)
if [[ ! -z "$DOCKER_CONTAINERS" ]]; then
    BUILDER=$(echo "$DOCKER_CONTAINERS" | awk 'NR==1{gsub(/\*$/, "", $1); print $1}')
    docker buildx use ${BUILDER}
else
    docker buildx create --name container-builder --driver docker-container --use --bootstrap
fi

MODELHUB_REGISTRY_USERNAME=$1
MODELHUB_REGISTRY_PASSWORD=$2
MODELHUB_REGISTRY=${MODELHUB_REGISTRY:-"ghcr.io/taylorelley"}
MODELHUB_REGISTRY_NAMESPACE=${MODELHUB_REGISTRY_NAMESPACE:-"public"}
DOCKER_IMAGE_PREFIX="$MODELHUB_REGISTRY/$MODELHUB_REGISTRY_NAMESPACE"

echo "Logging in to the registry..."
echo "$MODELHUB_REGISTRY_PASSWORD" | docker login "$MODELHUB_REGISTRY" -u "$MODELHUB_REGISTRY_USERNAME" --password-stdin

echo "Building images..."
export IMAGE_TAG=$3
docker buildx build --platform linux/amd64,linux/arm64 \
    -t ${DOCKER_IMAGE_PREFIX}/llama-factory:${IMAGE_TAG} \
    -t ${DOCKER_IMAGE_PREFIX}/llama-factory:latest \
    -f Dockerfile.llamafactory \
    --push .

echo "Done! New image pushed with tag: $NEW_TAG"
