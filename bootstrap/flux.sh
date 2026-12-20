#!/usr/bin/env bash
set -euo pipefail

GITHUB_OWNER=Discordant-Apex190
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

kubectl create namespace spotsiq --dry-run=client -o yaml | kubectl apply -f -
read -rp  "Infisical client ID: " INFISICAL_CLIENT_ID
read -rsp "Infisical client secret: " INFISICAL_CLIENT_SECRET; echo
kubectl -n spotsiq create secret generic universal-auth-credentials \
  --from-literal=clientId="$INFISICAL_CLIENT_ID" \
  --from-literal=clientSecret="$INFISICAL_CLIENT_SECRET" \
  --dry-run=client -o yaml | kubectl apply -f -
unset INFISICAL_CLIENT_ID INFISICAL_CLIENT_SECRET

flux bootstrap github \
  --owner="$GITHUB_OWNER" \
  --repository="$GITHUB_REPO" \
  --branch=main \
  --path="$FLUX_PATH" \
  --personal

unset GITHUB_TOKEN
flux get kustomizations