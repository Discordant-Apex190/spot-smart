minikube delete
minikube start --driver=docker --memory=6144

helm repo add nats https://nats-io.github.io/k8s/helm/charts/
helm install nats nats/nats -n nats --create-namespace --set config.jetstream.enabled=true
helm install nack nats/nack -n nats --set jetstream.nats.url=nats://nats.nats.svc.cluster.local:4222

minikube image load spot-smart:dev
kubectl apply -k kustomize/overlays/dev
kubectl get pods -A