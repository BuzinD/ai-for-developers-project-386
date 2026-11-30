#!/usr/bin/env bash
set -euo pipefail

mode=${1:-}
if [[ "$mode" != check && "$mode" != write ]]; then
  printf 'Usage: %s check|write\n' "$0" >&2
  exit 2
fi

project_dir=$PWD
generated_dir=$(mktemp -d)
trap 'rm -rf -- "$generated_dir"' EXIT

mkdir -p "$generated_dir/frontend" "$generated_dir/backend/internal/api"
cp package.json openapitools.json go.mod go.sum "$generated_dir/"
cp frontend/package.json "$generated_dir/frontend/"
cp -R contract "$generated_dir/"
rm -f -- "$generated_dir/contract/openapi.yaml"
ln -s "$project_dir/node_modules" "$generated_dir/node_modules"

cd "$generated_dir"
npm run generate:client
go tool oapi-codegen -config contract/oapi-codegen.yaml contract/openapi.yaml

go_api=backend/internal/api/api.gen.go
sdk=frontend/src/api/generated

if [[ "$mode" == check ]]; then
  if ! diff -u "$project_dir/contract/openapi.yaml" contract/openapi.yaml ||
    ! diff -u "$project_dir/$go_api" "$go_api" ||
    ! diff -ru --exclude=.openapi-generator "$project_dir/$sdk" "$sdk"; then
    printf '\nRun mise run generate and commit the updated artifacts.\n' >&2
    exit 1
  fi
else
  cp contract/openapi.yaml "$project_dir/contract/"
  mkdir -p "$project_dir/$(dirname "$go_api")" "$project_dir/$(dirname "$sdk")"
  cp "$go_api" "$project_dir/$go_api"
  rm -rf -- "${project_dir:?}/${sdk:?}"
  cp -R "$sdk" "$project_dir/$sdk"
fi
