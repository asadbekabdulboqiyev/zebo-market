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
  const [orders, setOrders] = useState<any[]>([]);
  const [shops, setShops] = useState<any[]>([]);
  const [err, setErr] = useState("");
  const [code, setCode] = useState("");
  const [authed, setAuthed] = useState(false);
  const [tab, setTab] = useState<'reports'|'orders'|'shops'|'audit'>('reports');

  async function load(useCode?: string) {
    try {
      setErr("");
      const c = useCode ?? code;
      const [s, r, a, o, sh] = await Promise.all([
        adminFetch('/admin/stats', {}, c),
        adminFetch('/admin/reports', {}, c),
        adminFetch('/admin/audit', {}, c),
        adminFetch('/admin/orders', {}, c),
        adminFetch('/admin/shops', {}, c),
      ]);
      setStats(s); setReports(r.items||[]); setAudit(a.items||[]); setOrders(o.items||[]); setShops(sh.items||[]);
      setAuthed(true);
    } catch(e:any) {
      setAuthed(false);
      setErr(String(e.message||'').includes('forbidden') ? 'Admin kod kiriting' : (e.message || 'Xatolik'));
    }
  }

  useEffect(()=>{ const c = localStorage.getItem('zebo_admin_code') || ''; setCode(c); load(c); }, []);

  async function submitCode(e:any) {
    e.preventDefault();
    localStorage.setItem('zebo_admin_code', code.trim());
    await load(code.trim());
  }

  async function setReportStatus(id:number, status:string) {
    await adminFetch(`/admin/reports/${id}/status`, {method:'POST', body: JSON.stringify({status})}, code); load(code);
  }
  async function toggleShop(shop:any) {
    const path = shop.is_blocked ? `/admin/shops/${shop.id}/unblock` : `/admin/shops/${shop.id}/block`;
    await adminFetch(path, {method:'POST'}, code); load(code);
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
            <p className="text-sm text-slate-500">Boshqaruv paneli</p>
          </div>
          <div className="flex gap-2">
            <button onClick={()=>load(code)} className="rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-black/5">Yangilash</button>
            <button onClick={()=>{ localStorage.removeItem('zebo_admin_code'); setAuthed(false); setCode(''); }} className="rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-black/5">Chiqish</button>
          </div>
        </div>

        <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
          {stats ? Object.entries(stats).slice(0,8).map(([k,v])=> (
            <div key={k} className="rounded-2xl bg-white p-4 ring-1 ring-black/5"><div className="text-xs text-slate-500">{k}</div><div className="mt-1 text-xl font-semibold">{String(v)}</div></div>
          )) : [1,2,3,4].map(i=><div key={i} className="h-20 animate-pulse rounded-2xl bg-white ring-1 ring-black/5"/>)}
        </div>

        <div className="mt-6 flex gap-2 overflow-x-auto">
          {([['reports','Shikoyatlar'],['orders','Buyurtmalar'],['shops','Do\'konlar'],['audit','Audit']] as const).map(([k,l])=> (
            <button key={k} onClick={()=>setTab(k)} className={`rounded-xl px-4 py-2 text-sm font-medium ${tab===k?'bg-slate-900 text-white':'bg-white ring-1 ring-black/5'}`}>{l}</button>
          ))}
        </div>

        {tab==='reports' && <section className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <div className="space-y-3">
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
        </section>}

        {tab==='orders' && <section className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <div className="space-y-3">
            {orders.map((o:any)=>(
              <div key={o.id} className="rounded-2xl border p-3 text-sm">
                <div className="flex items-center justify-between gap-2"><div className="font-medium">#{o.id} • {o.brand} {o.model}</div><span className="text-xs rounded-full bg-slate-100 px-2 py-0.5">{o.status}</span></div>
                <div className="mt-1 text-xs text-slate-500">{o.shop_name} • {o.buyer_name} {o.buyer_phone}</div>
                {o.note && <div className="mt-1 text-xs text-slate-500">{o.note}</div>}
              </div>
            ))}
            {orders.length===0 && <div className="text-sm text-slate-500">Buyurtmalar yo'q.</div>}
          </div>
        </section>}

        {tab==='shops' && <section className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <div className="space-y-3">
            {shops.map((s:any)=>(
              <div key={s.id} className="rounded-2xl border p-3 text-sm flex items-center justify-between gap-3">
                <div>
                  <div className="font-medium">{s.shop_name} <span className="text-slate-400">#{s.shop_number}</span></div>
                  <div className="text-xs text-slate-500">{s.mall_name} • {s.phone_number || 'tel yo\'q'} • {s.active_listings} ta e'lon • {s.subscription_tier || 'FREE'}</div>
                </div>
                <button onClick={()=>toggleShop(s)} className={`rounded-lg px-3 py-2 text-xs font-medium ${s.is_blocked?'bg-emerald-50 text-emerald-700':'bg-rose-50 text-rose-700'}`}>{s.is_blocked?'Blokdan chiqarish':'Bloklash'}</button>
              </div>
            ))}
            {shops.length===0 && <div className="text-sm text-slate-500">Do'konlar yo'q.</div>}
          </div>
        </section>}

        {tab==='audit' && <section className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
          <div className="overflow-auto">
            <table className="min-w-full text-xs">
              <thead><tr className="text-left text-slate-500"><th className="p-2">Vaqt</th><th className="p-2">Actor</th><th className="p-2">Action</th><th className="p-2">Entity</th><th className="p-2">Meta</th></tr></thead>
              <tbody>
                {audit.map((a:any)=>(<tr key={a.id} className="border-t"><td className="p-2 whitespace-nowrap">{a.created_at}</td><td className="p-2">{a.actor_tg_id}</td><td className="p-2">{a.action}</td><td className="p-2">{a.entity} #{a.entity_id}</td><td className="p-2 max-w-[320px] truncate">{a.meta}</td></tr>))}
              </tbody>
            </table>
            {audit.length===0 && <div className="text-sm text-slate-500 mt-2">Audit yo'q.</div>}
          </div>
        </section>}
      </div>
    </main>
  );
}
