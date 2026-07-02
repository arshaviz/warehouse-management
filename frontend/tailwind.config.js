/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      fontFamily: {
        sans: ["Geist", "ui-sans-serif", "system-ui", "sans-serif"],
        mono: ["Geist Mono", "ui-monospace", "monospace"],
      },
      colors: {
        // Signal Indigo accent (single accent per design guideline)
        brand: {
          DEFAULT: "#4F46E5",
          hover: "#4338CA",
        },
        rail: "#09090B", // sidebar Zinc-950
      },
    },
  },
  plugins: [],
};
