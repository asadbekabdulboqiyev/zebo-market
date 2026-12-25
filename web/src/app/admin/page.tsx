"use client";
import { useEffect, useState } from "react";
import { getApiBase, getInitData } from "@/lib/api";

async function adminFetch(path: string, opts: RequestInit = {}, code?: string) {
  const initData = getInitData();
  const adminCode = code ?? (typeof window !== 'undefined' ? localStorage.getItem('zebo_admin_code') || '' : '');
  const res = await fetch(`${getApiBase()}${path}`, { ...opts, headers: { "Content-Type":"application/json", ...(opts.headers||{}), ...(initData?{Authorization:`tma ${initData}`}:{}) , ...(adminCode?{"X-Admin-Code":adminCode}:{}) } });
  if (!res.ok) throw new Error(await res.text());
  return res.json();
}

export default function AdminPage() {
  const [stats, setStats] = useState<any>(null);
  const [reports, setReports] = useState<any[]>([]);
  const [audit, setAudit] = useState<any[]>([]);
  const [err, setErr] = useState("");
  const [code, setCode] = useState("");
  const [authed, setAuthed] = useState(false);

  async function load(useCode?: string) {
    try {
      setErr("");
      const [s, r, a] = await Promise.all([adminFetch('/admin/stats', {}, useCode), adminFetch('/admin/reports', {}, useCode), adminFetch('/admin/audit', {}, useCode)]);
      setStats(s); setReports(r.items||[]); setAudit(a.items||[]);
      setAuthed(true);
    } catch(e:any) {
      setAuthed(false);
      setErr(e.message?.includes('forbidden') ? 'Admin kod kiriting' : (e.message || 'Xatolik'));
    }
  }

  useEffect(()=>{ const c = localStorage.getItem('zebo_admin_code') || ''; setCode(c); load(c); }, []);

  async function submitCode(e:any) {
    e.preventDefault();
    localStorage.setItem('zebo_admin_code', code.trim());
    await load(code.trim());
  }

  async function setReportStatus(id:number, status:string) {
    await adminFetch(`/admin/reports/${id}/status`, {method:'POST', body: JSON.stringify({status})}, code);
    load(code);
  }

  if (!authed) {
    return (
      <main className="min-h-screen bg-[#F6F7FB] p-6 text-slate-900 flex items-center justify-center">
        <form onSubmit={submitCode} className="w-full max-w-sm rounded-3xl bg-white p-6 ring-1 ring-black/5 shadow-sm">
          <h1 className="text-xl font-bold">Admin kirish</h1>
          <p className="mt-2 text-sm text-slate-500">Davom etish uchun admin kodni kiriting.</p>
          <input value={code} onChange={e=>setCode(e.target.value)} type="password" placeholder="Admin kod" className="mt-4 w-full rounded-xl border px-3 py-3 text-sm" />
          {err && <div className="mt-3 text-sm text-rose-600">{err}</div>}
          <button type="submit" className="mt-4 w-full rounded-xl bg-slate-900 px-4 py-3 text-sm font-medium text-white">Kirish</button>
          <a href="/" className="mt-3 block text-center text-sm text-slate-500">Bosh sahifa</a>
        </form>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-[#F6F7FB] p-4 sm:p-6 text-slate-900">
      <div className="mx-auto max-w-6xl">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h1 className="text-2xl font-bold">Zebo Admin</h1>
            <p className="text-sm text-slate-500">Stats, shikoyatlar, audit</p>
          </div>
          <div className="flex gap-2">
            <button onClick={()=>{ localStorage.removeItem('zebo_admin_code'); setAuthed(false); setCode(''); }} className="rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-black/5">Chiqish</button>
            <a href="/" className="rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-black/5">Bosh sahifa</a>
          </div>
        </div>

        <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
          {stats ? Object.entries(stats).slice(0,8).map(([k,v])=> (
            <div key={k} className="rounded-2xl bg-white p-4 ring-1 ring-black/5"><div className="text-xs text-slate-500">{k}</div><div className="mt-1 text-xl font-semibold">{String(v)}</div></div>
          )) : [1,2,3,4].map(i=><div key={i} className="h-20 animate-pulse rounded-2xl bg-white ring-1 ring-black/5"/>)}
        </div>

        <section className="mt-6 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <div className="flex items-center justify-between"><h2 className="font-semibold">Shikoyatlar</h2><button onClick={()=>load(code)} className="text-sm text-slate-500">Yangilash</button></div>
          <div className="mt-4 space-y-3">
            {reports.map((r:any)=>(
              <div key={r.id} className="rounded-2xl border p-3 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="font-medium">#{r.id} • {r.reason} <span className="text-slate-400">({r.status})</span></div>
                  <div className="flex gap-2">
                    <button onClick={()=>setReportStatus(r.id,'REVIEWED')} className="rounded-lg bg-slate-100 px-2 py-1 text-xs">Ko'rildi</button>
                    <button onClick={()=>setReportStatus(r.id,'CLOSED')} className="rounded-lg bg-slate-100 px-2 py-1 text-xs">Yopish</button>
                  </div>
                </div>
                <div className="mt-1 text-xs text-slate-500">phone: {r.phone_id || '-'} • shop: {r.shop_id || '-'} • tg: {r.reporter_tg_id || '-'}</div>
                {r.details ? <div className="mt-1 text-xs text-slate-600">{r.details}</div> : null}
              </div>
            ))}
            {reports.length===0 && <div className="text-sm text-slate-500">Shikoyatlar yo'q.</div>}
          </div>
        </section>

        <section className="mt-6 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <h2 className="font-semibold">Audit log</h2>
          <div className="mt-4 overflow-auto">
            <table className="min-w-full text-xs">
              <thead><tr className="text-left text-slate-500"><th className="p-2">Vaqt</th><th className="p-2">Actor</th><th className="p-2">Action</th><th className="p-2">Entity</th><th className="p-2">Meta</th></tr></thead>
              <tbody>
                {audit.map((a:any)=>(<tr key={a.id} className="border-t"><td className="p-2 whitespace-nowrap">{a.created_at}</td><td className="p-2">{a.actor_tg_id}</td><td className="p-2">{a.action}</td><td className="p-2">{a.entity} #{a.entity_id}</td><td className="p-2 max-w-[320px] truncate">{a.meta}</td></tr>))}
              </tbody>
            </table>
            {audit.length===0 && <div className="text-sm text-slate-500 mt-2">Audit yo'q.</div>}
          </div>
        </section>
      </div>
    </main>
  );
}
