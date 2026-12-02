import assert from "node:assert/strict";
import { test } from "node:test";
import { needsFirstPassword, profileUpdate } from "./profile.js";

const saved = { name: "Nara Putri", email: "nara@example.test", phone: "628123456789" };
const google = { login_provider: "google", created_at: "2026-11-01T00:00:00Z" };

test("needs a first password when Google timestamps represent the same instant", () => {
  assert.equal(needsFirstPassword({ ...google, password_changed_at: "2026-11-01T07:00:00+07:00" }), true);
});

test("does not need a first password after a Google password change", () => {
  assert.equal(needsFirstPassword({ ...google, password_changed_at: "2026-11-02T00:00:00Z" }), false);
});

test("needs a first password only for the Google login provider", () => {
  for (const entry of [null, false, saved, { ...saved, login_provider: "local" }]) {
    assert.equal(needsFirstPassword(entry), false);
  }
  assert.equal(needsFirstPassword({ ...google, login_provider: "local", password_changed_at: google.created_at }), false);
});

test("needs a first password when the Google password timestamp is missing", () => {
  assert.equal(needsFirstPassword(google), true);
  assert.equal(needsFirstPassword({ ...google, password_changed_at: null }), true);
});

test("allows up to three seconds of timestamp skew in either direction", () => {
  assert.equal(needsFirstPassword({ ...google, password_changed_at: "2026-11-01T00:00:03Z" }), true);
  assert.equal(needsFirstPassword({ ...google, password_changed_at: "2026-10-31T23:59:57Z" }), true);
  assert.equal(needsFirstPassword({ ...google, password_changed_at: "2026-11-01T00:00:03.001Z" }), false);
});

test("omits unchanged profile fields and unrelated form values", () => {
  assert.deepEqual(profileUpdate(saved, {
    ...saved, email: "other@example.test", current_password: "example only",
  }), {});
});

test("sends only the changed name when the phone is blank or unchanged", () => {
  for (const phone of ["", "   ", saved.phone]) {
    assert.deepEqual(profileUpdate(saved, {
      name: "Nara Sari", phone, current_password: "example only",
    }), { name: "Nara Sari" });
  }
});

test("includes the current password only when adding or changing the phone", () => {
  for (const previousPhone of [undefined, saved.phone]) {
    assert.deepEqual(profileUpdate({ ...saved, phone: previousPhone }, {
      name: saved.name, phone: "081234567890", current_password: " example only ",
    }), { phone: "081234567890", current_password: " example only " });
  }
});

test("sends both changed fields together with the current password", () => {
  assert.deepEqual(profileUpdate(saved, {
    name: "Nara Sari", phone: "081234567890", current_password: "example only",
  }), { name: "Nara Sari", phone: "081234567890", current_password: "example only" });
});

test("treats the same phone in 08 or +62 form as unchanged", () => {
  assert.deepEqual(profileUpdate(saved, { phone: "08123456789" }), {});
  assert.deepEqual(profileUpdate(saved, { phone: "+628123456789" }), {});
});
