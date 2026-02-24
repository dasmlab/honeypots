#!/bin/bash
set -euo pipefail
app=dasm-honeypot
docker build -t ${app}:local .
