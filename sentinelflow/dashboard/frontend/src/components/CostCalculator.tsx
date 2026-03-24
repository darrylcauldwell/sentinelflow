import { useEffect, useState, useRef, useMemo } from 'react';
import { DollarSign, TrendingDown } from 'lucide-react';
import type { PodInfo } from '../hooks/useWebSocket';

interface CostCalculatorProps {
  podCounts: Record<string, PodInfo>;
}

const COST_PER_POD_PER_HOUR = 0.05;
const TOTAL_SERVICES = 6;
const ALWAYS_ON_PODS_PER_SERVICE = 2;

function AnimatedCost({ value, prefix = '$' }: { value: number; prefix?: string }) {
  const [displayed, setDisplayed] = useState(value);
  const rafRef = useRef<number>(0);
  const prevRef = useRef(value);
  const startTimeRef = useRef(0);

  useEffect(() => {
    const from = prevRef.current;
    if (Math.abs(from - value) < 0.001) return;

    const duration = 600;
    startTimeRef.current = performance.now();

    function tick(now: number) {
      const elapsed = now - startTimeRef.current;
      const progress = Math.min(elapsed / duration, 1);
      const eased = 1 - Math.pow(1 - progress, 3);
      setDisplayed(from + (value - from) * eased);

      if (progress < 1) {
        rafRef.current = requestAnimationFrame(tick);
      } else {
        prevRef.current = value;
      }
    }

    rafRef.current = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(rafRef.current);
  }, [value]);

  return (
    <span>
      {prefix}{displayed.toFixed(2)}
    </span>
  );
}

export default function CostCalculator({ podCounts }: CostCalculatorProps) {
  const [elapsedHours, setElapsedHours] = useState(0);

  useEffect(() => {
    const interval = setInterval(() => {
      setElapsedHours(prev => prev + 1 / 3600);
    }, 1000);
    return () => clearInterval(interval);
  }, []);

  const currentPods = useMemo(
    () => Object.values(podCounts).reduce((sum, p) => sum + p.ready, 0),
    [podCounts],
  );

  const alwaysOnPods = TOTAL_SERVICES * ALWAYS_ON_PODS_PER_SERVICE;

  const alwaysOnCost = alwaysOnPods * COST_PER_POD_PER_HOUR * Math.max(elapsedHours, 1 / 3600);
  const knativeCost = currentPods * COST_PER_POD_PER_HOUR * Math.max(elapsedHours, 1 / 3600);

  const alwaysOnHourly = alwaysOnPods * COST_PER_POD_PER_HOUR;
  const knativeHourly = currentPods * COST_PER_POD_PER_HOUR;

  const savingsPercent = alwaysOnHourly > 0
    ? Math.round(((alwaysOnHourly - knativeHourly) / alwaysOnHourly) * 100)
    : 0;

  const barMaxWidth = Math.max(alwaysOnHourly, knativeHourly, 0.01);

  return (
    <div className="card" role="region" aria-label="Cost comparison">
      <div className="flex items-center gap-2 mb-3">
        <DollarSign size={14} className="text-emerald-400" aria-hidden="true" />
        <h2 className="card-header mb-0">Cost Comparison</h2>
      </div>

      <div className="text-center mb-4">
        <div className={`
          inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full
          ${savingsPercent > 0
            ? 'bg-emerald-500/10 border border-emerald-500/20'
            : 'bg-slate-700/30 border border-slate-700/50'
          }
        `}>
          <TrendingDown size={14} className={savingsPercent > 0 ? 'text-emerald-400' : 'text-slate-500'} aria-hidden="true" />
          <span className={`text-lg font-bold font-mono ${savingsPercent > 0 ? 'text-emerald-400' : 'text-slate-500'}`}>
            {savingsPercent}%
          </span>
          <span className="text-xs text-slate-400">savings</span>
        </div>
      </div>

      <div className="space-y-3">
        <div>
          <div className="flex items-center justify-between mb-1.5">
            <span className="text-xs text-slate-400">Traditional (Always-On)</span>
            <span className="text-xs font-mono text-red-400">
              <AnimatedCost value={alwaysOnCost} />/hr-frac
            </span>
          </div>
          <div className="h-6 bg-slate-700/30 rounded-md overflow-hidden relative">
            <div
              className="h-full bg-linear-to-r from-red-500/60 to-red-400/40 rounded-md transition-all duration-500 flex items-center px-2"
              style={{ width: `${(alwaysOnHourly / barMaxWidth) * 100}%`, minWidth: '30%' }}
            >
              <span className="text-[10px] font-mono text-white/80 whitespace-nowrap">
                {alwaysOnPods} pods @ ${COST_PER_POD_PER_HOUR}/hr
              </span>
            </div>
          </div>
        </div>

        <div>
          <div className="flex items-center justify-between mb-1.5">
            <span className="text-xs text-slate-400">Knative (Scale-to-Zero)</span>
            <span className="text-xs font-mono text-emerald-400">
              <AnimatedCost value={knativeCost} />/hr-frac
            </span>
          </div>
          <div className="h-6 bg-slate-700/30 rounded-md overflow-hidden relative">
            <div
              className="h-full bg-linear-to-r from-emerald-500/60 to-emerald-400/40 rounded-md transition-all duration-500 flex items-center px-2"
              style={{
                width: knativeHourly > 0 ? `${(knativeHourly / barMaxWidth) * 100}%` : '0%',
                minWidth: knativeHourly > 0 ? '20%' : '0%',
              }}
            >
              {currentPods > 0 && (
                <span className="text-[10px] font-mono text-white/80 whitespace-nowrap">
                  {currentPods} pods @ ${COST_PER_POD_PER_HOUR}/hr
                </span>
              )}
            </div>
            {currentPods === 0 && (
              <span className="absolute inset-0 flex items-center justify-center text-[10px] text-emerald-400/60">
                $0.00 -- scaled to zero
              </span>
            )}
          </div>
        </div>
      </div>

      <div className="mt-3 pt-3 border-t border-slate-700/50 grid grid-cols-2 gap-3 text-center">
        <div>
          <div className="text-xs font-mono text-red-400">${alwaysOnHourly.toFixed(2)}/hr</div>
          <div className="text-[10px] text-slate-500">Always-On</div>
        </div>
        <div>
          <div className="text-xs font-mono text-emerald-400">${knativeHourly.toFixed(2)}/hr</div>
          <div className="text-[10px] text-slate-500">Knative</div>
        </div>
      </div>
    </div>
  );
}
