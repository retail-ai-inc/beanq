#!/bin/sh
set -eu

repository=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository"
workdir=$(mktemp -d "${TMPDIR:-/tmp}/beanq-integration.XXXXXX")
project="beanq-it-$(date +%s)-$$"
compose() {
    docker compose --env-file "$workdir/.env" -f "$repository/docker-compose.integration.yml" -p "$project" "$@"
}
cleanup() {
    status=$?
    trap - EXIT HUP INT TERM
    if [ -f "$workdir/.env" ]; then
        if [ "$status" -ne 0 ]; then
            compose logs --no-color --tail=100 || true
        fi
        compose down --volumes --remove-orphans || true
    fi
    rm -rf "$workdir"
    exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' HUP TERM

go run ./examples/setup -output "$workdir/.env"
set -a
. "$workdir/.env"
set +a
# The unit tests included in this run use their own UI configuration fixtures.
unset BEANQ_UI_ROOT_USERNAME BEANQ_UI_ROOT_PASSWORD BEANQ_UI_JWT_KEY BEANQ_UI_HOST
compose up -d --wait --wait-timeout "${COMPOSE_WAIT_TIMEOUT:-240}"
BEANQ_TEST_REDIS_ADDR=$(compose port redis 6379)
BEANQ_TEST_MONGO_ADDR=$(compose port mongo 27017)
BEANQ_TEST_MONGO_URI="mongodb://root:${BEANQ_MONGO_ROOT_PASSWORD}@${BEANQ_TEST_MONGO_ADDR}/?authSource=admin"
export BEANQ_TEST_REDIS_ADDR BEANQ_TEST_MONGO_URI

go test -race -tags=integration -count=1 -timeout=10m -coverprofile=coverage.txt "$@" ./...
