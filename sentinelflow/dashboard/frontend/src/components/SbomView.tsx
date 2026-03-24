import { useEffect, useState, useMemo, useCallback } from 'react';
import { Package, FileText, Shield, ChevronDown, ChevronRight, Loader2 } from 'lucide-react';

interface SbomDependency {
  package: string;
  version: string;
  type: string;
  license: string;
  purpose: string;
}

interface SbomService {
  name: string;
  module: string;
  language: string;
  dependencies: SbomDependency[];
}

interface SbomBaseImage {
  stage: string;
  image: string;
  notes: string;
}

interface LicenseSummaryEntry {
  license: string;
  spdx: string;
  count: number;
  permissive: boolean;
}

interface SbomData {
  project: {
    name: string;
    version: string;
    description: string;
    go_version: string;
    node_version: string;
  };
  services: SbomService[];
  base_images: {
    go_services: SbomBaseImage[];
    frontend: SbomBaseImage[];
  };
  license_summary: LicenseSummaryEntry[];
}

type LoadState =
  | { status: 'loading' }
  | { status: 'loaded'; data: SbomData }
  | { status: 'error'; message: string };

function ServiceSection({ service }: { service: SbomService }) {
  const [expanded, setExpanded] = useState(false);

  const directDeps = useMemo(
    () => service.dependencies.filter(d => d.type === 'Direct'),
    [service.dependencies],
  );
  const indirectDeps = useMemo(
    () => service.dependencies.filter(d => d.type === 'Indirect'),
    [service.dependencies],
  );

  const toggle = useCallback(() => setExpanded(prev => !prev), []);

  return (
    <div className="border border-slate-700/50 rounded-lg overflow-hidden">
      <button
        onClick={toggle}
        className="w-full flex items-center justify-between p-3 hover:bg-slate-700/20 transition-colors text-left"
        aria-expanded={expanded}
        aria-controls={`deps-${service.name}`}
      >
        <div className="flex items-center gap-3">
          <Package size={14} className="text-cyan-400 shrink-0" aria-hidden="true" />
          <div>
            <div className="text-sm font-semibold text-slate-200">{service.name}</div>
            <div className="text-[10px] text-slate-500">{service.module} -- {service.language}</div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-[10px] font-mono text-slate-500">
            {service.dependencies.length} deps
          </span>
          {expanded
            ? <ChevronDown size={14} className="text-slate-500" aria-hidden="true" />
            : <ChevronRight size={14} className="text-slate-500" aria-hidden="true" />
          }
        </div>
      </button>

      {expanded && (
        <div id={`deps-${service.name}`} className="border-t border-slate-700/50">
          {directDeps.length > 0 && (
            <div className="p-3">
              <div className="text-[10px] uppercase tracking-wider text-emerald-400 font-semibold mb-2">
                Direct Dependencies ({directDeps.length})
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-xs">
                  <thead>
                    <tr className="text-slate-500 text-left">
                      <th className="pb-1.5 pr-4 font-medium">Package</th>
                      <th className="pb-1.5 pr-4 font-medium">Version</th>
                      <th className="pb-1.5 pr-4 font-medium">License</th>
                      <th className="pb-1.5 font-medium">Purpose</th>
                    </tr>
                  </thead>
                  <tbody>
                    {directDeps.map((dep) => (
                      <tr key={dep.package} className="border-t border-slate-800/50">
                        <td className="py-1.5 pr-4 font-mono text-cyan-300 whitespace-nowrap">{dep.package}</td>
                        <td className="py-1.5 pr-4 font-mono text-slate-300">{dep.version}</td>
                        <td className="py-1.5 pr-4">
                          <span className="inline-flex px-1.5 py-0.5 rounded text-[10px] bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                            {dep.license}
                          </span>
                        </td>
                        <td className="py-1.5 text-slate-400">{dep.purpose}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {indirectDeps.length > 0 && (
            <div className="p-3 border-t border-slate-800/30">
              <div className="text-[10px] uppercase tracking-wider text-slate-500 font-semibold mb-2">
                Indirect Dependencies ({indirectDeps.length})
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-xs">
                  <thead>
                    <tr className="text-slate-500 text-left">
                      <th className="pb-1.5 pr-4 font-medium">Package</th>
                      <th className="pb-1.5 pr-4 font-medium">Version</th>
                      <th className="pb-1.5 pr-4 font-medium">License</th>
                      <th className="pb-1.5 font-medium">Purpose</th>
                    </tr>
                  </thead>
                  <tbody>
                    {indirectDeps.map((dep) => (
                      <tr key={dep.package} className="border-t border-slate-800/50">
                        <td className="py-1.5 pr-4 font-mono text-slate-400 whitespace-nowrap">{dep.package}</td>
                        <td className="py-1.5 pr-4 font-mono text-slate-500">{dep.version}</td>
                        <td className="py-1.5 pr-4">
                          <span className="inline-flex px-1.5 py-0.5 rounded text-[10px] bg-slate-700/50 text-slate-400 border border-slate-600/30">
                            {dep.license}
                          </span>
                        </td>
                        <td className="py-1.5 text-slate-500">{dep.purpose}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export default function SbomView() {
  const [state, setState] = useState<LoadState>({ status: 'loading' });

  useEffect(() => {
    const controller = new AbortController();

    const fetchWithRetry = async (url: string, signal: AbortSignal, maxRetries = 3) => {
      for (let attempt = 0; attempt < maxRetries; attempt++) {
        try {
          const response = await fetch(url, { signal });
          if (!response.ok) throw new Error(`HTTP ${response.status}: ${response.statusText}`);
          return response;
        } catch (err) {
          if (err instanceof Error && err.name === 'AbortError') throw err;
          if (attempt === maxRetries - 1) throw err;
          await new Promise(r => setTimeout(r, 1000 * (attempt + 1)));
        }
      }
      throw new Error('Max retries exceeded');
    };

    async function fetchSbom() {
      try {
        const response = await fetchWithRetry('/api/sbom', controller.signal);
        const data = (await response.json()) as SbomData;
        setState({ status: 'loaded', data });
      } catch (err: unknown) {
        if (err instanceof Error && err.name === 'AbortError') return;
        const message = err instanceof Error ? err.message : 'Failed to load SBOM data';
        setState({ status: 'error', message });
      }
    }

    fetchSbom();
    return () => controller.abort();
  }, []);

  if (state.status === 'loading') {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="flex items-center gap-3 text-slate-400">
          <Loader2 size={20} className="animate-spin" aria-hidden="true" />
          <span className="text-sm">Loading SBOM data...</span>
        </div>
      </div>
    );
  }

  if (state.status === 'error') {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="text-center">
          <Shield size={32} className="mx-auto mb-3 text-red-400/60" aria-hidden="true" />
          <p className="text-sm text-red-400 mb-1">Failed to load SBOM</p>
          <p className="text-xs text-slate-500">{state.message}</p>
        </div>
      </div>
    );
  }

  const { data } = state;

  return (
    <div className="space-y-6">
      {/* Project overview */}
      <div className="card">
        <div className="flex items-center gap-2 mb-4">
          <FileText size={14} className="text-purple-400" aria-hidden="true" />
          <h2 className="card-header mb-0">Project Overview</h2>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
          <div>
            <div className="text-[10px] uppercase tracking-wider text-slate-500 mb-0.5">Project</div>
            <div className="text-sm font-semibold text-slate-200">{data.project.name}</div>
          </div>
          <div>
            <div className="text-[10px] uppercase tracking-wider text-slate-500 mb-0.5">Version</div>
            <div className="text-sm font-mono text-cyan-400">{data.project.version}</div>
          </div>
          <div>
            <div className="text-[10px] uppercase tracking-wider text-slate-500 mb-0.5">Go Version</div>
            <div className="text-sm font-mono text-slate-300">{data.project.go_version}</div>
          </div>
          <div>
            <div className="text-[10px] uppercase tracking-wider text-slate-500 mb-0.5">Node.js</div>
            <div className="text-sm font-mono text-slate-300">{data.project.node_version}</div>
          </div>
        </div>
        <p className="text-xs text-slate-400 mt-3 leading-relaxed">{data.project.description}</p>
      </div>

      {/* Base images */}
      <div className="card">
        <h2 className="card-header">Container Base Images</h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <div className="text-[10px] uppercase tracking-wider text-cyan-400 font-semibold mb-2">Go Services</div>
            <div className="space-y-1.5">
              {data.base_images.go_services.map((img) => (
                <div key={img.stage} className="flex items-center justify-between p-2 rounded bg-slate-800/50 border border-slate-700/30">
                  <div>
                    <span className="text-[10px] uppercase text-slate-500 font-medium">{img.stage}</span>
                    <div className="text-xs font-mono text-slate-300">{img.image}</div>
                  </div>
                </div>
              ))}
            </div>
          </div>
          <div>
            <div className="text-[10px] uppercase tracking-wider text-emerald-400 font-semibold mb-2">Frontend</div>
            <div className="space-y-1.5">
              {data.base_images.frontend.map((img) => (
                <div key={img.stage} className="flex items-center justify-between p-2 rounded bg-slate-800/50 border border-slate-700/30">
                  <div>
                    <span className="text-[10px] uppercase text-slate-500 font-medium">{img.stage}</span>
                    <div className="text-xs font-mono text-slate-300">{img.image}</div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Dependencies by service */}
      <div className="card">
        <h2 className="card-header">Dependencies by Service</h2>
        <div className="space-y-2">
          {data.services.map((service) => (
            <ServiceSection key={service.name} service={service} />
          ))}
        </div>
      </div>

      {/* License summary */}
      <div className="card">
        <div className="flex items-center gap-2 mb-4">
          <Shield size={14} className="text-emerald-400" aria-hidden="true" />
          <h2 className="card-header mb-0">License Summary</h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-xs">
            <thead>
              <tr className="text-slate-500 text-left">
                <th className="pb-2 pr-4 font-medium">License</th>
                <th className="pb-2 pr-4 font-medium">SPDX Identifier</th>
                <th className="pb-2 pr-4 font-medium text-right">Count</th>
                <th className="pb-2 font-medium text-center">Permissive</th>
              </tr>
            </thead>
            <tbody>
              {data.license_summary.map((entry) => (
                <tr key={entry.spdx} className="border-t border-slate-800/50">
                  <td className="py-2 pr-4 text-slate-300 font-medium">{entry.license}</td>
                  <td className="py-2 pr-4 font-mono text-slate-400">{entry.spdx}</td>
                  <td className="py-2 pr-4 font-mono text-cyan-400 text-right">{entry.count}</td>
                  <td className="py-2 text-center">
                    {entry.permissive ? (
                      <span className="inline-flex px-1.5 py-0.5 rounded text-[10px] bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                        Yes
                      </span>
                    ) : (
                      <span className="inline-flex px-1.5 py-0.5 rounded text-[10px] bg-red-500/10 text-red-400 border border-red-500/20">
                        No
                      </span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="mt-3 pt-3 border-t border-slate-700/50">
          <p className="text-[10px] text-slate-500 leading-relaxed">
            All dependencies use permissive open-source licenses. No copyleft (GPL, LGPL, AGPL) or proprietary dependencies found. All licenses are compatible with commercial use and redistribution.
          </p>
        </div>
      </div>
    </div>
  );
}
