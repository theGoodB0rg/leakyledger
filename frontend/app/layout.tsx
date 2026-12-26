import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import Beacon from "@/components/Beacon";
import { SITE_URL } from "@/lib/site";

const geistSans = Geist({ variable: "--font-geist-sans", subsets: ["latin"] });
const geistMono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  alternates: { canonical: "/" },
  title: {
    default: "LeakyLedger — hack a fintech app (safely)",
    template: "%s · LeakyLedger",
  },
  description:
    "A realistic wallet app, on the web and on Android, that is secretly a hands-on hacking range. Spin up your own sandbox, break broken access control, SQL injection, JWT, business-logic and mobile flaws, and score each one on the leaderboard. A security lab: no real money or data.",
  keywords: [
    "web security lab",
    "CTF",
    "pentest practice",
    "OWASP",
    "IDOR",
    "SQL injection",
    "JWT alg none",
    "fintech security",
    "Android app security",
    "vulnerable app",
    "stored XSS",
    "SSRF",
  ],
  openGraph: {
    title: "LeakyLedger — hack a fintech app (safely)",
    description:
      "Spin up your own sandbox and break a realistic wallet on the web and on Android: IDOR, SQLi, JWT, XSS, SSRF and mobile flaws, scored and ranked. A security lab.",
    type: "website",
    url: "/",
    siteName: "LeakyLedger",
  },
  twitter: { card: "summary_large_image" },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${geistSans.variable} ${geistMono.variable} antialiased`}>
      <body className="min-h-full">
        {children}
        <Beacon />
      </body>
    </html>
  );
}
