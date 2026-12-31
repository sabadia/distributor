#!/usr/bin/env bash
# Rebuild the API client from ../api/openapi.json.
set -euo pipefail
cd "$(dirname "$0")/.."
rm -rf lib/api/generated
dart run swagger_parser
dart run build_runner build
dart format lib/api/generated
