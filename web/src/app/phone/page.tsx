"use client";

import { useEffect, useState } from "react";
import { fetchPhone, formatUSD, formatUZS, tgImageUrl, tgContactLink, createReport } from "@/lib/api";
import type { Phone } from "@/types";

export default function PhonePage() {
  const [phone, setPhone] = useState<Phone | null>(null);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");

  useEffect(() => {
    const sp = new URLSearchParams(window.location.search);
    const id = Number(sp.get("id") || sp.get("phone") || "0");
    if (!id) { setErr("Telefon topilmadi"); return; }
    fetchPhone(id).then((p)=>{ setPhone(p); if(p) document.title = `${p.brand} ${p.model} — Zebo Market`; }).catch((e) => setErr(e.message || "Xatolik"));
  }, []);

  if (err) return <main className="min-h-screen bg-[#F6F7FB] p-6"><div className="mx-auto max-w-xl rounded-3xl bg-white p-6 ring-1 ring-black/5">{err}<div className="mt-4"><a className="text-slate-900 underline" href="/">Bosh sahifaga qaytish</a></div></div></main>;
  if (!phone) return <main className="min-h-screen bg-[#F6F7FB] p-6"><div className="mx-auto max-w-xl animate-pulse rounded-3xl bg-white p-10 ring-1 ring-black/5">Yuklanmoqda...</div></main>;

  const p = phone;
  const img = p.image_url || (p.image_file_ids?.[0] ? tgImageUrl(p.image_file_ids[0]) : "");
  const contact = tgContactLink(p);
  const tel = p.shop_phone ? `tel:${p.shop_phone.replace(/[^+\d]/g, "")}` : null;

  return (
    <main className="min-h-screen bg-[#F6F7FB] text-slate-900">
      <div className="mx-auto max-w-4xl px-4 py-6 sm:px-6">
        <div className="flex items-center justify-between gap-3">
          <a href="/" className="inline-flex items-center gap-2 rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-black/5">← Zebo Market</a>
          <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="text-sm text-slate-500">Bot orqali sotish</a>
        </div>

        <div className="mt-5 grid gap-5 lg:grid-cols-[1.05fr_0.95fr]">
          <div className="overflow-hidden rounded-3xl bg-white ring-1 ring-black/5">
            <div className="aspect-[4/4] bg-slate-100">
              {img ? <img src={img} alt={`${p.brand} ${p.model}`} className="h-full w-full object-contain bg-white p-6" /> : <div className="flex h-full items-center justify-center text-slate-400">Rasm yo'q</div>}
            </div>
          </div>

          <div>
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">{p.brand}</p>
            <h1 className="mt-1 text-3xl font-bold tracking-tight">{p.model}</h1>
            <p className="mt-2 text-sm text-slate-500">{p.storage_gb ? `${p.storage_gb}GB` : ""}{p.ram_gb ? ` • ${p.ram_gb}GB RAM` : ""} • {p.condition === "NEW" ? "Yangi" : "B/U"}</p>

            <div className="mt-5 rounded-3xl bg-white p-5 ring-1 ring-black/5">
              <div className="text-sm text-slate-500">Narx</div>
              <div className="mt-1 text-3xl font-bold">{formatUZS(p.price_uzs)}</div>
              {p.price_usd ? <div className="mt-1 text-sm text-slate-500">{formatUSD(p.price_usd)}</div> : null}
            </div>

            <div className="mt-4 grid grid-cols-2 gap-3">
              <Info label="Batareya" value={p.battery_health ? `${p.battery_health}%` : "Ko'rsatilmagan"} />
              <Info label="IMEI" value={p.imei_registered === true ? "Toza/o'tgan" : p.imei_registered === false ? "Muammo bor" : "Ko'rsatilmagan"} />
              <Info label="Karobka/dok" value={p.has_box_docs ? "Bor" : "Ko'rsatilmagan"} />
              <Info label="Holat" value={p.condition === "NEW" ? "Yangi" : "B/U"} />
            </div>

            <div className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
              <div className="text-sm font-semibold">Do'kon</div>
              <div className="mt-2 text-sm text-slate-600 space-y-1.5">
                <div><span className="text-slate-500">Nomi:</span> {p.shop_name}</div>
                <div><span className="text-slate-500">Manzil:</span> {p.floor ? `${p.floor}-qavat` : ""} {p.shop_number}-do'kon</div>
                {p.shop_working_hours ? <div><span className="text-slate-500">Ish vaqti:</span> {p.shop_working_hours}</div> : null}
                {p.shop_phone ? <div><span className="text-slate-500">Tel:</span> {p.shop_phone}</div> : null}
              </div>
            </div>

            <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2">
              <a href={contact} target="_blank" rel="noreferrer" className="rounded-2xl bg-slate-900 px-4 py-3.5 text-center text-sm font-semibold text-white">Sotuvchiga yozish</a>
              {tel ? <a href={tel} className="rounded-2xl bg-white px-4 py-3.5 text-center text-sm font-semibold text-slate-900 ring-1 ring-black/10">Qo'ng'iroq qilish</a> : <a href="/" className="rounded-2xl bg-white px-4 py-3.5 text-center text-sm font-semibold text-slate-900 ring-1 ring-black/10">Bosh sahifa</a>}
            </div>

            <button onClick={async()=>{ try{ await createReport({phone_id:p.id, shop_id:p.shop_id, reason:"Noto'g'ri ma'lumot", details:""}); setMsg("Shikoyat yuborildi"); } catch { setMsg("Shikoyat yuborilmadi"); } }} className="mt-4 text-xs text-slate-500 underline underline-offset-4">Shikoyat qilish</button>
            {msg && <div className="mt-3 rounded-xl bg-slate-100 p-3 text-sm text-slate-700">{msg}</div>}
          </div>
        </div>
      </div>
    </main>
  );
}

function Info({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl bg-white p-4 ring-1 ring-black/5">
      <div className="text-xs text-slate-500">{label}</div>
      <div className="mt-1.5 text-sm font-semibold text-slate-900">{value}</div>
    </div>
  );
}
