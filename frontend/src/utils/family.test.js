import assert from "node:assert/strict";
import test from "node:test";
import { familyRoleLabel } from "./family.js";

test("family roles use Indonesian labels", () => {
  assert.equal(familyRoleLabel("owner"), "Pemilik");
  assert.equal(familyRoleLabel("member"), "Anggota");
});
