// Standalone minimal Proxy settings view — replaces the complex Settings pages while reusing /api/settings.
(function () {
  function injectStyle() {
    if (document.getElementById("px-view-style")) return;
    const st = document.createElement("style");
    st.id = "px-view-style";
    st.textContent = `
      .px-wrap { max-width:680px; display:flex; flex-direction:column; gap:14px; padding:8px 0 28px; }
      .px-card { background:var(--panel, var(--card, #fff)); border:1px solid var(--line, rgba(127,127,127,.16)); border-radius:14px; padding:18px 20px; display:flex; flex-direction:column; gap:14px; }
      .px-title { font-size:16px; font-weight:700; }
      .px-sub { font-size:12px; opacity:.62; margin-top:2px; }
      .px-opts { display:flex; gap:8px; flex-wrap:wrap; }
      .px-opt { appearance:none; border:1px solid var(--line, rgba(127,127,127,.22)); background:transparent; color:inherit; font-size:12.5px; font-weight:500; padding:7px 14px; border-radius:9px; cursor:pointer; }
      .px-opt.on { background:#2563eb; border-color:#2563eb; color:#fff; font-weight:600; }
      .px-field { display:flex; flex-direction:column; gap:5px; font-size:12px; }
      .px-field > span { opacity:.72; }
      .px-input { padding:8px 12px; border-radius:10px; border:1px solid var(--line, rgba(127,127,127,.24)); background:transparent; color:inherit; font-size:13px; outline:none; font-family:ui-monospace,Consolas,monospace; }
      .px-input:focus { border-color:#2563eb; box-shadow:0 0 0 3px rgba(37,99,235,.12); }
      .px-foot { display:flex; align-items:center; justify-content:space-between; gap:10px; }
      .px-msg { font-size:12px; opacity:.75; }
      .px-btn { appearance:none; border:1px solid #2563eb; background:#2563eb; color:#fff; font-size:12.5px; font-weight:600; padding:7px 16px; border-radius:9px; cursor:pointer; }
      .px-btn:hover { background:#1d4ed8; }
      .px-btn:disabled { opacity:.5; cursor:default; }
    `;
    document.head.append(st);
  }

  function h(tag, cls, text) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text !== undefined && text !== null) n.textContent = String(text);
    return n;
  }

  async function mountProxyView() {
    const host = document.getElementById("proxySimpleHost");
    if (!host || host.dataset.mounted === "1") return;
    host.dataset.mounted = "1";
    injectStyle();

    const wrap = h("div", "px-wrap");
    const card = h("div", "px-card");

    const head = h("div");
    head.append(
      h("div", "px-title", "网络代理"),
      h("div", "px-sub", "配置网关与上游模型请求使用的 HTTP / SOCKS5 代理")
    );

    const opts = h("div", "px-opts");
    let mode = "system"; // "system" | "direct" | "custom"
    const btns = {};
    for (const [k, label] of [["system", "跟随系统代理"], ["direct", "直连（无代理）"], ["custom", "自定义代理"]]) {
      const b = h("button", "px-opt", label);
      b.type = "button";
      b.onclick = () => setMode(k);
      btns[k] = b;
      opts.append(b);
    }

    const fUrl = h("label", "px-field");
    fUrl.append(h("span", "", "代理地址（支持 http://、https://、socks5://）"));
    const iUrl = h("input", "px-input");
    iUrl.placeholder = "http://127.0.0.1:12450";
    fUrl.append(iUrl);

    const foot = h("div", "px-foot");
    const msg = h("span", "px-msg", "");
    const btnSave = h("button", "px-btn", "保存");
    btnSave.type = "button";
    foot.append(msg, btnSave);

    card.append(head, opts, fUrl, foot);
    wrap.append(card);
    host.append(wrap);

    function setMode(m) {
      mode = m;
      for (const k in btns) btns[k].classList.toggle("on", k === m);
      fUrl.hidden = m !== "custom";
    }

    async function load() {
      try {
        const r = await fetch("/api/settings");
        if (!r.ok) return;
        const s = await r.json();
        const p = (s.proxy || "").trim();
        if (!p || p === "system") {
          setMode("system");
        } else if (p === "direct" || p === "none" || p === "off") {
          setMode("direct");
        } else {
          setMode("custom");
          iUrl.value = p;
        }
        if (!iUrl.value && s.proxyCustom) iUrl.value = s.proxyCustom;
      } catch {}
    }

    btnSave.onclick = async () => {
      const val = mode === "system" ? "" : mode === "direct" ? "direct" : iUrl.value.trim();
      if (mode === "custom" && !val) {
        msg.textContent = "请输入代理地址";
        return;
      }
      btnSave.disabled = true;
      msg.textContent = "正在保存...";
      try {
        const payload = { proxy: val };
        if (mode === "custom") payload.proxyCustom = val;
        const r = await fetch("/api/settings", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });
        if (!r.ok) throw new Error((await r.text()) || "HTTP " + r.status);
        msg.textContent = "已保存并生效";
      } catch (err) {
        msg.textContent = "保存失败: " + err.message;
      } finally {
        btnSave.disabled = false;
      }
    };

    load();
  }

  document.addEventListener("DOMContentLoaded", mountProxyView);
  if (document.readyState !== "loading") mountProxyView();
})();
