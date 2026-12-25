"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import type { Mall, Phone, SearchFilters, Shop } from "@/types";
import { fetchMalls, fetchShopPhones, fetchShops, formatUSD, formatUZS, logSearch, searchPhones, tgContactLink, fetchPromotions, fetchSettings, fetchMyShop, createMyPhone, markMyPhoneSold, deleteMyPhone, tgImageUrl, createOrder, fetchMyShopOrders, updateMyPhonePrice, updateMyPhone, updateMyShopProfile, fetchPhone, createReport, updateMyOrderStatus, uploadMyImage } from "@/lib/api";

const DEFAULT_FILTERS: SearchFilters = {
  q: "",
  mall: "",
  brand: "",
  model: "",
  storage: "",
  condition: "",
  min_price: "",
  max_price: "",
  min_battery: "",
  sort: "vip",
};

const BRANDS = ["Apple", "Samsung", "Xiaomi", "Redmi", "POCO", "Honor", "Google", "Huawei"];
const STORAGES = ["64", "128", "256", "512", "1024"];

function useDebounced<T>(value: T, delay = 350) {
  const [v, setV] = useState(value);
  useEffect(() => { const t = setTimeout(() => setV(value), delay); return () => clearTimeout(t); }, [value, delay]);
  return v;
}
function tg() { if (typeof window === "undefined") return null; return (window as any).Telegram?.WebApp ?? null; }
function haptic(type: "light" | "medium" | "success" = "light") {
  const w = tg();
  try { if (type === "success") w?.HapticFeedback?.notificationOccurred?.("success"); else w?.HapticFeedback?.impactOccurred?.(type); } catch {}
}


const IconPhone = ({className="w-5 h-5"}:{className?:string}) => (
  <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8"><rect x="7" y="3" width="10" height="18" rx="2"/><path d="M10 17h4"/></svg>
);
const IconStore = ({className="w-5 h-5"}:{className?:string}) => (
  <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8"><path d="M3 9l1.5-4.5h15L21 9"/><path d="M3 9a2 2 0 104 0 2 2 0 104 0 2 2 0 104 0 2 2 0 104 0"/><path d="M5 11v8h14v-8"/><path d="M9 19v-5h6v5"/></svg>
);
const IconPlus = ({className="w-4 h-4"}:{className?:string}) => (
  <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8"><path d="M12 5v14M5 12h14"/></svg>
);
const IconSearch = ({className="w-4 h-4"}:{className?:string}) => (
  <svg className={className} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/></svg>
);
export default function HomePage() {
  const [malls, setMalls] = useState<Mall[]>([]);
  const [shops, setShops] = useState<Shop[]>([]);
  const [promos, setPromos] = useState<any[]>([]);
  const [banner, setBanner] = useState<string>("");
  const [tickerEnabled, setTickerEnabled] = useState<boolean>(true);
  const [showAdd, setShowAdd] = useState(false);
  const [myShop, setMyShop] = useState<any>(null);
  const [myPhones, setMyPhones] = useState<any[]>([]);
  const [addForm, setAddForm] = useState({brand:"", model:"", storage_gb:"", price_usd:"", condition:"USED", image_url:""});
  const [myOrders, setMyOrders] = useState<any[]>([]);
  const [editPhoneId, setEditPhoneId] = useState<number|null>(null);
  const [editPhone, setEditPhone] = useState<any>({});
  const [shopForm, setShopForm] = useState<any>({shop_name:"", phone_number:"", description:"", working_hours:"", map_url:""});
  const [showProfile, setShowProfile] = useState(false);
  const [addMsg, setAddMsg] = useState<string>("");
  const [filters, setFilters] = useState<SearchFilters>(DEFAULT_FILTERS);
  const [items, setItems] = useState<Phone[]>([]);
  const [total, setTotal] = useState(0);
  const [visibleCount, setVisibleCount] = useState(24);
  const [showSavedOnly, setShowSavedOnly] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showFilters, setShowFilters] = useState(false);
  const [selected, setSelected] = useState<Phone | null>(null);
  useEffect(()=>{ if(!selected?.id) return; try{ const ids=JSON.parse(localStorage.getItem("zebo_recent")||"[]").filter((x:number)=>x!==selected.id); ids.unshift(selected.id); localStorage.setItem("zebo_recent", JSON.stringify(ids.slice(0,12))); }catch{} },[selected?.id]);
  const [selectedShop, setSelectedShop] = useState<Shop | null>(null);
  const [shopPhones, setShopPhones] = useState<Phone[]>([]);
  const [shopLoading, setShopLoading] = useState(false);
  const debouncedQ = useDebounced(filters.q, 350);
  const lastLogged = useRef("");

  useEffect(() => {
    const w = tg();
    try {
      w?.ready?.(); w?.expand?.();
      const tp = w?.themeParams;
      if (tp) {
        const root = document.documentElement;
        const map: Record<string, string> = { bg_color: "--tg-theme-bg-color", text_color: "--tg-theme-text-color", hint_color: "--tg-theme-hint-color", link_color: "--tg-theme-link-color", button_color: "--tg-theme-button-color", button_text_color: "--tg-theme-button-text-color", secondary_bg_color: "--tg-theme-secondary-bg-color" };
        Object.entries(map).forEach(([k, css]) => { if (tp[k]) root.style.setProperty(css, tp[k]); });
      }
    } catch {}
  }, []);

  useEffect(() => { 
    fetchMalls().then(setMalls).catch(() => {}); 
    fetchShops().then(setShops).catch(() => {}); 
    try {
      const sp = new URLSearchParams(window.location.search);
      const q = sp.get('q') || ''; const brand = sp.get('brand') || ''; const mall = sp.get('mall') || '';
      if (q || brand || mall) setFilters(f=>({...f, q, brand, mall}));
      const pid = sp.get('phone');
      if (pid) { fetchPhone(Number(pid)).then(d=>{ if(d && d.id) setSelected(d); }).catch(()=>{}); }
      const sid = sp.get('shop');
      if (sid) { fetchShopPhones(Number(sid)).then(d=>{ if(d?.shop) { setSelectedShop(d.shop); setShopPhones(d.items||[]); } }).catch(()=>{}); }
    } catch {}
  }, []);
  const effectiveFilters = useMemo(() => ({ ...filters, q: debouncedQ }), [filters, debouncedQ]);

  useEffect(() => { setVisibleCount(24); }, [effectiveFilters]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true); setError(null);
    searchPhones(effectiveFilters, 40, 0)
      .then((res) => {
        if (cancelled) return;
        setItems(res.items || []); setTotal(res.total || 0);
        const key = JSON.stringify(effectiveFilters);
        if (debouncedQ && key !== lastLogged.current) { lastLogged.current = key; logSearch(debouncedQ, effectiveFilters, res.total || 0); }
      })
      .catch((e) => { if (!cancelled) setError(String(e.message || e)); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [effectiveFilters, debouncedQ]);

  function set<K extends keyof SearchFilters>(key: K, value: SearchFilters[K]) { setFilters((prev) => ({ ...prev, [key]: value })); }
  function resetFilters() { haptic("light"); setFilters((p) => ({ ...DEFAULT_FILTERS, q: p.q, sort: p.sort })); }

  const activeFilterCount = [filters.mall, filters.brand, filters.storage, filters.condition, filters.min_price, filters.max_price, filters.min_battery].filter(Boolean).length;
  async function openShop(shop: Shop) {
    haptic("light");
    setSelectedShop(shop);
    setShopLoading(true);
    try {
      const res = await fetchShopPhones(shop.id);
      setShopPhones(res.items || []);
      setSelectedShop(res.shop || shop);
    } catch {
      setShopPhones([]);
    } finally {
      setShopLoading(false);
    }
  }
  const brands = useMemo(() => {
    const fromItems = Array.from(new Set(items.map((i) => i.brand).filter(Boolean)));
    return Array.from(new Set([...BRANDS, ...fromItems]));
  }, [items]);

  async function openAddPanel() {
    setAddMsg("");
    setShowAdd(true);
    try {
      const data = await fetchMyShop();
      setMyShop(data.shop || null);
      setMyPhones(data.phones || []);
      if (data.shop) setShopForm({shop_name:data.shop.shop_name||"", phone_number:data.shop.phone_number||"", description:data.shop.description||"", working_hours:data.shop.working_hours||"", map_url:data.shop.map_url||""});
      try { const o = await fetchMyShopOrders(); setMyOrders(o.items || []); } catch {}
    } catch (e:any) {
      setMyShop(null);
      setMyPhones([]);
      setAddMsg("Telegram orqali oching (Mini App). Yoki botdan foydalaning: @zebomarket_bot");
    }
  }

  async function submitAddPhone(e: any) {
    e.preventDefault();
    setAddMsg("Saqlanmoqda...");
    try {
      await createMyPhone({
        brand: addForm.brand,
        model: addForm.model,
        storage_gb: Number(addForm.storage_gb || 0),
        price_usd: Number(addForm.price_usd || 0),
        condition: addForm.condition,
        image_url: addForm.image_url,
      });
      setAddMsg("E'lon qo'shildi.");
      setAddForm({brand:"", model:"", storage_gb:"", price_usd:"", condition:"USED", image_url:""});
      const data = await fetchMyShop();
      setMyShop(data.shop || null);
      setMyPhones(data.phones || []);
    } catch (err:any) {
      setAddMsg("Xatolik: " + (err?.message || "saqlanmadi"));
    }
  }

  return (
    <main className="min-h-screen bg-[#F6F7FB] text-slate-900 pb-24 sm:pb-0 overflow-x-hidden">
      {(
        <div className="border-b border-white/10 bg-[#0B1220] text-white">
          <div className="mx-auto max-w-7xl px-4 py-2.5 flex items-center gap-3 overflow-hidden">
            <span className="shrink-0 inline-flex items-center gap-1.5 rounded-full bg-rose-500/20 px-2.5 py-1 text-[10px] font-semibold tracking-wide text-rose-200 ring-1 ring-rose-400/20">
              <span className="h-1.5 w-1.5 rounded-full bg-rose-400 animate-pulse"></span>CHEGIRMA
            </span>
            <div className="relative flex-1 overflow-hidden">
              <div className="marquee whitespace-nowrap text-xs sm:text-sm text-slate-200/95">
                <span className="mr-10">{banner || "Zebo Market — eng yaxshi narxlar va chegirmalar"}</span>
                <span className="mr-10 text-rose-300">Bugun chegirma: tanlangan modellarda arzon narxlar</span>
                {promos.map((p:any)=> (
                  <span key={p.id} className="mr-10"><span className="text-white/40 mr-2">•</span>{p.shop_name ? p.shop_name + ": " : ""}{p.title}{p.discount_percent ? ` (-${p.discount_percent}%)` : ""}</span>
                ))}
                <span className="mr-10 text-white/40">•</span>
                <span className="mr-10">{banner || "Zebo Market — eng yaxshi narxlar va chegirmalar"}</span>
                <span className="mr-10 text-rose-300">Har kuni yangi takliflar</span>
                {promos.map((p:any)=> (
                  <span key={`dup-${p.id}`} className="mr-10"><span className="text-white/40 mr-2">•</span>{p.shop_name ? p.shop_name + ": " : ""}{p.title}{p.discount_percent ? ` (-${p.discount_percent}%)` : ""}</span>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}
      {/* Top bar */}
      <div className="sticky top-0 z-30 border-b border-black/5 bg-white/92 backdrop-blur-xl">
        <div className="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-gradient-to-br from-slate-900 to-slate-700 text-white shadow-sm">
              <span className="text-lg font-bold">Z</span>
            </div>
            <div>
              <div className="text-base font-bold leading-none tracking-tight">Zebo Market</div>
              <div className="mt-1 text-[11px] text-slate-500">Telefonlar marketi • Jizzax</div>
            </div>
          </div>
          <div className="hidden md:flex items-center gap-6 text-sm text-slate-600">
            <button onClick={()=>document.getElementById('phones')?.scrollIntoView({behavior:'smooth'})} className="hover:text-slate-900">Telefonlar</button>
            <button onClick={()=>document.getElementById('shops')?.scrollIntoView({behavior:'smooth'})} className="hover:text-slate-900">Do'konlar</button>
            <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="hover:text-slate-900">Telegram bot</a>
          </div>
          <button
            onClick={openAddPanel}
            className="rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-slate-800 shadow-sm"
          >
            + E'lon joylash
          </button>
        </div>
      </div>

      <div className="mx-auto max-w-7xl px-4 pb-24 pt-5 sm:px-6 sm:pt-8">
        {/* Hero */}
        <section className="overflow-hidden rounded-[34px] bg-[radial-gradient(ellipse_at_20%_20%,_#3b82f6_0%,_#132a52_28%,_#0b1220_62%,_#070d18_100%)] text-white shadow-[0_30px_90px_rgba(11,18,32,0.35)] ring-1 ring-white/10">
          <div className="grid gap-8 px-5 py-7 sm:px-8 sm:py-10 lg:grid-cols-[1.1fr_0.9fr] lg:items-center">
            <div>
              <div className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3 py-1.5 text-[11px] font-medium text-white/90 backdrop-blur">
                <span className="h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_0_6px_rgba(74,222,128,0.12)]"></span>
                Zebo Market • Jizzax telefon bozori
              </div>
              <h1 className="mt-5 max-w-3xl text-[34px] font-black tracking-tight sm:text-6xl sm:leading-[0.98]">
                Telefon bozori.
                <span className="block bg-gradient-to-r from-white to-white/60 bg-clip-text text-transparent">Endi onlayn va qulay.</span>
              </h1>
              <p className="mt-5 max-w-xl text-sm leading-7 text-white/72 sm:text-base">Real do'konlar. Real narxlar. Bir joyda qidiring, solishtiring va sotuvchi bilan bog'laning.</p>

              <div className="mt-7 rounded-2xl bg-white/95 p-2 shadow-2xl shadow-black/20 ring-1 ring-white/40">
                <div className="flex flex-col gap-2 sm:flex-row">
                  <div className="relative flex-1">
                    <span className="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-slate-400"><IconSearch className="w-4 h-4" /></span>
                    <input
                      value={filters.q}
                      onChange={(e) => set("q", e.target.value)}
                      placeholder="iPhone 15, Samsung S24, Redmi Note 13..."
                      className="w-full rounded-xl border border-slate-200 bg-white px-11 py-4 text-slate-900 outline-none placeholder:text-slate-400 focus:border-slate-300"
                    />
                  </div>
                  <button onClick={() => { haptic("light"); setShowFilters((v) => !v); }} className="rounded-xl bg-slate-900 px-6 py-4 text-sm font-semibold text-white hover:bg-slate-800 sm:min-w-[150px]">
                    Filtrlar {activeFilterCount ? `(${activeFilterCount})` : ""}
                  </button>
                </div>
              </div>

              <div className="mt-5 flex flex-wrap gap-2 text-xs text-white/80">
                {["Real do'konlar","Tekshirib olib ketish","1 klik aloqa","Bron qilish"].map(x=> (
                  <span key={x} className="rounded-full bg-white/10 px-3 py-1.5 ring-1 ring-white/10">{x}</span>
                ))}
              </div>
            </div>

            <div className="relative">
              <div className="absolute -inset-6 rounded-[40px] bg-blue-500/10 blur-3xl"></div>
              <div className="relative grid grid-cols-2 gap-3">
                <div className="rounded-3xl bg-white/10 p-5 ring-1 ring-white/10 backdrop-blur">
                  <div className="text-xs text-white/60">E'lonlar</div>
                  <div className="mt-2 text-4xl font-black">{total || items.length || 0}</div>
                  <div className="mt-2 text-xs text-white/60">aktiv takliflar</div>
                </div>
                <div className="rounded-3xl bg-white/10 p-5 ring-1 ring-white/10 backdrop-blur">
                  <div className="text-xs text-white/60">Do'konlar</div>
                  <div className="mt-2 text-4xl font-black">{shops.length || 0}</div>
                  <div className="mt-2 text-xs text-white/60">ishonchli sotuvchi</div>
                </div>
                <div className="col-span-2 rounded-3xl bg-gradient-to-r from-white/14 to-white/5 p-5 ring-1 ring-white/10 backdrop-blur">
                  <div className="flex items-center justify-between gap-4">
                    <div>
                      <div className="text-sm font-semibold">Bugun toping</div>
                      <div className="mt-1 text-xs text-white/65">iPhone, Samsung, Xiaomi va boshqalar</div>
                    </div>
                    <button onClick={()=>document.getElementById('phones')?.scrollIntoView({behavior:'smooth'})} className="rounded-xl bg-white px-4 py-2.5 text-sm font-semibold text-slate-900">Ko'rish</button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Trust strip */}
        <section className="mt-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
          {[["Keng tanlov","Ko'p do'konlar bir joyda"],["Shaffof narx","Narx va holat ko'rsatiladi"],["Tez aloqa","Telegram/qo'ng'iroq/bron"],["Mahalliy bozor","Zebo Jizzax do'konlari"]].map(([t,d])=> (
            <div key={t} className="rounded-2xl bg-white p-4 ring-1 ring-black/5 shadow-sm">
              <div className="text-sm font-semibold text-slate-900">{t}</div>
              <div className="mt-1 text-xs text-slate-500">{d}</div>
            </div>
          ))}
        </section>

        {/* Categories */}
        <section className="mt-6">
          <div className="flex items-end justify-between gap-3">
            <div>
              <h2 className="text-xl font-semibold tracking-tight">Kategoriyalar</h2>
              <p className="mt-1 text-sm text-slate-500">Tez tanlang va mos telefonlarni ko'ring</p>
            </div>
          </div>
          <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
            {[
              ["Apple","iPhone modellari"],
              ["Samsung","Galaxy seriyasi"],
              ["Xiaomi","Xiaomi / Redmi"],
              ["Yangi","NEW holat"],
              ["Arzon","Eng past narx"],
              ["Saqlangan","Sevimlilar"],
            ].map(([title,sub])=> (
              <button key={title} onClick={()=>{ haptic("light");
                if(title==="Yangi") { set("condition","NEW"); set("sort","newest"); }
                else if(title==="Arzon") { set("condition",""); set("sort","cheapest"); }
                else if(title==="Saqlangan") { setShowSavedOnly(v=>!v); }
                else { set("brand", title==="Xiaomi"?"Xiaomi":title); }
                document.getElementById('phones')?.scrollIntoView({behavior:'smooth'});
              }} className="rounded-2xl bg-white p-4 text-left ring-1 ring-black/5 shadow-sm hover:shadow-md transition">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-slate-100 text-slate-700"><IconPhone className="w-5 h-5"/></div>
                <div className="mt-3 text-sm font-semibold text-slate-900">{title}</div>
                <div className="mt-1 text-xs text-slate-500">{sub}</div>
              </button>
            ))}
          </div>
        </section>

        {/* Recently viewed */}
        {!showSavedOnly && (()=>{ let ids:number[]=[]; try{ ids=JSON.parse(localStorage.getItem("zebo_recent")||"[]"); }catch{} const recent = ids.map((id:number)=>items.find((x:any)=>x.id===id)).filter(Boolean).slice(0,4) as any[]; return recent.length>0 ? (
          <section className="mt-6">
            <div className="flex items-end justify-between gap-3">
              <div>
                <h2 className="text-xl font-semibold tracking-tight">Yaqinda ko'rilganlar</h2>
                <p className="mt-1 text-sm text-slate-500">Siz ko'rgan e'lonlar</p>
              </div>
            </div>
            <div className="mt-4 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
              {recent.map((p)=>(
                <button key={`recent-${p.id}`} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                  <ProductCard phone={p} />
                </button>
              ))}
            </div>
          </section>
        ) : null; })()}

        {/* New arrivals */}
        {!showSavedOnly && items.length > 0 && (
          <section className="mt-6">
            <div className="flex items-end justify-between gap-3">
              <div>
                <h2 className="text-xl font-semibold tracking-tight">Yangi kelganlar</h2>
                <p className="mt-1 text-sm text-slate-500">Oxirgi qo'shilgan e'lonlar</p>
              </div>
              <button onClick={()=>{ set("sort","newest"); document.getElementById('phones')?.scrollIntoView({behavior:'smooth'}); }} className="text-sm font-medium text-slate-700 underline underline-offset-4">Hammasi</button>
            </div>
            <div className="mt-4 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
              {[...items].sort((a:any,b:any)=> (new Date(b.created_at||0).getTime() - new Date(a.created_at||0).getTime())).slice(0,4).map((p)=>(
                <button key={`new-${p.id}`} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                  <ProductCard phone={p} />
                </button>
              ))}
            </div>
          </section>
        )}

        {/* Promo banners */}
        {(promos.length>0 || banner) && (
          <section className="mt-6 grid gap-3 lg:grid-cols-3">
            <div className="rounded-3xl bg-gradient-to-r from-amber-100 to-orange-50 p-5 ring-1 ring-amber-200/60 lg:col-span-2">
              <div className="text-xs font-semibold uppercase tracking-wide text-amber-800">Aksiya va takliflar</div>
              <div className="mt-2 text-2xl font-bold tracking-tight text-slate-900">{banner || "Eng yaxshi telefon takliflari"}</div>
              <p className="mt-2 text-sm text-slate-600">Do'konlar bo'yicha chegirma va top e'lonlarni kuzating.</p>
            </div>
            <div className="rounded-3xl bg-white p-5 ring-1 ring-black/5 shadow-sm">
              <div className="text-sm font-semibold text-slate-900">Bugun foydali</div>
              <div className="mt-3 space-y-2 text-sm text-slate-600">
                {(promos.slice(0,3).map((p:any)=> <div key={p.id} className="rounded-xl bg-slate-50 px-3 py-2">{p.shop_name ? `${p.shop_name}: ` : ""}{p.title}{p.discount_percent ? ` (-${p.discount_percent}%)`:""}</div>))}
                {promos.length===0 && <div className="rounded-xl bg-slate-50 px-3 py-2">Yangi e'lonlarni ko'rib chiqing</div>}
              </div>
            </div>
          </section>
        )}

        {/* Popular brands */}
        <section className="mt-6">
          <div className="flex items-end justify-between gap-3">
            <div>
              <h2 className="text-xl font-semibold tracking-tight">Mashhur brendlar</h2>
              <p className="mt-1 text-sm text-slate-500">Bir bosishda kerakli bo'limga o'ting</p>
            </div>
          </div>
          <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
            {["Apple","Samsung","Xiaomi","Redmi","Honor","Vivo"].map((b)=>{
              const count = items.filter((x:any)=>String(x.brand||"").toLowerCase()===b.toLowerCase()).length;
              return (
                <button key={b} onClick={()=>{ set("brand", b); document.getElementById('phones')?.scrollIntoView({behavior:'smooth'}); }} className="rounded-2xl bg-white p-4 text-left ring-1 ring-black/5 shadow-sm hover:shadow-md transition">
                  <div className="text-sm font-bold text-slate-900">{b}</div>
                  <div className="mt-1 text-xs text-slate-500">{count ? `${count} ta e'lon` : "Ko'rish"}</div>
                </button>
              );
            })}
          </div>
        </section>

        {/* Brand quick filters */}
        <section className="mt-5">
          <div className="flex gap-2 overflow-x-auto pb-1 no-scrollbar">
            <button
              onClick={() => { haptic("light"); set("brand", ""); }}
              className={`whitespace-nowrap rounded-full px-4 py-2 text-sm font-medium transition ${!filters.brand ? "bg-slate-900 text-white" : "bg-white text-slate-700 ring-1 ring-black/5 hover:bg-slate-50"}`}
            >
              Barchasi
            </button>
            <button onClick={()=>setShowSavedOnly(v=>!v)} className={`whitespace-nowrap rounded-full px-4 py-2 text-sm font-medium transition ${showSavedOnly ? "bg-emerald-600 text-white" : "bg-white text-slate-700 ring-1 ring-black/5 hover:bg-slate-50"}`}>Saqlanganlar</button>
            {brands.slice(0, 10).map((b) => (
              <button
                key={b}
                onClick={() => { haptic("light"); set("brand", filters.brand === b ? "" : b); }}
                className={`whitespace-nowrap rounded-full px-4 py-2 text-sm font-medium transition ${filters.brand === b ? "bg-slate-900 text-white" : "bg-white text-slate-700 ring-1 ring-black/5 hover:bg-slate-50"}`}
              >
                {b}
              </button>
            ))}
          </div>
        </section>

        {/* Filters panel */}
        {showFilters && (
          <section className="mt-4 rounded-3xl bg-white p-5 shadow-sm ring-1 ring-black/5">
            <div className="mb-4 flex items-center justify-between">
              <div>
                <h2 className="text-base font-semibold">Filtrlar</h2>
                <p className="mt-1 text-sm text-slate-500">Kerakli telefonni tezroq toping</p>
              </div>
              <button onClick={resetFilters} className="text-sm font-medium text-slate-700 underline underline-offset-4">Tozalash</button>
            </div>
            <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
              <Select label="Bozor" value={filters.mall} onChange={(v) => set("mall", v)} options={[["", "Barchasi"], ...malls.map(m => [m.slug, m.name] as [string,string])]} />
              <Select label="Brend" value={filters.brand} onChange={(v) => set("brand", v)} options={[["", "Barchasi"], ...BRANDS.map(b => [b,b] as [string,string])]} />
              <Select label="Xotira" value={filters.storage} onChange={(v) => set("storage", v)} options={[["", "Barchasi"], ...STORAGES.map(s => [s, s === "1024" ? "1TB" : `${s}GB`] as [string,string])]} />
              <Select label="Holati" value={filters.condition} onChange={(v) => set("condition", v)} options={[["","Barchasi"],["NEW","Yangi"],["USED","B/U"]]} />
              <Input label="Min narx (so'm)" value={filters.min_price} onChange={(v) => set("min_price", v)} placeholder="0" />
              <Input label="Max narx (so'm)" value={filters.max_price} onChange={(v) => set("max_price", v)} placeholder="50000000" />
              <Input label="Min batareya (%)" value={filters.min_battery} onChange={(v) => set("min_battery", v)} placeholder="85" />
              <Select label="Saralash" value={filters.sort} onChange={(v) => set("sort", v as any)} options={[["vip","TOP / tavsiya"],["cheapest","Eng arzon"],["newest","Eng yangi"]]} />
            </div>
          </section>
        )}

        {/* Sort + count */}
        <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="text-xl font-semibold tracking-tight">Mavjud telefonlar</h2>
            <p className="mt-1 text-sm text-slate-500">{loading ? "Yuklanmoqda..." : `${showSavedOnly ? "Saqlanganlar" : `${total} ta e'lon topildi`}`}{filters.brand ? ` • ${filters.brand}` : ""}{filters.mall ? ` • ${malls.find(m=>m.slug===filters.mall)?.name || "Bozor"}` : ""}</p>
          </div>
          <div className="flex gap-2 overflow-x-auto no-scrollbar">
            {([
              ["vip", "Tavsiya"],
              ["cheapest", "Eng arzon"],
              ["newest", "Eng yangi"],
            ] as const).map(([val, label]) => (
              <button key={val} onClick={() => { haptic("light"); set("sort", val); }}
                className={`whitespace-nowrap rounded-xl px-4 py-2 text-sm font-medium transition ${filters.sort === val ? "bg-white text-slate-900 shadow-sm ring-1 ring-black/10" : "text-slate-600 hover:bg-white"}`}>
                {label}
              </button>
            ))}
          </div>
        </div>
        {activeFilterCount > 0 && (
          <div className="mt-3 flex flex-wrap items-center gap-2">
            <span className="text-xs text-slate-500">Faol filtrlar:</span>
            {filters.brand && <button onClick={()=>set("brand","")} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">Brend: {filters.brand} ×</button>}
            {filters.mall && <button onClick={()=>set("mall","")} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">Bozor ×</button>}
            {filters.condition && <button onClick={()=>set("condition","")} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">{filters.condition==="NEW"?"Yangi":"B/U"} ×</button>}
            {filters.storage && <button onClick={()=>set("storage","")} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">{filters.storage}GB ×</button>}
            {(filters.min_price||filters.max_price) && <button onClick={()=>{set("min_price",""); set("max_price","");}} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">Narx ×</button>}
            {filters.min_battery && <button onClick={()=>set("min_battery","")} className="rounded-full bg-white px-3 py-1 text-xs ring-1 ring-black/10">Batareya {filters.min_battery}%+ ×</button>}
            <button onClick={resetFilters} className="text-xs font-medium text-slate-700 underline underline-offset-4">Tozalash</button>
          </div>
        )}

        {/* Error */}
        {error && (
          <div className="mt-4 rounded-2xl border border-red-100 bg-red-50 p-4 text-sm text-red-700">
            Xatolik: {error}
          </div>
        )}



        {/* Discounted */}
        {!showSavedOnly && items.filter((p:any)=>Number((p as any).discount_percent||0) > 0).slice(0,4).length > 0 && (
          <section className="mt-6">
            <div className="flex items-end justify-between gap-3">
              <div>
                <h2 className="text-xl font-semibold tracking-tight">Chegirmadagi takliflar</h2>
                <p className="mt-1 text-sm text-slate-500">Narxi tushgan yoki aksiya qo'yilgan e'lonlar</p>
              </div>
            </div>
            <div className="mt-4 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
              {items.filter((p:any)=>Number((p as any).discount_percent||0) > 0).slice(0,4).map((p)=>(
                <button key={`disc-${p.id}`} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                  <ProductCard phone={p} />
                </button>
              ))}
            </div>
          </section>
        )}

        {/* Cheapest */}
        {!showSavedOnly && items.length > 0 && (
          <section className="mt-6">
            <div className="flex items-end justify-between gap-3">
              <div>
                <h2 className="text-xl font-semibold tracking-tight">Eng arzon takliflar</h2>
                <p className="mt-1 text-sm text-slate-500">Budjetga mos variantlar</p>
              </div>
              <button onClick={()=>{ set("sort","cheapest"); document.getElementById('phones')?.scrollIntoView({behavior:'smooth'}); }} className="text-sm font-medium text-slate-700 underline underline-offset-4">Hammasi</button>
            </div>
            <div className="mt-4 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
              {[...items].sort((a:any,b:any)=>Number(a.price_uzs||a.price_usd*13000||0)-Number(b.price_uzs||b.price_usd*13000||0)).slice(0,4).map((p)=>(
                <button key={`cheap-${p.id}`} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                  <ProductCard phone={p} />
                </button>
              ))}
            </div>
          </section>
        )}

        {/* Recommended */}
        {!showSavedOnly && items.filter((p:any)=>p.is_vip).slice(0,4).length > 0 && (
          <section className="mt-6">
            <div className="flex items-end justify-between gap-3">
              <div>
                <h2 className="text-xl font-semibold tracking-tight">Tavsiya etiladi</h2>
                <p className="mt-1 text-sm text-slate-500">Top e'lonlar va diqqatga sazovor takliflar</p>
              </div>
            </div>
            <div className="mt-4 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
              {items.filter((p:any)=>p.is_vip).slice(0,4).map((p)=>(
                <button key={`rec-${p.id}`} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                  <ProductCard phone={p} />
                </button>
              ))}
            </div>
          </section>
        )}

        {/* Grid */}
        <section id="phones">
        {loading ? (
          <div className="mt-5 grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
            {[1,2,3,4,5,6].map((i) => <div key={i} className="h-[260px] sm:h-[340px] animate-pulse rounded-3xl bg-white ring-1 ring-black/5" />)}
          </div>
        ) : ((showSavedOnly ? items.filter((x:any)=>{ try { return (JSON.parse(localStorage.getItem("zebo_saved")||"[]") as number[]).includes(x.id);} catch { return false; } }) : items).length === 0) ? (
          <div className="mt-5 rounded-3xl bg-white p-10 text-center shadow-sm ring-1 ring-black/5">
            <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-100 text-slate-500"><IconPhone className="w-7 h-7"/></div>
            <h3 className="mt-4 text-lg font-semibold">{showSavedOnly ? "Saqlangan e'lonlar yo'q" : "Mos e'lon topilmadi"}</h3>
            <p className="mt-2 text-sm text-slate-500">{showSavedOnly ? "Yoqtirgan telefoningizni saqlab qo'ying." : "Filtrlarni kamaytiring yoki boshqa model yozing."}</p>
            <button onClick={()=>{ setShowSavedOnly(false); resetFilters(); }} className="mt-5 rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-medium text-white">Filtrlarni tozalash</button>
          </div>
        ) : (
          <>
          <div className="mt-5 grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4">
            {(showSavedOnly ? items.filter((x:any)=>{ try { return (JSON.parse(localStorage.getItem("zebo_saved")||"[]") as number[]).includes(x.id);} catch { return false; } }) : items).slice(0, visibleCount).map((p) => (
              <button key={p.id} onClick={() => { haptic("light"); setSelected(p); }} className="text-left">
                <ProductCard phone={p} />
              </button>
            ))}
          </div>
          {items.length > visibleCount && (
            <div className="mt-5 flex justify-center">
              <button onClick={() => setVisibleCount(c => c + 24)} className="rounded-2xl bg-white px-6 py-3 text-sm font-semibold text-slate-900 ring-1 ring-black/10 shadow-sm hover:bg-slate-50">
                Yana ko'rsatish
              </button>
            </div>
          )}
          </>
        )}
        </section>

        {/* Shops */}
        <section className="mt-12" id="shops">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <div className="inline-flex items-center gap-2 rounded-full bg-amber-50 px-3 py-1 text-xs font-medium text-amber-800 ring-1 ring-amber-200">★ Premium do'konlar vitrinasi</div>
              <h2 className="mt-3 text-2xl font-semibold tracking-tight">Do'konlar</h2>
              <p className="mt-1 max-w-2xl text-sm text-slate-500">Zebo savdo markazidagi ishonchli do'konlar. Har bir do'konning manzili, ish vaqti, telefoni va barcha telefonlari bitta joyda.</p>
            </div>
            <div className="text-sm text-slate-500">{shops.length} ta do'kon</div>
          </div>

          <div className="mt-5 flex gap-4 overflow-x-auto pb-2 no-scrollbar md:grid md:grid-cols-2 xl:grid-cols-3 md:overflow-visible">
            {shops.map((shop) => (
              <button key={shop.id} onClick={() => openShop(shop)} className="text-left min-w-[290px] md:min-w-0">
                <div className="group overflow-hidden rounded-3xl bg-white shadow-sm ring-1 ring-black/5 transition hover:-translate-y-0.5 hover:shadow-md">
                  <div className="relative h-28 bg-gradient-to-r from-slate-900 via-slate-800 to-slate-700">
                    {shop.cover_url ? <img src={shop.cover_url} alt={shop.shop_name} className="h-full w-full object-cover opacity-70" loading="lazy" decoding="async" /> : null}
                    <div className="absolute inset-0 bg-gradient-to-t from-black/35 to-transparent" />
                    <div className="absolute bottom-3 left-4 right-4 flex items-end justify-between gap-3">
                      <div>
                        <div className="text-white/80 text-[11px]">{shop.mall_name || "Zebo Savdo Markazi"}</div>
                        <div className="text-white font-semibold text-lg leading-tight">{shop.shop_name}</div>
                      </div>
                      <div className="flex gap-1.5">
                        {(shop.subscription_tier === 'PRO' || shop.subscription_tier === 'START') && <span className="rounded-full bg-amber-400/25 px-2.5 py-1 text-[11px] font-medium text-amber-100 backdrop-blur">Reklama</span>}
                        {shop.is_verified && <span className="rounded-full bg-white/20 px-2.5 py-1 text-[11px] font-medium text-white backdrop-blur">Tasdiqlangan</span>}
                      </div>
                    </div>
                  </div>
                  <div className="p-4">
                    <p className="text-sm text-slate-600 line-clamp-2 min-h-[40px]">{shop.description || "Telefonlar va aksessuarlar sotiladi."}</p>
                    <div className="mt-3 flex flex-wrap gap-2">
                      <span className="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-medium text-slate-700">{shop.floor ? `${shop.floor}-qavat` : "Qavat"} • {shop.shop_number}-do'kon</span>
                      <span className="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-medium text-slate-700">{shop.active_listings || 0} ta e'lon</span>
                      {shop.rating_avg ? <span className="rounded-full bg-amber-50 px-2.5 py-1 text-[11px] font-medium text-amber-800">★ {shop.rating_avg}</span> : null}
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3 text-sm gap-3">
                      <div className="min-w-0">
                        <div className="text-slate-500 truncate">{shop.working_hours || "09:00 - 21:00"}</div>
                        {shop.phone_number ? <div className="text-slate-700 font-medium mt-0.5">{shop.phone_number}</div> : null}
                      </div>
                      <span className="shrink-0 rounded-xl bg-slate-900 px-3 py-2 text-xs font-semibold text-white">Do'konni ko'rish</span>
                    </div>
                  </div>
                </div>
              </button>
            ))}
          </div>
        </section>

        {/* CTA */}
        <section className="mt-10 rounded-[28px] bg-white p-6 shadow-sm ring-1 ring-black/5 sm:p-8">
          <div className="flex flex-col gap-5 md:flex-row md:items-center md:justify-between">
            <div>
              <h3 className="text-2xl font-semibold tracking-tight">Sotuvchisiz? E'loningizni shu yerga qo'ying.</h3>
              <p className="mt-2 max-w-2xl text-sm leading-6 text-slate-600">
                Botga telefon ma'lumotini yuboring — e'lon avtomatik chiqadi. Ro'yxatdan o'tish, uzun forma yoki murakkab panel yo'q.
              </p>
            </div>
            <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="inline-flex items-center justify-center rounded-2xl bg-slate-900 px-6 py-3.5 text-sm font-semibold text-white hover:bg-slate-800">
              Telegram botga o'tish
            </a>
          </div>
        </section>

        <section className="mt-10 grid gap-3 lg:grid-cols-3">
          <div className="rounded-3xl bg-white p-6 ring-1 ring-black/5 shadow-sm">
            <div className="text-sm font-semibold text-slate-900">Real do'konlar</div>
            <p className="mt-2 text-sm leading-6 text-slate-600">E'lonlar Zebo bozori do'konlari bilan bog'langan. Joyini ko'rib, tekshirib olishingiz mumkin.</p>
          </div>
          <div className="rounded-3xl bg-white p-6 ring-1 ring-black/5 shadow-sm">
            <div className="text-sm font-semibold text-slate-900">Tez qaror</div>
            <p className="mt-2 text-sm leading-6 text-slate-600">Narx, xotira, batareya va holat bir joyda. Keraksiz qo'ng'iroqlarsiz oldindan tanlang.</p>
          </div>
          <div className="rounded-3xl bg-slate-900 p-6 text-white shadow-sm">
            <div className="text-sm font-semibold">Do'konmisiz?</div>
            <p className="mt-2 text-sm leading-6 text-white/75">Telefonlaringizni joylang, mijozlar sizni topasin.</p>
            <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="mt-4 inline-flex rounded-xl bg-white px-4 py-2.5 text-sm font-semibold text-slate-900">Botga kirish</a>
          </div>
        </section>

        {/* Footer */}
        <footer className="mt-12 rounded-[28px] bg-white p-6 sm:p-8 ring-1 ring-black/5 shadow-sm">
          <div className="grid gap-8 md:grid-cols-4">
            <div className="md:col-span-2">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-2xl bg-slate-900 text-white font-bold">Z</div>
                <div>
                  <div className="font-semibold text-slate-900">Zebo Market</div>
                  <div className="text-xs text-slate-500">Jizzax telefon bozori</div>
                </div>
              </div>
              <p className="mt-4 max-w-md text-sm leading-6 text-slate-600">Telefon narxlari, do'konlar va real e'lonlar — bitta qulay vitrinda. Xarid qilishdan oldin qurilmani joyida tekshiring.</p>
            </div>
            <div>
              <div className="text-sm font-semibold text-slate-900">Bo'limlar</div>
              <div className="mt-3 space-y-2 text-sm text-slate-600">
                <button onClick={()=>document.getElementById('phones')?.scrollIntoView({behavior:'smooth'})} className="block hover:text-slate-900">Telefonlar</button>
                <button onClick={()=>document.getElementById('shops')?.scrollIntoView({behavior:'smooth'})} className="block hover:text-slate-900">Do'konlar</button>
                <button onClick={openAddPanel} className="block hover:text-slate-900">E'lon joylash</button>
              </div>
            </div>
            <div>
              <div className="text-sm font-semibold text-slate-900">Aloqa</div>
              <div className="mt-3 space-y-2 text-sm text-slate-600">
                <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="block hover:text-slate-900">@zebomarket_bot</a>
                <div>Jizzax, Zebo savdo markazi</div>
                <div className="text-slate-400">© 2026 Zebo Market</div>
              </div>
            </div>
          </div>
        </footer>
      </div>

      <button onClick={()=>window.scrollTo({top:0,behavior:'smooth'})} className="fixed bottom-24 right-4 z-40 hidden sm:flex h-11 w-11 items-center justify-center rounded-full bg-white shadow-lg ring-1 ring-black/10 text-slate-700" aria-label="Yuqoriga">↑</button>

      {/* Mobile bottom bar */}
      <div className="fixed inset-x-0 bottom-0 z-40 border-t border-black/10 bg-white/95 backdrop-blur sm:hidden">
        <div className="mx-auto grid max-w-7xl grid-cols-3 gap-2 px-3 py-2 pb-[calc(env(safe-area-inset-bottom)+8px)]">
          <button onClick={()=>document.getElementById('phones')?.scrollIntoView({behavior:'smooth', block:'start'})} className="rounded-xl bg-slate-100 px-3 py-3 text-xs font-medium text-slate-800 flex items-center justify-center gap-1.5"><IconPhone className="w-4 h-4"/>Telefonlar</button>
          <button onClick={()=>document.getElementById('shops')?.scrollIntoView({behavior:'smooth', block:'start'})} className="rounded-xl bg-slate-100 px-3 py-3 text-xs font-medium text-slate-800 flex items-center justify-center gap-1.5"><IconStore className="w-4 h-4"/>Do'konlar</button>
          <button onClick={openAddPanel} className="rounded-xl bg-slate-900 px-3 py-3 text-xs font-medium text-white flex items-center justify-center gap-1.5"><IconPlus className="w-4 h-4"/>E'lon</button>
        </div>
      </div>

      {showAdd && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/40 p-0 sm:p-4" onClick={() => setShowAdd(false)}>
          <div className="w-full sm:max-w-lg rounded-t-3xl sm:rounded-3xl bg-white p-5 shadow-2xl max-h-[90vh] overflow-auto" onClick={(e)=>e.stopPropagation()}>
            <div className="flex items-center justify-between gap-3">
              <div>
                <div className="text-lg font-semibold">Do'kon paneli</div>
                <div className="text-xs text-slate-500">E'lonlar, profil, buyurtmalar</div>
              </div>
              <button onClick={()=>setShowAdd(false)} className="rounded-xl bg-slate-100 px-3 py-2 text-sm">Yopish</button>
            </div>

            {myShop ? (
              <div className="mt-4">
                <div className="rounded-2xl bg-slate-50 p-3 text-sm flex items-center justify-between gap-3">
                  <div>
                    <div className="font-medium">{myShop.shop_name}</div>
                    <div className="text-slate-500">Do'kon №{myShop.shop_number} • {myShop.active_listings} ta e'lon</div>
                  </div>
                  <button onClick={()=>setShowProfile(v=>!v)} className="rounded-lg bg-white border px-3 py-2 text-xs">Profil</button>
                </div>

                {showProfile && (
                  <div className="mt-3 grid grid-cols-1 gap-2 rounded-2xl border p-3">
                    <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Do'kon nomi" value={shopForm.shop_name} onChange={e=>setShopForm({...shopForm, shop_name:e.target.value})} />
                    <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Telefon" value={shopForm.phone_number} onChange={e=>setShopForm({...shopForm, phone_number:e.target.value})} />
                    <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Ish vaqti (09:00-21:00)" value={shopForm.working_hours} onChange={e=>setShopForm({...shopForm, working_hours:e.target.value})} />
                    <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Xarita linki" value={shopForm.map_url} onChange={e=>setShopForm({...shopForm, map_url:e.target.value})} />
                    <textarea className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Tavsif" value={shopForm.description} onChange={e=>setShopForm({...shopForm, description:e.target.value})} />
                    <button onClick={async()=>{ try{ await updateMyShopProfile(shopForm); setAddMsg("Profil saqlandi"); const d=await fetchMyShop(); setMyShop(d.shop||null);}catch(e:any){setAddMsg(e.message)} }} className="rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-medium text-white">Profilni saqlash</button>
                  </div>
                )}

                <form onSubmit={submitAddPhone} className="mt-4 grid grid-cols-2 gap-3">
                  <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Brend (Apple)" value={addForm.brand} onChange={e=>setAddForm({...addForm, brand:e.target.value})} />
                  <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Model (iPhone 13)" value={addForm.model} onChange={e=>setAddForm({...addForm, model:e.target.value})} />
                  <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Xotira (128)" value={addForm.storage_gb} onChange={e=>setAddForm({...addForm, storage_gb:e.target.value})} />
                  <input className="rounded-xl border px-3 py-2.5 text-sm" placeholder="Narx USD (350)" value={addForm.price_usd} onChange={e=>setAddForm({...addForm, price_usd:e.target.value})} />
                  <select className="rounded-xl border px-3 py-2.5 text-sm" value={addForm.condition} onChange={e=>setAddForm({...addForm, condition:e.target.value})}>
                    <option value="USED">Ishlatilgan</option>
                    <option value="NEW">Yangi</option>
                  </select>
                  <div className="col-span-2 space-y-2">
                    <input className="w-full rounded-xl border px-3 py-2.5 text-sm" placeholder="Rasm URL (ixtiyoriy)" value={addForm.image_url} onChange={e=>setAddForm({...addForm, image_url:e.target.value})} />
                    <label className="block rounded-xl border border-dashed px-3 py-2.5 text-xs text-slate-600 cursor-pointer hover:bg-slate-50">
                      Rasm yuklash (telefondan)
                      <input type="file" accept="image/*" className="hidden" onChange={async(e)=>{ const f=e.target.files?.[0]; if(!f) return; try{ setAddMsg("Rasm yuklanmoqda..."); const r=await uploadMyImage(f); const base=(process.env.NEXT_PUBLIC_API_BASE_URL || "https://zebo-api-proxy.jyhbd2yc9p.workers.dev/api/v1").replace(/\/$/,""); const full = r.image_url ? (String(r.image_url).startsWith("http") ? String(r.image_url) : base + String(r.image_url)) : ""; setAddForm((prev:any)=>({...prev, image_url: full || prev.image_url })); setAddMsg("Rasm yuklandi."); } catch(err:any){ setAddMsg("Rasm yuklanmadi: "+(err?.message||"xatolik")); } finally { (e.target as HTMLInputElement).value=""; } }} />
                    </label>
                  </div>
                  <button type="submit" className="col-span-2 rounded-xl bg-slate-900 px-4 py-3 text-sm font-medium text-white">E'lon qo'shish</button>
                </form>
                {addMsg && <div className="mt-3 text-sm text-slate-600">{addMsg}</div>}

                <div className="mt-5">
                  <div className="text-sm font-medium mb-2">E'lonlaringiz</div>
                  <div className="space-y-2">
                    {myPhones.slice(0,10).map((p:any)=>(
                      <div key={p.id} className="rounded-xl border px-3 py-2 text-sm">
                        <div className="flex items-center justify-between gap-2">
                          <div className="min-w-0">
                            <div className="font-medium truncate">{p.brand} {p.model} {p.storage_gb?`${p.storage_gb}GB`:""}</div>
                            <div className="text-xs text-slate-500">${p.price_usd} • {p.status}</div>
                          </div>
                          <div className="flex gap-1.5 shrink-0">
                            <button onClick={()=>{ setEditPhoneId(editPhoneId===p.id?null:p.id); setEditPhone({brand:p.brand||"", model:p.model||"", storage_gb:p.storage_gb||"", ram_gb:p.ram_gb||"", battery_health:p.battery_health||"", condition:p.condition||"USED", has_box_docs:!!p.has_box_docs, imei_registered:!!p.imei_registered, price_usd:p.price_usd||"", image_url:p.image_url||""}); }} className="rounded-lg bg-slate-100 px-2 py-1 text-xs text-slate-700">Tahrir</button>
                            <button onClick={async()=>{ try{ await markMyPhoneSold(p.id); const d=await fetchMyShop(); setMyPhones(d.phones||[]);}catch(e:any){setAddMsg(e.message)} }} className="rounded-lg bg-emerald-50 px-2 py-1 text-xs text-emerald-700">Sotildi</button>
                            <button onClick={async()=>{ if(!confirm("O'chirilsinmi?")) return; try{ await deleteMyPhone(p.id); const d=await fetchMyShop(); setMyPhones(d.phones||[]);}catch(e:any){setAddMsg(e.message)} }} className="rounded-lg bg-rose-50 px-2 py-1 text-xs text-rose-700">O'chirish</button>
                          </div>
                        </div>
                        {editPhoneId===p.id && (
                          <div className="mt-3 grid grid-cols-2 gap-2">
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.brand} onChange={e=>setEditPhone({...editPhone, brand:e.target.value})} placeholder="Brend" />
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.model} onChange={e=>setEditPhone({...editPhone, model:e.target.value})} placeholder="Model" />
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.storage_gb} onChange={e=>setEditPhone({...editPhone, storage_gb:e.target.value})} placeholder="Xotira GB" />
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.ram_gb} onChange={e=>setEditPhone({...editPhone, ram_gb:e.target.value})} placeholder="RAM GB" />
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.battery_health} onChange={e=>setEditPhone({...editPhone, battery_health:e.target.value})} placeholder="Batareya %" />
                            <input className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.price_usd} onChange={e=>setEditPhone({...editPhone, price_usd:e.target.value})} placeholder="Narx USD" />
                            <select className="rounded-lg border px-2.5 py-2 text-xs" value={editPhone.condition} onChange={e=>setEditPhone({...editPhone, condition:e.target.value})}>
                              <option value="USED">B/U</option><option value="NEW">Yangi</option>
                            </select>
                            <label className="flex items-center gap-2 text-xs px-1"><input type="checkbox" checked={!!editPhone.has_box_docs} onChange={e=>setEditPhone({...editPhone, has_box_docs:e.target.checked})} /> Karobka/dok</label>
                            <label className="flex items-center gap-2 text-xs px-1"><input type="checkbox" checked={!!editPhone.imei_registered} onChange={e=>setEditPhone({...editPhone, imei_registered:e.target.checked})} /> IMEI toza</label>
                            <input className="rounded-lg border px-2.5 py-2 text-xs col-span-2" value={editPhone.image_url||""} onChange={e=>setEditPhone({...editPhone, image_url:e.target.value})} placeholder="Rasm URL (https://...)" />
                            <button onClick={async()=>{ try{ await updateMyPhone(p.id,{...editPhone, storage_gb:Number(editPhone.storage_gb||0)||null, ram_gb:Number(editPhone.ram_gb||0)||null, battery_health:Number(editPhone.battery_health||0)||null, price_usd:Number(editPhone.price_usd||0)}); setEditPhoneId(null); const d=await fetchMyShop(); setMyPhones(d.phones||[]); setAddMsg("Saqlandi"); }catch(e:any){setAddMsg(e.message)} }} className="col-span-2 rounded-lg bg-slate-900 px-3 py-2 text-xs font-medium text-white">Saqlash</button>
                          </div>
                        )}
                      </div>
                    ))}
                    {myPhones.length===0 && <div className="text-xs text-slate-500">Hozircha e'lon yo'q.</div>}
                  </div>
                </div>

                <div className="mt-5">
                  <div className="text-sm font-medium mb-2">Buyurtmalar / bronlar</div>
                  <div className="space-y-2">
                    {myOrders.slice(0,10).map((o:any)=>(
                      <div key={o.id} className="rounded-xl border px-3 py-2 text-sm">
                        <div className="flex items-center justify-between gap-2">
                          <div className="font-medium">#{o.id} • Telefon ID: {o.phone_id}</div>
                          <span className="text-[11px] rounded-full bg-slate-100 px-2 py-0.5">{o.status}</span>
                        </div>
                        <div className="text-xs text-slate-500">{o.buyer_name || "Mijoz"} {o.buyer_phone ? `• ${o.buyer_phone}` : ""}</div>
                        {o.note ? <div className="text-xs text-slate-500 mt-1">{o.note}</div> : null}
                        <div className="mt-2 flex flex-wrap gap-1.5">
                          {[["ACCEPTED","Qabul"],["CONTACTED","Bog'landim"],["SOLD","Sotildi"],["CANCELLED","Bekor"]].map(([st,label])=> (
                            <button key={st} onClick={async()=>{ try{ await updateMyOrderStatus(o.id, st); const ord=await fetchMyShopOrders(); setMyOrders(ord.items||[]);}catch(e:any){ setAddMsg(e.message);} }} className="rounded-lg bg-slate-100 px-2 py-1 text-[11px] text-slate-700 hover:bg-slate-200">{label}</button>
                          ))}
                        </div>
                      </div>
                    ))}
                    {myOrders.length===0 && <div className="text-xs text-slate-500">Hozircha buyurtma yo'q.</div>}
                  </div>
                </div>
              </div>
            ) : (
              <div className="mt-4 rounded-2xl bg-slate-50 p-4 text-sm text-slate-600">
                <p>Bu bo'lim do'kon egalari uchun (Telegram Mini App orqali).</p>
                <p className="mt-2">Botga kiring va e'lonni matn ko'rinishida yuboring: <b>@zebomarket_bot</b></p>
                <a href="https://t.me/zebomarket_bot" target="_blank" rel="noreferrer" className="mt-3 inline-flex rounded-xl bg-slate-900 px-4 py-2.5 text-white">Botni ochish</a>
                {addMsg && <div className="mt-3 text-xs text-rose-600">{addMsg}</div>}
              </div>
            )}
          </div>
        </div>
      )}

      {selectedShop && (
        <ShopSheet
          shop={selectedShop}
          phones={shopPhones}
          loading={shopLoading}
          onClose={() => { haptic("light"); setSelectedShop(null); setShopPhones([]); }}
          onOpenPhone={(p) => { haptic("light"); setSelected(p); }}
        />
      )}
      {selected && <DetailSheet phone={selected} onClose={() => { haptic("light"); setSelected(null); }} />}
    </main>
  );
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/10 p-4 backdrop-blur">
      <div className="text-xs text-white/65">{label}</div>
      <div className="mt-2 text-2xl font-semibold">{value}</div>
    </div>
  );
}

function Select({ label, value, onChange, options }: { label: string; value: string; onChange: (v: string) => void; options: [string,string][] }) {
  return (
    <label className="text-sm">
      <span className="mb-1.5 block text-slate-500">{label}</span>
      <select value={value} onChange={(e) => onChange(e.target.value)} className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-3 text-slate-900 outline-none focus:border-slate-300">
        {options.map(([v,l]) => <option key={v+l} value={v}>{l}</option>)}
      </select>
    </label>
  );
}
function Input({ label, value, onChange, placeholder }: { label: string; value: string; onChange: (v: string) => void; placeholder?: string }) {
  return (
    <label className="text-sm">
      <span className="mb-1.5 block text-slate-500">{label}</span>
      <input value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} inputMode="numeric" className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-3 text-slate-900 outline-none placeholder:text-slate-400 focus:border-slate-300" />
    </label>
  );
}

function ProductCard({ phone: p }: { phone: Phone }) {
  const [saved, setSaved] = useState(false);
  useEffect(()=>{ try{ const ids=JSON.parse(localStorage.getItem("zebo_saved")||"[]"); setSaved(ids.includes(p.id)); }catch{} },[p.id]);
  function toggleSave(e:any){ e.preventDefault(); e.stopPropagation(); try{ const ids=JSON.parse(localStorage.getItem("zebo_saved")||"[]"); const next=ids.includes(p.id)?ids.filter((x:number)=>x!==p.id):[...ids,p.id]; localStorage.setItem("zebo_saved", JSON.stringify(next)); setSaved(next.includes(p.id)); }catch{} }
  return (
    <div className={`group relative overflow-hidden rounded-3xl bg-white shadow-[0_2px_12px_rgba(15,23,42,0.04)] ring-1 transition duration-200 hover:-translate-y-1 hover:shadow-[0_16px_40px_rgba(15,23,42,0.10)] ${p.is_vip ? "ring-amber-200" : "ring-slate-200/70"}`}>
      <div className="absolute left-3 top-3 z-10 flex gap-2">
        {p.is_vip && <div className="rounded-full bg-amber-100 px-2.5 py-1 text-[11px] font-semibold text-amber-800 shadow-sm">TOP</div>}
        {p.condition === "NEW" && <div className="rounded-full bg-emerald-100 px-2.5 py-1 text-[11px] font-semibold text-emerald-800 shadow-sm">Yangi</div>}
        {(p as any).discount_percent ? <div className="rounded-full bg-rose-500 px-2.5 py-1 text-[11px] font-semibold text-white shadow-sm">-{(p as any).discount_percent}%</div> : null}
      </div>
      <button onClick={toggleSave} aria-label="Saqlash" className={`absolute right-3 top-3 z-10 flex h-9 w-9 items-center justify-center rounded-full backdrop-blur ring-1 transition ${saved ? "bg-rose-500 text-white ring-rose-500" : "bg-white/90 text-slate-600 ring-black/10 hover:bg-white"}`}>
        <svg className="w-4 h-4" viewBox="0 0 24 24" fill={saved?"currentColor":"none"} stroke="currentColor" strokeWidth="1.8"><path d="M12 21s-7-4.4-9.3-8.1C.8 9.8 1.3 6.8 3.4 4.7 5.6 2.4 9.2 2.2 11.6 4.2c.2.1.3.3.4.4.1-.1.2-.3.4-.4 2.4-2 6-1.8 8.2.5 2.1 2.1 2.6 5.1.7 8.2C19 16.6 12 21 12 21z"/></svg>
      </button>
      <div className="aspect-[4/3] overflow-hidden bg-slate-100">
        {(p.image_url || (p.image_file_ids && p.image_file_ids[0])) ? (
          <img src={p.image_url || tgImageUrl(p.image_file_ids?.[0])} alt={`${p.brand} ${p.model}`} className="h-full w-full object-cover transition duration-500 group-hover:scale-[1.02]" loading="lazy" decoding="async" />
        ) : (
          <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-slate-100 to-slate-200">
            <div className="text-center">
              <div className="mx-auto text-slate-400 flex justify-center"><IconPhone className="w-12 h-12"/></div>
              <div className="mt-2 text-xs font-medium text-slate-500">{p.brand}</div>
            </div>
          </div>
        )}
      </div>
      <div className="p-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="text-xs font-medium uppercase tracking-wide text-slate-500">{p.brand}</p>
            <h3 className="mt-1 truncate text-lg font-semibold text-slate-900">{p.model}</h3>
            <p className="mt-1 text-sm text-slate-500">
              {p.storage_gb ? `${p.storage_gb}GB` : "Xotira ko'rsatilmagan"}{p.ram_gb ? ` • ${p.ram_gb}GB RAM` : ""} • {p.condition === "NEW" ? "Yangi" : "B/U"}
            </p>
          </div>
        </div>

        <div className="mt-3 flex flex-wrap gap-1.5">
          {p.battery_health ? <Badge>Batareya {p.battery_health}%</Badge> : null}
          {p.has_box_docs ? <Badge>Karobka/dok</Badge> : null}
          {p.imei_registered ? <Badge>IMEI toza</Badge> : null}
        </div>

        <div className="mt-4 border-t border-slate-100 pt-4">
          <div className="flex items-end justify-between gap-3">
            <div>
              <div className="text-[20px] font-extrabold tracking-tight text-slate-900">{formatUZS(p.price_uzs)}</div>
              {p.price_usd ? <div className="mt-0.5 text-xs text-slate-500">{formatUSD(p.price_usd)}</div> : null}
            </div>
            <div className="text-right">
              <div className="text-xs font-medium text-slate-700">{p.shop_name}</div>
              <div className="mt-0.5 text-[11px] text-slate-500">{p.floor ? `${p.floor}-qavat` : ""} {p.shop_number}-do'kon</div>
            </div>
          </div>
          <div className="mt-3 rounded-xl bg-slate-900 px-3 py-2.5 text-center text-xs font-semibold text-white group-hover:bg-slate-800">Ko'rish / Bron qilish</div>
        </div>
      </div>
    </div>
  );
}

function Badge({ children }: { children: React.ReactNode }) {
  return <span className="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-medium text-slate-700">{children}</span>;
}

function DetailSheet({ phone: p, onClose }: { phone: Phone; onClose: () => void }) {
  const contact = tgContactLink(p);
  const tel = p.shop_phone ? `tel:${p.shop_phone.replace(/[^+\d]/g, "")}` : null;
  const img = p.image_url || (p.image_file_ids && p.image_file_ids[0] ? tgImageUrl(p.image_file_ids[0]) : "");
  const [showOrder, setShowOrder] = useState(false);
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [note, setNote] = useState("");
  const [deliveryType, setDeliveryType] = useState("pickup");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [showReport, setShowReport] = useState(false);
  const [reportReason, setReportReason] = useState("Narx noto'g'ri");
  const [reportDetails, setReportDetails] = useState("");
  const [saved, setSaved] = useState(false);
  useEffect(()=>{ try{ const ids = JSON.parse(localStorage.getItem("zebo_saved")||"[]"); setSaved(ids.includes(p.id)); }catch{} },[p.id]);
  function toggleSave(){ try{ const ids = JSON.parse(localStorage.getItem("zebo_saved")||"[]"); const next = ids.includes(p.id)? ids.filter((x:number)=>x!==p.id): [...ids,p.id]; localStorage.setItem("zebo_saved", JSON.stringify(next)); setSaved(next.includes(p.id)); }catch{} }

  async function submitOrder(e:any){
    e.preventDefault();
    const cleanPhone = phone.replace(/[^\d+]/g, "");
    if (name.trim().length < 2) { setMsg("Ismingizni kiriting."); return; }
    if (cleanPhone.length < 9) { setMsg("Telefon raqamingizni to'g'ri kiriting."); return; }
    setBusy(true); setMsg("");
    try {
      await createOrder({phone_id: p.id, name: name.trim(), phone: cleanPhone, note, delivery_type: deliveryType});
      setMsg("So'rov yuborildi. Sotuvchi siz bilan bog'lanadi.");
      setShowOrder(false); setName(""); setPhone(""); setNote("");
    } catch(err:any) {
      setMsg("Xatolik: " + (err?.message || "yuborilmadi"));
    } finally { setBusy(false); }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-slate-900/40 p-0 backdrop-blur-[2px] sm:items-center sm:p-4" onClick={onClose}>
      <div className="max-h-[92vh] w-full max-w-3xl overflow-y-auto rounded-t-[28px] bg-[#F6F7FB] p-4 shadow-2xl sm:rounded-[28px] sm:p-6" onClick={(e) => e.stopPropagation()}>
        <div className="mx-auto mb-4 h-1.5 w-12 rounded-full bg-slate-300 sm:hidden" />
        <div className="grid gap-5 lg:grid-cols-[1.05fr_0.95fr]">
          <div className="overflow-hidden rounded-3xl bg-white ring-1 ring-black/5">
            <div className="aspect-[4/4] bg-slate-100">
              {img ? (
                <img src={img} alt={`${p.brand} ${p.model}`} className="h-full w-full object-contain bg-white p-6" />
              ) : (
                <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-slate-100 to-slate-200">
                  <div className="text-center">
                    <div className="mx-auto text-slate-400 flex justify-center"><IconPhone className="w-16 h-16"/></div>
                    <div className="mt-3 text-sm text-slate-500">{p.brand} {p.model}</div>
                  </div>
                </div>
              )}
            </div>
          </div>

          <div>
            <div className="flex items-start justify-between gap-4">
              <div>
                {p.is_vip && <span className="mb-2 inline-block rounded-full bg-amber-100 px-2.5 py-1 text-[11px] font-semibold text-amber-800">TOP e'lon</span>}
                <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">{p.brand}</p>
                <h2 className="mt-1 text-3xl font-bold tracking-tight text-slate-900">{p.model}</h2>
                <p className="mt-2 text-sm text-slate-500">{p.storage_gb ? `${p.storage_gb}GB` : "Xotira ko'rsatilmagan"}{p.ram_gb ? ` • ${p.ram_gb}GB RAM` : ""} • {p.condition === "NEW" ? "Yangi" : "Ishlatilgan (B/U)"}</p>
              </div>
              <button onClick={onClose} className="rounded-xl bg-white px-3 py-2 text-sm font-medium text-slate-700 ring-1 ring-black/5">Yopish</button>
            </div>

            <div className="mt-5 rounded-3xl bg-white p-5 ring-1 ring-black/5">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="text-sm text-slate-500">Narx</div>
                  <div className="mt-1 text-3xl font-bold text-slate-900">{formatUZS(p.price_uzs)}</div>
                  {p.price_usd ? <div className="mt-1 text-sm text-slate-500">{formatUSD(p.price_usd)}</div> : null}
                  {(p as any).discount_percent ? <div className="mt-2 inline-flex rounded-full bg-rose-50 px-2.5 py-1 text-xs font-semibold text-rose-700">Chegirma -{(p as any).discount_percent}%</div> : null}
                </div>
                <div className="rounded-2xl bg-emerald-50 px-3 py-2 text-right">
                  <div className="text-[11px] text-emerald-700">Mavjud</div>
                  <div className="text-sm font-semibold text-emerald-800">Bog'lanish mumkin</div>
                </div>
              </div>
            </div>

            <div className="mt-4 grid grid-cols-2 gap-3">
              <Info label="Batareya" value={p.battery_health ? `${p.battery_health}%` : "Ko'rsatilmagan"} />
              <Info label="Karobka/dok" value={p.has_box_docs ? "Bor" : "Ko'rsatilmagan"} />
              <Info label="IMEI" value={p.imei_registered === true ? "Toza/o'tgan" : p.imei_registered === false ? "Muammo bor" : "Ko'rsatilmagan"} />
              <Info label="Holat" value={p.condition === "NEW" ? "Yangi" : "B/U"} />
            </div>

            <div className="mt-4 rounded-3xl bg-white p-5 ring-1 ring-black/5">
              <div className="text-sm font-semibold text-slate-900">Do'kon ma'lumotlari</div>
              <div className="mt-3 space-y-1.5 text-sm text-slate-600">
                <div><span className="text-slate-500">Bozor:</span> {p.mall_name}</div>
                <div><span className="text-slate-500">Joylashuv:</span> {p.floor ? `${p.floor}-qavat` : "Qavat ko'rsatilmagan"}, {p.shop_number}-do'kon</div>
                <div><span className="text-slate-500">Do'kon:</span> {p.shop_name}</div>
                {p.shop_working_hours ? <div><span className="text-slate-500">Ish vaqti:</span> {p.shop_working_hours}</div> : null}
                {p.shop_phone ? <div><span className="text-slate-500">Telefon:</span> {p.shop_phone}</div> : null}
              </div>
              {p.shop_description ? <p className="mt-3 text-sm leading-6 text-slate-500">{p.shop_description}</p> : null}
              {p.shop_map_url ? <a className="mt-3 inline-flex text-sm font-medium text-slate-900 underline underline-offset-4" href={p.shop_map_url} target="_blank" rel="noreferrer">Xaritada ko'rish</a> : null}
            </div>

            <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2">
              <a href={contact} target="_blank" rel="noreferrer" onClick={() => haptic("medium")}
                className="rounded-2xl bg-slate-900 px-4 py-3.5 text-center text-sm font-semibold text-white hover:bg-slate-800">
                Sotuvchiga yozish
              </a>
              {tel ? (
                <a href={tel} onClick={() => haptic("medium")} className="rounded-2xl bg-white px-4 py-3.5 text-center text-sm font-semibold text-slate-900 ring-1 ring-black/10 hover:bg-slate-50">
                  Qo'ng'iroq qilish
                </a>
              ) : (
                <button onClick={() => setShowOrder(v=>!v)} className="rounded-2xl bg-white px-4 py-3.5 text-center text-sm font-semibold text-slate-900 ring-1 ring-black/10 hover:bg-slate-50">
                  Bron qilish
                </button>
              )}
            </div>
            <button onClick={() => setShowOrder(v=>!v)} className="mt-3 w-full rounded-2xl bg-emerald-600 px-4 py-3.5 text-center text-sm font-semibold text-white hover:bg-emerald-700">Bron qilish / Buyurtma</button>

            {showOrder && (
              <form onSubmit={submitOrder} className="mt-3 rounded-2xl bg-white p-4 ring-1 ring-black/5 space-y-3">
                <div>
                  <div className="text-sm font-semibold">Bron / buyurtma</div>
                  <p className="mt-1 text-xs text-slate-500">Raqamingizni qoldiring — sotuvchi siz bilan bog'lanadi.</p>
                </div>
                <input value={name} onChange={e=>setName(e.target.value)} placeholder="Ismingiz" className="w-full rounded-xl border border-slate-200 px-3 py-3 text-sm outline-none focus:border-slate-400" />
                <input value={phone} onChange={e=>setPhone(e.target.value)} placeholder="Telefon raqam (+998...)" inputMode="tel" className="w-full rounded-xl border border-slate-200 px-3 py-3 text-sm outline-none focus:border-slate-400" />
                <select value={deliveryType} onChange={e=>setDeliveryType(e.target.value)} className="w-full rounded-xl border border-slate-200 px-3 py-3 text-sm outline-none focus:border-slate-400">
                  <option value="pickup">O'zim olib ketaman</option>
                  <option value="delivery">Yetkazib berish</option>
                </select>
                <input value={note} onChange={e=>setNote(e.target.value)} placeholder="Izoh (ixtiyoriy)" className="w-full rounded-xl border border-slate-200 px-3 py-3 text-sm outline-none focus:border-slate-400" />
                <button disabled={busy} type="submit" className="w-full rounded-xl bg-slate-900 px-4 py-3 text-sm font-medium text-white disabled:opacity-60">{busy?"Yuborilmoqda...":"So'rov yuborish"}</button>
              </form>
            )}
            {msg && <div className="mt-3 rounded-xl bg-slate-100 p-3 text-sm text-slate-700">{msg}</div>}
            <div className="mt-3 grid grid-cols-2 gap-3">
              <button onClick={toggleSave} className="rounded-2xl bg-white px-4 py-3 text-center text-sm font-medium text-slate-700 ring-1 ring-black/10 hover:bg-slate-50">{saved ? "Saqlandi" : "Saqlab qo'yish"}</button>
              <button onClick={async()=>{ try{ const url = window.location.origin + '/phone?id=' + p.id; await navigator.clipboard.writeText(url); setMsg("Havola nusxalandi"); }catch{ setMsg("Havolani nusxalab bo'lmadi"); } }} className="rounded-2xl bg-white px-4 py-3 text-center text-sm font-medium text-slate-700 ring-1 ring-black/10 hover:bg-slate-50">Havolani nusxalash</button>
            </div>

            <p className="mt-4 text-xs leading-5 text-slate-500">E'lon ma'lumotlari sotuvchi tomonidan taqdim etilgan. Xarid oldidan qurilmani joyida tekshirish tavsiya etiladi.</p>
            <button onClick={()=>setShowReport(v=>!v)} className="mt-2 inline-block text-xs text-slate-500 underline underline-offset-4">E'lon haqida shikoyat qilish</button>
            {showReport && (
              <div className="mt-3 rounded-2xl bg-white p-4 ring-1 ring-black/5 space-y-3">
                <div className="text-sm font-semibold">Shikoyat</div>
                <select value={reportReason} onChange={e=>setReportReason(e.target.value)} className="w-full rounded-xl border px-3 py-2.5 text-sm">
                  <option>Narx noto'g'ri</option>
                  <option>Telefon sotilgan</option>
                  <option>Soxta ma'lumot</option>
                  <option>Firibgarlik shubhasi</option>
                  <option>Boshqa</option>
                </select>
                <input value={reportDetails} onChange={e=>setReportDetails(e.target.value)} placeholder="Qo'shimcha izoh (ixtiyoriy)" className="w-full rounded-xl border px-3 py-2.5 text-sm" />
                <button onClick={async()=>{ try{ await createReport({phone_id:p.id, shop_id:p.shop_id, reason:reportReason, details:reportDetails}); setMsg("Shikoyat yuborildi. Rahmat."); setShowReport(false); setReportDetails(""); } catch(e:any){ setMsg("Xatolik: "+(e?.message||"yuborilmadi")); } }} className="w-full rounded-xl bg-slate-900 px-4 py-3 text-sm font-medium text-white">Yuborish</button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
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

function ShopSheet({ shop, phones, loading, onClose, onOpenPhone }: { shop: Shop; phones: Phone[]; loading: boolean; onClose: () => void; onOpenPhone: (p: Phone) => void }) {
  const tel = shop.phone_number ? `tel:${shop.phone_number.replace(/[^\d+]/g, "")}` : null;
  const tgLink = "https://t.me/zebomarket_bot";
  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-slate-900/45 p-0 backdrop-blur-[2px] sm:items-center sm:p-4" onClick={onClose}>
      <div className="max-h-[94vh] w-full max-w-5xl overflow-y-auto rounded-t-[28px] bg-[#F6F7FB] shadow-2xl sm:rounded-[28px]" onClick={(e) => e.stopPropagation()}>
        <div className="mx-auto mt-3 mb-1 h-1.5 w-12 rounded-full bg-slate-300 sm:hidden" />
        {/* Header */}
        <div className="relative overflow-hidden bg-slate-900 text-white sm:rounded-t-[28px]">
          {shop.cover_url ? <img src={shop.cover_url} alt={shop.shop_name} className="absolute inset-0 h-full w-full object-cover opacity-35" /> : null}
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950/90 via-slate-900/75 to-slate-900/40" />
          <div className="relative px-5 py-6 sm:px-8 sm:py-8">
            <div className="flex items-start justify-between gap-4">
              <div className="flex items-start gap-4">
                <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-white/15 text-xl font-bold ring-1 ring-white/20 backdrop-blur">
                  {shop.shop_name.slice(0,1)}
                </div>
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    {shop.is_verified && <span className="rounded-full bg-emerald-400/20 px-2.5 py-1 text-[11px] font-semibold text-emerald-100 ring-1 ring-emerald-300/30">Tasdiqlangan do'kon</span>}
                    {shop.subscription_tier === "PRO" && <span className="rounded-full bg-amber-400/20 px-2.5 py-1 text-[11px] font-semibold text-amber-100 ring-1 ring-amber-300/30">PREMIUM</span>}
                    {shop.subscription_tier === "START" && <span className="rounded-full bg-sky-400/20 px-2.5 py-1 text-[11px] font-semibold text-sky-100 ring-1 ring-sky-300/30">START</span>}
                  </div>
                  <h2 className="mt-2 text-2xl font-bold tracking-tight sm:text-3xl">{shop.shop_name}</h2>
                  <p className="mt-2 max-w-2xl text-sm text-white/75">{shop.description || "Telefonlar, aksessuarlar va mobil qurilmalar. Ishonchli xizmat va real narxlar."}</p>
                </div>
              </div>
              <button onClick={onClose} className="rounded-xl bg-white/10 px-3 py-2 text-sm font-medium text-white ring-1 ring-white/15 hover:bg-white/15">Yopish</button>
            </div>

            <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
              <div className="rounded-2xl bg-white/10 p-3 ring-1 ring-white/10"><div className="text-[11px] text-white/60">Joylashuv</div><div className="mt-1 text-sm font-semibold">{shop.floor ? `${shop.floor}-qavat` : "Zebo"} • {shop.shop_number}-do'kon</div></div>
              <div className="rounded-2xl bg-white/10 p-3 ring-1 ring-white/10"><div className="text-[11px] text-white/60">Ish vaqti</div><div className="mt-1 text-sm font-semibold">{shop.working_hours || "09:00 - 21:00"}</div></div>
              <div className="rounded-2xl bg-white/10 p-3 ring-1 ring-white/10"><div className="text-[11px] text-white/60">E'lonlar</div><div className="mt-1 text-sm font-semibold">{shop.active_listings || phones.length} ta telefon</div></div>
              <div className="rounded-2xl bg-white/10 p-3 ring-1 ring-white/10"><div className="text-[11px] text-white/60">Reyting</div><div className="mt-1 text-sm font-semibold">★ {shop.rating_avg || "—"} <span className="text-white/60 font-normal">({shop.rating_count || 0})</span></div></div>
            </div>

            <div className="mt-5 flex flex-col gap-3 sm:flex-row">
              {tel && <a href={tel} className="inline-flex items-center justify-center rounded-2xl bg-white px-5 py-3 text-sm font-semibold text-slate-900 hover:bg-slate-100">Qo'ng'iroq qilish</a>}
              {shop.map_url && <a href={shop.map_url} target="_blank" rel="noreferrer" className="inline-flex items-center justify-center rounded-2xl bg-white/10 px-5 py-3 text-sm font-semibold text-white ring-1 ring-white/15 hover:bg-white/15">Xaritada ko'rish</a>}
              <a href={tgLink} target="_blank" rel="noreferrer" className="inline-flex items-center justify-center rounded-2xl bg-white/10 px-5 py-3 text-sm font-semibold text-white ring-1 ring-white/15 hover:bg-white/15">Telegram orqali yozish</a>
            </div>
          </div>
        </div>

        {/* Body */}
        <div className="p-5 sm:p-8">
          <div className="grid gap-4 lg:grid-cols-[1fr_320px]">
            <div>
              <div className="flex items-end justify-between gap-4">
                <div>
                  <h3 className="text-lg font-semibold text-slate-900">Do'kondagi telefonlar</h3>
                  <p className="mt-1 text-sm text-slate-500">Barcha mavjud e'lonlar — narx va holati bilan.</p>
                </div>
              </div>

              {loading ? (
                <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                  {[1,2,3,4].map(i => <div key={i} className="h-28 animate-pulse rounded-2xl bg-white ring-1 ring-black/5" />)}
                </div>
              ) : phones.length === 0 ? (
                <div className="mt-4 rounded-2xl bg-white p-6 text-sm text-slate-500 ring-1 ring-black/5">Hozircha aktiv e'lon yo'q.</div>
              ) : (
                <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                  {phones.map((p) => (
                    <button key={p.id} onClick={() => onOpenPhone(p)} className="flex gap-3 rounded-2xl bg-white p-3 text-left ring-1 ring-black/5 transition hover:shadow-sm">
                      <div className="h-20 w-20 shrink-0 overflow-hidden rounded-xl bg-slate-100">
                        {(p.image_url || p.image_file_ids?.[0]) ? <img src={p.image_url || tgImageUrl(p.image_file_ids?.[0])} alt={p.model} className="h-full w-full object-cover" loading="lazy" decoding="async" /> : <div className="flex h-full w-full items-center justify-center text-slate-400"><IconPhone className="w-8 h-8"/></div>}
                      </div>
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-sm font-semibold text-slate-900">{p.brand} {p.model}</div>
                        <div className="mt-0.5 text-xs text-slate-500">{p.storage_gb ? `${p.storage_gb}GB` : ""} {p.condition === "NEW" ? "• Yangi" : "• B/U"} {p.battery_health ? `• ${p.battery_health}%` : ""}</div>
                        <div className="mt-2 text-sm font-bold text-slate-900">{formatUZS(p.price_uzs)}</div>
                      </div>
                    </button>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-4">
              <div className="rounded-3xl bg-white p-5 ring-1 ring-black/5">
                <div className="text-sm font-semibold text-slate-900">Do'kon haqida</div>
                <div className="mt-3 space-y-2 text-sm text-slate-600">
                  <div><span className="text-slate-500">Nomi:</span> {shop.shop_name}</div>
                  <div><span className="text-slate-500">Bozor:</span> {shop.mall_name || "Zebo Savdo Markazi"}</div>
                  <div><span className="text-slate-500">Manzil:</span> {shop.floor ? `${shop.floor}-qavat` : "Qavat ko'rsatilmagan"}, {shop.shop_number}-do'kon</div>
                  <div><span className="text-slate-500">Ish vaqti:</span> {shop.working_hours || "09:00 - 21:00"}</div>
                  <div><span className="text-slate-500">Telefon:</span> {shop.phone_number || "Ko'rsatilmagan"}</div>
                  <div><span className="text-slate-500">Holat:</span> {shop.is_verified ? "Tasdiqlangan do'kon" : "Do'kon"}</div>
                </div>
              </div>

              <div className="rounded-3xl bg-slate-900 p-5 text-white">
                <div className="text-sm font-semibold">Nega shu do'kon?</div>
                <ul className="mt-3 space-y-2 text-sm text-white/80">
                  <li>• Real do'kon, real manzil</li>
                  <li>• Telefonlarni joyida ko'rib olish mumkin</li>
                  <li>• Narx va holat oldindan ko'rsatilgan</li>
                  <li>• To'g'ridan-to'g'ri sotuvchi bilan aloqa</li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
