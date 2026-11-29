import assert from "node:assert/strict";
import test from "node:test";
import { commandModules } from "../web/screens/commands-data.js";

test("fourth Commands Guide batch lists verified utility modules and aliases", () => {
  const expected = {
    filters: ["/filter", "/addfilter", "/filters", "/stop", "/rmfilter", "/removefilter", "/stopall"],
    notes: ["/save", "/addnote", "/get", "/notes", "/saved", "/clear", "/rmnote", "/clearall", "/privnote", "/privatenotes"],
    logchannels: ["/setlog", "/unsetlog", "/logchannel", "/logcategories", "/log", "/nolog"],
    rules: ["/rules", "/setrules", "/resetrules", "/clearrules", "/privaterules", "/rulesbtn", "/rulesbutton", "/resetrulesbutton", "/resetrulesbtn"],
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
