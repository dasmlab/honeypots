#!/bin/bash
set -euo pipefail
app=dasm-honeypot
docker rm -f ${app}-local-instance || true
docker run -d -p 8080:8080 --env LOG_LEVEL=info --restart always --name ${app}-local-instance ${app}:local
