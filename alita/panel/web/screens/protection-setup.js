import { api } from "../api.js?v=2026.11.16-bootfix1";
import { registerBack, unregisterBack } from "../back.js?v=2026.11.17-backstack1";
import { createProtectionSetupState, backOneProtectionStep, withNightModeDisabled } from "../preset-state.mjs?v=2026.11.18-preset1";
import { clear, haptic, loading, onLeave, setHeader, showError, textElement, toast } from "../ui.js?v=2026.11.16-bootfix1";
import {
  FEATURES, MAX_CUSTOM_NAME, buildTarget, cleanCustomName, defaultFeatureStates, emptyFeatureStates,
  enabledCount, fieldGroup, presetPayload, summarize,
} from "../protection-features.mjs?v=2026.12.05-simple-setup1";

const PRESETS = {
  low: {
    label: "Basic Security",
    description: "Halki safety. Flood aur warnings ON, baaki aap chuno.",
    tone: "khula",
    values: withNightModeDisabled({
      "captcha.enabled": false,
      "antiflood.limit": 10, "antiflood.action": "tmute", "antiflood.action_time": 3600, "antiflood.delete_messages": false,
      "warns.limit": 5, "warns.mode": "tmute", "warns.action_time": 3600, "warns.expiry": 604800,
      "antiraid.auto_threshold": 0,
      "antispam.spamdb_enabled": false,
      "antispam.probation_enabled": false,
      "reports.enabled": true, "reports.mute_threshold": 0,
    }),
  },
  balanced: {
    label: "Balanced Security - Recommended",
    description: "Roz ke group ke liye best. Spam aur naye members par bhi nazar.",
    tone: "balanced",
    values: withNightModeDisabled({
      "captcha.enabled": false, "captcha.mode": "math", "captcha.timeout": 2, "captcha.action": "kick", "captcha.max_attempts": 3,
      "antiflood.limit": 7, "antiflood.action": "tmute", "antiflood.action_time": 3600, "antiflood.delete_messages": true,
      "warns.limit": 3, "warns.mode": "tmute", "warns.action_time": 3600, "warns.expiry": 604800,
      "antiraid.auto_threshold": 0,
      "antispam.spamdb_enabled": true, "antispam.spamdb_action": "ban", "antispam.spamdb_cas": true,
      "antispam.probation_enabled": true, "antispam.probation_time": 86400, "antispam.probation_messages": 5,
      "antispam.probation_min_length": 20, "antispam.probation_block_links": true,
      "antispam.probation_block_forwards": true, "antispam.probation_block_media": false,
      "antispam.probation_notice": false,
      "reports.enabled": true, "reports.mute_threshold": 0,
    }),
  },
  strict: {
    label: "High Security",
    description: "Sabse zyada protection. Raid protection bhi ON.",
    tone: "sakht",
    values: withNightModeDisabled({
      "captcha.enabled": false, "captcha.mode": "math", "captcha.timeout": 2, "captcha.action": "kick", "captcha.max_attempts": 2,
      "antiflood.limit": 5, "antiflood.action": "tmute", "antiflood.action_time": 21600, "antiflood.delete_messages": true,
      "warns.limit": 2, "warns.mode": "tmute", "warns.action_time": 21600, "warns.expiry": 259200,
      "antiraid.auto_threshold": 15,
      "antispam.spamdb_enabled": true, "antispam.spamdb_action": "ban", "antispam.spamdb_cas": true,
      "antispam.probation_enabled": true, "antispam.probation_time": 86400, "antispam.probation_messages": 5,
      "antispam.probation_min_length": 20, "antispam.probation_block_links": true,
      "antispam.probation_block_forwards": true, "antispam.probation_block_media": false,
      "antispam.probation_notice": false,
      "reports.enabled": true, "reports.mute_threshold": 0,
    }),
  },
};

// Fourth card: everything starts OFF and the user picks what they need.
const CUSTOM_LEVEL = {
  label: "Apni security banao",
  description: "Sab kuch band se shuru. Jo chahiye sirf wahi ON karo aur apna naam do.",
  tone: "custom",
};

// Exact declaration rights mirrored from alita/settings and
// alita/panel/permissions.go. The settings PATCH envelope additionally requires
// caller+bot admin for every field; RestrictUser adds caller can_restrict_members;
// Restrict adds both caller and bot can_restrict_members.
const FIELD_RIGHTS = Object.freeze({
  "nightmode.enabled": "AdminBot",
  "captcha.enabled": "AdminBot",
  "captcha.mode": "Admin",
  "captcha.timeout": "Admin",
  "captcha.action": "Admin",
  "captcha.max_attempts": "AdminBot",
  "antiflood.limit": "AdminBot",
  "antiflood.action": "AdminBot",
  "antiflood.action_time": "AdminBot",
  "antiflood.delete_messages": "AdminBot",
  "warns.limit": "AdminBot",
  "warns.mode": "AdminBot",
  "warns.action_time": "AdminBot",
  "warns.expiry": "AdminBot",
  "antiraid.auto_threshold": "AdminBot",
  "antispam.spamdb_enabled": "Admin",
  "antispam.spamdb_action": "Admin",
  "antispam.spamdb_cas": "Admin",
  "antispam.probation_enabled": "RestrictUser",
  "antispam.probation_time": "RestrictUser",
  "antispam.probation_messages": "RestrictUser",
  "antispam.probation_min_length": "RestrictUser",
  "antispam.probation_block_links": "RestrictUser",
  "antispam.probation_block_forwards": "RestrictUser",
  "antispam.probation_block_media": "RestrictUser",
  "antispam.probation_notice": "RestrictUser",
  "reports.enabled": "AdminBot",
  "reports.mute_threshold": "Restrict",
});

const GROUPS = [
  { key: "captcha", label: "CAPTCHA", description: "Naye members ki verification." },
  { key: "antiflood", label: "FLOOD", description: "Ek member ke message burst par control." },
  { key: "warns", label: "WARNINGS", description: "Warning threshold aur action." },
  { key: "antiraid", label: "ANTIRAID", description: "Tez aur unique joins par raid protection." },
  { key: "antispam", label: "SPAM DATABASE", description: "Known spammer database check." },
  { key: "probation", label: "PROBATION", description: "Naye members ke initial messages par limits." },
  { key: "reports", label: "REPORTS", description: "Member reports aur automatic mute threshold." },
  { key: "nightmode", label: "NIGHT MODE", description: "Preset apply karte waqt Night Mode OFF rahega." },
];

const LABELS = {
  "nightmode.enabled": "Night Mode",
  "captcha.enabled": "Captcha",
  "captcha.mode": "Captcha type",
  "captcha.timeout": "Answer time",
  "captcha.action": "Captcha fail action",
  "captcha.max_attempts": "Allowed attempts",
  "antiflood.limit": "Flood limit",
  "antiflood.action": "Flood action",
  "antiflood.action_time": "Flood action duration",
  "antiflood.delete_messages": "Delete flood messages",
  "warns.limit": "Warning limit",
  "warns.mode": "Warning action",
  "warns.action_time": "Warning action duration",
  "warns.expiry": "Warning expiry",
  "antiraid.auto_threshold": "Automatic raid threshold",
  "antispam.spamdb_enabled": "Spam DB check",
  "antispam.spamdb_action": "Listed member action",
  "antispam.spamdb_cas": "CAS database",
  "antispam.probation_enabled": "New-member probation",
  "antispam.probation_time": "Probation time",
  "antispam.probation_messages": "Probation messages",
  "antispam.probation_min_length": "Minimum message length",
  "antispam.probation_block_links": "Block links during probation",
  "antispam.probation_block_forwards": "Block forwards during probation",
  "antispam.probation_block_media": "Block media during probation",
  "antispam.probation_notice": "Probation notice",
  "reports.enabled": "Reports",
  "reports.mute_threshold": "Report auto-mute threshold",
};

function indexFields(data) {
  const map = new Map();
  for (const module of data.modules || []) {
    for (const field of module.fields || []) map.set(module.key + "." + field.key, field);
  }
  return map;
}

function same(left, right) {
  if (Array.isArray(left) && Array.isArray(right)) {
    return left.length === right.length && left.every((value, index) => value === right[index]);
  }
  return left === right;
}

function duration(seconds) {
  if (!Number.isInteger(seconds) || seconds < 0) return "Unavailable";
  if (seconds === 0) return "0 sec";
  const parts = [];
  for (const [label, size] of [["d", 86400], ["h", 3600], ["m", 60], ["s", 1]]) {
    if (seconds >= size) {
      parts.push(Math.floor(seconds / size) + label);
      seconds %= size;
    }
  }
  return parts.join(" ");
}

function showValue(key, value) {
  if (value === null || value === undefined) return "Unavailable";
  if (typeof value === "boolean") return value ? "ON" : "OFF";
  if (key === "captcha.timeout") return value + " min";
  if (key === "antiflood.limit") return value === 0 ? "OFF" : value + " messages";
  if (key === "antiraid.auto_threshold") return value === 0 ? "OFF" : value + " joins / 60 sec";
  if (key === "reports.mute_threshold") return value === 0 ? "OFF" : value + " reports";
  if (key === "antispam.probation_time" || key === "antiflood.action_time" ||
      key === "warns.action_time" || key === "warns.expiry" ||
      key === "antiraid.raid_time" || key === "antiraid.raid_action_time") {
    return value === 0 && key === "warns.expiry" ? "Never" : duration(value);
  }
  if (key === "antispam.probation_messages") return value + " messages";
  if (key === "antispam.probation_min_length") return value + " characters";
  if (key === "antiflood.action" || key === "warns.mode" || key === "captcha.action" || key === "antispam.spamdb_action") {
    const labels = { tmute: "Timed mute", mute: "Mute", kick: "Kick", tban: "Timed ban", ban: "Permanent ban", log: "Log only" };
    return labels[value] || String(value);
  }
  if (key === "captcha.mode") return value === "math" ? "Math" : String(value);
  return String(value);
}

function lessProtection(key, before, after) {
  if (typeof before === "boolean" && typeof after === "boolean") {
    if (before && !after && [
      "nightmode.enabled", "captcha.enabled", "antiflood.delete_messages", "antispam.spamdb_enabled",
      "antispam.spamdb_cas", "antispam.probation_enabled", "antispam.probation_block_links",
      "antispam.probation_block_forwards", "antispam.probation_block_media", "reports.enabled",
    ].includes(key)) return true;
  }
  if (key === "antiflood.limit") {
    const current = Number(before);
    const next = Number(after);
    return current > 0 && (next === 0 || next > current);
  }
  if (["warns.limit", "captcha.timeout", "captcha.max_attempts", "antispam.probation_messages", "antispam.probation_min_length"].includes(key)) {
    return Number(after) > Number(before) && ["warns.limit", "captcha.timeout", "captcha.max_attempts"].includes(key) ||
      Number(after) < Number(before) && ["antispam.probation_messages", "antispam.probation_min_length"].includes(key);
  }
  if (key === "antispam.probation_time") return Number(before) > 0 && Number(after) < Number(before);
  if (key === "antiraid.auto_threshold") {
    return Number(before) > 0 && (Number(after) === 0 || Number(after) > Number(before));
  }
  if (key === "reports.mute_threshold") return Number(before) > 0 && Number(after) === 0;
  if (key === "warns.expiry") {
    return Number(after) > 0 && (Number(before) === 0 || Number(after) < Number(before));
  }
  if (["antiflood.action_time", "warns.action_time"].includes(key)) {
    return Number(before) > 0 && Number(after) < Number(before);
  }
  if (key === "captcha.action") {
    const strength = { mute: 1, kick: 2, ban: 3 };
    return strength[before] !== undefined && strength[after] !== undefined && strength[after] < strength[before];
  }
  if (key === "antispam.spamdb_action") {
    const strength = { log: 1, mute: 2, ban: 3 };
    return strength[before] !== undefined && strength[after] !== undefined && strength[after] < strength[before];
  }
  if (["antiflood.action", "warns.mode"].includes(key)) {
    const strength = { tmute: 1, mute: 2, kick: 3, tban: 4, ban: 5 };
    return strength[before] !== undefined && strength[after] !== undefined && strength[after] < strength[before];
  }
  return false;
}

function svgIcon(kind) {
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "2");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  svg.classList.add("ng-setup-svg", "ng-setup-svg-" + kind);

  if (kind === "check" || kind === "cross") {
    const circle = document.createElementNS(ns, "circle");
    circle.setAttribute("cx", "12");
    circle.setAttribute("cy", "12");
    circle.setAttribute("r", "9");
    const path = document.createElementNS(ns, "path");
    path.setAttribute("d", kind === "check" ? "m8 12 2.5 2.5L16 9" : "m9 9 6 6m0-6-6 6");
    svg.append(circle, path);
  } else if (kind === "info") {
    const circle = document.createElementNS(ns, "circle");
    circle.setAttribute("cx", "12");
    circle.setAttribute("cy", "12");
    circle.setAttribute("r", "9");
    const line = document.createElementNS(ns, "path");
    line.setAttribute("d", "M12 11v5m0-8h.01");
    svg.append(circle, line);
  } else {
    const path = document.createElementNS(ns, "path");
    path.setAttribute("d", "M12 3 19 6v5c0 4.5-3 8-7 10-4-2-7-5.5-7-10V6l7-3Z");
    svg.append(path);
  }
  return svg;
}

function sectionLabel(text) {
  return textElement("h3", text, "ng-tool-section-label ng-setup-section-label");
}

function glassCard() {
  const card = document.createElement("section");
  card.className = "ng-tool-card ng-setup-glass";
  return card;
}

function actionButton(label, variant, onClick, disabled = false) {
  const button = textElement("button", label, variant + " ng-setup-action");
  button.type = "button";
  button.disabled = disabled;
  if (disabled) button.setAttribute("aria-disabled", "true");
  button.addEventListener("click", onClick);
  return button;
}

function actionBar(root, buttons, stacked = false) {
  const bar = document.createElement("div");
  bar.className = "ng-setup-actionbar" + (stacked ? " stacked" : "");
  bar.setAttribute("role", "group");
  bar.setAttribute("aria-label", "Wizard actions");
  for (const item of buttons) bar.append(actionButton(item.label, item.variant, item.onClick, item.disabled));
  root.append(bar);
  return bar;
}

function statusRow(title, detail, ok) {
  const row = document.createElement("div");
  row.className = "ng-setup-access-row" + (ok === null ? " is-unknown" : "");
  row.append(svgIcon(ok === null ? "info" : ok ? "check" : "cross"));
  const copy = document.createElement("span");
  copy.className = "ng-setup-access-copy";
  copy.append(textElement("strong", title, "ng-setup-access-title"), textElement("span", detail, "ng-setup-muted"));
  row.append(copy);
  return row;
}

function levelIcon(tone) {
  const icon = document.createElement("span");
  icon.className = "ng-tool-icon ng-setup-level-icon tone-" + tone;
  icon.append(svgIcon("shield"));
  return icon;
}

function descriptionFor(key, value) {
  const descriptions = {
    "captcha.enabled": value ? "Naye members ko verify karna hoga." : "Captcha verification band rahega.",
    "captcha.mode": "Verification ka sawal kis type ka hoga.",
    "captcha.timeout": "Member ko verification ke liye itna waqt milega.",
    "captcha.action": "Verification fail hone par ye action hoga.",
    "captcha.max_attempts": "Member ko itni attempts milengi.",
    "antiflood.action": "Message limit cross hone par ye action hoga.",
    "antiflood.action_time": "Flood action itni der tak rahega.",
    "antiflood.delete_messages": value ? "Flood burst ke messages delete honge." : "Flood messages auto-delete nahi honge.",
    "warns.limit": "Itni warnings par configured action trigger hoga.",
    "warns.mode": "Warning limit poori hone par ye action hoga.",
    "warns.action_time": "Warning action itni der tak rahega.",
    "warns.expiry": "Warnings is duration ke baad expire hongi.",
    "antiraid.auto_threshold": value === 0 ? "Automatic raid trigger band rahega." : value + " unique joins in 60 seconds par raid trigger hoga.",
    "antispam.spamdb_enabled": value ? "New members ko selected spam database se check kiya jayega." : "Spam database check band rahega.",
    "antispam.spamdb_action": "Database mein listed member par ye action hoga.",
    "antispam.spamdb_cas": value ? "CAS database check hoga." : "CAS database check nahi hoga.",
    "antispam.probation_enabled": value ? "Naye members probation rules follow karenge." : "Probation band rahega.",
    "antispam.probation_time": "Member itne samay tak probation mein rahega.",
    "antispam.probation_messages": "Itne qualifying messages ke baad probation complete hoga.",
    "antispam.probation_min_length": "Probation message ki minimum length.",
    "antispam.probation_block_links": value ? "Probation mein links block honge." : "Probation mein links allowed honge.",
    "antispam.probation_block_forwards": value ? "Probation mein forwards block honge." : "Probation mein forwards allowed honge.",
    "antispam.probation_block_media": value ? "Probation mein media block hoga." : "Probation mein media allowed hoga.",
    "antispam.probation_notice": value ? "Member ko probation notice milega." : "Probation notice nahi bheja jayega.",
    "reports.enabled": value ? "Members report bhej sakenge." : "Reports band rahenge.",
    "nightmode.enabled": value ? "Night Mode active rahega." : "Preset apply hone ke baad Night Mode band rahega.",
    "reports.mute_threshold": value === 0 ? "Automatic report-mute threshold OFF rahega." : value + " reports par auto-mute trigger hoga.",
  };
  if (key === "antiflood.limit") {
    return value === 0
      ? "Antiflood band rahega."
      : "Ek user ke 60 sec ke andar lagatar " + (Number(value) + 1) + " messages par action hoga.";
  }
  return descriptions[key] || "Ye setting update hogi.";
}

function changedRow(key, before, after, meta = {}) {
  const row = document.createElement("div");
  row.className = "ng-setup-diff-row";
  const head = document.createElement("div");
  head.className = "ng-setup-diff-head";
  const values = document.createElement("span");
  values.className = "ng-setup-values";
  values.append(
    textElement("span", showValue(key, before), "ng-setup-old-value"),
    textElement("span", "→", "ng-setup-arrow"),
    textElement("strong", showValue(key, after), "ng-setup-new-value"),
  );
  head.append(textElement("strong", LABELS[key] || key, "ng-setup-diff-title"), values);
  row.append(head, textElement("p", descriptionFor(key, after), "ng-setup-muted"));
  if (lessProtection(key, before, after)) {
    row.append(textElement("span", "Protection kam hogi", "ng-setup-chip ng-setup-chip-amber"));
  }
  if (meta.skip) {
    const prefix = meta.skip.kind === "right" ? "Skip (right nahi): " : "Skip: ";
    row.append(textElement("span", prefix + meta.skip.reason, "ng-setup-chip"));
  } else if (meta.already) {
    row.append(textElement("span", "Already set — PATCH nahi bheja", "ng-setup-chip"));
  }
  return row;
}

function summaryLine(title, items, tone) {
  const row = document.createElement("div");
  row.className = "ng-summary-row ng-summary-" + tone;
  row.append(svgIcon(tone === "on" ? "check" : "cross"));
  const copy = document.createElement("span");
  copy.className = "ng-setup-access-copy";
  copy.append(textElement("strong", title, "ng-setup-access-title"), textElement("span", items.length ? items.join(", ") : "Kuch nahi", "ng-setup-muted"));
  row.append(copy);
  return row;
}

function groupCard(label, description) {
  const wrap = document.createElement("section");
  wrap.className = "ng-setup-group";
  wrap.append(sectionLabel(label));
  const card = glassCard();
  card.append(textElement("p", description, "ng-setup-group-description"));
  wrap.append(card);
  return { wrap, card };
}

export async function renderProtectionSetup(root, chatID, chat = {}) {
  clear(root);
  setHeader("Protection Setup", chat.title || "Your Telegram group");
  root.append(loading("Loading protection settings…"));
  const route = window.location.hash;
  let initial;
  try {
    initial = await api("chats/" + encodeURIComponent(chatID) + "/settings");
  } catch (error) {
    if (window.location.hash === route) showError(root, error, () => renderProtectionSetup(root, chatID, chat));
    return;
  }
  if (window.location.hash !== route) return;

  const original = indexFields(initial);
  const accessOK = chat.role === "admin" && Boolean(chat.bot_admin) && !initial.read_only;
  const state = {
    ...createProtectionSetupState(),
    features: null,
    customName: "",
    presetNote: null,
    presetSaved: false,
    targetChanges: new Map(),
    reviewValues: new Map(),
    skipped: new Map(),
    already: new Map(),
    saved: [],
    failed: {},
    applied: {},
    undo: null,
  };

  state.features = defaultFeatureStates(PRESETS[state.preset].values);

  function wizardBack() {
    if (backOneProtectionStep(state)) {
      draw();
      return;
    }
    window.location.hash = "#/chats/" + encodeURIComponent(chatID);
  }

  registerBack(wizardBack);
  onLeave(() => unregisterBack(wizardBack));

  function fieldPermission(key) {
    const required = FIELD_RIGHTS[key];
    if (!required) return { allowed: false, kind: "unavailable", reason: "Permission mapping missing." };
    if (chat.role !== "admin" || !chat.bot_admin || initial.read_only) {
      return { allowed: false, kind: "right", reason: "Group admin aur bot admin required." };
    }
    if (required === "Admin" || required === "AdminBot") return { allowed: true };
    const rights = initial.rights ?? null;
    if (!rights) {
      return { allowed: false, kind: "right", reason: "Telegram rights unknown hain; settings dobara open karo." };
    }
    if (rights.can_restrict_members !== true) {
      return { allowed: false, kind: "right", reason: "Aapke paas Restrict members right nahi hai." };
    }
    if (required === "Restrict" && rights.bot_can_restrict_members !== true) {
      return { allowed: false, kind: "right", reason: "NexGuard ke paas Restrict members right nahi hai." };
    }
    return { allowed: true };
  }

  function currentLevel() {
    return state.preset === "custom" ? CUSTOM_LEVEL : PRESETS[state.preset];
  }

  function chooseLevel(key) {
    state.preset = key;
    state.features = key === "custom" ? emptyFeatureStates() : defaultFeatureStates(PRESETS[key].values);
  }

  // The exact settings for the switches the user left ON or OFF.
  function targetValues() {
    const base = state.preset === "custom" ? {} : PRESETS[state.preset].values;
    return buildTarget(base, PRESETS.balanced.values, state.features, { nightModeOff: state.preset !== "custom" });
  }

  function planned() {
    const values = new Map(Object.entries(targetValues()));
    const changes = new Map();
    const skipped = new Map();
    const already = new Map();
    for (const [key, value] of values) {
      const field = original.get(key);
      if (!field || !field.writable) {
        skipped.set(key, { kind: "unavailable", reason: "Setting abhi PATCH ke liye writable nahi hai." });
        continue;
      }
      if (same(field.value, value)) {
        already.set(key, true);
        continue;
      }
      const permission = fieldPermission(key);
      if (!permission.allowed) {
        skipped.set(key, permission);
        continue;
      }
      changes.set(key, value);
    }
    return { values, changes, skipped, already };
  }

  const settingsURL = "chats/" + encodeURIComponent(chatID) + "/settings";
  const getSettings = () => api(settingsURL);
  const patch = changes => api(settingsURL, { method: "PATCH", body: { changes } });

  function pageHeader(step, title, subtitle) {
    const head = document.createElement("header");
    head.className = "ng-setup-page-head";
    head.append(
      textElement("p", "Step " + step + " of 4", "ng-setup-step-label"),
      textElement("h1", title, "ng-setup-page-title"),
      textElement("p", subtitle, "ng-setup-page-subtitle"),
    );
    return head;
  }

  function accessNotes() {
    const rights = initial.rights ?? null;
    if (chat.role !== "admin") return ["Aap group admin nahi ho, isliye abhi sirf dekh sakte ho."];
    if (!chat.bot_admin) return ["NexGuard ko Telegram mein group admin banao, tabhi settings badal paoge."];
    if (initial.read_only) return ["Ye group abhi sirf dekhne ke liye khula hai."];
    if (rights && rights.can_restrict_members !== true) {
      return ["Aapke paas Restrict members right nahi hai, isliye kuch settings skip ho sakti hain."];
    }
    return [];
  }

  function renderLevels() {
    root.append(pageHeader(1, "Security level chuno", "Ek level chuno. Agle step mein har cheez ko apne hisaab se ON ya OFF kar sakte ho."));
    for (const note of accessNotes()) {
      const info = glassCard();
      info.classList.add("ng-setup-info-card");
      info.append(svgIcon("info"), textElement("p", note, "ng-setup-info-copy"));
      root.append(info);
    }
    const choices = document.createElement("div");
    choices.className = "ng-setup-levels";
    for (const [key, preset] of Object.entries({ ...PRESETS, custom: CUSTOM_LEVEL })) {
      const label = document.createElement("label");
      label.className = "ng-setup-level-card" + (state.preset === key ? " selected" : "");
      const radio = document.createElement("input");
      radio.type = "radio";
      radio.name = "ng-setup-level";
      radio.value = key;
      radio.checked = state.preset === key;
      radio.setAttribute("aria-label", preset.label);
      radio.addEventListener("change", () => { chooseLevel(key); haptic("selection"); draw(); });
      const radioVisual = document.createElement("span");
      radioVisual.className = "ng-setup-radio-visual";
      radioVisual.setAttribute("aria-hidden", "true");
      const copy = document.createElement("span");
      copy.className = "ng-setup-level-copy";
      copy.append(textElement("strong", preset.label, "ng-setup-level-title"), textElement("span", preset.description, "ng-setup-muted"));
      label.append(radio, levelIcon(preset.tone), copy, radioVisual);
      choices.append(label);
    }
    root.append(choices);
    root.append(textElement("p", "Captcha kisi bhi level mein ON nahi hota. Chahiye to agle step mein ON kar lena.", "ng-setup-footnote"));
    actionBar(root, [
      { label: "Back", variant: "secondary", onClick: wizardBack },
      { label: accessOK ? "Continue" : "Abhi sirf dekh sakte ho", variant: "primary", disabled: !accessOK, onClick: () => { if (accessOK) { state.step = 2; draw(); } } },
    ]);
  }

  function renderFeatures() {
    const custom = state.preset === "custom";
    root.append(pageHeader(
      2,
      custom ? "Apni security banao" : "Kya ON rakhna hai?",
      custom ? "Naam do, phir jo chahiye wo ON karo." : currentLevel().label + " ke switch niche hain. Koi bhi ON ya OFF kar sakte ho.",
    ));

    let syncNext = () => {};
    if (custom) {
      const nameCard = glassCard();
      const nameLabel = textElement("label", "Security ka naam", "ng-setup-access-title");
      nameLabel.htmlFor = "ng-custom-name";
      const input = document.createElement("input");
      input.id = "ng-custom-name";
      input.type = "text";
      input.className = "ng-setup-input";
      input.maxLength = MAX_CUSTOM_NAME;
      input.autocomplete = "off";
      input.placeholder = "Jaise: Mera group";
      input.value = state.customName;
      input.addEventListener("input", () => { state.customName = input.value; syncNext(); });
      nameCard.append(nameLabel, input, textElement("span", "Ye naam sirf aapko dikhega. Maximum " + MAX_CUSTOM_NAME + " characters.", "ng-setup-muted"));
      root.append(nameCard);
    }

    const count = textElement("span", "", "ng-setup-chip ng-setup-chip-preset");
    const updateCount = () => { count.textContent = enabledCount(state.features) + " / " + FEATURES.length + " ON"; };
    updateCount();
    root.append(count);

    const list = glassCard();
    list.classList.add("ng-feature-list");
    for (const feature of FEATURES) {
      const row = document.createElement("label");
      row.className = "ng-feature-row" + (state.features[feature.key] ? " on" : "");
      const input = document.createElement("input");
      input.type = "checkbox";
      input.className = "ng-feature-input";
      input.setAttribute("role", "switch");
      input.checked = state.features[feature.key];
      const copy = document.createElement("span");
      copy.className = "ng-feature-copy";
      copy.append(textElement("strong", feature.label, "ng-feature-title"), textElement("span", feature.hint, "ng-setup-muted"));
      const stateText = textElement("span", input.checked ? "ON" : "OFF", "ng-feature-state");
      const track = document.createElement("span");
      track.className = "ng-switch";
      track.setAttribute("aria-hidden", "true");
      input.addEventListener("change", () => {
        state.features[feature.key] = input.checked;
        row.classList.toggle("on", input.checked);
        stateText.textContent = input.checked ? "ON" : "OFF";
        haptic("selection");
        updateCount();
        syncNext();
      });
      row.append(input, copy, stateText, track);
      list.append(row);
    }
    root.append(list);

    const needs = textElement("p", "Naam likho aur kam se kam ek switch ON karo.", "ng-setup-footnote ng-setup-needs");
    if (custom) root.append(needs);
    root.append(textElement(
      "p",
      custom
        ? "Night Mode aur Locks waise hi rahenge. Time, limit aur action ke simple default lagenge; baad mein Security Center mein badal sakte ho."
        : "Night Mode har preset mein OFF hoga. Locks waise hi rahenge. Time, limit aur action level ke hisaab se lagenge.",
      "ng-setup-footnote",
    ));

    const bar = actionBar(root, [
      { label: "Back", variant: "secondary", onClick: wizardBack },
      { label: "Continue", variant: "primary", onClick: () => {
        if (custom && (!cleanCustomName(state.customName) || enabledCount(state.features) === 0)) return;
        const plan = planned();
        state.targetChanges = plan.changes;
        state.reviewValues = plan.values;
        state.skipped = plan.skipped;
        state.already = plan.already;
        state.step = 3;
        draw();
      } },
    ]);
    const next = bar.querySelector(".primary");
    syncNext = () => {
      const ready = !custom || (Boolean(cleanCustomName(state.customName)) && enabledCount(state.features) > 0);
      next.disabled = !ready;
      next.setAttribute("aria-disabled", String(!ready));
      needs.hidden = ready;
    };
    syncNext();
  }

  function renderReview() {
    root.append(pageHeader(3, "Confirm karo", "Ye changes aapke group par lagenge."));
    root.append(textElement("span", currentLevel().label, "ng-setup-chip ng-setup-chip-preset"));
    const words = summarize(state.features);
    const summary = glassCard();
    summary.append(summaryLine("ON hoga", words.on, "on"), summaryLine("OFF rahega", words.off, "off"));
    if (state.preset === "custom") {
      summary.append(textElement("p", "Naam: " + cleanCustomName(state.customName) + ". Apply ke baad ye aapke private presets mein save hoga.", "ng-setup-muted"));
    }
    root.append(summary);
    const details = document.createElement("details");
    details.className = "ng-setup-details";
    details.append(textElement("summary", "Poori details dekho"));
    const detailsBody = document.createElement("div");
    detailsBody.className = "ng-setup-details-body";
    details.append(detailsBody);
    root.append(details);

    let shown = 0;
    for (const group of GROUPS) {
      const rows = Array.from(state.reviewValues.entries()).filter(([key]) => fieldGroup(key) === group.key);
      const showRaidPreview = group.key === "antiraid" && Number(state.reviewValues.get("antiraid.auto_threshold")) > 0;
      const showSpamWarnings = group.key === "antispam" && state.reviewValues.get("antispam.spamdb_enabled") === true;
      if (!rows.length && !showRaidPreview && !showSpamWarnings) continue;
      const section = groupCard(group.label, group.description);
      for (const [key, value] of rows) {
        section.card.append(changedRow(key, original.get(key)?.value, value, {
          skip: state.skipped.get(key),
          already: state.already.has(key),
        }));
      }
      if (showSpamWarnings) {
        section.card.append(textElement("p", "New member join par CAS mein listed known spammer permanently ban hoga. LOLS/Shared ke separate toggles is preset se change nahi hote; agar ON hain to BAN action un par bhi lagega.", "ng-setup-muted"));
        if (original.get("antispam.spamdb_lols")?.value === true) {
          section.card.append(textElement("span", "LOLS abhi ON hai; false-positive ka risk ho sakta hai. LOLS-listed users par bhi BAN action lagega.", "ng-setup-chip ng-setup-chip-amber"));
        }
      }
      if (group.key === "probation") {
        const builtInTime = original.get("antispam.probation_time")?.default;
        const builtInMessages = original.get("antispam.probation_messages")?.default;
        const selectedTime = state.reviewValues.get("antispam.probation_time");
        const selectedMessages = state.reviewValues.get("antispam.probation_messages");
        section.card.append(textElement(
          "p",
          "Built-in: " + duration(builtInTime) + " / " + builtInMessages + " messages. Selected: " +
            duration(selectedTime) + " / " + selectedMessages + " messages.",
          "ng-setup-muted",
        ));
      }
      if (showRaidPreview) {
        section.card.append(textElement("span", state.reviewValues.get("antiraid.auto_threshold") + " joins / 60 sec par raid trigger ho sakta hai; genuine join burst bhi affect ho sakta hai.", "ng-setup-chip ng-setup-chip-amber"));
        section.card.append(textElement("p", "Raid duration: " + duration(original.get("antiraid.raid_time")?.value) + " (current)", "ng-setup-muted"));
        section.card.append(textElement("p", "New-member ban duration: " + duration(original.get("antiraid.raid_action_time")?.value) + " (current)", "ng-setup-muted"));
        const info = document.createElement("div");
        info.className = "ng-setup-info-line";
        info.append(svgIcon("info"), textElement("span", "Antiraid ke liye Redis chahiye.", "ng-setup-muted"));
        section.card.append(info);
      }
      detailsBody.append(section.wrap);
      shown += rows.length;
    }

    if (shown === 0) {
      const empty = glassCard();
      empty.append(textElement("strong", "Koi setting change nahi hogi", "ng-setup-access-title"));
      empty.append(textElement("p", "Selected values already current settings se match karti hain.", "ng-setup-muted"));
      root.append(empty);
    }

    const pendingCount = Array.from(state.targetChanges.keys()).filter(key => !state.saved.includes(key)).length;
    actionBar(root, [
      { label: "Back", variant: "secondary", onClick: wizardBack },
      {
        label: pendingCount > 0 ? "Confirm & apply" : (state.preset === "custom" && !state.presetSaved ? "Save preset" : "Back to result"),
        variant: "primary",
        onClick: () => void apply(false),
      },
    ]);
  }

  function resultGroups() {
    const keys = Array.from(state.reviewValues.keys());
    return GROUPS.map(group => ({ group, keys: keys.filter(key => fieldGroup(key) === group.key) })).filter(item => item.keys.length);
  }

  function renderResult() {
    root.append(pageHeader(4, "Apply result", "Har permitted field ko fresh GET se verify kiya gaya hai."));
    const chips = document.createElement("div");
    chips.className = "ng-setup-result-chips";
    chips.append(
      textElement("span", state.saved.length + " verified", "ng-setup-chip ng-setup-chip-saved"),
      textElement("span", state.skipped.size + " skipped", "ng-setup-chip ng-setup-chip-amber"),
      textElement("span", state.already.size + " already set", "ng-setup-chip"),
      textElement("span", Object.keys(state.failed).length + " failed", "ng-setup-chip ng-setup-chip-failed"),
    );
    root.append(chips);
    if (state.presetNote) {
      const note = glassCard();
      note.append(textElement("strong", state.presetNote.title, "ng-setup-access-title"), textElement("p", state.presetNote.detail, "ng-setup-muted"));
      root.append(note);
    }

    for (const item of resultGroups()) {
      const section = groupCard(item.group.label, item.group.description);
      for (const key of item.keys) {
        const row = document.createElement("div");
        row.className = "ng-setup-result-row";
        const saved = state.saved.includes(key);
        const skipped = state.skipped.get(key);
        const already = state.already.has(key);
        const failed = state.failed[key];
        const icon = saved || already ? "check" : skipped ? "info" : "cross";
        row.append(svgIcon(icon));
        let detail = "Failed: " + (failed || "GET value expected value se match nahi hui");
        if (saved) detail = "Saved — fresh GET mein value confirm hui.";
        else if (already) detail = "Already set — koi PATCH nahi bheja.";
        else if (skipped) detail = (skipped.kind === "right" ? "Skip (right nahi): " : "Skip: ") + skipped.reason;
        const copy = document.createElement("span");
        copy.className = "ng-setup-result-copy";
        copy.append(textElement("strong", LABELS[key] || key, "ng-setup-result-title"), textElement("span", detail, "ng-setup-muted"));
        row.append(copy);
        section.card.append(row);
      }
      root.append(section.wrap);
    }

    if (state.undo) {
      const undoCard = glassCard();
      undoCard.append(textElement("strong", "Undo verification", "ng-setup-access-title"));
      undoCard.append(textElement("p", "Restored: " + state.undo.restored.length, "ng-setup-muted"));
      if (state.undo.skipped.length) {
        undoCard.append(textElement("p", "Skipped — value apply ke baad badal gayi: " + state.undo.skipped.map(key => LABELS[key] || key).join(", "), "ng-setup-chip ng-setup-chip-amber"));
      }
      if (state.undo.failed.length) {
        undoCard.append(textElement("p", "Restore verify nahi hua: " + state.undo.failed.map(key => LABELS[key] || key).join(", "), "ng-setup-chip ng-setup-chip-failed"));
      }
      root.append(undoCard);
    }

    actionBar(root, [
      { label: "Back", variant: "secondary", onClick: wizardBack },
      { label: "Retry failed", variant: "primary", disabled: Object.keys(state.failed).length === 0, onClick: () => void apply(true) },
      { label: "Undo verified changes", variant: "secondary", disabled: state.saved.length === 0 || Boolean(state.undo && state.undo.restored.length + state.undo.skipped.length + state.undo.failed.length >= state.saved.length), onClick: () => void undo() },
    ], true);
  }

  async function verifyTargets(patchErrors = {}) {
    let latest;
    try {
      latest = indexFields(await getSettings());
    } catch (error) {
      state.saved = [];
      state.failed = {};
      for (const key of state.targetChanges.keys()) state.failed[key] = "GET verify failed";
      toast("GET verification failed. Result ko saved nahi mark kiya.", "error");
      return;
    }

    state.saved = [];
    state.failed = {};
    state.applied = {};
    for (const [key, expected] of state.targetChanges) {
      const field = latest.get(key);
      if (field && same(field.value, expected)) {
        state.saved.push(key);
        state.applied[key] = field.value;
      } else {
        state.failed[key] = patchErrors[key] || "GET value expected value se match nahi hui";
      }
    }
  }

  // The custom level is also kept as a private preset, once the settings are in place.
  async function saveCustomPreset() {
    if (state.preset !== "custom" || state.presetSaved || Object.keys(state.failed).length > 0) return;
    const name = cleanCustomName(state.customName);
    try {
      await api("chats/" + encodeURIComponent(chatID) + "/custom-presets", {
        method: "POST",
        body: { name, changes: presetPayload(Object.fromEntries(state.reviewValues)) },
      });
      state.presetSaved = true;
      state.presetNote = { title: "Preset save ho gaya: " + name, detail: "Isse Security Center ke My custom security presets mein dobara apply kar sakte ho." };
    } catch (error) {
      state.presetNote = { title: "Settings lag gayi, par preset save nahi hua", detail: error.message || "Dobara try karo." };
    }
  }

  async function apply(retryOnly) {
    const pending = retryOnly
      ? new Map(Array.from(state.targetChanges).filter(([key]) => Object.prototype.hasOwnProperty.call(state.failed, key)))
      : new Map(Array.from(state.targetChanges).filter(([key]) => !state.saved.includes(key)));
    if (!pending.size) {
      await saveCustomPreset();
      state.step = 4;
      draw();
      return;
    }

    let patchErrors = {};
    try {
      const response = await patch(Object.fromEntries(pending));
      patchErrors = response.failed || {};
    } catch (error) {
      patchErrors = error.payload?.failed || error.payload?.errors || {};
      if (!Object.keys(patchErrors).length) {
        for (const key of pending.keys()) patchErrors[key] = error.message || "Save request failed";
      }
    }
    await verifyTargets(patchErrors);
    await saveCustomPreset();
    state.undo = null;
    state.step = 4;
    draw();
  }

  async function undo() {
    const restored = [];
    const skipped = [];
    const failed = [];

    for (const key of state.saved) {
      if (!Object.prototype.hasOwnProperty.call(state.applied, key) || !original.has(key)) {
        skipped.push(key);
        continue;
      }
      try {
        const beforeRestore = indexFields(await getSettings());
        const current = beforeRestore.get(key);
        if (!current || !same(current.value, state.applied[key])) {
          skipped.push(key);
          continue;
        }

        const response = await patch({ [key]: original.get(key).value });
        if (response.failed && response.failed[key]) {
          failed.push(key);
          continue;
        }
        const afterRestore = indexFields(await getSettings());
        const restoredField = afterRestore.get(key);
        if (restoredField && same(restoredField.value, original.get(key).value)) restored.push(key);
        else failed.push(key);
      } catch (error) {
        failed.push(key);
      }
    }

    try {
      const finalFields = indexFields(await getSettings());
      for (const key of restored.slice()) {
        const field = finalFields.get(key);
        if (!field || !same(field.value, original.get(key).value)) {
          restored.splice(restored.indexOf(key), 1);
          failed.push(key);
        }
      }
    } catch (error) {
      for (const key of restored.splice(0)) failed.push(key);
    }

    state.undo = { restored, skipped, failed: Array.from(new Set(failed)) };
    state.step = 4;
    draw();
  }

  function draw() {
    clear(root);
    root.classList.add("ng-setup-page");
    if (state.step === 1) renderLevels();
    else if (state.step === 2) renderFeatures();
    else if (state.step === 3) renderReview();
    else renderResult();
  }

  draw();
}
