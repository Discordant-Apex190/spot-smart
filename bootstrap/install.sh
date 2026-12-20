#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

CILIUM_VERSION=1.20.5
GATEWAY_API_VERSION=v1.6.3

# Tools (installed only if missing)
if ! command -v helm >/dev/null; then
  curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
fi
if ! command -v cilium >/dev/null; then
  CILIUM_CLI_VERSION=$(curl -s https://raw.githubusercontent.com/cilium/cilium-cli/main/stable.txt)
  curl -L --fail --remote-name-all \
    "https://github.com/cilium/cilium-cli/releases/download/${CILIUM_CLI_VERSION}/cilium-linux-amd64.tar.gz"{,.sha256sum}
  sha256sum --check cilium-linux-amd64.tar.gz.sha256sum
  tar xzf cilium-linux-amd64.tar.gz -C /usr/local/bin
  rm cilium-linux-amd64.tar.gz{,.sha256sum}
fi

NODE_IP=$(ip -4 route get 1.1.1.1 | awk '{print $7; exit}')
TS_IP=$(tailscale ip -4)
echo "Node IP: ${NODE_IP}  Tailscale IP: ${TS_IP}  Hostname: $(hostname)"

# Let pods reach the API server and each other through ufw
ufw allow from 10.42.0.0/16 to any
ufw allow from 10.43.0.0/16 to any
ufw route allow from 10.42.0.0/16 to 10.42.0.0/16
ufw route allow from 10.42.0.0/16 to 10.43.0.0/16
ufw reload

# k3s
mkdir -p /etc/rancher/k3s
sed -e "s/TAILSCALE_IP/${TS_IP}/" \
    -e "s/NODE_HOSTNAME/$(hostname)/" \
    k3s-config.yaml > /etc/rancher/k3s/config.yaml
curl -sfL https://get.k3s.io | sh -
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml

# Wait for the API server to answer
until kubectl get --raw /readyz >/dev/null 2>&1; do sleep 2; done

# Gateway API CRDs (must exist before Cilium starts its Gateway controller)
for crd in gatewayclasses gateways httproutes referencegrants grpcroutes tlsroutes backendtlspolicies; do
  kubectl apply --server-side -f "https://raw.githubusercontent.com/kubernetes-sigs/gateway-api/${GATEWAY_API_VERSION}/config/crd/standard/gateway.networking.k8s.io_${crd}.yaml"
done

# Cilium
helm repo add cilium https://helm.cilium.io --force-update
helm repo update
helm upgrade --install cilium cilium/cilium \
  --version "$CILIUM_VERSION" \
  --namespace kube-system \
  -f cilium-values.yaml \
  --set k8sServiceHost="${NODE_IP}"

cilium status --wait