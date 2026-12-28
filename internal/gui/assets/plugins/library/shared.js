window.agentEnvActs = (a) => a.env && !gatewayMode && !featuresOff.has("library")
  ? [{ name: t("Add environment variable"), literal: true, icon: "M5.5 3.5h-1.5v9h1.5 M10.5 3.5h1.5v9h-1.5 M6.5 8h3", sep: !agentPrefsOf(a) && !a.fields.length, run: async () => { if (await show("library") !== false) magpie.call("library", "env", a.id); } }]
  : [];

function libWay(name, label, cls) {
  if (gatewayMode) return [];
  const libOff = featuresOff.has("library");
  const go = el("button", "link " + cls, libOff ? t("Turn on the Library") : label);
  go.type = "button";
  go.onclick = async () => {
    if (!libOff) {
      if (await show("library") !== false) magpie.call("library", "server", name);
      return;
    }
    go.disabled = true;
    try {
      const next = await api("plugins/builtin", { id: "library", on: true });
      if (state.settings) state.settings.builtins = next;
      applyFeatures(next);
      status(t("The Library is on"), "ok", 1500);
      renderSettings();
    } catch (err) {
      go.disabled = false;
      status(t(err.message), "err");
    }
  };
  const line = el("div", "sub lib-way");
  line.append(go);
  return [line];
}

function libHidden(a) {
  return isHidden(a)
    || !!a.covers?.some((id) => isHidden({ id }))
    || !!(a.sharedBy?.length && a.sharedBy.every((id) => isHidden({ id })));
}

function libTabs(few, n = () => "", more = []) {
  const all = [
    ["instructions", t("Instructions")],
    ["memory", t("Memory")],
    ["mcp", t("MCP servers") + n("mcp")],
    ["skills", t("Skills") + n("skills")],
  ];
  return few ? all : [
    ...all,
    ["hooks", t("Hooks") + n("hooks")],
    ["env", t("Environment variables") + n("env")],
    ["subagents", t("Subagents") + n("subagents")],
    ["commands", t("Slash commands") + n("commands")],
    ["rules", t("Rules") + n("rules")],
    ["plugins", t("Claude plugins") + n("plugins")],
    ...more,
  ];
}
