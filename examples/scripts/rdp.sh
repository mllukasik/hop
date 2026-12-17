#!/usr/bin/env bash
# examples/scripts/rdp.sh
set -euo pipefail

# no /p: on purpose: FreeRDP prompts for the password,
# so it never shows up in `ps`
exec xfreerdp3 \
  /v:"$HOP_HOST" \
  /u:"$HOP_USER" \
  /d:"$HOP_DOMAIN" \
  /dynamic-resolution \
  +clipboard \
  /drive:home,"$HOME" \
  /cert:tofu
