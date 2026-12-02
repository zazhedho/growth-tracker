import { randomBytes } from "node:crypto";
import { NextResponse } from "next/server.js";

export function proxy(request) {
  const nonce = randomBytes(16).toString("base64");
  const development = process.env.NODE_ENV === "development";
  // Every workspace route can show the login form; only the reset page stays free of Google.
  const google = request.nextUrl.pathname !== "/reset-password" && Boolean(process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID);
  const gsi = "https://accounts.google.com/gsi/";
  const evalSource = development ? " 'unsafe-eval'" : "";
  const styleSource = development ? "unsafe-inline" : "nonce-" + nonce;
  const googleScript = google ? " " + gsi + "client" : "";
  const googleStyle = google ? " " + gsi + "style" : "";
  const csp = [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${evalSource}${googleScript}`,
    `style-src 'self' '${styleSource}'${googleStyle}`,
    // GIS sizes its button with inline style attributes, which a nonce cannot cover.
    ...(google ? ["style-src-attr 'unsafe-inline'", "img-src 'self' data:", `connect-src 'self' ${gsi}`, `frame-src ${gsi}`] : []),
    "object-src 'none'",
    "base-uri 'none'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
  const headers = new Headers(request.headers);
  headers.set("Content-Security-Policy", csp);
  headers.set("x-nonce", nonce);
  const response = NextResponse.next({ request: { headers } });
  response.headers.set("Content-Security-Policy", csp);
  response.headers.set("Referrer-Policy", "no-referrer");
  response.headers.set("X-Content-Type-Options", "nosniff");
  return response;
}

export const config = { matcher: ["/", "/imunisasi", "/keluarga", "/akun", "/reset-password"] };
