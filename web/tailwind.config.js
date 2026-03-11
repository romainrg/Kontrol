/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        kontrol: {
          bg: '#0f172a',
          surface: '#1e293b',
          border: '#334155',
          hover: '#3b4a63',
          accent: '#3b82f6',
          'accent-hover': '#2563eb',
          'accent-dim': '#1d4ed8',
          text: '#f1f5f9',
          'text-muted': '#94a3b8',
          'text-dim': '#64748b',
          success: '#22c55e',
          warning: '#eab308',
          danger: '#ef4444',
          info: '#06b6d4',
        },
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', '-apple-system', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'monospace'],
      },
    },
  },
  plugins: [],
}
