import assert from "node:assert/strict";
import test from "node:test";

test("lists the four workspace routes in tab order", async () => {
  const { navigationItems } = await import("./navigation.js");
  assert.deepEqual(navigationItems.map(({ href, label }) => [href, label]), [
    ["/", "Catatan"], ["/imunisasi", "Imunisasi"], ["/keluarga", "Keluarga"], ["/akun", "Akun"],
  ]);
});

test("defaults to expanded and remembers the rail choice", async () => {
  const { readPreference, writePreference } = await import("./navigation.js");
  const entries = new Map();
  const browser = {
    localStorage: {
      getItem: (key) => entries.get(key),
      setItem: (key, value) => entries.set(key, value),
    },
  };
  assert.equal(readPreference(browser, "localStorage", "growth-sidebar"), null);
  writePreference(browser, "localStorage", "growth-sidebar", "collapsed");
  assert.equal(readPreference(browser, "localStorage", "growth-sidebar"), "collapsed");
  writePreference(browser, "localStorage", "growth-sidebar", "expanded");
  assert.equal(readPreference(browser, "localStorage", "growth-sidebar"), "expanded");
});

test("keeps storage optional when the getter or methods throw", async () => {
  const { readPreference, writePreference } = await import("./navigation.js");
  function blocked() { throw new Error("Storage blocked"); }
  const getterBlocked = { get localStorage() { return blocked(); } };
  const methodsBlocked = { localStorage: { getItem: blocked, setItem: blocked } };
  for (const browser of [getterBlocked, methodsBlocked]) {
    assert.equal(readPreference(browser, "localStorage", "growth-sidebar"), null);
    assert.doesNotThrow(() => writePreference(browser, "localStorage", "growth-sidebar", "collapsed"));
  }
});

test("reads and decodes the invitation token from the hash", async () => {
  const { invitationFromHash } = await import("./navigation.js");
  assert.equal(invitationFromHash("#undangan=ab%2Bc"), "ab+c");
  assert.equal(invitationFromHash("#undangan="), null);
  assert.equal(invitationFromHash("#bagian"), null);
});

test("treats used, expired, invalid and already-joined invitations as settled", async () => {
  const { invitationSettled } = await import("./navigation.js");
  assert.equal(invitationSettled(400), true);
  assert.equal(invitationSettled(409), true);
  assert.equal(invitationSettled(500), false);
  assert.equal(invitationSettled(undefined), false);
});
