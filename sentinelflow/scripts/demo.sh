#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="sentinelflow"
GENERATOR_URL=$(kubectl get ksvc event-generator -n "$NAMESPACE" -o jsonpath='{.status.url}' 2>/dev/null || echo "http://localhost:8080")
DASHBOARD_URL=$(kubectl get ksvc dashboard-frontend -n "$NAMESPACE" -o jsonpath='{.status.url}' 2>/dev/null || echo "http://localhost:3000")

pause() {
  echo
  read -rp "  Press ENTER to continue..." _
  echo
}

echo "========================================="
echo "  SentinelFlow -- 4-Act Demo"
echo "========================================="
echo
echo "Dashboard: $DASHBOARD_URL"
echo "Open the dashboard in your browser before continuing."
pause

# --- ACT 1: EFFICIENCY (Scale-to-Zero) ---
echo "========================================="
echo "  ACT 1: EFFICIENCY -- Scale to Zero"
echo "========================================="
echo
echo "  All processing services are currently at ZERO pods."
echo "  No compute, no cost."
echo
echo "  Watch the Pod Monitor panel -- we will send a single event"
echo "  and watch pods spin up from nothing."
echo
pause

echo "  Sending a single event..."
curl -s -X POST "$GENERATOR_URL/rate" -H 'Content-Type: application/json' -d '{"rate": 1}' || true
sleep 3
curl -s -X POST "$GENERATOR_URL/rate" -H 'Content-Type: application/json' -d '{"rate": 0}' || true
echo "  Event sent. Watch pods activate then scale back to zero."
echo
echo "  Current pods:"
kubectl get pods -n "$NAMESPACE" --no-headers 2>/dev/null | grep -v "Completed" || echo "  (no running pods -- perfect scale-to-zero)"
pause

# --- ACT 2: INTELLIGENCE (Eventing) ---
echo "========================================="
echo "  ACT 2: INTELLIGENCE -- Event-Driven Fan-Out"
echo "========================================="
echo
echo "  Each customer interaction flows through the Knative Broker"
echo "  and fans out to THREE services simultaneously:"
echo "    -> Sentiment Analyzer (how does the customer feel?)"
echo "    -> Priority Classifier (how urgent is this?)"
echo "    -> Alert Service (does this need immediate attention?)"
echo
echo "  Starting 50 events/sec..."
curl -s -X POST "$GENERATOR_URL/rate" -H 'Content-Type: application/json' -d '{"rate": 50}' || true
echo
echo "  Watch the EventFlow animation and MetricsPanel."
echo "  Events fan out, get processed, results stream back."
pause

# --- ACT 3: SAFETY (Traffic Splitting) ---
echo "========================================="
echo "  ACT 3: SAFETY -- Canary Deployments"
echo "========================================="
echo
echo "  We have deployed v2 of the Sentiment Analyzer with"
echo "  improved accuracy and lower latency."
echo
echo "  Use the Traffic Splitter panel in the dashboard to:"
echo "    1. Start with 90/10 canary split"
echo "    2. Compare v1 vs v2 metrics side-by-side"
echo "    3. Gradually shift to 50/50"
echo "    4. If anything goes wrong -- one-click rollback to 100% v1"
echo
echo "  Try the preset buttons: '90/10 Canary' -> '50/50 Split'"
pause

# --- ACT 4: RESILIENCE (Autoscaling) ---
echo "========================================="
echo "  ACT 4: RESILIENCE -- Autoscaling Under Load"
echo "========================================="
echo
echo "  It is Black Friday. Traffic surges to 1000 events/sec."
echo "  Watch Knative automatically scale pods to handle the load."
echo
echo "  Ramping up to Black Friday traffic..."
curl -s -X POST "$GENERATOR_URL/rate" -H 'Content-Type: application/json' -d '{"rate": 1000}' || true
echo
echo "  Watch the Pod Monitor -- pods multiply automatically."
echo "  Watch MetricsPanel -- throughput climbs, latency stays flat."
echo "  Watch CostCalculator -- Knative cost follows actual usage."
pause

echo "  Scaling back to zero..."
curl -s -X POST "$GENERATOR_URL/rate" -H 'Content-Type: application/json' -d '{"rate": 0}' || true
echo
echo "  Traffic stopped. Pods will scale back to zero in ~30 seconds."
echo "  Cost returns to \$0."
pause

# --- FINALE ---
echo "========================================="
echo "  DEMO COMPLETE"
echo "========================================="
echo
echo "  What we demonstrated:"
echo "    - Scale-to-Zero    -- Pay nothing when idle"
echo "    - Event Fan-Out    -- One event, multiple processors"
echo "    - Traffic Splitting -- Safe canary deployments"
echo "    - Autoscaling      -- Handle any load, then scale back"
echo
echo "  All powered by Knative on VMware VKS."
echo
echo "  To tear down: ./scripts/teardown.sh"
