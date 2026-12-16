#!/bin/bash
set -e

helm repo add nats https://nats-io.github.io/k8s/helm/charts/

helm upgrade --install nats nats/nats -f values.yaml

helm upgrade --install nack nats/nack \
  --set jetstream.nats.url=nats://nats.default.svc.cluster.local:4222