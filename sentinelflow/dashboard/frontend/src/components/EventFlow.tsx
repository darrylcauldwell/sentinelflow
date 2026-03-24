import { useEffect, useRef, useState, useCallback } from 'react';
import type { PodInfo, EventResult } from '../hooks/useWebSocket';

interface EventFlowProps {
  podCounts: Record<string, PodInfo>;
  events: EventResult[];
}

interface Particle {
  id: number;
  x: number;
  y: number;
  targetX: number;
  targetY: number;
  startX: number;
  startY: number;
  progress: number;
  speed: number;
  color: string;
  size: number;
  opacity: number;
  pathIndex: number;
  segment: number;
}

interface ServiceNode {
  id: string;
  label: string;
  shortLabel: string;
  x: number;
  y: number;
  width: number;
  height: number;
  color: string;
  glowColor: string;
}

const SERVICES: ServiceNode[] = [
  { id: 'event-generator', label: 'Event Generator', shortLabel: 'Generator', x: 60, y: 200, width: 120, height: 50, color: '#06b6d4', glowColor: 'rgba(6, 182, 212, 0.4)' },
  { id: 'broker', label: 'Knative Broker', shortLabel: 'Broker', x: 280, y: 200, width: 120, height: 50, color: '#a855f7', glowColor: 'rgba(168, 85, 247, 0.4)' },
  { id: 'sentiment-analyzer', label: 'Sentiment Analyzer', shortLabel: 'Sentiment', x: 500, y: 100, width: 130, height: 50, color: '#10b981', glowColor: 'rgba(16, 185, 129, 0.4)' },
  { id: 'priority-classifier', label: 'Priority Classifier', shortLabel: 'Priority', x: 500, y: 200, width: 130, height: 50, color: '#f59e0b', glowColor: 'rgba(245, 158, 11, 0.4)' },
  { id: 'alert-service', label: 'Alert Service', shortLabel: 'Alert', x: 500, y: 300, width: 130, height: 50, color: '#ef4444', glowColor: 'rgba(239, 68, 68, 0.4)' },
  { id: 'dashboard-backend', label: 'Dashboard', shortLabel: 'Dashboard', x: 720, y: 200, width: 120, height: 50, color: '#06b6d4', glowColor: 'rgba(6, 182, 212, 0.4)' },
];

const PATHS = [
  { from: 0, to: 1, segments: [[180, 200, 280, 200]] },
  { from: 1, to: 2, segments: [[400, 200, 440, 150, 500, 125]] },
  { from: 1, to: 3, segments: [[400, 200, 500, 200]] },
  { from: 1, to: 4, segments: [[400, 200, 440, 250, 500, 300]] },
  { from: 2, to: 5, segments: [[630, 125, 670, 175, 720, 200]] },
  { from: 3, to: 5, segments: [[630, 200, 720, 200]] },
  { from: 4, to: 5, segments: [[630, 300, 670, 250, 720, 225]] },
];

const SENTIMENT_COLORS: Record<string, string> = {
  positive: '#10b981',
  negative: '#ef4444',
  neutral: '#f59e0b',
};

let particleIdCounter = 0;
function nextParticleId(): number {
  particleIdCounter = (particleIdCounter + 1) % 1_000_000;
  return particleIdCounter;
}

export default function EventFlow({ podCounts, events }: EventFlowProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const particlesRef = useRef<Particle[]>([]);
  const animationRef = useRef<number>(0);
  const lastSpawnRef = useRef(0);
  const [dimensions, setDimensions] = useState({ width: 860, height: 400 });
  const containerRef = useRef<HTMLDivElement>(null);

  const eventsRef = useRef<EventResult[]>(events);
  const podCountsRef = useRef<Record<string, PodInfo>>(podCounts);

  useEffect(() => { eventsRef.current = events; }, [events]);
  useEffect(() => { podCountsRef.current = podCounts; }, [podCounts]);

  const isServiceActive = useCallback((serviceId: string): boolean => {
    const pods = podCountsRef.current;
    if (serviceId === 'broker') return Object.values(pods).some(p => p.ready > 0);
    const pod = pods[serviceId];
    return pod ? pod.ready > 0 : false;
  }, []);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const { width } = entry.contentRect;
        const height = Math.max(320, Math.min(400, width * 0.45));
        setDimensions({ width, height });
      }
    });

    observer.observe(container);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    let disposed = false;

    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;

    canvas.width = dimensions.width * dpr;
    canvas.height = dimensions.height * dpr;
    canvas.style.width = `${dimensions.width}px`;
    canvas.style.height = `${dimensions.height}px`;
    ctx.scale(dpr, dpr);

    const scaleX = dimensions.width / 860;
    const scaleY = dimensions.height / 400;

    function spawnParticle() {
      const currentEvents = eventsRef.current;
      const recentEvent = currentEvents[0];
      const color = recentEvent ? (SENTIMENT_COLORS[recentEvent.sentiment] || '#06b6d4') : '#06b6d4';
      const pathIndex = Math.floor(Math.random() * PATHS.length);
      const path = PATHS[pathIndex];
      const fromService = SERVICES[path.from];
      const toService = SERVICES[path.to];

      particlesRef.current.push({
        id: nextParticleId(),
        x: (fromService.x + fromService.width) * scaleX,
        y: (fromService.y + fromService.height / 2) * scaleY,
        startX: (fromService.x + fromService.width) * scaleX,
        startY: (fromService.y + fromService.height / 2) * scaleY,
        targetX: toService.x * scaleX,
        targetY: (toService.y + toService.height / 2) * scaleY,
        progress: 0,
        speed: 0.008 + Math.random() * 0.012,
        color,
        size: 2.5 + Math.random() * 2,
        opacity: 0.8 + Math.random() * 0.2,
        pathIndex,
        segment: 0,
      });
    }

    function drawServiceNode(service: ServiceNode, active: boolean) {
      if (!ctx) return;
      const x = service.x * scaleX;
      const y = service.y * scaleY;
      const w = service.width * scaleX;
      const h = service.height * scaleY;
      const r = 8;

      ctx.save();

      if (active) {
        ctx.shadowColor = service.glowColor;
        ctx.shadowBlur = 20;
      }

      ctx.beginPath();
      ctx.roundRect(x, y, w, h, r);
      ctx.fillStyle = active ? 'rgba(30, 41, 59, 0.9)' : 'rgba(30, 41, 59, 0.4)';
      ctx.fill();

      ctx.strokeStyle = active ? service.color : 'rgba(71, 85, 105, 0.3)';
      ctx.lineWidth = active ? 2 : 1;
      ctx.stroke();

      ctx.restore();

      ctx.font = `${active ? '600' : '400'} ${Math.max(10, 11 * scaleX)}px Inter, system-ui, sans-serif`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = active ? service.color : 'rgba(148, 163, 184, 0.5)';
      ctx.fillText(service.shortLabel, x + w / 2, y + h / 2);

      if (active) {
        ctx.beginPath();
        ctx.arc(x + w - 8, y + 8, 4, 0, Math.PI * 2);
        ctx.fillStyle = '#10b981';
        ctx.fill();
        ctx.shadowColor = '#10b981';
        ctx.shadowBlur = 6;
        ctx.fill();
        ctx.shadowBlur = 0;
      }
    }

    function drawConnections() {
      if (!ctx) return;
      for (const path of PATHS) {
        const from = SERVICES[path.from];
        const to = SERVICES[path.to];
        const fromActive = isServiceActive(from.id);
        const toActive = isServiceActive(to.id);
        const active = fromActive || toActive;

        ctx.beginPath();
        ctx.moveTo(
          (from.x + from.width) * scaleX,
          (from.y + from.height / 2) * scaleY,
        );

        for (const seg of path.segments) {
          if (seg.length === 4) {
            ctx.lineTo(seg[2] * scaleX, seg[3] * scaleY);
          } else if (seg.length === 6) {
            ctx.quadraticCurveTo(
              seg[2] * scaleX, seg[3] * scaleY,
              seg[4] * scaleX, seg[5] * scaleY,
            );
          }
        }

        ctx.strokeStyle = active ? 'rgba(148, 163, 184, 0.2)' : 'rgba(71, 85, 105, 0.1)';
        ctx.lineWidth = active ? 2 : 1;
        ctx.setLineDash(active ? [] : [4, 4]);
        ctx.stroke();
        ctx.setLineDash([]);
      }
    }

    function drawParticle(p: Particle) {
      if (!ctx) return;
      ctx.save();
      ctx.globalAlpha = p.opacity * (1 - Math.abs(p.progress - 0.5) * 0.4);

      ctx.shadowColor = p.color;
      ctx.shadowBlur = 8;

      ctx.beginPath();
      ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
      ctx.fillStyle = p.color;
      ctx.fill();

      ctx.beginPath();
      ctx.arc(p.x, p.y, p.size * 0.4, 0, Math.PI * 2);
      ctx.fillStyle = '#ffffff';
      ctx.globalAlpha = p.opacity * 0.6;
      ctx.fill();

      ctx.restore();
    }

    function animate(timestamp: number) {
      if (disposed) return;
      if (!ctx) return;

      ctx.clearRect(0, 0, dimensions.width, dimensions.height);

      ctx.strokeStyle = 'rgba(148, 163, 184, 0.03)';
      ctx.lineWidth = 1;
      const gridSize = 24;
      for (let x = 0; x < dimensions.width; x += gridSize) {
        ctx.beginPath();
        ctx.moveTo(x, 0);
        ctx.lineTo(x, dimensions.height);
        ctx.stroke();
      }
      for (let y = 0; y < dimensions.height; y += gridSize) {
        ctx.beginPath();
        ctx.moveTo(0, y);
        ctx.lineTo(dimensions.width, y);
        ctx.stroke();
      }

      drawConnections();

      for (const service of SERVICES) {
        drawServiceNode(service, isServiceActive(service.id));
      }

      const currentPods = podCountsRef.current;
      const currentEvents = eventsRef.current;
      const anyActive = Object.values(currentPods).some(p => p.ready > 0);
      if (anyActive && currentEvents.length > 0) {
        const spawnInterval = Math.max(50, 300 - currentEvents.length * 5);
        if (timestamp - lastSpawnRef.current > spawnInterval) {
          spawnParticle();
          lastSpawnRef.current = timestamp;
        }
      }

      particlesRef.current = particlesRef.current.filter((p) => {
        p.progress += p.speed;

        p.x = p.startX + (p.targetX - p.startX) * p.progress;
        p.y = p.startY + (p.targetY - p.startY) * p.progress;

        p.y += Math.sin(p.progress * Math.PI * 3) * 3;

        if (p.progress >= 1) return false;

        drawParticle(p);
        return true;
      });

      animationRef.current = requestAnimationFrame(animate);
    }

    animationRef.current = requestAnimationFrame(animate);

    return () => {
      disposed = true;
      cancelAnimationFrame(animationRef.current);
    };
  }, [dimensions, isServiceActive]);

  return (
    <div className="card h-full flex flex-col" role="region" aria-label="Event pipeline visualization">
      <div className="flex items-center justify-between mb-2">
        <h2 className="card-header mb-0">Event Pipeline</h2>
        <div className="flex items-center gap-3 text-xs text-slate-500">
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-emerald-500" aria-hidden="true"></span> Positive
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-red-500" aria-hidden="true"></span> Negative
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-amber-500" aria-hidden="true"></span> Neutral
          </span>
        </div>
      </div>
      <div ref={containerRef} className="flex-1 min-h-0 relative">
        <canvas
          ref={canvasRef}
          aria-label="Animated event flow between services"
          role="img"
        />
        {Object.values(podCounts).every(p => p.ready === 0) && (
          <div className="absolute inset-0 flex items-center justify-center">
            <div className="text-center">
              <p className="text-slate-500 text-sm">Pipeline idle -- all services scaled to zero</p>
              <p className="text-slate-600 text-xs mt-1">Set event rate to activate</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
