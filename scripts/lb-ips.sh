#!/usr/bin/env bash
# Print the LoadBalancer IPs for the nkp-go-dashboard Service on both finance clusters.
# Run from the management cluster.
set -u

for c in finance-dev finance-prod; do
  echo "===== $c ====="
  nkp get kubeconfig -c "$c" -n finance-h28gg-qc5zw > /tmp/$c.conf 2>/dev/null
  NS=$([ "$c" = "finance-dev" ] && echo demo-app-dev || echo demo-app-gjght)
  IP=$(KUBECONFIG=/tmp/$c.conf kubectl get svc nkp-go-dashboard -n "$NS" -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
  echo "LoadBalancer IP: $IP"
done
