import { useState, useEffect, useRef, useCallback } from 'react';

export interface PodInfo {
  name: string;
  ready: number;
  total: number;
  status: 'running' | 'scaling' | 'zero';
}

export interface EventResult {
  id: string;
  type: string;
  sentiment: 'positive' | 'negative' | 'neutral';
  priority: 'critical' | 'high' | 'medium' | 'low';
  customer_id: string;
  message: string;
  latency_ms: number;
  timestamp: string;
  version?: string;
}

export interface Alert {
  id: string;
  priority: 'critical' | 'high' | 'medium' | 'low';
  customer_id: string;
  message: string;
  timestamp: string;
}

export interface Metrics {
  throughput: number;
  avg_latency_ms: number;
  total_events: number;
  events_by_sentiment: {
    positive: number;
    negative: number;
    neutral: number;
  };
}

export interface TrafficSplit {
  v1_percent: number;
  v2_percent: number;
  v1_latency_ms?: number;
  v2_latency_ms?: number;
  v1_throughput?: number;
  v2_throughput?: number;
}

export interface MetricsHistory {
  throughput: number[];
  latency: number[];
}

export interface WebSocketState {
  connected: boolean;
  podCounts: Record<string, PodInfo>;
  events: EventResult[];
  alerts: Alert[];
  metrics: Metrics;
  metricsHistory: MetricsHistory;
  trafficSplit: TrafficSplit;
  currentRate: number;
  send: (command: string, payload: Record<string, unknown>) => void;
}

const MAX_EVENTS = 100;
const MAX_ALERTS = 50;
const MAX_HISTORY = 60;
const RECONNECT_BASE_DELAY = 1000;
const RECONNECT_MAX_DELAY = 10000;

const defaultPodCounts: Record<string, PodInfo> = {
  'event-generator': { name: 'Event Generator', ready: 0, total: 0, status: 'zero' },
  'sentiment-analyzer': { name: 'Sentiment Analyzer', ready: 0, total: 0, status: 'zero' },
  'priority-classifier': { name: 'Priority Classifier', ready: 0, total: 0, status: 'zero' },
  'alert-service': { name: 'Alert Service', ready: 0, total: 0, status: 'zero' },
  'dashboard-backend': { name: 'Dashboard Backend', ready: 0, total: 0, status: 'zero' },
};

const defaultMetrics: Metrics = {
  throughput: 0,
  avg_latency_ms: 0,
  total_events: 0,
  events_by_sentiment: { positive: 0, negative: 0, neutral: 0 },
};

export function useWebSocket(): WebSocketState {
  const [connected, setConnected] = useState(false);
  const [podCounts, setPodCounts] = useState<Record<string, PodInfo>>(defaultPodCounts);
  const [events, setEvents] = useState<EventResult[]>([]);
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [metrics, setMetrics] = useState<Metrics>(defaultMetrics);
  const [metricsHistory, setMetricsHistory] = useState<MetricsHistory>({
    throughput: [],
    latency: [],
  });
  const [trafficSplit, setTrafficSplit] = useState<TrafficSplit>({
    v1_percent: 100,
    v2_percent: 0,
  });
  const [currentRate, setCurrentRate] = useState(0);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectAttemptRef = useRef(0);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const send = useCallback((command: string, payload: Record<string, unknown>) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: command, ...payload }));
    }
  }, []);

  useEffect(() => {
    let disposed = false;

    function connect() {
      if (disposed) return;

      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const wsUrl = `${protocol}//${window.location.host}/ws`;
      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.onopen = () => {
        if (disposed) { ws.close(); return; }
        setConnected(true);
        reconnectAttemptRef.current = 0;
      };

      ws.onclose = () => {
        if (disposed) return;
        setConnected(false);
        wsRef.current = null;

        const delay = Math.min(
          RECONNECT_BASE_DELAY * Math.pow(2, reconnectAttemptRef.current),
          RECONNECT_MAX_DELAY,
        ) + Math.random() * 1000;
        reconnectAttemptRef.current += 1;
        reconnectTimerRef.current = setTimeout(connect, delay);
      };

      ws.onerror = () => {
        ws.close();
      };

      ws.onmessage = (event: MessageEvent) => {
        try {
          const data = JSON.parse(event.data as string) as Record<string, unknown>;
          handleMessage(data);
        } catch {
          // Ignore malformed messages
        }
      };
    }

    function handleMessage(data: Record<string, unknown>) {
      const msgType = data.type as string;

      switch (msgType) {
        case 'pod_update': {
          const services = (data.services ?? data.pods) as Record<string, { ready: number; total: number }>;
          if (!services) break;
          setPodCounts((prev) => {
            const next = { ...prev };
            for (const [key, info] of Object.entries(services)) {
              const existing = prev[key];
              next[key] = {
                name: existing?.name ?? key,
                ready: info.ready,
                total: info.total,
                status: info.ready > 0 ? 'running' : 'zero',
              };
            }
            return next;
          });
          break;
        }

        case 'event_result': {
          if (typeof data === 'object' && data !== null && 'service' in data) {
            const evt = data as unknown as EventResult;
            setEvents((prev) => [evt, ...prev].slice(0, MAX_EVENTS));
          }
          break;
        }

        case 'alert': {
          if (typeof data === 'object' && data !== null && 'message' in data && 'priority' in data) {
            const alert = data as unknown as Alert;
            setAlerts((prev) => [alert, ...prev].slice(0, MAX_ALERTS));
          }
          break;
        }

        case 'metrics': {
          if (typeof data === 'object' && data !== null && 'throughput' in data) {
            const m: Metrics = {
              throughput: (data.throughput as number) ?? 0,
              avg_latency_ms: (data.avg_latency_ms as number) ?? 0,
              total_events: (data.total_events as number) ?? 0,
              events_by_sentiment: (data.events_by_sentiment as Metrics['events_by_sentiment']) ?? { positive: 0, negative: 0, neutral: 0 },
            };
            setMetrics(m);
            setMetricsHistory((prev) => ({
              throughput: [...prev.throughput, m.throughput].slice(-MAX_HISTORY),
              latency: [...prev.latency, m.avg_latency_ms].slice(-MAX_HISTORY),
            }));
          }
          break;
        }

        case 'traffic_update': {
          setTrafficSplit({
            v1_percent: (data.v1_percent as number) ?? 100,
            v2_percent: (data.v2_percent as number) ?? 0,
            v1_latency_ms: data.v1_latency_ms as number | undefined,
            v2_latency_ms: data.v2_latency_ms as number | undefined,
            v1_throughput: data.v1_throughput as number | undefined,
            v2_throughput: data.v2_throughput as number | undefined,
          });
          break;
        }

        case 'rate_update': {
          const rate = data.rate as number;
          if (rate !== undefined) {
            setCurrentRate(rate);
          }
          break;
        }
      }
    }

    connect();

    return () => {
      disposed = true;
      if (reconnectTimerRef.current) {
        clearTimeout(reconnectTimerRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, []);

  return {
    connected,
    podCounts,
    events,
    alerts,
    metrics,
    metricsHistory,
    trafficSplit,
    currentRate,
    send,
  };
}
