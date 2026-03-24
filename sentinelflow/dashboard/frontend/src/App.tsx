import React, { useState, useCallback, useMemo } from 'react';
import { Shield, Wifi, WifiOff, FileText, LayoutDashboard } from 'lucide-react';
import { useWebSocket } from './hooks/useWebSocket';
import EventFlow from './components/EventFlow';
import PodMonitor from './components/PodMonitor';
import TrafficSplitter from './components/TrafficSplitter';
import EventRateControl from './components/EventRateControl';
import CostCalculator from './components/CostCalculator';
import MetricsPanel from './components/MetricsPanel';
import AlertFeed from './components/AlertFeed';
import ActNarrator from './components/ActNarrator';
import SbomView from './components/SbomView';

interface ErrorBoundaryState {
  hasError: boolean;
  error: Error | null;
}

class ErrorBoundary extends React.Component<
  { children: React.ReactNode },
  ErrorBoundaryState
> {
  constructor(props: { children: React.ReactNode }) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    console.error('Dashboard error:', error, errorInfo);
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-screen bg-slate-950 flex items-center justify-center">
          <div className="text-center p-8">
            <h2 className="text-xl font-bold text-red-400 mb-2">Dashboard Error</h2>
            <p className="text-slate-400 mb-4">{this.state.error?.message}</p>
            <button
              onClick={() => this.setState({ hasError: false, error: null })}
              className="px-4 py-2 bg-indigo-600 text-white rounded hover:bg-indigo-500"
            >
              Retry
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}

type View = 'dashboard' | 'sbom';

export default function App() {
  const {
    connected,
    podCounts,
    events,
    alerts,
    metrics,
    metricsHistory,
    trafficSplit,
    currentRate,
    send,
  } = useWebSocket();

  const [currentView, setCurrentView] = useState<View>('dashboard');

  const handleViewChange = useCallback((view: View) => {
    setCurrentView(view);
  }, []);

  const activePods = useMemo(
    () => Object.values(podCounts).reduce((s, p) => s + p.ready, 0),
    [podCounts],
  );

  return (
    <ErrorBoundary>
    <div className="min-h-screen bg-slate-900 bg-grid">
      <header className="sticky top-0 z-50 bg-slate-900/80 backdrop-blur-xl border-b border-slate-800/80">
        <div className="max-w-[1600px] mx-auto px-4 py-3 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="flex items-center gap-2">
              <Shield size={22} className="text-emerald-400" aria-hidden="true" />
              <h1 className="text-lg font-bold tracking-tight">
                <span className="text-gradient">SentinelFlow</span>
              </h1>
            </div>
            <div className="hidden sm:block h-4 w-px bg-slate-700" aria-hidden="true" />
            <span className="hidden sm:block text-xs text-slate-500 font-medium">
              Knative Event Processing Platform
            </span>
          </div>

          <div className="flex items-center gap-4">
            {/* Navigation tabs */}
            <nav className="flex items-center gap-1 bg-slate-800/60 rounded-lg p-0.5 border border-slate-700/40" aria-label="Main navigation">
              <button
                onClick={() => handleViewChange('dashboard')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-all duration-200 ${
                  currentView === 'dashboard'
                    ? 'bg-slate-700/80 text-emerald-400 shadow-sm'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700/40'
                }`}
                aria-current={currentView === 'dashboard' ? 'page' : undefined}
              >
                <LayoutDashboard size={12} aria-hidden="true" />
                <span className="hidden sm:inline">Dashboard</span>
              </button>
              <button
                onClick={() => handleViewChange('sbom')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-all duration-200 ${
                  currentView === 'sbom'
                    ? 'bg-slate-700/80 text-purple-400 shadow-sm'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700/40'
                }`}
                aria-current={currentView === 'sbom' ? 'page' : undefined}
              >
                <FileText size={12} aria-hidden="true" />
                <span className="hidden sm:inline">SBOM</span>
              </button>
            </nav>

            <div className="hidden md:flex items-center gap-2 text-xs text-slate-500">
              <span className="font-mono">{metrics.total_events.toLocaleString()}</span>
              <span>events</span>
            </div>
            <div
              className={`
                flex items-center gap-2 px-3 py-1.5 rounded-full text-xs font-medium
                transition-all duration-300
                ${connected
                  ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20'
                  : 'bg-red-500/10 text-red-400 border border-red-500/20'
                }
              `}
              role="status"
              aria-label={connected ? 'WebSocket connected' : 'WebSocket disconnected, reconnecting'}
            >
              {connected ? (
                <>
                  <Wifi size={12} aria-hidden="true" />
                  <span>Connected</span>
                  <span className="status-dot bg-emerald-400" aria-hidden="true" />
                </>
              ) : (
                <>
                  <WifiOff size={12} aria-hidden="true" />
                  <span>Reconnecting...</span>
                  <span className="w-2 h-2 rounded-full bg-red-400 animate-pulse" aria-hidden="true" />
                </>
              )}
            </div>
          </div>
        </div>
      </header>

      <main className="max-w-[1600px] mx-auto px-4 py-4">
        {currentView === 'dashboard' ? (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
            <div className="lg:col-span-3 space-y-4">
              <ActNarrator
                currentRate={currentRate}
                trafficSplit={trafficSplit}
              />
              <EventRateControl
                currentRate={currentRate}
                send={send}
              />
              <TrafficSplitter
                trafficSplit={trafficSplit}
                send={send}
              />
              <CostCalculator podCounts={podCounts} />
            </div>

            <div className="lg:col-span-6">
              <div className="space-y-4">
                <EventFlow
                  podCounts={podCounts}
                  events={events}
                />
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                  <MetricCard
                    label="Active Pods"
                    value={activePods.toString()}
                    color="emerald"
                  />
                  <MetricCard
                    label="Throughput"
                    value={`${metrics.throughput.toFixed(0)}/s`}
                    color="cyan"
                  />
                  <MetricCard
                    label="Latency"
                    value={`${metrics.avg_latency_ms.toFixed(0)}ms`}
                    color="amber"
                  />
                  <MetricCard
                    label="Alerts"
                    value={alerts.length.toString()}
                    color={alerts.length > 0 ? 'red' : 'slate'}
                  />
                </div>
              </div>
            </div>

            <div className="lg:col-span-3 space-y-4">
              <PodMonitor podCounts={podCounts} />
              <MetricsPanel
                metrics={metrics}
                metricsHistory={metricsHistory}
              />
              <AlertFeed alerts={alerts} />
            </div>
          </div>
        ) : (
          <SbomView />
        )}
      </main>

      <footer className="max-w-[1600px] mx-auto px-4 py-3 mt-4 border-t border-slate-800/50">
        <div className="flex items-center justify-between text-[10px] text-slate-600">
          <span>SentinelFlow v0.1.0</span>
          <span>Powered by Knative Serving + Eventing</span>
        </div>
      </footer>
    </div>
    </ErrorBoundary>
  );
}

function MetricCard({
  label,
  value,
  color,
}: {
  label: string;
  value: string;
  color: string;
}) {
  const colorMap: Record<string, { text: string; bg: string; border: string }> = {
    emerald: { text: 'text-emerald-400', bg: 'bg-emerald-500/10', border: 'border-emerald-500/20' },
    cyan: { text: 'text-cyan-400', bg: 'bg-cyan-500/10', border: 'border-cyan-500/20' },
    amber: { text: 'text-amber-400', bg: 'bg-amber-500/10', border: 'border-amber-500/20' },
    red: { text: 'text-red-400', bg: 'bg-red-500/10', border: 'border-red-500/20' },
    slate: { text: 'text-slate-400', bg: 'bg-slate-500/5', border: 'border-slate-700/30' },
  };

  const styles = colorMap[color] || colorMap.slate;

  return (
    <div className={`rounded-lg p-3 border ${styles.bg} ${styles.border}`}>
      <div className={`text-lg font-bold font-mono ${styles.text}`}>{value}</div>
      <div className="text-[10px] text-slate-500 font-medium mt-0.5">{label}</div>
    </div>
  );
}
