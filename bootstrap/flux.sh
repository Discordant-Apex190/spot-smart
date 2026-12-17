#!/usr/bin/env bash
set -euo pipefail

GITHUB_OWNER=<your-github-username>
GITHUB_REPO=spot-smart
FLUX_PATH=clusters/prod

export KUBECONFIG=/etc/rancher/k3s/k3s.yaml

# Flux CLI (installed only if missing)
if ! command -v flux >/dev/null; then
  curl -s https://fluxcd.io/install.sh | bash
fi

flux check --pre

# GitHub token: read from the prompt, never stored in the repo or shell history
if [[ -z "${GITHUB_TOKEN:-}" ]]; then
  read -rsp "GitHub token: " GITHUB_TOKEN
  echo
fi
export GITHUB_TOKEN

flux bootstrap github \
  --owner="$GITHUB_OWNER" \
  --repository="$GITHUB_REPO" \
  --branch=main \
  --path="$FLUX_PATH" \
  --personal

unset GITHUB_TOKEN
flux get kustomizations