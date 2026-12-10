#!/usr/bin/env bash
# Show pods for the nkp-go-dashboard app on both finance clusters.
# Run from the management cluster (kubie context or KUBECONFIG set).
set -u

for c in finance-dev finance-prod; do
  echo "===== $c ====="
  nkp get kubeconfig -c "$c" -n finance-h28gg-qc5zw > /tmp/$c.conf 2>/dev/null
  NS=$([ "$c" = "finance-dev" ] && echo demo-app-dev || echo demo-app-gjght)
  KUBECONFIG=/tmp/$c.conf kubectl get pods -n "$NS" -o wide
done
