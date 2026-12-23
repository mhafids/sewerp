/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        matcha: {
          50: '#F2F7F0',
          100: '#EAF3E6',
          200: '#C8E0BE',
          300: '#9FC890',
          400: '#74AC62',
          500: '#558B47',
          600: '#3F6F34',
          700: '#2F5726',
          800: '#23421D',
          900: '#172B13',
        },
        sakura: {
          50: '#FFF5F7',
          100: '#FCE4EC',
          200: '#FAC9D8',
          300: '#F5A3BD',
          400: '#EC7FA0',
          500: '#D9537C',
          600: '#BE3862',
          700: '#9B2249',
          800: '#7D1D3D',
          900: '#5C142C',
        },
        domain: {
          iam: '#435246',
          crm: '#0284C7',
          ordering: '#3F6F34',
          production: '#D97706',
          qc: '#7C3AED',
          billing: '#059669',
          fulfillment: '#0D9488',
        },
      },
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', 'Inter', '-apple-system', 'BlinkMacSystemFont', '"Segoe UI"', 'sans-serif'],
        mono: ['"JetBrains Mono"', 'ui-monospace', 'SFMono-Regular', 'Menlo', 'Monaco', 'Consolas', 'monospace'],
      },
      minHeight: {
        floor: '48px',
      },
      minWidth: {
        floor: '48px',
      },
      zIndex: {
        60: '60',
      },
      boxShadow: {
        'acrylic-sm': 'inset 0 1px 0 rgba(255,255,255,0.85), 0 2px 10px rgba(23,43,19,0.05)',
        'acrylic-md': 'inset 0 1px 0 rgba(255,255,255,0.9), 0 8px 24px rgba(23,43,19,0.08)',
        'acrylic-lg': 'inset 0 1px 0 rgba(255,255,255,0.95), 0 20px 44px rgba(23,43,19,0.14)',
      },
    },
  },
  plugins: [
    // Varian untuk dokumen cetak: `thermal:` aktif saat kertas thermal/label
    // dipilih (58mm, 80mm, label), `mono:` saat mode hitam-putih.
    function ({ addVariant }) {
      addVariant('thermal', '.print-thermal &');
      addVariant('mono', '.print-mono &');
    },
  ],
};
