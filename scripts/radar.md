ssh -L 9280:localhost:9280 root@100.95.68.45

Then, inside that SSH session:

export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
kubectl radar --port 9280