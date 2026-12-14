import assert from "node:assert/strict";
import test from "node:test";
import { googleLoginRequest, newLoginNonce } from "./oidc-nonce.js";

test("login nonce is a 22-character base64url value and changes between calls", () => {
  const first = newLoginNonce();
  const second = newLoginNonce();

  assert.match(first, /^[A-Za-z0-9_-]{22}$/);
  assert.match(second, /^[A-Za-z0-9_-]{22}$/);
  assert.notEqual(first, second);
});

test("login nonce encodes the injected 16 random bytes as base64url", () => {
  const nonce = newLoginNonce((bytes) => {
    bytes.forEach((_, index) => { bytes[index] = index; });
    return bytes;
  });

  assert.equal(nonce, "AAECAwQFBgcICQoLDA0ODw");
});

test("Google login request includes the ID token and nonce", () => {
  assert.deepEqual(googleLoginRequest("tok", "n1"), { id_token: "tok", nonce: "n1" });
});

test("login nonce uses the URL-safe alphabet and drops padding", () => {
  const random = (bytes) => bytes.map((_, index) => [0xfb, 0xff, 0xbf][index % 3]);

  assert.equal(newLoginNonce(random), "-_-_-_-_-_-_-_-_-_-_-w");
});
