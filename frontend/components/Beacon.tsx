"use client";

import { usePathname } from "next/navigation";
import { useEffect, useRef } from "react";
import { API_BASE } from "@/lib/api";

// Tells the lab's own visit counter that a real browser is here, and reports
// moves between pages (which never reach the server as page loads). First-party,
// no third-party scripts; the server honours Do-Not-Track.
export default function Beacon() {
  const pathname = usePathname();
  const first = useRef(true);

  useEffect(() => {
    const url = API_BASE + "/api/collect" + (first.current ? "" : "?nav=" + encodeURIComponent(pathname));
    first.current = false;
    try {
      if (!navigator.sendBeacon?.(url)) void fetch(url, { method: "POST", keepalive: true, credentials: "include" });
    } catch {
      /* analytics must never break the page */
    }
  }, [pathname]);

  return null;
}
