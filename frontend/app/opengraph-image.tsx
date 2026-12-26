import { ImageResponse } from "next/og";

export const alt = "LeakyLedger: a wallet app that is meant to be broken";
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

// The card shown when the site is shared in chats and on social media.
export default function Image() {
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
          padding: "72px 84px",
          background: "linear-gradient(135deg, #1b1430 0%, #0b0d12 55%, #2a1f08 100%)",
          color: "#e8edf4",
          fontFamily: "sans-serif",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 22 }}>
          <div
            style={{
              width: 92,
              height: 66,
              borderRadius: 16,
              background: "linear-gradient(135deg, #ffc84a, #e89b1c)",
              display: "flex",
              alignItems: "center",
              justifyContent: "flex-end",
            }}
          >
            <div style={{ width: 40, height: 22, borderRadius: 11, background: "#0b0d12", marginRight: -4 }} />
          </div>
          <div style={{ fontSize: 44, fontWeight: 700 }}>LeakyLedger</div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", marginTop: 44, fontSize: 82, fontWeight: 800, lineHeight: 1.05 }}>
          <div>A wallet app that is</div>
          <div style={{ color: "#ffc84a" }}>meant to be broken.</div>
        </div>
        <div style={{ marginTop: 34, fontSize: 32, color: "#9aa4b2" }}>
          Your own sandbox. 12 scored challenges. Web and Android.
        </div>
        <div style={{ display: "flex", gap: 14, marginTop: 40, fontSize: 24 }}>
          {["IDOR", "SQL injection", "Forged JWT", "Stored XSS", "SSRF", "Mobile"].map((t) => (
            <div
              key={t}
              style={{ padding: "8px 18px", borderRadius: 999, border: "2px solid #262c38", background: "#141821", color: "#e8edf4" }}
            >
              {t}
            </div>
          ))}
        </div>
      </div>
    ),
    size,
  );
}
