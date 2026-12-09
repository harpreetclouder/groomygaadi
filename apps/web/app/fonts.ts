import { Archivo, Newsreader } from "next/font/google";
import localFont from "next/font/local";

// CALIBRATED brand DNA (DESIGN_SYSTEM §4): Newsreader (editorial display) + Archivo (functional UI).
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
export const chivoMono = localFont({
  src: "./fonts/ChivoMono-wght.woff2",
  weight: "100 900",
  variable: "--font-chivo-mono",
  display: "swap",
});
