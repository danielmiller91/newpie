const navBtn = () => mode === "window" && document.querySelector('#nav button[data-view="plugins"]');
window.renderPluginDot = async () => {
  if (!navBtn()) return;
  const u = await api("plugins/updates").catch(() => null);
  const n = u?.waiting?.length || 0;
  if (pluginUpdates !== n) {
    pluginUpdates = n;
    navSubs();
  }
  const title = n ? t(n === 1 ? "An update for {name} is out" : "Updates for {n} plugins are out", { n, name: u.waiting[0].package }) : "";
  const button = navBtn();
  if (button) {
    button.classList.toggle("has-dot", !!title);
    if (title) button.title = title;
    else button.removeAttribute("title");
  }
};

renderPluginDot();
window.addEventListener("focus", () => renderPluginDot());
setInterval(() => renderPluginDot(), 15 * 60 * 1000);
