import { api, telegram } from "../api.js?v=2026.11.16-bootfix1";
import { clear, errorMessage, haptic, leaveScreen, loading, onLeave, setLeaveGuard, showError, supports, textElement, toast } from "../ui.js?v=2026.11.16-bootfix1";

const readOnlyMessages = {
	not_admin: "Aap is group ke admin nahi ho, isliye settings sirf dekh sakte ho.",
	bot_not_admin: "NexGuard bot ko group mein admin access nahi mila. Settings badalne ke liye bot ko admin banao.",
};

// fieldInfo supplies labels, hints and display units, never setting policy.
// A field the server adds later still renders, labelled from its key.
const fieldInfo = {
	"language.code": { label: "Language", hint: "The language of my replies in this chat" },
	"greetings.welcome_enabled": { label: "Welcome new members" },
	"greetings.welcome_text": { label: "Welcome message", hint: "Text sent to new members. Supports up to 1,024 characters." },
	"greetings.clean_welcome": { label: "Delete the previous welcome", hint: "Keep only the latest welcome message" },
	"greetings.goodbye_enabled": { label: "Say goodbye to leaving members" },
	"greetings.clean_goodbye": { label: "Delete the previous goodbye" },
	"greetings.clean_service": { label: "Delete join and leave notices", hint: "Telegram's “joined the group” service messages" },
	"rules.rules_text": { label: "Rules", hint: "Change them with /setrules in the group" },
	"rules.private_rules": { label: "Send rules in a private chat", hint: "/rules answers with a button that opens them in PM" },
	"captcha.enabled": { label: "Captcha for new members" },
	"captcha.mode": { label: "Captcha type" },
	"captcha.timeout": { label: "Time to answer", unit: "min" },
	"captcha.action": { label: "When the captcha fails" },
	"captcha.max_attempts": { label: "Attempts allowed" },
	"antiflood.limit": { label: "Flood limit", unit: "msgs", hint: "Messages in a row before acting" },
	"antiflood.action": { label: "Flood action" },
	"antiflood.action_time": { label: "Flood temp-ban/mute length", unit: "s", duration: true },
	"antiflood.delete_messages": { label: "Delete flood messages" },
	"antispam.aispam_enabled": { label: "AI spam detection" },
	"antispam.spamdb_enabled": { label: "Check joins against spam databases" },
	"antispam.spamdb_action": { label: "Action for listed members", hint: "Log only reports them and takes no action" },
	"antispam.spamdb_cas": { label: "Ask CAS (cas.chat)" },
	"antispam.spamdb_lols": { label: "Ask lols.bot", hint: "Lists more accounts; expect more false positives" },
	"antispam.spamdb_shared": { label: "Use shared bans", hint: "Users several chats removed recently" },
	"antispam.probation_enabled": { label: "New-member probation", hint: "Only members who join from now on" },
	"antispam.probation_time": { label: "Probation lasts", unit: "s", duration: true },
	"antispam.probation_messages": { label: "Messages that end probation", unit: "msgs", hint: "Different messages" },
	"antispam.probation_min_length": { label: "Characters a message needs to count", unit: "chars" },
	"antispam.probation_block_links": { label: "Probation blocks links" },
	"antispam.probation_block_forwards": { label: "Probation blocks forwards" },
	"antispam.probation_block_media": { label: "Probation blocks media" },
	"antispam.probation_notice": { label: "Tell the member once why a message was removed" },
	"antiraid.raid_time": { label: "Raid mode lasts", unit: "s", duration: true },
	"antiraid.raid_action_time": { label: "Raid temp-ban length", unit: "s", duration: true },
	"antiraid.auto_threshold": { label: "Auto raid mode at", unit: "joins/min", hint: "0 turns the automatic trigger off" },
	"warns.limit": { label: "Warning limit", hint: "Warnings before acting" },
	"warns.mode": { label: "Warning action" },
	"warns.action_time": { label: "Warning action duration", unit: "s", duration: true },
	"warns.expiry": { label: "Warnings expire after", unit: "s", duration: true, hint: "0 means never" },
	"digest.enabled": { label: "Weekly digest" },
	"digest.destination": { label: "Digest destination" },
	"reports.enabled": { label: "Member reports" },
	"reports.mute_threshold": { label: "Auto-mute after reports", unit: "members", hint: "Different reporters" },
	"timezone.name": { label: "Chat timezone", hint: "IANA name, such as Asia/Kolkata; used by night mode and the activity heatmap" },
	"ephemeral.enabled": { label: "Show private answers only to the asker", hint: "Private rules, private notes and the /help redirect appear in the group for the member who asked, instead of a PM button" },
	"nightmode.enabled": { label: "Night mode" },
	"nightmode.start": { label: "Night mode starts", hint: "24-hour HH:MM in the chat timezone" },
	"nightmode.end": { label: "Night mode ends", hint: "24-hour HH:MM; a window can cross midnight" },
	"nightmode.lock_types": { label: "Night lock types", hint: "Comma-separated /lock names, such as media,url" },
	"locks.active": { label: "Locked", hint: "Change them with /lock and /unlock in the group" },
	"log_channel.bound": { label: "Log channel connected", hint: "Set one with /setlog" },
};

function capitalize(text) {
	return text.charAt(0).toUpperCase() + text.slice(1);
}

function infoFor(moduleKey, field) {
	return fieldInfo[`${moduleKey}.${field.key}`] ?? { label: capitalize(field.key.replaceAll("_", " ")) };
}

const languageNames = {
	en: "English",
	es: "Español",
	fr: "Français",
	hi: "हिन्दी",
	id: "Bahasa Indonesia",
	pt: "Português",
	ru: "Русский",
};

function optionLabel(moduleKey, option) {
	if (moduleKey === "language") {
		return languageNames[option] ?? option;
	}
	if (moduleKey === "digest" && option === "") {
		return "Default";
	}
	return capitalize(option);
}

// duration renders seconds the way the antiraid commands take them: "6h",
// "1h 30m", "45s".
function duration(seconds) {
	if (!Number.isInteger(seconds) || seconds < 0) {
		return "";
	}
	if (seconds === 0) {
		return "0s";
	}
	const parts = [];
	for (const [unit, size] of [
		["d", 86400],
		["h", 3600],
		["m", 60],
		["s", 1],
	]) {
		if (seconds >= size) {
			parts.push(`${Math.floor(seconds / size)}${unit}`);
			seconds %= size;
		}
	}
	return parts.join(" ");
}

function formatValue(moduleKey, field, value) {
	if (field.type === "bool") {
		return value ? "On" : "Off";
	}
	if (field.options?.length) {
		return optionLabel(moduleKey, String(value));
	}
	if (infoFor(moduleKey, field).duration) {
		return duration(value);
	}
	if (value === "") {
		return "Empty";
	}
	return String(value);
}

function sameValue(left, right) {
	if (Array.isArray(left) && Array.isArray(right)) {
		return left.length === right.length && left.every((value, index) => value === right[index]);
	}
	return left === right;
}

function readControl(field, control) {
	if (field.type === "bool") {
		return control.checked;
	}
	if (field.type === "int") {
		if (control.value === "") {
			return "";
		}
		const value = Number(control.value);
		return Number.isInteger(value) ? value : control.value;
	}
	return control.value;
}

function writeControl(field, control, value) {
	if (field.type === "bool") {
		control.checked = Boolean(value);
	} else {
		control.value = String(value ?? "");
	}
}

// buildControl returns the input for a writable field, or a read-only view
// of the value for one the panel cannot change.
function buildControl(moduleKey, field, disabled) {
	if (field.type === "list") {
		const list = document.createElement("span");
		list.className = "setting-chips";
		const values = Array.isArray(field.value) ? field.value : [];
		if (values.length === 0) {
			list.append(textElement("span", "None", "muted"));
		}
		for (const value of values) {
			list.append(textElement("span", value, "pill accent"));
		}
		return list;
	}
	if (field.type === "bool" && !field.writable) {
		return textElement("span", field.value ? "Yes" : "No", "muted");
	}
	if (field.type === "bool") {
		const toggle = document.createElement("input");
		toggle.type = "checkbox";
		toggle.className = "switch";
		toggle.setAttribute("role", "switch");
		toggle.checked = Boolean(field.value);
		toggle.disabled = disabled;
		return toggle;
	}
	if (field.options && field.options.length > 0) {
		const select = document.createElement("select");
		for (const option of field.options) {
			const item = new Option(optionLabel(moduleKey, option), option);
			item.selected = option === field.value;
			select.append(item);
		}
		select.disabled = disabled;
		return select;
	}
	if (field.type === "int") {
		const input = document.createElement("input");
		input.type = "number";
		input.inputMode = "numeric";
		input.step = "1";
		input.value = String(field.value);
		input.disabled = disabled;
		return input;
	}
	if (moduleKey === "greetings" && field.key === "welcome_text" && field.writable) {
		const textarea = document.createElement("textarea");
		textarea.className = "setting-textarea";
		textarea.rows = 4;
		textarea.maxLength = 1024;
		textarea.value = String(field.value ?? "");
		textarea.disabled = disabled;
		textarea.setAttribute("aria-label", "Welcome message");
		return textarea;
	}
	if (field.writable) {
		const input = document.createElement("input");
		input.type = "text";
		input.value = String(field.value ?? "");
		input.disabled = disabled;
		return input;
	}
	return textElement("p", String(field.value ?? "") || "Not set", "setting-text");
}

function securityIcon(moduleKey, fieldKey = "") {
	const symbols = {
		language: "文", greetings: "✦", rules: "▤", captcha: "◈",
		antiflood: "≋", antispam: "⛨", antiraid: "⚡", warns: "⚑",
		digest: "◷", reports: "⚑", timezone: "◷", ephemeral: "◉",
		nightmode: "☾", locks: "⌑", log_channel: "▣",
	};
	const tones = {
		language: "cyan", greetings: "purple", rules: "blue", captcha: "blue",
		antiflood: "orange", antispam: "green", antiraid: "gold", warns: "orange",
		digest: "purple", reports: "cyan", timezone: "gold", ephemeral: "purple",
		nightmode: "blue", locks: "orange", log_channel: "green",
	};
	const symbol = fieldKey.includes("enabled") ? (symbols[moduleKey] || "◉") : (symbols[moduleKey] || "•");
	const tile = textElement("span", symbol, `ng-icon-tile tone-${tones[moduleKey] || "blue"}`);
	tile.setAttribute("aria-hidden", "true");
	return tile;
}

function settingLockIcon(reason) {
	const ns = "http://www.w3.org/2000/svg";
	const svg = document.createElementNS(ns, "svg");
	svg.setAttribute("viewBox", "0 0 24 24");
	svg.setAttribute("fill", "none");
	svg.setAttribute("stroke", "currentColor");
	svg.setAttribute("stroke-width", "2");
	svg.setAttribute("stroke-linecap", "round");
	svg.setAttribute("stroke-linejoin", "round");
	svg.setAttribute("class", "ng-setting-lock-icon");
	svg.setAttribute("role", "img");
	svg.setAttribute("aria-label", reason);
	svg.setAttribute("focusable", "false");
	const body = document.createElementNS(ns, "rect");
	body.setAttribute("x", "4");
	body.setAttribute("y", "10");
	body.setAttribute("width", "16");
	body.setAttribute("height", "11");
	body.setAttribute("rx", "2");
	const shackle = document.createElementNS(ns, "path");
	shackle.setAttribute("d", "M8 10V7a4 4 0 0 1 8 0v3");
	svg.append(body, shackle);
	return svg;
}

function fieldLockReason(moduleKey, fieldKey, rights, botAdmin) {
	if (!rights) return "";
	if (moduleKey === "antispam" && fieldKey.startsWith("probation_") && !rights.can_restrict_members) {
		return "Is setting ke liye aapko Telegram par Restrict members permission chahiye.";
	}
	if (moduleKey === "reports" && fieldKey === "mute_threshold" &&
		(!rights.can_restrict_members || !rights.bot_can_restrict_members)) {
		return "Auto-mute ke liye aap aur NexGuard dono ko Restrict members permission chahiye.";
	}
	if (moduleKey === "timezone" && fieldKey === "name" && !rights.can_change_info) {
		return "Timezone badalne ke liye aapko Telegram par Change group info permission chahiye.";
	}
	if (moduleKey === "greetings" && fieldKey.startsWith("clean_") &&
		(!rights.can_change_info || (fieldKey === "clean_service" && !botAdmin))) {
		return "Clean settings ke liye Change group info permission aur zaroori bot admin access chahiye.";
	}
	if (moduleKey === "greetings" && fieldKey === "welcome_text" && !rights.can_change_info) {
		return "Welcome message badalne ke liye Change group info permission chahiye.";
	}
	return "";
}

function securityMiniStat(label, value, symbol, tone) {
	const item = document.createElement("div");
	item.className = "ng-mini-stat";
	const icon = textElement("span", symbol, `ng-icon-tile tone-${tone}`);
	icon.setAttribute("aria-hidden", "true");
	item.append(icon);
	const copy = document.createElement("span");
	copy.className = "ng-stat-copy";
	copy.append(textElement("span", label, "ng-stat-label"), textElement("strong", String(value), "ng-stat-value"));
	item.append(copy);
	return item;
}

function securityDashboard(data, chat) {
	const modules = Array.isArray(data.modules) ? data.modules : [];
	const fields = modules.flatMap((module) => (module.fields || []).map((field) => ({ module, field })));
	const booleanFields = fields.filter(({ field }) => field.type === "bool");
	const enabled = booleanFields.filter(({ field }) => Boolean(field.value)).length;
	const editable = fields.filter(({ field }) => field.writable && !data.read_only).length;

	const hero = document.createElement("section");
	hero.className = "ng-screen-hero";
	hero.append(
		textElement("span", "SECURITY CENTER", "ng-eyebrow"),
		textElement("h2", chat.title || "Your Telegram group", "ng-hero-title"),
		textElement("p", "Protection controls and safety settings for this community", "ng-hero-subtitle"),
	);
	const meta = document.createElement("div");
	meta.className = "ng-hero-meta";
	meta.append(
		textElement("span", chat.role === "admin" ? "Admin access" : "View-only access", "ng-hero-chip"),
		textElement("span", chat.bot_admin ? "Bot admin active" : "Bot admin needed", chat.bot_admin ? "ng-hero-chip ok" : "ng-hero-chip warn"),
	);
	hero.append(meta);

	const mini = document.createElement("div");
	mini.className = "ng-mini-stats";
	mini.append(
		securityMiniStat("Protection groups", modules.length, "▦", "blue"),
		securityMiniStat("Enabled switches", enabled, "◉", "green"),
		securityMiniStat("Editable settings", editable, "⚙", "purple"),
	);

	const quick = document.createElement("section");
	quick.className = "ng-security-quick";
	quick.append(textElement("h3", "PROTECTION STATUS", "ng-section-label"));
	const grid = document.createElement("div");
	grid.className = "ng-security-grid";
	const definitions = [
		["captcha", "Captcha", "New-member verification", "◈", "blue"],
		["antiflood", "Anti-flood", "Message flood protection", "≋", "orange"],
		["antispam", "Anti-spam", "Spam and suspicious joins", "⛨", "green"],
		["antiraid", "Anti-raid", "Rapid-join protection", "⚡", "gold"],
	];
	for (const [key, label, description, symbol, tone] of definitions) {
		const module = modules.find((item) => item.key === key);
		if (!module) continue;
		const switches = (module.fields || []).filter((field) => field.type === "bool");
		const active = switches.some((field) => Boolean(field.value));
		const card = document.createElement("article");
		card.className = "ng-security-card";
		const icon = textElement("span", symbol, `ng-icon-tile tone-${tone}`);
		icon.setAttribute("aria-hidden", "true");
		const copy = document.createElement("span");
		copy.className = "ng-security-card-copy";
		copy.append(
			textElement("strong", label, "ng-security-card-title"),
			textElement("span", description, "ng-security-card-subtitle"),
			textElement("span", active ? "Active" : "Off", active ? "ng-status active" : "ng-status"),
		);
		card.append(icon, copy);
		grid.append(card);
	}
	quick.append(grid);
	return [hero, mini, quick];
}

// drawSettings renders the grouped form and returns helpers so a failed save
// can mark fields and put back what the admin typed.
function drawSettings(root, chatID, data, chat = {}, pendingUndo = null) {
	clear(root);
	// A focused input removed with the screen still fires change on blur, and
	// a save can answer after the user left; once the screen is left, neither
	// counts.
	let active = true;
	onLeave(() => {
		active = false;
		setClosingConfirmation(false);
		document.body.classList.remove("has-save-bar");
	});

	const readOnly = Boolean(data.read_only);
	root.append(...securityDashboard(data, chat));
	if (readOnly) {
		root.append(textElement("p", readOnlyMessages[data.read_only_reason] ?? "Settings are read-only.", "callout warn"));
	}

	const form = document.createElement("form");
	form.className = "settings-form";
	form.noValidate = true;
	// Disabling the fieldset locks every control while a save is in flight.
	const fields = document.createElement("fieldset");
	fields.className = "settings-fields";

	const changes = new Map();
	const errors = new Map();
	// restores puts a field back to a value, by default the saved one.
	const restores = new Map();

	const bar = document.createElement("div");
	bar.className = "save-bar";
	bar.hidden = true;
	const discard = textElement("button", "Discard", "secondary");
	discard.type = "button";
	const save = textElement("button", "Save", "primary settings-save");
	save.type = "submit";
	bar.append(discard, save);

	const showErrors = (fieldErrors) => {
		for (const [key, element] of errors) {
			element.textContent = fieldErrors[key] ?? "";
		}
	};

	const syncBar = () => {
		if (!active) {
			return;
		}
		const count = changes.size;
		bar.hidden = count === 0;
		document.body.classList.toggle("has-save-bar", count > 0);
		save.textContent = count === 1 ? "Save 1 change" : `Save ${count} changes`;
		setClosingConfirmation(count > 0);
	};
	setLeaveGuard(() => changes.size > 0);

	for (const module of data.modules) {
		const section = document.createElement("details");
		section.className = "settings-module ng-settings-module";
		section.open = true;
		const heading = document.createElement("summary");
		heading.className = "ng-module-header";
		const moduleCopy = document.createElement("span");
		moduleCopy.className = "ng-module-copy";
		const descriptions = {
			language: "Choose the language used in this group",
			greetings: "Welcome and goodbye messages",
			captcha: "Verify new members before they join",
			antiflood: "Control repeated messages",
			antispam: "Detect spam and suspicious joins",
			antiraid: "Protect against sudden join raids",
			warns: "Set warning limits and actions",
			nightmode: "Schedule automatic quiet hours",
			locks: "Control restricted message types",
		};
		moduleCopy.append(
			textElement("strong", module.label, "ng-module-title"),
			textElement("span", descriptions[module.key] || `Manage ${String(module.label).toLocaleLowerCase()} settings`, "ng-module-subtitle"),
		);
		heading.append(securityIcon(module.key), moduleCopy, textElement("span", "⌄", "ng-module-chevron"));
		section.append(heading);
		const group = document.createElement("div");
		group.className = "group-list";

		for (const field of module.fields) {
			const key = `${module.key}.${field.key}`;
			const info = infoFor(module.key, field);
			const lockReason = fieldLockReason(module.key, field.key, data.rights, chat.bot_admin);
			const writable = field.writable && !readOnly && !lockReason;
			const row = document.createElement("div");
			row.className = "setting-row ng-setting-row";
			if (field.type === "list" || (!field.writable && field.type === "string") || (module.key === "greetings" && field.key === "welcome_text")) {
				row.classList.add("stacked");
			}

			const control = buildControl(module.key, field, !writable);
			const isInput = control.tagName === "INPUT" || control.tagName === "SELECT" || control.tagName === "TEXTAREA";
			const label = textElement(isInput ? "label" : "span", info.label, "setting-name");
			if (isInput) {
				control.id = `setting-${key}`;
				label.htmlFor = control.id;
			}
			if (lockReason) label.append(settingLockIcon(lockReason));

			const text = document.createElement("div");
			text.className = "setting-text-block";
			text.append(label);
			if (lockReason) {
				text.append(textElement("span", lockReason, "setting-lock-note"));
			}
			if (info.hint) {
				text.append(textElement("span", info.hint, "setting-hint"));
			}

			const value = document.createElement("div");
			value.className = "setting-value";
			value.append(control);
			if (module.key === "greetings" && field.key === "welcome_text" && control.tagName === "TEXTAREA") {
				const tokens = document.createElement("div");
				tokens.className = "welcome-token-buttons";
				for (const [labelText, token] of [["Mention", "{mention}"], ["First name", "{first}"], ["Group name", "{chatname}"]]) {
					const button = document.createElement("button");
					button.type = "button";
					button.textContent = labelText;
					button.disabled = !writable;
					button.addEventListener("click", () => {
						const start = control.selectionStart ?? control.value.length;
						const end = control.selectionEnd ?? start;
						control.setRangeText(token, start, end, "end");
						control.dispatchEvent(new Event("input", { bubbles: true }));
						control.focus();
					});
					tokens.append(button);
				}
				value.append(tokens);
			}
			if (info.unit && field.type === "int") {
				value.append(textElement("span", info.unit, "muted"));
			}

			const head = document.createElement("div");
			head.className = "setting-head";
			head.append(text, value);
			row.append(securityIcon(module.key, field.key), head);

			const meta = document.createElement("div");
			meta.className = "setting-meta";
			const live = textElement("span", "");
			const reset = textElement("button", "Reset to default", "link-button");
			reset.type = "button";
			meta.append(live, reset);
			row.append(meta);

			const error = textElement("p", "", "field-error");
			row.append(error);
			errors.set(key, error);

			const syncMeta = () => {
				const current = isInput ? readControl(field, control) : field.value;
				const parts = [];
				if (info.duration && Number.isInteger(current)) {
					parts.push(`= ${duration(current)}`);
				}
				const atDefault = sameValue(current, field.default);
				if (!atDefault && field.writable) {
					parts.push(`Default: ${formatValue(module.key, field, field.default)}`);
				}
				live.textContent = parts.join(" · ");
				reset.hidden = !writable || atDefault;
				meta.hidden = live.textContent === "" && reset.hidden;
			};

			const noteDirty = () => {
				if (!active) {
					return;
				}
				const current = readControl(field, control);
				const dirty = !sameValue(current, field.value);
				if (dirty) {
					changes.set(key, current);
				} else {
					changes.delete(key);
				}
				row.classList.toggle("dirty", dirty);
				error.textContent = "";
				syncMeta();
				syncBar();
			};

			if (isInput && writable) {
				control.addEventListener("input", noteDirty);
				control.addEventListener("change", () => {
					if (field.type === "bool" || control.tagName === "SELECT") {
						haptic("selection");
					}
					noteDirty();
				});
				reset.addEventListener("click", () => {
					writeControl(field, control, field.default);
					haptic("selection");
					noteDirty();
				});
				restores.set(key, (next = field.value) => {
					writeControl(field, control, next);
					noteDirty();
				});
			}
			syncMeta();
			group.append(row);
		}

		section.append(group);
		fields.append(section);
	}

	form.append(fields, bar);
	discard.addEventListener("click", () => {
		for (const restore of restores.values()) {
			restore();
		}
		showErrors({});
		haptic("light");
	});

	form.addEventListener("submit", async (event) => {
		event.preventDefault();
		if (changes.size === 0) {
			return;
		}
		const payload = Object.fromEntries(changes);
		fields.disabled = true;
		save.disabled = true;
		discard.disabled = true;
		save.textContent = "Saving…";
		showErrors({});

		let result;
		try {
			result = await api(`chats/${encodeURIComponent(chatID)}/settings`, {
				method: "PATCH",
				body: { changes: payload },
			});
		} catch (error) {
			if (!active) {
				return;
			}
			const detail = error.payload ?? {};
			if (detail.failed && detail.modules) {
				haptic("warning");
				const next = redraw(detail);
				next.restore(Object.fromEntries(Object.keys(detail.failed).map((key) => [key, payload[key]])));
				next.showErrors(detail.failed);
				toast(`Saved ${detail.saved.length}; ${Object.keys(detail.failed).length} failed. The failed ones are marked.`, "error");
				return;
			}
			fields.disabled = false;
			save.disabled = false;
			discard.disabled = false;
			syncBar();
			haptic("error");
			const count = Object.keys(detail.errors ?? {}).length;
			if (count === 0) {
				toast(errorMessage(error, "Could not save the settings."), "error");
				return;
			}
			showErrors(detail.errors);
			errors.get(Object.keys(detail.errors)[0])?.closest(".setting-row")?.scrollIntoView({ block: "center", behavior: "smooth" });
			toast(count === 1 ? "Fix the marked setting and save again." : `Fix the ${count} marked settings and save again.`, "error");
			return;
		}
		if (!active) {
			return;
		}
		haptic("success");
		toast("Settings saved");
		if (result.modules) {
			redraw(result);
		}
	});

	// redraw retires this form and draws the server's new state.
	function redraw(result) {
		leaveScreen();
		return drawSettings(root, chatID, {
			modules: result.modules,
			rights: result.rights ?? data.rights ?? null,
			read_only: result.read_only,
			read_only_reason: result.read_only_reason,
		}, chat, pendingUndo);
	}

	root.append(form);
	mountSecurityPresets(root, chatID, data, changes, active, pendingUndo, (undo) => {
		leaveScreen();
		return renderSettings(root, chatID, chat, undo);
	});
	syncBar();
	return {
		showErrors,
		restore(values) {
			for (const [key, next] of Object.entries(values)) {
				restores.get(key)?.(next);
			}
		},
	};
}

const SECURITY_PRESET_MODULES = new Set(["captcha", "antiflood", "antispam", "antiraid", "warns", "nightmode"]);

function presetSnapshot(data, pendingChanges) {
	const values = {};
	const modules = Array.isArray(data.modules) ? data.modules : [];
	const nightModeEnabled = pendingChanges.has("nightmode.enabled")
		? pendingChanges.get("nightmode.enabled")
		: Boolean(modules.find((module) => module.key === "nightmode")?.fields?.find((field) => field.key === "enabled")?.value);
	for (const module of modules) {
		if (!SECURITY_PRESET_MODULES.has(module.key)) continue;
		for (const field of module.fields || []) {
			if (!field.writable) continue;
			if (module.key === "nightmode" && field.key !== "enabled" && !nightModeEnabled) continue;
			const key = module.key + "." + field.key;
			values[key] = pendingChanges.has(key) ? pendingChanges.get(key) : field.value;
		}
	}
	return values;
}

function presetDisplayValue(value) {
	if (typeof value === "boolean") return value ? "ON" : "OFF";
	if (value === null || value === undefined || value === "") return "Not set";
	return String(value);
}

function presetSettingLabel(key, data) {
	const [moduleKey, fieldKey] = key.split(".");
	const module = data.modules?.find((item) => item.key === moduleKey);
	const field = module?.fields?.find((item) => item.key === fieldKey);
	return field ? infoFor(moduleKey, field).label : key;
}

function presetButton(label, className, onClick, disabled = false) {
	const button = document.createElement("button");
	button.type = "button";
	button.className = className;
	button.textContent = label;
	button.disabled = disabled;
	button.addEventListener("click", onClick);
	return button;
}

function mountSecurityPresets(root, chatID, data, pendingChanges, active, pendingUndo, refresh) {
	const section = document.createElement("section");
	section.className = "ng-custom-presets";
	const heading = document.createElement("div");
	heading.className = "ng-custom-presets-heading";
	heading.append(
		textElement("h3", "MY CUSTOM SECURITY PRESETS", "ng-section-label"),
		textElement("p", "Private to your Telegram admin account. Maximum 3 presets per group.", "ng-custom-presets-hint"),
	);
	section.append(heading);

	const undoCard = document.createElement("div");
	if (!data.read_only && pendingUndo?.presetID && pendingUndo?.payload) {
		undoCard.className = "ng-preset-undo";
		undoCard.append(textElement("p", "Last preset apply can be undone. NexGuard will skip settings changed elsewhere.", "ng-custom-presets-hint"));
		const undoButton = presetButton("Undo last apply", "secondary", async () => {
			undoButton.disabled = true;
			undoButton.textContent = "Undoing…";
			try {
				const result = await api(`chats/${encodeURIComponent(chatID)}/custom-presets/${encodeURIComponent(pendingUndo.presetID)}/undo`, {
					method: "POST",
					body: pendingUndo.payload,
				});
				if (!active) return;
				haptic("success");
				const skipped = Array.isArray(result.skipped) ? result.skipped.length : 0;
				toast(skipped ? `Undo complete. ${skipped} externally changed setting(s) were kept.` : "Previous settings restored.");
				refresh(null);
			} catch (error) {
				if (!active) return;
				undoButton.disabled = false;
				undoButton.textContent = "Undo last apply";
				toast(errorMessage(error, "Could not undo this preset."), "error");
			}
		});
		undoCard.append(undoButton);
		section.append(undoCard);
	}

	const create = document.createElement("form");
	create.className = "ng-preset-create";
	create.noValidate = true;
	const name = document.createElement("input");
	name.type = "text";
	name.maxLength = 32;
	name.placeholder = "Preset name";
	name.setAttribute("aria-label", "Custom security preset name");
	name.autocomplete = "off";
	const save = presetButton("Save current security setup", "primary", () => create.requestSubmit(), Boolean(data.read_only));
	const saveError = textElement("p", "", "field-error");
	create.append(name, save, saveError);
	if (!data.read_only) section.append(create);

	const list = document.createElement("div");
	list.className = "ng-custom-presets-list";
	section.append(list);
	root.append(section);

	const basePath = `chats/${encodeURIComponent(chatID)}/custom-presets`;
	const load = async () => {
		list.replaceChildren(loading("Loading your presets…"));
		try {
			const result = await api(basePath);
			if (!active) return;
			const presets = Array.isArray(result.presets) ? result.presets : [];
			list.replaceChildren();
			const count = textElement("p", `${presets.length} of ${result.limit ?? 3} saved`, "ng-custom-presets-count");
			list.append(count);
			if (presets.length === 0) {
				list.append(textElement("p", "No custom presets saved yet.", "ng-custom-presets-empty"));
			}
			for (const preset of presets) {
				const card = document.createElement("article");
				card.className = "ng-preset-card";
				const top = document.createElement("div");
				top.className = "ng-preset-card-top";
				top.append(textElement("strong", preset.name, "ng-preset-name"));
				const actions = document.createElement("div");
				actions.className = "ng-preset-actions";
				const previewButton = presetButton("Preview", "secondary", async () => {
					previewButton.disabled = true;
					previewButton.textContent = "Loading…";
					try {
						const preview = await api(`${basePath}/${encodeURIComponent(preset.id)}/preview`, { method: "POST", body: {} });
						if (!active) return;
						previewButton.disabled = false;
						previewButton.textContent = "Refresh preview";
						previewBox.replaceChildren();
						previewBox.append(textElement("strong", "Changes before applying", "ng-preset-preview-title"));
						if (!preview.changes?.length) {
							previewBox.append(textElement("p", "This preset already matches the current settings.", "ng-custom-presets-hint"));
							return;
						}
						for (const change of preview.changes) {
							const row = document.createElement("div");
							row.className = "ng-preset-diff-row";
							row.append(
								textElement("span", presetSettingLabel(change.key, data), "ng-preset-diff-label"),
								textElement("span", `${presetDisplayValue(change.current)} → ${presetDisplayValue(change.target)}`, "ng-preset-diff-values"),
							);
							previewBox.append(row);
						}
						previewBox.append(presetButton("Apply preset", "primary", async () => {
							const applyButton = previewBox.querySelector("button");
							if (applyButton) {
								applyButton.disabled = true;
								applyButton.textContent = "Applying…";
							}
							try {
								const applied = await api(`${basePath}/${encodeURIComponent(preset.id)}/apply`, { method: "POST", body: {} });
								if (!active) return;
								haptic("success");
								toast("Custom security preset applied.");
								refresh(applied.undo ? { presetID: preset.id, payload: applied.undo } : null);
							} catch (error) {
								if (!active) return;
								if (error.payload?.undo) {
									refresh({ presetID: preset.id, payload: error.payload.undo });
									return;
								}
								if (applyButton) {
									applyButton.disabled = false;
									applyButton.textContent = "Apply preset";
								}
								toast(errorMessage(error, "Could not apply this preset."), "error");
							}
						}));
					} catch (error) {
						if (!active) return;
						previewButton.disabled = false;
						previewButton.textContent = "Preview";
						previewBox.replaceChildren(textElement("p", errorMessage(error, "Could not preview this preset."), "field-error"));
					}
				});
				const previewBox = document.createElement("div");
				previewBox.className = "ng-preset-preview";
				const renameInput = document.createElement("input");
				renameInput.type = "text";
				renameInput.maxLength = 32;
				renameInput.value = preset.name;
				renameInput.setAttribute("aria-label", "New preset name");
				renameInput.hidden = true;
				const renameButton = presetButton("Rename", "secondary", async () => {
					if (renameInput.hidden) { renameInput.hidden = false; renameButton.textContent = "Save name"; renameInput.focus(); return; }
					renameButton.disabled = true;
					try {
						await api(`${basePath}/${encodeURIComponent(preset.id)}`, { method: "PUT", body: { name: renameInput.value.trim(), changes: preset.changes } });
						if (!active) return;
						toast("Preset updated.");
						await load();
					} catch (error) { if (active) toast(errorMessage(error, "Could not update this preset."), "error"); }
					finally { renameButton.disabled = false; }
				});
				const duplicateButton = presetButton("Duplicate", "secondary", async () => {
					duplicateButton.disabled = true;
					try {
						await api(`${basePath}/${encodeURIComponent(preset.id)}/duplicate`, { method: "POST", body: { name: (preset.name + " copy").slice(0, 32) } });
						if (!active) return;
						toast("Preset duplicated.");
						await load();
					} catch (error) { if (active) toast(errorMessage(error, "Could not duplicate this preset."), "error"); duplicateButton.disabled = false; }
				});
				const deleteButton = presetButton("Delete", "link-button", async () => {
					if (deleteButton.dataset.confirm !== "yes") {
						deleteButton.dataset.confirm = "yes";
						deleteButton.textContent = "Confirm delete";
						return;
					}
					deleteButton.disabled = true;
					try {
						await api(`${basePath}/${encodeURIComponent(preset.id)}`, { method: "DELETE" });
						if (!active) return;
						toast("Preset deleted.");
						await load();
					} catch (error) {
						if (!active) return;
						deleteButton.disabled = false;
						deleteButton.dataset.confirm = "no";
						deleteButton.textContent = "Delete";
						toast(errorMessage(error, "Could not delete this preset."), "error");
					}
				});
				if (!data.read_only) {
					actions.append(previewButton, renameButton, duplicateButton, deleteButton);
					top.append(actions);
				}
				card.append(top, renameInput, previewBox);
				list.append(card);
			}
			if (!data.read_only) {
				const atLimit = presets.length >= (result.limit ?? 3);
				name.disabled = atLimit;
				save.disabled = atLimit;
				save.textContent = atLimit ? "3 presets saved" : "Save current security setup";
			}
		} catch (error) {
			if (!active) return;
			list.replaceChildren(
				textElement("p", errorMessage(error, "Could not load your custom presets."), "field-error"),
				presetButton("Retry", "secondary", load),
			);
		}
	};

	create.addEventListener("submit", async (event) => {
		event.preventDefault();
		const presetName = name.value.trim();
		const changes = presetSnapshot(data, pendingChanges);
		if (!presetName) {
			saveError.textContent = "Enter a name for this preset.";
			name.focus();
			return;
		}
		if (Object.keys(changes).length === 0) {
			saveError.textContent = "No security settings are available to save.";
			return;
		}
		save.disabled = true;
		save.textContent = "Saving…";
		saveError.textContent = "";
		try {
			await api(basePath, { method: "POST", body: { name: presetName, changes } });
			if (!active) return;
			name.value = "";
			toast("Custom preset saved.");
			haptic("success");
			await load();
		} catch (error) {
			if (!active) return;
			save.disabled = false;
			save.textContent = "Save current security setup";
			saveError.textContent = errorMessage(error, "Could not save this preset.");
		}
	});
	load();
}

// setClosingConfirmation makes Telegram ask before closing the Mini App while
// changes are unsaved.
let closingConfirmation = false;
function setClosingConfirmation(enabled) {
	if (!supports("6.2") || enabled === closingConfirmation) {
		return;
	}
	closingConfirmation = enabled;
	if (enabled) {
		telegram.enableClosingConfirmation();
	} else {
		telegram.disableClosingConfirmation();
	}
}

export async function renderSettings(root, chatID, chat = {}, pendingUndo = null) {
	clear(root);
	root.append(loading("Loading settings…"));
	const route = window.location.hash;

	let data;
	try {
		data = await api(`chats/${encodeURIComponent(chatID)}/settings`);
	} catch (error) {
		if (window.location.hash === route) {
			showError(root, error, () => renderSettings(root, chatID, chat, pendingUndo));
		}
		return;
	}
	// The user may have moved on while this loaded; drawing now would put a
	// leave guard on another screen.
	if (window.location.hash !== route) {
		return;
	}
	drawSettings(root, chatID, data, chat, pendingUndo);
}
