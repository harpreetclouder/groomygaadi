import { Inter_Tight, JetBrains_Mono } from "next/font/google";

// Display & UI font inspired by OrderBlock: tight-tracked geometric sans-serif.
export const interTight = Inter_Tight({
  subsets: ["latin", "latin-ext"],
  weight: ["400", "500", "600", "700", "800"],
  variable: "--font-inter-tight",
  display: "swap",
});

// Technical readouts, numbers, prices, registration plates, and typewriter cursor alignment.
export const jetbrainsMono = JetBrains_Mono({
  subsets: ["latin", "latin-ext"],
  weight: ["400", "500", "600"],
  variable: "--font-jetbrains-mono",
  display: "swap",
});
