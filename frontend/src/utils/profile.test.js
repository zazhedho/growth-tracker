import assert from "node:assert/strict";
import { test } from "node:test";
import { profileUpdate, showGooglePasswordHelp } from "./profile.js";

const saved = { name: "Nara Putri", email: "nara@example.test", phone: "628123456789" };

test("offers password setup help only for the Google login provider", () => {
  assert.equal(showGooglePasswordHelp({ ...saved, login_provider: "google" }), true);
  for (const entry of [null, false, saved, { ...saved, login_provider: "local" }]) {
    assert.equal(showGooglePasswordHelp(entry), false);
  }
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
