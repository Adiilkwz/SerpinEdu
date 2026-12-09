import type { Metadata } from "next";
import { Manrope } from "next/font/google";
import type { ReactNode } from "react";
import "./globals.css";

// Manrope has Latin and Cyrillic letters, so English and Russian use one font (FR-UI-01).
// next/font downloads the font at build time and serves it from the application itself.
const manrope = Manrope({
  subsets: ["latin", "cyrillic"],
  variable: "--font-manrope",
  display: "swap",
});

export const metadata: Metadata = {
  title: "SerpinEdu",
};

// Root layout. The language of the page is set by the EN/RU routing (added later in DIP-30).
export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className={manrope.variable}>
      <body>{children}</body>
    </html>
  );
}
