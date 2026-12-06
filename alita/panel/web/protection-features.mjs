// Protection Setup checklist logic. No DOM here, so node:test can run it.
//
// A "feature" is one switch the user sees (Captcha, Flood control, ...). Every
// feature owns a group of settings keys. A level (Basic / Balanced / High) only
// decides which switches start ON; the user can flip any switch afterwards.
// Captcha starts OFF in every level and in the custom level.

// master: the single setting that turns the feature on or off.
// off / on: that setting's value when the feature is OFF, and its fallback value
// when a level does not carry an ON value for it.
// Warnings have no master: OFF means "leave the current warning settings alone".
export const FEATURES = Object.freeze([
  { key: "captcha", label: "Captcha", hint: "Naye member ko pehle verify karna hoga.", master: "captcha.enabled", off: false, on: true },
  { key: "antiflood", label: "Flood control", hint: "Ek member ke bahut zyada messages par action.", master: "antiflood.limit", off: 0, on: 7 },
  { key: "warns", label: "Warnings", hint: "Warning limit aur action set hoga. OFF rakhoge to abhi ki settings waisi hi rahengi.", master: null },
  { key: "antiraid", label: "Raid protection", hint: "Ek saath bahut saare joins aaye to group ko bachata hai.", master: "antiraid.auto_threshold", off: 0, on: 15 },
  { key: "antispam", label: "Spam database", hint: "Known spammer join karte hi ban ho jata hai.", master: "antispam.spamdb_enabled", off: false, on: true },
  { key: "probation", label: "New member limits", hint: "Naye members shuru mein links aur forwards nahi bhej paate.", master: "antispam.probation_enabled", off: false, on: true },
  { key: "reports", label: "Reports", hint: "Members galat messages admins ko report kar sakte hain.", master: "reports.enabled", off: false, on: true },
]);

// Settings the custom-presets API accepts (see securityPresetModules in
// alita/panel/security_presets.go). Reports are not part of a saved preset.
const SAVABLE_MODULES = new Set(["captcha", "antiflood", "antispam", "antiraid", "warns", "nightmode"]);

export const MAX_CUSTOM_NAME = 32;

export function fieldGroup(key) {
  if (key.startsWith("captcha.")) return "captcha";
  if (key.startsWith("antiflood.")) return "antiflood";
  if (key.startsWith("warns.")) return "warns";
  if (key.startsWith("antiraid.")) return "antiraid";
  if (key.startsWith("antispam.probation_")) return "probation";
  if (key.startsWith("antispam.spamdb_")) return "antispam";
  if (key.startsWith("reports.")) return "reports";
  if (key.startsWith("nightmode.")) return "nightmode";
  return "other";
}

export function emptyFeatureStates() {
  return Object.fromEntries(FEATURES.map(feature => [feature.key, false]));
}

// Which switches a level starts with. Captcha is always OFF at the start.
export function defaultFeatureStates(values) {
  const states = emptyFeatureStates();
  for (const feature of FEATURES) {
    if (feature.key === "captcha") continue;
    if (feature.master) {
      states[feature.key] = Object.prototype.hasOwnProperty.call(values, feature.master) && values[feature.master] !== feature.off;
    } else {
      states[feature.key] = Object.keys(values).some(key => fieldGroup(key) === feature.key);
    }
  }
  return states;
}

export function enabledCount(states) {
  return FEATURES.filter(feature => states[feature.key]).length;
}

// buildTarget returns the exact settings to write for the chosen switches.
// base: the level's values. fallback: values used when base lacks a key (the
// Balanced values), so a switch the level starts OFF still gets sane details
// when the user turns it ON.
export function buildTarget(base, fallback, states, { nightModeOff = true } = {}) {
  const target = {};
  for (const feature of FEATURES) {
    if (!states[feature.key]) {
      if (feature.master) target[feature.master] = feature.off;
      continue;
    }
    const keys = new Set([...Object.keys(base), ...Object.keys(fallback)].filter(key => fieldGroup(key) === feature.key));
    for (const key of keys) {
      target[key] = Object.prototype.hasOwnProperty.call(base, key) ? base[key] : fallback[key];
    }
    if (feature.master && target[feature.master] === feature.off) target[feature.master] = feature.on;
    if (feature.master && target[feature.master] === undefined) target[feature.master] = feature.on;
  }
  if (nightModeOff) target["nightmode.enabled"] = false;
  return target;
}

// Only the settings a saved custom preset may hold.
export function presetPayload(target) {
  return Object.fromEntries(Object.entries(target).filter(([key]) => SAVABLE_MODULES.has(key.split(".")[0])));
}

export function cleanCustomName(value) {
  return String(value ?? "").trim().slice(0, MAX_CUSTOM_NAME);
}

// Plain words for the review summary.
export function summarize(states) {
  const on = [];
  const off = [];
  for (const feature of FEATURES) (states[feature.key] ? on : off).push(!states[feature.key] && !feature.master ? feature.label + " (abhi ki settings waisi hi)" : feature.label);
  return { on, off };
}
