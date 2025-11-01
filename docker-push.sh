#!/bin/bash

# Script to build and push Docker image to Docker Hub
# Usage: ./docker-push.sh [tag]
# If no tag is provided, 'latest' will be used

set -e

IMAGE_NAME="etiennedi/slowcharger"
TAG="${1:-latest}"
FULL_IMAGE="${IMAGE_NAME}:${TAG}"

echo "Building Docker image: ${FULL_IMAGE}"
docker build -t "${FULL_IMAGE}" .

echo "Tagging as latest..."
docker tag "${FULL_IMAGE}" "${IMAGE_NAME}:latest"

echo "Pushing ${FULL_IMAGE} to Docker Hub..."
docker push "${FULL_IMAGE}"

if [ "$TAG" != "latest" ]; then
    echo "Pushing ${IMAGE_NAME}:latest to Docker Hub..."
    docker push "${IMAGE_NAME}:latest"
fi

echo "Successfully pushed ${FULL_IMAGE}"
echo ""
echo "To run the container:"
echo "  docker run -v \$(pwd)/config.yaml:/root/config.yaml ${FULL_IMAGE}"
