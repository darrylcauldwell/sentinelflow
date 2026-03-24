import { useMemo } from 'react';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  ResponsiveContainer,
  Tooltip,
} from 'recharts';
import { Activity, Clock, Hash } from 'lucide-react';
import type { Metrics, MetricsHistory } from '../hooks/useWebSocket';

interface MetricsPanelProps {
  metrics: Metrics;
  metricsHistory: MetricsHistory;
}

interface ChartDataPoint {
  index: number;
  value: number;
}

function MiniChart({
  data,
  color,
  label,
}: {
  data: number[];
  color: string;
  label: string;
}) {
  const chartData = useMemo(
    (): ChartDataPoint[] => data.map((value, index) => ({ index, value })),
    [data],
  );

  if (chartData.length < 2) {
    return (
      <div className="h-16 flex items-center justify-center text-slate-600 text-xs">
        Waiting for data...
      </div>
    );
  }

  return (
    <ResponsiveContainer width="100%" height={64}>
      <LineChart data={chartData} margin={{ top: 4, right: 4, bottom: 0, left: 4 }}>
        <defs>
          <linearGradient id={`gradient-${label}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor={color} stopOpacity={0.3} />
            <stop offset="100%" stopColor={color} stopOpacity={0} />
          </linearGradient>
        </defs>
        <XAxis dataKey="index" hide />
        <YAxis hide domain={['dataMin', 'dataMax']} />
        <Tooltip
          contentStyle={{
            backgroundColor: 'rgba(15, 23, 42, 0.95)',
            border: '1px solid rgba(71, 85, 105, 0.5)',
            borderRadius: '8px',
            fontSize: '11px',
            color: '#94a3b8',
            padding: '4px 8px',
          }}
          formatter={(value: number) => [value.toFixed(1), label]}
          labelFormatter={() => ''}
        />
        <Line
          type="monotone"
          dataKey="value"
          stroke={color}
          strokeWidth={2}
          dot={false}
          activeDot={{ r: 3, fill: color, strokeWidth: 0 }}
          isAnimationActive={false}
        />
      </LineChart>
    </ResponsiveContainer>
  );
}

export default function MetricsPanel({ metrics, metricsHistory }: MetricsPanelProps) {
  return (
    <div className="card" role="region" aria-label="Live metrics">
      <h2 className="card-header">Live Metrics</h2>

      <div className="mb-4">
        <div className="flex items-center justify-between mb-1">
          <div className="flex items-center gap-1.5">
            <Activity size={12} className="text-cyan-400" aria-hidden="true" />
            <span className="text-xs text-slate-400">Throughput</span>
          </div>
          <span className="text-sm font-mono font-semibold text-cyan-400">
            {metrics.throughput.toFixed(0)}
            <span className="text-[10px] text-slate-500 ml-1">evt/s</span>
          </span>
        </div>
        <MiniChart
          data={metricsHistory.throughput}
          color="#06b6d4"
          label="Throughput"
        />
      </div>

      <div className="mb-4">
        <div className="flex items-center justify-between mb-1">
          <div className="flex items-center gap-1.5">
            <Clock size={12} className="text-amber-400" aria-hidden="true" />
            <span className="text-xs text-slate-400">Avg Latency</span>
          </div>
          <span className="text-sm font-mono font-semibold text-amber-400">
            {metrics.avg_latency_ms.toFixed(0)}
            <span className="text-[10px] text-slate-500 ml-1">ms</span>
          </span>
        </div>
        <MiniChart
          data={metricsHistory.latency}
          color="#f59e0b"
          label="Latency (ms)"
        />
      </div>

      <div className="border-t border-slate-700/50 pt-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-1.5">
            <Hash size={12} className="text-emerald-400" aria-hidden="true" />
            <span className="text-xs text-slate-400">Total Processed</span>
          </div>
          <span className="text-sm font-mono font-bold text-emerald-400">
            {metrics.total_events.toLocaleString()}
          </span>
        </div>

        <div className="mt-3 grid grid-cols-3 gap-2">
          <div className="text-center">
            <div className="text-xs font-mono text-emerald-400">
              {metrics.events_by_sentiment.positive}
            </div>
            <div className="text-[10px] text-slate-500">Positive</div>
          </div>
          <div className="text-center">
            <div className="text-xs font-mono text-amber-400">
              {metrics.events_by_sentiment.neutral}
            </div>
            <div className="text-[10px] text-slate-500">Neutral</div>
          </div>
          <div className="text-center">
            <div className="text-xs font-mono text-red-400">
              {metrics.events_by_sentiment.negative}
            </div>
            <div className="text-[10px] text-slate-500">Negative</div>
          </div>
        </div>
      </div>
    </div>
  );
}
