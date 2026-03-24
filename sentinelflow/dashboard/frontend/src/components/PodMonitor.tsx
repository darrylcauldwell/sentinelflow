import { useEffect, useRef, useState, memo } from 'react';
import { Server } from 'lucide-react';
import type { PodInfo } from '../hooks/useWebSocket';

interface PodMonitorProps {
  podCounts: Record<string, PodInfo>;
}

function AnimatedNumber({ value }: { value: number }) {
  const [displayed, setDisplayed] = useState(value);
  const prevRef = useRef(value);
  const animRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    if (prevRef.current === value) return;

    const start = prevRef.current;
    const diff = value - start;
    const steps = Math.max(1, Math.abs(diff));
    const stepDuration = Math.max(16, 300 / steps);
    let current = start;

    if (animRef.current) clearInterval(animRef.current);

    animRef.current = setInterval(() => {
      current += diff > 0 ? 1 : -1;
      setDisplayed(current);
      if ((diff > 0 && current >= value) || (diff < 0 && current <= value) || current === value) {
        setDisplayed(value);
        if (animRef.current) clearInterval(animRef.current);
      }
    }, stepDuration);

    prevRef.current = value;

    return () => {
      if (animRef.current) clearInterval(animRef.current);
    };
  }, [value]);

  return <span>{displayed}</span>;
}

const PodCard = memo(function PodCard({ pod }: { pod: PodInfo }) {
  const isActive = pod.ready > 0;
  const maxDots = Math.max(pod.total, 5);

  return (
    <div
      className={`
        rounded-lg p-3 transition-all duration-500 border
        ${isActive
          ? 'bg-slate-800/80 border-emerald-500/30 shadow-glow-emerald'
          : 'bg-slate-800/30 border-slate-700/30'
        }
      `}
      role="status"
      aria-label={`${pod.name}: ${isActive ? `${pod.ready} of ${pod.total} pods running` : 'scaled to zero'}`}
    >
      <div className="flex items-center justify-between mb-2">
        <div className="flex items-center gap-2">
          <Server
            size={14}
            className={isActive ? 'text-emerald-400' : 'text-slate-600'}
            aria-hidden="true"
          />
          <span className={`text-xs font-medium ${isActive ? 'text-slate-200' : 'text-slate-500'}`}>
            {pod.name}
          </span>
        </div>
        <div
          className={`
            status-dot
            ${isActive ? 'bg-emerald-400' : 'bg-slate-600'}
          `}
          style={{ animationPlayState: isActive ? 'running' : 'paused' }}
          aria-hidden="true"
        />
      </div>

      <div className="flex items-end justify-between">
        <div>
          <span className={`text-xl font-bold font-mono ${isActive ? 'text-emerald-400' : 'text-slate-600'}`}>
            <AnimatedNumber value={pod.ready} />
          </span>
          <span className="text-slate-500 text-xs ml-1">
            / {pod.total} pods
          </span>
        </div>

        <div className="flex gap-1" aria-hidden="true">
          {Array.from({ length: maxDots }).map((_, i) => (
            <div
              key={`dot-${i}`}
              className={`
                w-2 h-2 rounded-full transition-all duration-500
                ${i < pod.ready
                  ? 'bg-emerald-400 shadow-[0_0_4px_rgba(16,185,129,0.6)]'
                  : i < pod.total
                    ? 'bg-amber-400/40'
                    : 'bg-slate-700/50'
                }
              `}
            />
          ))}
        </div>
      </div>

      <div className="mt-2">
        <span
          className={`
            inline-flex items-center gap-1 text-[10px] font-medium px-1.5 py-0.5 rounded-full
            ${isActive
              ? 'bg-emerald-500/10 text-emerald-400'
              : 'bg-slate-700/50 text-slate-500'
            }
          `}
        >
          {isActive ? 'Running' : 'Scaled to Zero'}
        </span>
      </div>
    </div>
  );
});

export default function PodMonitor({ podCounts }: PodMonitorProps) {
  const totalRunning = Object.values(podCounts).reduce((sum, p) => sum + p.ready, 0);

  return (
    <div className="card" role="region" aria-label="Pod monitor">
      <div className="flex items-center justify-between mb-3">
        <h2 className="card-header mb-0">Pod Monitor</h2>
        <span className="text-xs font-mono text-slate-500">
          {totalRunning} running
        </span>
      </div>
      <div className="space-y-2">
        {Object.values(podCounts).map((pod) => (
          <PodCard key={pod.name} pod={pod} />
        ))}
      </div>
    </div>
  );
}
