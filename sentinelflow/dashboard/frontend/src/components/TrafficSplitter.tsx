import { useCallback, useEffect, useRef } from 'react';
import { GitBranch, ArrowLeftRight } from 'lucide-react';
import type { TrafficSplit } from '../hooks/useWebSocket';

interface TrafficSplitterProps {
  trafficSplit: TrafficSplit;
  send: (command: string, payload: Record<string, unknown>) => void;
}

const PRESETS = [
  { label: '100% v1', v1: 100 },
  { label: '90/10 Canary', v1: 90 },
  { label: '50/50 Split', v1: 50 },
  { label: '100% v2', v1: 0 },
] as const;

export default function TrafficSplitter({ trafficSplit, send }: TrafficSplitterProps) {
  const v1Pct = trafficSplit.v1_percent;
  const v2Pct = trafficSplit.v2_percent;
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  const handleSliderChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const v1 = parseInt(e.target.value, 10);
      if (debounceRef.current) clearTimeout(debounceRef.current);
      debounceRef.current = setTimeout(() => {
        send('set_traffic', { v1_percent: v1, v2_percent: 100 - v1 });
      }, 150);
    },
    [send],
  );

  const handlePreset = useCallback(
    (v1: number) => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
      send('set_traffic', { v1_percent: v1, v2_percent: 100 - v1 });
    },
    [send],
  );

  return (
    <div className="card" role="region" aria-label="Traffic split control">
      <div className="flex items-center gap-2 mb-3">
        <GitBranch size={14} className="text-cyan-400" aria-hidden="true" />
        <h2 className="card-header mb-0">Traffic Split</h2>
      </div>

      <div className="relative h-8 rounded-lg overflow-hidden bg-slate-700/30 mb-3" role="img" aria-label={`Traffic split: v1 ${v1Pct}%, v2 ${v2Pct}%`}>
        <div
          className="absolute inset-y-0 left-0 bg-linear-to-r from-cyan-500/80 to-cyan-400/60 transition-all duration-500 ease-out"
          style={{ width: `${v1Pct}%` }}
        >
          {v1Pct > 15 && (
            <span className="absolute inset-0 flex items-center justify-center text-xs font-semibold text-white/90">
              v1: {v1Pct}%
            </span>
          )}
        </div>
        <div
          className="absolute inset-y-0 right-0 bg-linear-to-r from-emerald-500/60 to-emerald-400/80 transition-all duration-500 ease-out"
          style={{ width: `${v2Pct}%` }}
        >
          {v2Pct > 15 && (
            <span className="absolute inset-0 flex items-center justify-center text-xs font-semibold text-white/90">
              v2: {v2Pct}%
            </span>
          )}
        </div>
      </div>

      <div className="mb-3">
        <label htmlFor="traffic-slider" className="sr-only">Traffic split v1 percentage</label>
        <input
          id="traffic-slider"
          type="range"
          min="0"
          max="100"
          value={v1Pct}
          onChange={handleSliderChange}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={v1Pct}
          aria-label={`v1 traffic: ${v1Pct}%`}
          className="w-full h-1.5 bg-slate-700 rounded-lg appearance-none cursor-pointer
            [&::-webkit-slider-thumb]:appearance-none
            [&::-webkit-slider-thumb]:w-4
            [&::-webkit-slider-thumb]:h-4
            [&::-webkit-slider-thumb]:rounded-full
            [&::-webkit-slider-thumb]:bg-cyan-400
            [&::-webkit-slider-thumb]:shadow-[0_0_8px_rgba(6,182,212,0.5)]
            [&::-webkit-slider-thumb]:cursor-pointer
            [&::-webkit-slider-thumb]:transition-all
            [&::-webkit-slider-thumb]:hover:scale-125
          "
        />
      </div>

      <div className="grid grid-cols-2 gap-1.5 mb-3">
        {PRESETS.map((p) => (
          <button
            key={p.label}
            onClick={() => handlePreset(p.v1)}
            className={`btn-preset text-center ${v1Pct === p.v1 ? 'btn-preset-active' : ''}`}
            aria-pressed={v1Pct === p.v1}
          >
            {p.label}
          </button>
        ))}
      </div>

      {v1Pct > 0 && v2Pct > 0 && (
        <div className="border-t border-slate-700/50 pt-3">
          <div className="flex items-center gap-1.5 mb-2">
            <ArrowLeftRight size={12} className="text-slate-400" aria-hidden="true" />
            <span className="text-[10px] uppercase tracking-wider text-slate-400 font-semibold">
              Version Comparison
            </span>
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="text-[10px] text-slate-500 font-medium">Metric</div>
            <div className="text-[10px] text-cyan-400 font-medium">v1</div>
            <div className="text-[10px] text-emerald-400 font-medium">v2</div>

            <div className="text-[10px] text-slate-400">Latency</div>
            <div className="text-xs font-mono text-cyan-300">
              {trafficSplit.v1_latency_ms?.toFixed(0) ?? '--'}ms
            </div>
            <div className="text-xs font-mono text-emerald-300">
              {trafficSplit.v2_latency_ms?.toFixed(0) ?? '--'}ms
            </div>

            <div className="text-[10px] text-slate-400">Throughput</div>
            <div className="text-xs font-mono text-cyan-300">
              {trafficSplit.v1_throughput?.toFixed(0) ?? '--'}/s
            </div>
            <div className="text-xs font-mono text-emerald-300">
              {trafficSplit.v2_throughput?.toFixed(0) ?? '--'}/s
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
