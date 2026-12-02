import assert from "node:assert/strict";
import test from "node:test";
import { config, proxy } from "./proxy.js";

const policies = [
  ["development", false, "default-src 'self'; script-src 'self' 'nonce-NONCE' 'strict-dynamic' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"],
  ["development", true, "default-src 'self'; script-src 'self' 'nonce-NONCE' 'strict-dynamic' 'unsafe-eval' https://accounts.google.com/gsi/client; style-src 'self' 'unsafe-inline' https://accounts.google.com/gsi/style; style-src-attr 'unsafe-inline'; img-src 'self' data:; connect-src 'self' https://accounts.google.com/gsi/; frame-src https://accounts.google.com/gsi/; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"],
  ["production", false, "default-src 'self'; script-src 'self' 'nonce-NONCE' 'strict-dynamic'; style-src 'self' 'nonce-NONCE'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"],
  ["production", true, "default-src 'self'; script-src 'self' 'nonce-NONCE' 'strict-dynamic' https://accounts.google.com/gsi/client; style-src 'self' 'nonce-NONCE' https://accounts.google.com/gsi/style; style-src-attr 'unsafe-inline'; img-src 'self' data:; connect-src 'self' https://accounts.google.com/gsi/; frame-src https://accounts.google.com/gsi/; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"],
];

function withEnv(values, run) {
  const previous = Object.fromEntries(Object.keys(values).map((key) => [key, process.env[key]]));
  Object.assign(process.env, values);
  try {
    run();
  } finally {
    for (const [key, value] of Object.entries(previous)) {
      if (value === undefined) delete process.env[key];
      else process.env[key] = value;
    }
  }
}

for (const [environment, google, policy] of policies) {
  test(`pins CSP for ${environment} with Google ${google ? "on" : "off"}`, () => {
    withEnv({ NODE_ENV: environment, NEXT_PUBLIC_GOOGLE_CLIENT_ID: google ? "fixture-client" : "" }, () => {
      const response = proxy({ nextUrl: { pathname: "/" }, headers: new Headers() });
      const nonce = response.headers.get("x-middleware-request-x-nonce");
      assert.match(nonce, /^[A-Za-z0-9+/]{22}==$/);
      const expected = policy.replaceAll("NONCE", nonce);
      assert.equal(response.headers.get("Content-Security-Policy"), expected);
      assert.equal(response.headers.get("x-middleware-request-content-security-policy"), expected);
    });
  });
}

for (const pathname of ["/imunisasi", "/keluarga", "/akun"]) {
  test(`allows Google sign-in on ${pathname}, where a signed-out visitor sees the login form`, () => {
    withEnv({ NODE_ENV: "production", NEXT_PUBLIC_GOOGLE_CLIENT_ID: "fixture-client" }, () => {
      const csp = proxy({ nextUrl: { pathname }, headers: new Headers() }).headers.get("Content-Security-Policy");
      assert.match(csp, /script-src [^;]*https:\/\/accounts\.google\.com\/gsi\/client/);
      assert.match(csp, /frame-src https:\/\/accounts\.google\.com\/gsi\//);
    });
  });
}

test("matches the immunization workspace route", () => {
  assert.ok(config.matcher.includes("/imunisasi"));
});

test("keeps the reset page free of Google allowances", () => {
  withEnv({ NODE_ENV: "production", NEXT_PUBLIC_GOOGLE_CLIENT_ID: "fixture-client" }, () => {
    const csp = proxy({ nextUrl: { pathname: "/reset-password" }, headers: new Headers() }).headers.get("Content-Security-Policy");
    assert.doesNotMatch(csp, /accounts\.google\.com/);
  });
});
