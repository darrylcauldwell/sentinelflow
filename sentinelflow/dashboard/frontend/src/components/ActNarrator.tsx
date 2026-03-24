import { useMemo } from 'react';
import { BookOpen, ChevronRight } from 'lucide-react';
import type { TrafficSplit } from '../hooks/useWebSocket';

interface ActNarratorProps {
  currentRate: number;
  trafficSplit: TrafficSplit;
}

interface Act {
  number: number;
  title: string;
  subtitle: string;
  description: string;
  color: string;
  bgColor: string;
  borderColor: string;
}

const ACTS: Act[] = [
  {
    number: 1,
    title: 'Efficiency',
    subtitle: 'Scale to Zero',
    description:
      'All services are idle, consuming zero resources. Knative automatically scales pods to zero when there is no traffic, eliminating idle infrastructure costs entirely.',
    color: 'text-cyan-400',
    bgColor: 'bg-cyan-500/10',
    borderColor: 'border-cyan-500/30',
  },
  {
    number: 2,
    title: 'Intelligence',
    subtitle: 'Event-Driven Processing',
    description:
      'Events flow through the pipeline. The broker routes each event to sentiment analysis, priority classification, and alert services -- all auto-scaling based on demand.',
    color: 'text-emerald-400',
    bgColor: 'bg-emerald-500/10',
    borderColor: 'border-emerald-500/30',
  },
  {
    number: 3,
    title: 'Safety',
    subtitle: 'Canary Deployments',
    description:
      'Traffic splitting enables safe rollouts. Route a small percentage to v2 while monitoring latency and error rates. Roll back instantly if issues are detected.',
    color: 'text-amber-400',
    bgColor: 'bg-amber-500/10',
    borderColor: 'border-amber-500/30',
  },
  {
    number: 4,
    title: 'Resilience',
    subtitle: 'Elastic Scaling',
    description:
      'Under extreme load, Knative auto-scales to meet demand. Watch pods scale up to handle peak traffic, then scale back down when the surge passes.',
    color: 'text-purple-400',
    bgColor: 'bg-purple-500/10',
    borderColor: 'border-purple-500/30',
  },
];

function determineActiveAct(currentRate: number, trafficSplit: TrafficSplit): number {
  if (currentRate >= 500) return 4;
  if (trafficSplit.v1_percent < 100 && trafficSplit.v2_percent > 0) return 3;
  if (currentRate > 0) return 2;
  return 1;
}

export default function ActNarrator({ currentRate, trafficSplit }: ActNarratorProps) {
  const activeActIndex = useMemo(
    () => determineActiveAct(currentRate, trafficSplit) - 1,
    [currentRate, trafficSplit],
  );

  const activeAct = ACTS[activeActIndex];

  return (
    <div className="card" role="region" aria-label="Demo narrative">
      <div className="flex items-center gap-2 mb-3">
        <BookOpen size={14} className="text-purple-400" aria-hidden="true" />
        <h2 className="card-header mb-0">Demo Narrative</h2>
      </div>

      <nav className="flex items-center gap-1 mb-4" aria-label="Demo acts">
        {ACTS.map((act, index) => (
          <div key={act.number} className="flex items-center">
            <div
              className={`
                w-6 h-6 rounded-full flex items-center justify-center text-[10px] font-bold
                transition-all duration-500
                ${index === activeActIndex
                  ? `${act.bgColor} ${act.color} ${act.borderColor} border ring-2 ring-offset-1 ring-offset-slate-800 ring-current/20`
                  : index < activeActIndex
                    ? 'bg-slate-600/50 text-slate-400 border border-slate-600/30'
                    : 'bg-slate-800/50 text-slate-600 border border-slate-700/30'
                }
              `}
              aria-current={index === activeActIndex ? 'step' : undefined}
              aria-label={`Act ${act.number}: ${act.title}${index === activeActIndex ? ' (current)' : ''}`}
            >
              {act.number}
            </div>
            {index < ACTS.length - 1 && (
              <ChevronRight
                size={12}
                className={`mx-0.5 ${index < activeActIndex ? 'text-slate-500' : 'text-slate-700'}`}
                aria-hidden="true"
              />
            )}
          </div>
        ))}
      </nav>

      <div
        className={`
          rounded-lg p-3 border transition-all duration-500
          ${activeAct.bgColor} ${activeAct.borderColor}
        `}
      >
        <div className="flex items-center gap-2 mb-1.5">
          <span className={`text-xs font-bold uppercase tracking-wider ${activeAct.color}`}>
            Act {activeAct.number}: {activeAct.title}
          </span>
        </div>
        <div className={`text-[10px] font-semibold ${activeAct.color} opacity-70 mb-2`}>
          {activeAct.subtitle}
        </div>
        <p className="text-xs text-slate-300 leading-relaxed">
          {activeAct.description}
        </p>
      </div>

      <div className="mt-3 space-y-1">
        {ACTS.map((act, index) => (
          index !== activeActIndex && (
            <div
              key={act.number}
              className="flex items-center gap-2 py-1 px-2 rounded text-slate-500 text-[10px]"
            >
              <span className="font-mono font-bold">{act.number}</span>
              <span>{act.title}</span>
              <span className="text-slate-600">-- {act.subtitle}</span>
            </div>
          )
        ))}
      </div>
    </div>
  );
}
