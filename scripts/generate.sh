#!/usr/bin/env sh
set -eu
command -v protoc >/dev/null 2>&1 || { echo "protoc is required" >&2; exit 1; }
find api -name '*.proto' -print0 | xargs -0 protoc --proto_path=. --go_out=. --go_opt=paths=source_relative
