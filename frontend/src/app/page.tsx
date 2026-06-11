"use client";

import { useEffect, useState } from "react";

interface Metric {
  server_name: string;
  cpu_usage: number;
  ram_usage: number;
  status: string;
}

export default function Home() {
  // Fix: Changed back to a single metric state so multiple payloads don't stack up infinitely
  const [metric, setMetric] = useState<Metric | null>(null);

  useEffect(() => {
    // Dynamic URL detection wrapper to prevent static CDN build fallback bugs
    const getBackendUrl = () => {
      if (process.env.NEXT_PUBLIC_API_URL) {
        return process.env.NEXT_PUBLIC_API_URL;
      }
      // Failover fallback check if window context is live on the browser client
      if (typeof window !== "undefined" && window.location.hostname === "localhost") {
        return "http://localhost:8080";
      }
      return "https://pulse-backend-api-duyf.onrender.com";
    };

    const apiUrl = getBackendUrl();
    const eventSource = new EventSource(`${apiUrl}/api/stream`);

    eventSource.onmessage = (event) => {
      try {
        const data: Metric = JSON.parse(event.data);
        // Overwrite state completely with the latest incoming pulse item
        setMetric(data);
      } catch (err) {
        console.error("Error parsing stream data:", err);
      }
    };

    eventSource.onerror = (err) => {
      console.error("SSE Streaming Connection Error encountered:", err);
      eventSource.close();
    };

    return () => {
      eventSource.close();
    };
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 p-8">
      <div className="max-w-5xl mx-auto">
        <header className="mb-10 border-b border-slate-800 pb-5">
          <h1 className="text-3xl font-bold tracking-tight text-emerald-400">⚡ StackPulse</h1>
          <p className="text-slate-400 text-sm mt-1">Real-time Ephemeral Server Health Streams via Native SSE.</p>
        </header>

        {metric === null ? (
          <div className="text-center p-12 border border-dashed border-slate-800 rounded-xl bg-slate-900/50">
            <p className="text-slate-500 animate-pulse">Awaiting ingestion payloads from Postman or external agents...</p>
          </div>
        ) : (
          <div className="max-w-md mx-auto">
            <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl shadow-xl transition-all">
              <div className="flex justify-between items-center mb-4">
                <h3 className="text-lg font-mono font-bold text-slate-200">{metric.server_name}</h3>
                <span className={`px-2.5 py-1 rounded-full text-xs font-semibold ${metric.status === "healthy" ? "bg-emerald-500/10 text-emerald-400" : "bg-rose-500/10 text-rose-400"}`}>
                  {metric.status.toUpperCase()}
                </span>
              </div>
              
              <div className="space-y-3">
                <div>
                  <div className="flex justify-between text-xs mb-1 text-slate-400">
                    <span>CPU Utilization</span>
                    <span>{metric.cpu_usage}%</span>
                  </div>
                  <div className="w-full bg-slate-800 h-2 rounded-full overflow-hidden">
                    <div className="bg-cyan-500 h-full transition-all duration-500" style={{ width: `${Math.min(metric.cpu_usage, 100)}%` }} />
                  </div>
                </div>

                <div>
                  <div className="flex justify-between text-xs mb-1 text-slate-400">
                    <span>Memory Profile</span>
                    <span>{metric.ram_usage}%</span>
                  </div>
                  <div className="w-full bg-slate-800 h-2 rounded-full overflow-hidden">
                    <div className="bg-purple-500 h-full transition-all duration-500" style={{ width: `${Math.min(metric.ram_usage, 100)}%` }} />
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </main>
  );
}