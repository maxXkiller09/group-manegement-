import assert from "node:assert/strict";
import test from "node:test";
import { commandModules } from "../web/screens/commands-data.js";

test("second Commands Guide batch lists verified security modules", () => {
  const expected = {
    antiflood: ["/flood", "/setflood", "/setfloodmode", "/delflood"],
    antiraid: ["/antiraid", "/raidtime", "/raidactiontime", "/autoantiraid"],
    captcha: ["/captcha", "/captchamode", "/captchajoin", "/captchatime", "/captchaaction", "/captchamaxattempts", "/captchapending", "/captchaclear"],
    spamdb: ["/spamdb"],
  };

  for (const [id, commands] of Object.entries(expected)) {
    const module = commandModules.find(item => item.id === id);
    assert.ok(module, "missing command module: " + id);
    assert.deepEqual(module.commands.map(item => item.name), commands);
    for (const command of module.commands) {
      assert.ok(command.title && command.what && command.how && command.example);
      assert.ok(["admin", "member", "owner"].includes(command.access));
      assert.ok(["direct", "builder", "mini", "conditional", "settings"].includes(command.action));
    }
  }
});
