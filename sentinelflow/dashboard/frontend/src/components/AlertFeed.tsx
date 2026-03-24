import { useEffect, useRef, useMemo, memo } from 'react';
import { AlertTriangle, Bell, ShieldAlert } from 'lucide-react';
import type { Alert } from '../hooks/useWebSocket';

interface AlertFeedProps {
  alerts: Alert[];
}

const PRIORITY_STYLES: Record<string, { bg: string; border: string; text: string; badge: string }> = {
  critical: {
    bg: 'bg-red-500/5',
    border: 'border-red-500/20',
    text: 'text-red-400',
    badge: 'bg-red-500/20 text-red-400 border-red-500/30',
  },
  high: {
    bg: 'bg-amber-500/5',
    border: 'border-amber-500/20',
    text: 'text-amber-400',
    badge: 'bg-amber-500/20 text-amber-400 border-amber-500/30',
  },
  medium: {
    bg: 'bg-yellow-500/5',
    border: 'border-yellow-500/15',
    text: 'text-yellow-400',
    badge: 'bg-yellow-500/15 text-yellow-400 border-yellow-500/25',
  },
  low: {
    bg: 'bg-slate-500/5',
    border: 'border-slate-500/15',
    text: 'text-slate-400',
    badge: 'bg-slate-500/15 text-slate-400 border-slate-500/25',
  },
};

function formatTime(timestamp: string): string {
  try {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-GB', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  } catch {
    return '--:--:--';
  }
}

const AlertCard = memo(function AlertCard({ alert, isNew }: { alert: Alert; isNew: boolean }) {
  const styles = PRIORITY_STYLES[alert.priority] || PRIORITY_STYLES.low;

  return (
    <div
      className={`
        rounded-lg p-3 border transition-all duration-500
        ${styles.bg} ${styles.border}
        ${isNew ? 'animate-fade-in' : ''}
      `}
      role="alert"
    >
      <div className="flex items-start gap-2">
        <ShieldAlert size={14} className={`${styles.text} mt-0.5 shrink-0`} aria-hidden="true" />
        <div className="flex-1 min-w-0">
          <div className="flex items-center justify-between gap-2 mb-1">
            <span
              className={`
                inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-semibold uppercase
                border ${styles.badge}
              `}
            >
              {alert.priority}
            </span>
            <span className="text-[10px] text-slate-500 font-mono shrink-0">
              {formatTime(alert.timestamp)}
            </span>
          </div>
          <p className="text-xs text-slate-300 leading-relaxed line-clamp-2">
            {alert.message}
          </p>
          <span className="text-[10px] text-slate-500 mt-1 inline-block">
            Customer: {alert.customer_id}
          </span>
        </div>
      </div>
    </div>
  );
});

export default function AlertFeed({ alerts }: AlertFeedProps) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const prevLengthRef = useRef(0);

  const cappedAlerts = useMemo(() => alerts.slice(0, 50), [alerts]);

  const newCount = Math.max(0, cappedAlerts.length - prevLengthRef.current);

  useEffect(() => {
    if (cappedAlerts.length > prevLengthRef.current && scrollRef.current) {
      scrollRef.current.scrollTop = 0;
    }
    prevLengthRef.current = cappedAlerts.length;
  }, [cappedAlerts.length]);

  return (
    <div className="card flex flex-col" style={{ maxHeight: '400px' }} role="region" aria-label="Alert feed">
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center gap-2">
          <AlertTriangle size={14} className="text-red-400" aria-hidden="true" />
          <h2 className="card-header mb-0">Alert Feed</h2>
        </div>
        {cappedAlerts.length > 0 && (
          <span className="flex items-center gap-1 text-[10px] font-mono text-red-400/80 bg-red-500/10 px-2 py-0.5 rounded-full">
            <Bell size={10} aria-hidden="true" />
            {cappedAlerts.length}
          </span>
        )}
      </div>

      <div ref={scrollRef} className="flex-1 overflow-y-auto space-y-2 min-h-0">
        {cappedAlerts.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-8 text-slate-600">
            <ShieldAlert size={24} className="mb-2 opacity-40" aria-hidden="true" />
            <p className="text-xs">No alerts</p>
            <p className="text-[10px] text-slate-700 mt-0.5">
              Alerts appear when negative sentiment is detected
            </p>
          </div>
        ) : (
          cappedAlerts.map((alert, index) => (
            <AlertCard
              key={alert.id}
              alert={alert}
              isNew={index < newCount}
            />
          ))
        )}
      </div>
    </div>
  );
}
