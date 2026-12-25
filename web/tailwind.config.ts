import type { Config } from "tailwindcss";

export default {
  content: ["./src/**/*.{js,ts,jsx,tsx,mdx}"],
  theme: {
    extend: {
      colors: {
        tg: {
          bg: "var(--tg-theme-bg-color, #ffffff)",
          text: "var(--tg-theme-text-color, #111827)",
          hint: "var(--tg-theme-hint-color, #6b7280)",
          link: "var(--tg-theme-link-color, #2563eb)",
          button: "var(--tg-theme-button-color, #2563eb)",
          buttonText: "var(--tg-theme-button-text-color, #ffffff)",
          secondary: "var(--tg-theme-secondary-bg-color, #f3f4f6)",
        },
        brand: {
          50: "#eff6ff",
          500: "#2563eb",
          600: "#1d4ed8",
          700: "#1e40af",
        }
      },
      boxShadow: {
        card: "0 1px 2px rgba(0,0,0,0.06), 0 6px 16px rgba(0,0,0,0.04)"
      }
    },
  },
  plugins: [],
} satisfies Config;
