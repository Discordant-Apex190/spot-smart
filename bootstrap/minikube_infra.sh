set -euo pipefail

docker build -t spot-smart:dev .

minikube delete
minikube start --driver=docker --memory=6144

helm repo add nats https://nats-io.github.io/k8s/helm/charts/ --force-update
helm install nats nats/nats -n nats --create-namespace --set config.jetstream.enabled=true
helm install nack nats/nack -n nats --set jetstream.nats.url=nats://nats.nats.svc.cluster.local:4222

POSTGRES_PASSWORD="$(openssl rand -hex 24)"
kubectl create namespace spotsiq --dry-run=client -o yaml | kubectl apply -f -
kubectl create secret generic spot-postgres-credentials \
  --namespace spotsiq \
  --from-literal=POSTGRES_DB=spotsiq \
  --from-literal=POSTGRES_USER=spotsiq \
  --from-literal=POSTGRES_PASSWORD="${POSTGRES_PASSWORD}" \
  --from-literal=DATABASE_URL="postgres://spotsiq:${POSTGRES_PASSWORD}@spot-postgres:5432/spotsiq?sslmode=disable" \
  --dry-run=client -o yaml | kubectl apply -f -
unset POSTGRES_PASSWORD

minikube image load spot-smart:dev
kubectl apply -k kustomize/overlays/dev
kubectl get pods -A