import type { MetadataRoute } from "next";
import { SITE_URL } from "@/lib/site";

// The landing page is for everyone; sandboxes are private scratch space and the
// API is not content, so crawlers are kept out of both.
export default function robots(): MetadataRoute.Robots {
  return {
    rules: { userAgent: "*", allow: "/", disallow: ["/t/", "/api/", "/stats"] },
    sitemap: `${SITE_URL}/sitemap.xml`,
  };
}
