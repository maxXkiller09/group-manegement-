import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import {
  FEATURES, buildTarget, defaultFeatureStates, emptyFeatureStates, enabledCount, presetPayload, summarize, cleanCustomName,
} from "../web/protection-features.mjs";

const source = readFileSync(new URL("../web/screens/protection-setup.js", import.meta.url), "utf8");

// Pull the three real preset value maps out of the screen's source so the test
// checks what users get, not a copy.
async function loadPresets() {
  const start = source.indexOf("const PRESETS = {");
  const end = source.indexOf("// Fourth card:");
  const body = source.slice(start, end).replace("const PRESETS =", "return").trim().replace(/;\s*$/, "");
  const helper = 'const withNightModeDisabled = values => ({ ...values, "nightmode.enabled": false });';
  return new Function(helper + body)();
}

test("captcha starts OFF in Basic, Balanced and High", async () => {
  const presets = await loadPresets();
  for (const key of ["low", "balanced", "strict"]) {
    assert.equal(presets[key].values["captcha.enabled"], false, key);
    assert.equal(defaultFeatureStates(presets[key].values).captcha, false, key);
  }
});

test("levels start with the expected switches ON", async () => {
  const { low, balanced, strict } = await loadPresets();
  const on = states => Object.entries(states).filter(([, v]) => v).map(([k]) => k);
  assert.deepEqual(on(defaultFeatureStates(low.values)), ["antiflood", "warns", "reports"]);
  assert.deepEqual(on(defaultFeatureStates(balanced.values)), ["antiflood", "warns", "antispam", "probation", "reports"]);
  assert.deepEqual(on(defaultFeatureStates(strict.values)), ["antiflood", "warns", "antiraid", "antispam", "probation", "reports"]);
});

test("custom level starts with every switch OFF", () => {
  const states = emptyFeatureStates();
  assert.equal(enabledCount(states), 0);
  assert.equal(Object.keys(states).length, FEATURES.length);
});

test("user can turn Captcha ON from Balanced and gets real captcha details", async () => {
  const { balanced } = await loadPresets();
  const states = { ...defaultFeatureStates(balanced.values), captcha: true };
  const target = buildTarget(balanced.values, balanced.values, states);
  assert.equal(target["captcha.enabled"], true);
  assert.equal(target["captcha.mode"], "math");
  assert.equal(target["captcha.max_attempts"], 3);
  assert.equal(target["nightmode.enabled"], false);
});

test("user can turn a switch OFF and only its master setting is written", async () => {
  const { strict } = await loadPresets();
  const states = { ...defaultFeatureStates(strict.values), antiflood: false, antispam: false };
  const target = buildTarget(strict.values, strict.values, states);
  assert.equal(target["antiflood.limit"], 0);
  assert.equal(target["antispam.spamdb_enabled"], false);
  assert.equal("antiflood.action" in target, false);
  assert.equal("antispam.spamdb_cas" in target, false);
});

test("a switch a level starts OFF gets fallback details when turned ON", async () => {
  const { low, balanced } = await loadPresets();
  const states = { ...defaultFeatureStates(low.values), antispam: true, antiraid: true };
  const target = buildTarget(low.values, balanced.values, states);
  assert.equal(target["antispam.spamdb_enabled"], true);
  assert.equal(target["antispam.spamdb_action"], "ban");
  assert.equal(target["antiraid.auto_threshold"], 15);
});

test("OFF warnings leave the current warning settings alone", async () => {
  const { balanced } = await loadPresets();
  const target = buildTarget(balanced.values, balanced.values, { ...defaultFeatureStates(balanced.values), warns: false });
  assert.equal(Object.keys(target).some(key => key.startsWith("warns.")), false);
});

test("custom level writes only what the user switched, Night Mode untouched", async () => {
  const { balanced } = await loadPresets();
  const states = { ...emptyFeatureStates(), antiflood: true };
  const target = buildTarget({}, balanced.values, states, { nightModeOff: false });
  assert.equal(target["antiflood.limit"], 7);
  assert.equal(target["captcha.enabled"], false);
  assert.equal("nightmode.enabled" in target, false);
});

test("saved custom preset never carries Reports and stays within the API limit", async () => {
  const { balanced } = await loadPresets();
  const all = Object.fromEntries(FEATURES.map(feature => [feature.key, true]));
  const payload = presetPayload(buildTarget({}, balanced.values, all, { nightModeOff: false }));
  assert.equal(Object.keys(payload).some(key => key.startsWith("reports.")), false);
  assert.ok(Object.keys(payload).length >= 1 && Object.keys(payload).length <= 40);
});

test("custom name is trimmed and capped at 32 characters", () => {
  assert.equal(cleanCustomName("  Mera group  "), "Mera group");
  assert.equal(cleanCustomName("x".repeat(60)).length, 32);
  assert.equal(cleanCustomName(undefined), "");
});

test("summary lists ON and OFF switches in plain words", () => {
  const { on, off } = summarize({ ...emptyFeatureStates(), antiflood: true });
  assert.deepEqual(on, ["Flood control"]);
  assert.ok(off.includes("Captcha"));
  assert.ok(off.some(label => label.startsWith("Warnings")));
});

test("the screen offers the custom level and keeps the Night Mode wording", () => {
  assert.match(source, /Apni security banao/);
  assert.match(source, /Night Mode har preset mein OFF hoga/);
  assert.match(source, /Basic Security/);
  assert.match(source, /High Security/);
});
