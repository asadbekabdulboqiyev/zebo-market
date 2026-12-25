export default {
  async scheduled(event, env, ctx) {
    ctx.waitUntil(fetch('https://zebo-market.onrender.com/health').catch(()=>{}));
  },
  async fetch() { return new Response('ok'); }
}
