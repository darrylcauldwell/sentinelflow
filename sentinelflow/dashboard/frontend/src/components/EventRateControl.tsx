import { useCallback, useEffect, useRef, useState } from 'react';
import { Gauge, Zap } from 'lucide-react';

interface EventRateControlProps {
  currentRate: number;
  send: (command: string, payload: Record<string, unknown>) => void;
}

const PRESETS = [
  { label: 'Idle', rate: 0, description: 'Scale to zero' },
  { label: 'Normal', rate: 50, description: '50 evt/s' },
  { label: 'Peak', rate: 200, description: '200 evt/s' },
  { label: 'Black Friday', rate: 1000, description: '1000 evt/s' },
] as const;

function AnimatedCounter({ value }: { value: number }) {
  const [displayed, setDisplayed] = useState(value);
  const rafRef = useRef<number>(0);
  const startRef = useRef(displayed);
  const startTimeRef = useRef(0);

  useEffect(() => {
    if (startRef.current === value) return;

    const from = startRef.current;
    const duration = 400;
    startTimeRef.current = performance.now();

    function tick(now: number) {
      const elapsed = now - startTimeRef.current;
      const progress = Math.min(elapsed / duration, 1);
      const eased = 1 - Math.pow(1 - progress, 3);
      const current = Math.round(from + (value - from) * eased);
      setDisplayed(current);

      if (progress < 1) {
        rafRef.current = requestAnimationFrame(tick);
      } else {
        startRef.current = value;
      }
    }

    rafRef.current = requestAnimationFrame(tick);

    return () => cancelAnimationFrame(rafRef.current);
  }, [value]);

  return <span>{displayed.toLocaleString()}</span>;
}

export default function EventRateControl({ currentRate, send }: EventRateControlProps) {
  const [localRate, setLocalRate] = useState(currentRate);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    setLocalRate(currentRate);
  }, [currentRate]);

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  const handleSliderChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const rate = parseInt(e.target.value, 10);
      setLocalRate(rate);

      if (debounceRef.current) clearTimeout(debounceRef.current);
      debounceRef.current = setTimeout(() => {
        send('set_rate', { rate });
      }, 150);
    },
    [send],
  );

  const handlePreset = useCallback(
    (rate: number) => {
      setLocalRate(rate);
      if (debounceRef.current) clearTimeout(debounceRef.current);
      send('set_rate', { rate });
    },
    [send],
  );

  const intensity = Math.min(localRate / 1000, 1);

  return (
    <div className="card" role="region" aria-label="Event rate control">
      <div className="flex items-center gap-2 mb-3">
        <Gauge size={14} className="text-amber-400" aria-hidden="true" />
        <h2 className="card-header mb-0">Event Rate</h2>
      </div>

      <div className="text-center mb-4">
        <div className="relative inline-block">
          <div
            className={`
              metric-value transition-colors duration-300
              ${localRate === 0 ? 'text-slate-500' : localRate >= 500 ? 'text-red-400' : 'text-emerald-400'}
            `}
          >
            <AnimatedCounter value={localRate} />
          </div>
          <div className="metric-label mt-0.5">events / second</div>
          {localRate > 0 && (
            <Zap
              size={12}
              className="absolute -right-4 top-1 text-amber-400"
              style={{ opacity: intensity }}
              aria-hidden="true"
            />
          )}
        </div>
      </div>

      <div className="relative mb-4">
        <div
          className="absolute top-1/2 -translate-y-1/2 left-0 h-1.5 rounded-full transition-all duration-300"
          style={{
            width: `${(localRate / 1000) * 100}%`,
            background: 'linear-gradient(90deg, #10b981 0%, #f59e0b 50%, #ef4444 100%)',
            opacity: 0.8,
          }}
          aria-hidden="true"
        />
        <label htmlFor="rate-slider" className="sr-only">Event rate</label>
        <input
          id="rate-slider"
          type="range"
          min="0"
          max="1000"
          step="10"
          value={localRate}
          onChange={handleSliderChange}
          aria-valuemin={0}
          aria-valuemax={1000}
          aria-valuenow={localRate}
          aria-label={`Event rate: ${localRate} per second`}
          className="relative w-full h-1.5 bg-slate-700 rounded-lg appearance-none cursor-pointer z-10
            [&::-webkit-slider-thumb]:appearance-none
            [&::-webkit-slider-thumb]:w-4
            [&::-webkit-slider-thumb]:h-4
            [&::-webkit-slider-thumb]:rounded-full
            [&::-webkit-slider-thumb]:bg-white
            [&::-webkit-slider-thumb]:shadow-[0_0_10px_rgba(255,255,255,0.3)]
            [&::-webkit-slider-thumb]:cursor-pointer
            [&::-webkit-slider-thumb]:transition-transform
            [&::-webkit-slider-thumb]:hover:scale-125
            [&::-webkit-slider-thumb]:active:scale-110
          "
          style={{ background: 'transparent' }}
        />
      </div>

      <div className="flex justify-between text-[10px] text-slate-500 mb-3 px-0.5" aria-hidden="true">
        <span>0</span>
        <span>250</span>
        <span>500</span>
        <span>750</span>
        <span>1000</span>
      </div>

      <div className="grid grid-cols-2 gap-1.5">
        {PRESETS.map((p) => (
          <button
            key={p.label}
            onClick={() => handlePreset(p.rate)}
            className={`btn-preset text-center ${localRate === p.rate ? 'btn-preset-active' : ''}`}
            aria-pressed={localRate === p.rate}
          >
            <div className="font-semibold">{p.label}</div>
            <div className="text-[10px] opacity-60">{p.description}</div>
          </button>
        ))}
      </div>
    </div>
  );
}
