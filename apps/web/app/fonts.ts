import { Archivo, Newsreader } from "next/font/google";
import localFont from "next/font/local";

// Newsreader (voice) and Archivo (function) load from Google Fonts at build time.
export const newsreader = Newsreader({
  subsets: ["latin", "latin-ext"],
  axes: ["opsz"],
  style: ["normal", "italic"],
  variable: "--font-newsreader",
  display: "swap",
});

export const archivo = Archivo({
  subsets: ["latin", "latin-ext"],
  axes: ["wdth"],
  variable: "--font-archivo",
  display: "swap",
});

// Chivo Mono is self-hosted: the Google Fonts API strips its slashed zero, which registration numbers need.
// Subset and OFL licence are in ./fonts (DESIGN_SYSTEM §4.2).
export const chivoMono = localFont({
  src: "./fonts/ChivoMono-wght.woff2",
  weight: "100 900",
  variable: "--font-chivo-mono",
  display: "swap",
});
