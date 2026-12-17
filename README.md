



### Basic flow

Square → order.created → into stream → spot filled → write to db

read from db → consumer/website?



# Bootstrap

1. Server: Hetzner Cloud, Ubuntu 24.04, Cloud Firewall with no inbound rules (attached by label).
2. Tailscale: `curl -fsSL https://tailscale.com/install.sh | sh && tailscale up --ssh`
3. ufw: `ufw default deny incoming && ufw allow in on tailscale0 && ufw enable`
4. Install Helm and the Cilium CLI.
5. `sudo ./install.sh`
6. Bootstrap Flux (see clusters/prod).

Notes:
- Pods need ufw ALLOW IN from 10.42.0.0/16 and 10.43.0.0/16, or CoreDNS can't reach the API server.
- Add `export KUBECONFIG=/etc/rancher/k3s/k3s.yaml` to ~/.bashrc.