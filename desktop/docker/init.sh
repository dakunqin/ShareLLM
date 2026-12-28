#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ -e .env ]; then echo ".env exists; keeping existing credentials"; exit 1; fi
umask 077
token=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
[ "${#token}" -eq 64 ]
set -C
{
  printf 'SHARELLM_NODE_TOKEN=%s\n' "$token"
  if [ -n "${1:-}" ]; then
    printf 'DOMAIN=%s\nCOMPOSE_FILE=compose.yaml:compose.https.yaml\n' "$1"
  fi
} > .env
echo "Created .env"
