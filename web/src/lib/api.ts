import type { Mall, Phone, SearchFilters, SearchResponse, Shop } from "@/types";

export function getApiBase(): string {
  if (typeof window !== "undefined") {
    const qp = new URLSearchParams(window.location.search).get("api");
    const ls = window.localStorage.getItem("zebo_api");
    if (qp) { window.localStorage.setItem("zebo_api", qp); return qp.replace(/\/+$/, ""); }
    if (ls) return ls.replace(/\/+$/, "");
  }
  return (process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080/api/v1").replace(/\/+$/, "");
}

export function getInitData(): string {
  if (typeof window === "undefined") return "";
  const tg = (window as any).Telegram?.WebApp;
  return tg?.initData || "";
}

async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers || {});
  headers.set("Content-Type", "application/json");
  const initData = getInitData();
  if (initData) headers.set("Authorization", `tma ${initData}`);
  const res = await fetch(`${getApiBase()}${path}`, { ...init, headers, cache: "no-store" });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export async function fetchMalls(): Promise<Mall[]> {
  const data = await apiFetch<{ items: Mall[] }>("/malls");
  return data.items || [];
}

export async function fetchShops(mall?: string): Promise<Shop[]> {
  const q = mall ? `?mall=${encodeURIComponent(mall)}` : "";
  const data = await apiFetch<{ items: Shop[] }>(`/shops${q}`);
  return data.items || [];
}

export async function fetchShopPhones(shopId: number): Promise<{ shop: Shop; items: Phone[]; total: number }> {
  return apiFetch<{ shop: Shop; items: Phone[]; total: number }>(`/shops/${shopId}/phones?limit=100`);
}

export async function searchPhones(filters: Partial<SearchFilters>, limit = 20, offset = 0): Promise<SearchResponse> {
  const params = new URLSearchParams();
  Object.entries(filters).forEach(([k, v]) => {
    if (v !== undefined && v !== null && String(v).trim() !== "") params.set(k, String(v));
  });
  params.set("limit", String(limit));
  params.set("offset", String(offset));
  return apiFetch<SearchResponse>(`/phones?${params.toString()}`);
}

export async function fetchPhone(id: number): Promise<Phone> {
  return apiFetch<Phone>(`/phones/${id}`);
}

export async function logSearch(query: string, filters: Partial<SearchFilters>, resultsCount: number): Promise<void> {
  try {
    await apiFetch("/search/log", {
      method: "POST",
      body: JSON.stringify({ query, filters, results_count: resultsCount }),
    });
  } catch {
    // non-critical
  }
}

export function formatUZS(v?: number | null): string {
  if (v === undefined || v === null) return "—";
  return new Intl.NumberFormat("uz-UZ").format(v) + " so'm";
}

export function formatUSD(v?: number | null): string {
  if (v === undefined || v === null) return "";
  return `$${new Intl.NumberFormat("en-US").format(v)}`;
}

export function tgImageUrl(fileId?: string): string {
  if (!fileId) return "";
  return `${getApiBase()}/tg/file/${encodeURIComponent(fileId)}`;
}

export async function createOrder(payload: {phone_id:number; name:string; phone:string; note?:string; delivery_type?:string}) {
  const initData = getInitData();
  const res = await fetch(`${getApiBase()}/orders`, {method:'POST', headers:{'Content-Type':'application/json', ...(initData?{'Authorization':`tma ${initData}`}:{})}, body: JSON.stringify(payload)});
  if(!res.ok) throw new Error(await res.text());
  return res.json();
}
export async function createReport(payload: {phone_id?:number; shop_id?:number; reason:string; details?:string}) {
  const initData = getInitData();
  const res = await fetch(`${getApiBase()}/reports`, {method:'POST', headers:{'Content-Type':'application/json', ...(initData?{'Authorization':`tma ${initData}`}:{})}, body: JSON.stringify(payload)});
  if(!res.ok) throw new Error(await res.text());
  return res.json();
}
export async function updateMyOrderStatus(id:number, status:string) {
  return authApiFetch<any>(`/me/shop/orders/${id}/status`, {method:'POST', body: JSON.stringify({status})});
}
export async function uploadMyImage(file: File) {
  const initData = getInitData();
  const fd = new FormData();
  fd.append('image', file);
  const res = await fetch(`${getApiBase()}/me/shop/upload`, {method:'POST', headers:{...(initData?{'Authorization':`tma ${initData}`}:{})}, body: fd});
  if(!res.ok) throw new Error(await res.text());
  return res.json();
}

export async function fetchMyShopOrders() {
  return authApiFetch<any>(`/me/shop/orders`);
}

export async function updateMyPhonePrice(id:number, price_usd:number) {
  return authApiFetch<any>(`/me/shop/phones/${id}/price`, {method:'POST', body: JSON.stringify({price_usd})});
}

export async function updateMyPhone(id:number, payload:any) {
  return authApiFetch<any>(`/me/shop/phones/${id}`, {method:'POST', body: JSON.stringify(payload)});
}

export async function updateMyShopProfile(payload:any) {
  return authApiFetch<any>(`/me/shop/profile`, {method:'POST', body: JSON.stringify(payload)});
}

export function tgContactLink(phone: Phone): string {
  if (phone.owner_tg_username) return `https://t.me/${phone.owner_tg_username}`;
  return `tg://user?id=${phone.owner_tg_id}`;
}

export async function fetchPromotions(): Promise<any[]> {
  try { const data = await apiFetch<{items:any[]}>("/promotions"); return data.items||[]; } catch { return []; }
}
export async function fetchSettings(): Promise<any> {
  try { return await apiFetch<any>("/settings"); } catch { return {banner_text:"", ticker_enabled:false}; }
}

async function authApiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const initData = getInitData();
  const res = await fetch(`${getApiBase()}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", "Authorization": `tma ${initData}`, ...(init?.headers || {}) },
    cache: "no-store",
  });
  if (!res.ok) throw new Error(await res.text());
  return res.json();
}

export async function fetchMyShop(): Promise<any> {
  return authApiFetch<any>("/me/shop");
}

export async function createMyPhone(payload: any): Promise<any> {
  return authApiFetch<any>("/me/shop/phones", { method: "POST", body: JSON.stringify(payload) });
}

export async function markMyPhoneSold(id: number): Promise<any> {
  return authApiFetch<any>(`/me/shop/phones/${id}/sold`, { method: "POST" });
}

export async function deleteMyPhone(id: number): Promise<any> {
  return authApiFetch<any>(`/me/shop/phones/${id}`, { method: "DELETE" });
}
