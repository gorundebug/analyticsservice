#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVICE_NAME="$(basename "$(dirname "$SCRIPT_DIR")")"
OUT_DIR="$SCRIPT_DIR/dist"

cd "$SCRIPT_DIR"

# The tag identifies the dashboard sources. An existing image is reused: even a
# fully cached build asks the registry about the base image every time.
IMAGE_TAG="$(find Dockerfile dashboards -type f | LC_ALL=C sort | while IFS= read -r file; do
    printf '%s\n' "$file"
    cat "$file"
done | { sha256sum 2>/dev/null || shasum -a 256; } | cut -c1-16)"
IMAGE="servicelib-dashboards-${SERVICE_NAME}:${IMAGE_TAG}"

if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "==> Building Docker image for ${SERVICE_NAME}..."
    set --
    if [[ -n "${DEPENDENCY_PROXY_DOCKER_ARGS:-}" ]]; then
        read -r -a dependency_docker_args <<< "${DEPENDENCY_PROXY_DOCKER_ARGS}"
        set -- "${dependency_docker_args[@]}"
    fi
    docker build \
        "$@" \
        --build-arg SERVICE_NAME="${SERVICE_NAME}" \
        --build-arg DEPENDENCY_DOCKER_REGISTRY="${DEPENDENCY_DOCKER_REGISTRY:-docker.io}" \
        --build-arg DEPENDENCY_GITHUB_RAW_URL="${DEPENDENCY_GITHUB_RAW_URL:-https://github.com}" \
        --build-arg DEPENDENCY_APT_DEBIAN_URL="${DEPENDENCY_APT_DEBIAN_URL:-}" \
        --build-arg DEPENDENCY_APT_DEBIAN_SECURITY_URL="${DEPENDENCY_APT_DEBIAN_SECURITY_URL:-}" \
        -t "$IMAGE" .
fi

mkdir -p "$OUT_DIR"

echo "==> Generating dashboards -> $OUT_DIR"
docker run --rm -v "$OUT_DIR:/output" "$IMAGE"
