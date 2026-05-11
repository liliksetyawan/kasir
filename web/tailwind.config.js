/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        // shadcn-ish neutral surface palette so cards/buttons feel uniform
        // without pulling the full shadcn theme machinery.
        surface: {
          DEFAULT: 'hsl(0 0% 100%)',
          muted: 'hsl(220 14% 96%)',
          border: 'hsl(220 13% 91%)',
        },
        ink: {
          DEFAULT: 'hsl(222 47% 11%)',
          muted: 'hsl(215 16% 47%)',
        },
        brand: {
          DEFAULT: 'hsl(160 84% 39%)',
          fg: 'hsl(0 0% 100%)',
        },
      },
      fontFamily: {
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'monospace'],
      },
    },
  },
  plugins: [],
};
