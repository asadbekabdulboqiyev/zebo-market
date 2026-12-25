import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  images: {
    remotePatterns: [
      { protocol: "https", hostname: "api.telegram.org" },
      { protocol: "https", hostname: "**" }
    ]
  },
  experimental: {
    optimizePackageImports: ["@telegram-apps/sdk-react"]
  }
};

export default nextConfig;
