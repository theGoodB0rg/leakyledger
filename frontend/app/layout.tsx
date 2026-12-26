import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";

const geistSans = Geist({ variable: "--font-geist-sans", subsets: ["latin"] });
const geistMono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  title: {
    default: "LeakyLedger — hack a fintech app (safely)",
    template: "%s · LeakyLedger",
  },
  description:
    "A realistic wallet app that is secretly a hands-on hacking range. Spin up your own sandbox, break broken access control, SQL injection, JWT and business-logic flaws, and score each one on the leaderboard. A security lab — no real money or data.",
  keywords: [
    "web security lab",
    "CTF",
    "pentest practice",
    "OWASP",
    "IDOR",
    "SQL injection",
    "JWT alg none",
    "fintech security",
  ],
  openGraph: {
    title: "LeakyLedger — hack a fintech app (safely)",
    description:
      "Spin up your own sandbox and break a realistic wallet: IDOR, SQLi, JWT, business-logic — scored and ranked. A security lab.",
    type: "website",
  },
  twitter: { card: "summary" },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${geistSans.variable} ${geistMono.variable} antialiased`}>
      <body className="min-h-full">{children}</body>
    </html>
  );
}
