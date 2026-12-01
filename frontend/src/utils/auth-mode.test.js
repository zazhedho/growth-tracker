import assert from "node:assert/strict";
import { test } from "node:test";
import { authModeHref, parseAuthMode } from "./auth-mode.js";

test("recognises signup and forgot links", () => {
  assert.equal(parseAuthMode(new URLSearchParams("mode=daftar")), "daftar");
  assert.equal(parseAuthMode(new URLSearchParams("mode=lupa")), "lupa");
});

test("defaults to login for missing, empty, or unknown modes", () => {
  for (const query of ["", "mode=", "mode=signup", "mode=unknown"]) {
    assert.equal(parseAuthMode(new URLSearchParams(query)), "login");
  }
});

test("writes the mode without changing the pathname or unrelated parameters", () => {
  const params = new URLSearchParams("view=all&mode=lupa&view=mine");
  assert.equal(authModeHref("/keluarga", params, "daftar"), "/keluarga?view=all&mode=daftar&view=mine");
  assert.equal(authModeHref("/akun", params, "login"), "/akun?view=all&view=mine");
  assert.equal(params.get("mode"), "lupa");
});

test("omits an empty query string on login", () => {
  assert.equal(authModeHref("/", new URLSearchParams("mode=daftar"), "login"), "/");
  assert.equal(authModeHref("/", new URLSearchParams(), "lupa"), "/?mode=lupa");
});
