#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

CILIUM_VERSION=1.20.5
GATEWAY_API_VERSION=v1.6.3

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
for crd in gatewayclasses gateways httproutes referencegrants grpcroutes; do
  kubectl apply --server-side -f "https://raw.githubusercontent.com/kubernetes-sigs/gateway-api/${GATEWAY_API_VERSION}/config/crd/standard/gateway.networking.k8s.io_${crd}.yaml"
done

# Cilium
helm repo add cilium https://helm.cilium.io
helm repo update
helm upgrade --install cilium cilium/cilium \
  --version "$CILIUM_VERSION" \
  --namespace kube-system \
  -f cilium-values.yaml \
  --set k8sServiceHost="${NODE_IP}"

cilium status --wait