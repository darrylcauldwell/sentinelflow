#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="sentinelflow"

echo "========================================="
echo "  SentinelFlow -- Teardown"
echo "========================================="
echo

read -rp "This will delete all SentinelFlow resources. Continue? [y/N] " confirm
if [[ "$confirm" != [yY] ]]; then
  echo "Aborted."
  exit 0
fi

echo "Deleting Knative services and traffic split..."
kubectl delete -f deploy/05-traffic-split.yaml --ignore-not-found 2>/dev/null || true

echo "Deleting triggers..."
kubectl delete -f deploy/04-triggers.yaml --ignore-not-found 2>/dev/null || true

echo "Deleting services..."
kubectl delete -f deploy/03-services.yaml --ignore-not-found 2>/dev/null || true

echo "Deleting broker..."
kubectl delete -f deploy/02-broker.yaml --ignore-not-found 2>/dev/null || true

echo "Deleting RBAC..."
kubectl delete -f deploy/01-rbac.yaml --ignore-not-found 2>/dev/null || true

echo "Waiting for pods to terminate..."
if kubectl get namespace "$NAMESPACE" &>/dev/null; then
  kubectl delete pods --all -n "$NAMESPACE" --grace-period=5 2>/dev/null || true
  # Wait for pods to actually terminate
  timeout 30 bash -c "while kubectl get pods -n $NAMESPACE --no-headers 2>/dev/null | grep -q .; do sleep 2; done" 2>/dev/null || true
fi

echo "Deleting namespace..."
kubectl delete -f deploy/00-namespace.yaml --ignore-not-found 2>/dev/null || true

echo
echo "SentinelFlow removed. Cluster is clean."
