import { randomBytes } from "node:crypto";
import { NextResponse } from "next/server";

export function proxy(request) {
  const nonce = randomBytes(16).toString("base64");
  const development = process.env.NODE_ENV === "development";
  const google = request.nextUrl.pathname === "/" && Boolean(process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID);
  const gsi = "https://accounts.google.com/gsi/";
  const csp = [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${development ? " 'unsafe-eval'" : ""}${google ? ` ${gsi}client` : ""}`,
    `style-src 'self' '${development ? "unsafe-inline" : "nonce-" + nonce}'${google ? ` ${gsi}style` : ""}`,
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

export const config = { matcher: ["/", "/keluarga", "/akun", "/reset-password"] };
