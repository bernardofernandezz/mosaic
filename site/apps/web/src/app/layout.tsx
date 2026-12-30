import type { Metadata, Viewport } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import type { ReactNode } from "react";

import { MarkGradients } from "@/components/brand";

const sans = Geist({ variable: "--font-geist-sans", subsets: ["latin"] });
const mono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  // A link preview needs a full address, and only the host knows it.
  metadataBase: new URL(process.env.SITE_URL ?? "http://localhost:3001"),
  title: { default: "MOSAIC: see what your coding agents really use", template: "%s | MOSAIC" },
  description:
    "MOSAIC finds the coding agents on your machine and shows how much memory and CPU each one uses. One small program for Linux and Windows.",
  openGraph: { siteName: "MOSAIC", type: "website" },
  twitter: { card: "summary_large_image" },
};

export const viewport: Viewport = { themeColor: "#050507", colorScheme: "dark" };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html
      lang="en"
      className={`dark motion-safe:scroll-smooth ${sans.variable} ${mono.variable}`}
      data-scroll-behavior="smooth"
    >
      <body className="flex min-h-screen flex-col bg-ground font-sans antialiased">
        <MarkGradients />
        {children}
      </body>
    </html>
  );
}
