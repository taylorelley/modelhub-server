#!/usr/bin/env bash

if [ -z "$1" ] || [ -z "$2" ] || [ -z "$3" ]; then
    echo "Usage: $0 <MODELHUB_REGISTRY_USERNAME> <MODELHUB_REGISTRY_PASSWORD> <IMAGE>"
    echo -e "IMAGE example: \n  vllm-local:2.9\n  vllm-cpu:2.5\n  tgi:2.3"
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
export IMAGE=$3
export PLATFORMS="linux/amd64,linux/arm64"
BUILD_TARGET_ARGS=()
case "${IMAGE%:*}" in
  vllm-local)
    DOCKERFILE="Dockerfile.vllm"
    ;;
  vllm-cpu)
    DOCKERFILE="Dockerfile.vllm-cpu"
    ;;
  tgi)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.tgi"
    ;;
  tgi-rocm)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.tgi-rocm"
    ;;
  audiofly)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.audiofly"
    ;;
  audiofly-rocm)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.audiofly-rocm"
    ;;
  longcat-video)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.longcat-video"
    ;;
  longcat-video-rocm)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.longcat-video-rocm"
    ;;
  paddleocr)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.paddleocr"
    BUILD_TARGET_ARGS=(--target paddleocr)
    ;;
  paddleocr-vl)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.paddleocr"
    BUILD_TARGET_ARGS=(--target paddleocr-vl)
    ;;
  paddleocr-cpu)
    DOCKERFILE="Dockerfile.paddleocr-cpu"
    ;;
  laya)
    PLATFORMS="linux/amd64"
    DOCKERFILE="Dockerfile.laya"
    ;;
  laya-cpu)
    DOCKERFILE="Dockerfile.laya-cpu"
    ;;
esac

docker buildx build --platform ${PLATFORMS} \
    -t ${DOCKER_IMAGE_PREFIX}/${IMAGE} \
    -t ${DOCKER_IMAGE_PREFIX}/${IMAGE%:*}:latest \
    "${BUILD_TARGET_ARGS[@]}" \
    -f ${DOCKERFILE} \
    --push .

echo "Done! New image pushed with tag: $NEW_TAG"
