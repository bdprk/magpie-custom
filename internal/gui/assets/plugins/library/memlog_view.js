// Generic external memory provider view — self-contained styling, decoupled from any specific memory engine.
(function () {
  function injectStyle() {
    if (document.getElementById("ml-view-style")) return;
    const st = document.createElement("style");
    st.id = "ml-view-style";
    st.textContent = `
      .ml-wrap { display:flex; flex-direction:column; gap:16px; padding:4px 0 28px; max-width:1040px; }
      .ml-card { background:var(--panel, var(--card, #fff)); border:1px solid var(--line, rgba(127,127,127,.16)); border-radius:14px; padding:16px 18px; }
      .ml-head { display:flex; align-items:center; justify-content:space-between; gap:12px; flex-wrap:wrap; }
      .ml-title-row { display:flex; align-items:center; gap:8px; }
      .ml-title { font-size:16px; font-weight:700; letter-spacing:-.2px; }
      .ml-sub { font-size:12px; opacity:.62; margin-top:3px; }
      .ml-badge { font-size:11px; font-weight:600; padding:2px 9px; border-radius:99px; }
      .ml-badge.ok { background:rgba(16,185,129,.13); color:#059669; }
      .ml-badge.err { background:rgba(239,68,68,.13); color:#dc2626; }
      .ml-actions { display:flex; align-items:center; gap:8px; flex-wrap:wrap; }
      .ml-btn { appearance:none; border:1px solid var(--line, rgba(127,127,127,.22)); background:var(--panel, var(--card, #fff)); color:inherit; font-size:12px; font-weight:500; padding:6px 12px; border-radius:9px; cursor:pointer; transition:background .15s, border-color .15s, opacity .15s; }
      .ml-btn:hover { background:rgba(127,127,127,.08); }
      .ml-btn:disabled { opacity:.5; cursor:default; }
      .ml-btn.primary { background:#2563eb; border-color:#2563eb; color:#fff; font-weight:600; }
      .ml-btn.primary:hover { background:#1d4ed8; border-color:#1d4ed8; }
      .ml-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(200px,1fr)); gap:12px; }
      .ml-m-label { font-size:12px; opacity:.62; }
      .ml-m-val { font-size:24px; font-weight:700; letter-spacing:-.4px; margin:6px 0 4px; }
      .ml-m-note { font-size:11.5px; opacity:.62; }
      .ml-bar { height:5px; border-radius:99px; background:rgba(127,127,127,.14); overflow:hidden; margin-top:10px; }
      .ml-bar > i { display:block; height:100%; border-radius:99px; }
      .ml-notice { margin-top:12px; padding:10px 14px; border-radius:10px; font-size:12px; line-height:1.6; background:rgba(245,158,11,.08); border:1px solid rgba(245,158,11,.24); }
      .ml-s-head { display:flex; justify-content:space-between; align-items:center; gap:8px; margin-bottom:12px; }
      .ml-s-title { font-size:14px; font-weight:600; }
      .ml-s-hint { font-size:11.5px; opacity:.58; }
      .ml-s-form { display:flex; gap:8px; }
      .ml-input { flex:1; padding:8px 12px; border-radius:10px; border:1px solid var(--line, rgba(127,127,127,.24)); background:transparent; color:inherit; font-size:13px; outline:none; }
      .ml-input:focus { border-color:#2563eb; box-shadow:0 0 0 3px rgba(37,99,235,.12); }
      .ml-hits { display:flex; flex-direction:column; gap:10px; margin-top:12px; }
      .ml-hit { padding:12px 14px; border-radius:10px; border:1px solid var(--line, rgba(127,127,127,.16)); background:rgba(127,127,127,.03); }
      .ml-hit-top { display:flex; justify-content:space-between; align-items:center; gap:8px; flex-wrap:wrap; font-size:12px; margin-bottom:6px; }
      .ml-hit-id { opacity:.72; font-family:ui-monospace,Consolas,monospace; }
      .ml-hit-score { font-weight:600; color:#2563eb; }
      .ml-hit-body { font-size:12.5px; line-height:1.6; white-space:pre-wrap; word-break:break-word; }
      .ml-hit-det { margin-top:6px; font-size:11px; opacity:.7; }
      .ml-hit-det summary { cursor:pointer; user-select:none; }
      .ml-hit-det div { margin-top:4px; font-family:ui-monospace,Consolas,monospace; }
      .ml-cfg-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(220px,1fr)); gap:10px; margin-top:10px; }
      .ml-field { display:flex; flex-direction:column; gap:4px; font-size:12px; }
      .ml-field > span { opacity:.72; }
      .ml-textarea { width:100%; min-height:110px; padding:10px 12px; border-radius:10px; border:1px solid var(--line, rgba(127,127,127,.24)); background:transparent; color:inherit; font-size:12.5px; line-height:1.6; font-family:ui-monospace,Consolas,monospace; resize:vertical; outline:none; box-sizing:border-box; }
      .ml-textarea:focus { border-color:#2563eb; box-shadow:0 0 0 3px rgba(37,99,235,.12); }
      .ml-btn.danger { color:#dc2626; border-color:rgba(239,68,68,.3); }
      .ml-btn.danger:hover { background:rgba(239,68,68,.08); }
      .ml-btn.sm { font-size:11px; padding:3px 8px; border-radius:7px; }
      .ml-tag { display:inline-block; font-size:10.5px; font-weight:600; padding:1px 7px; border-radius:99px; background:rgba(37,99,235,.12); color:#2563eb; margin-left:6px; }
      .ml-tag.tool { background:rgba(107,114,128,.14); color:#6b7280; }
      .ml-tag.stale { background:rgba(245,158,11,.15); color:#d97706; }
    `;
    document.head.append(st);
  }

  function h(tag, cls, text) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text !== undefined && text !== null) n.textContent = String(text);
    return n;
  }

  let cache = null;
  let lastQuery = "";
  let lastSearch = null;
  let cfgOpen = false;

  async function req(url, opts) {
    const r = await fetch(url, opts);
    if (!r.ok) throw new Error((await r.text()) || "HTTP " + r.status);
    return r.json();
  }

  window.renderMemlogPage = function renderMemlogPage(body) {
    injectStyle();
    body.replaceChildren();
    const wrap = h("div", "ml-wrap");

    // Header
    const head = h("div", "ml-head");
    const titleBox = h("div");
    const ttlRow = h("div", "ml-title-row");
    const ttl = h("span", "ml-title", "长期记忆");
    const badge = h("span", "ml-badge", "连接中...");
    ttlRow.append(ttl, badge);
    const sub = h("div", "ml-sub", "通用外部记忆引擎接口");
    titleBox.append(ttlRow, sub);

    const actions = h("div", "ml-actions");
    const btnCfg = h("button", "ml-btn", "引擎配置");
    btnCfg.type = "button";
    const btnRefresh = h("button", "ml-btn", "刷新");
    btnRefresh.type = "button";
    const btnSync = h("button", "ml-btn primary", "同步 / 整理");
    btnSync.type = "button";
    btnSync.hidden = true;
    actions.append(btnCfg, btnRefresh, btnSync);
    head.append(titleBox, actions);
    wrap.append(head);

    // Collapsible Provider Config Card
    const cfgCard = h("div", "ml-card");
    cfgCard.hidden = !cfgOpen;
    wrap.append(cfgCard);

    const statusBox = h("div");
    wrap.append(statusBox);

    // L0 Profile Card
    const profileCard = h("div", "ml-card");
    profileCard.hidden = true;
    wrap.append(profileCard);

    // Quick Record Card
    const recordCard = h("div", "ml-card");
    const rHead = h("div", "ml-s-head");
    rHead.append(
      h("span", "ml-s-title", "手动写入长期记忆"),
      h("span", "ml-s-hint", "直接追加高权重决策或事实到 L2 事件流")
    );
    const rRow = h("div", "ml-s-form");
    rRow.style.marginBottom = "8px";
    const rRole = document.createElement("select");
    rRole.className = "ml-input";
    rRole.style.flex = "0 0 130px";
    for (const [v, t] of [["decision", "decision (决策)"], ["user", "user (偏好/规则)"]]) {
      const opt = h("option", "", t);
      opt.value = v;
      rRole.append(opt);
    }
    const rProj = h("input", "ml-input");
    rProj.placeholder = "项目路径（留空则为全局记忆）";
    rRow.append(rRole, rProj);
    const rText = document.createElement("textarea");
    rText.className = "ml-textarea";
    rText.style.minHeight = "68px";
    rText.placeholder = "输入需要长期记住的规则、决策或事实...";
    const rFoot = h("div", "ml-actions");
    rFoot.style.cssText = "justify-content:flex-end;margin-top:8px;";
    const rStatus = h("span", "ml-sub", "");
    rStatus.style.marginRight = "auto";
    const rBtn = h("button", "ml-btn primary", "写入记忆");
    rBtn.type = "button";
    rBtn.onclick = async () => {
      const content = rText.value.trim();
      if (!content) return;
      rBtn.disabled = true;
      rStatus.textContent = "写入中...";
      try {
        await req("/api/memlog/record", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ content, role: rRole.value, project_root: rProj.value.trim() }),
        });
        rText.value = "";
        rStatus.textContent = "已写入 L2";
        await load(true);
      } catch (err) {
        rStatus.textContent = "写入失败: " + err.message;
      } finally {
        rBtn.disabled = false;
      }
    };
    rFoot.append(rStatus, rBtn);
    recordCard.append(rHead, rRow, rText, rFoot);
    wrap.append(recordCard);

    // Generic Search Card
    const searchCard = h("div", "ml-card");
    const sHead = h("div", "ml-s-head");
    sHead.append(
      h("span", "ml-s-title", "记忆检索与召回测试"),
      h("span", "ml-s-hint", "检验当前记忆引擎的检索命中与评分")
    );
    const sForm = h("form", "ml-s-form");
    const sInput = h("input", "ml-input");
    sInput.type = "search";
    sInput.placeholder = "输入关键词测试记忆召回...";
    sInput.value = lastQuery;
    const sBtn = h("button", "ml-btn primary", "检索");
    sBtn.type = "submit";
    sForm.append(sInput, sBtn);
    const sOut = h("div");
    searchCard.append(sHead, sForm, sOut);
    wrap.append(searchCard);

    body.append(wrap);

    function drawConfigForm(cfg) {
      cfgCard.replaceChildren();
      cfgCard.append(h("div", "ml-s-title", "外部记忆引擎配置（~/.config/magpie/memory-provider.json）"));
      const grid = h("div", "ml-cfg-grid");

      const field = (lbl, val, ph, isSelect) => {
        const box = h("label", "ml-field");
        box.append(h("span", "", lbl));
        const inp = isSelect ? document.createElement("select") : document.createElement("input");
        inp.className = "ml-input";
        if (isSelect) {
          for (const [v, t] of [["memlog", "memlog CLI"], ["http", "通用 HTTP JSON 接口"]]) {
            const opt = h("option", "", t);
            opt.value = v;
            if (v === val) opt.selected = true;
            inp.append(opt);
          }
        } else {
          inp.value = val || "";
          inp.placeholder = ph || "";
        }
        box.append(inp);
        return [box, inp];
      };

      const [bName, iName] = field("引擎名称", cfg.name, "memlog");
      const [bType, iType] = field("接入方式", cfg.type || "memlog", "", true);
      const [bExe, iExe] = field("可执行文件路径", cfg.exe_path, "D:\\...\\memlog.exe");
      const [bDir, iDir] = field("数据目录", cfg.data_dir, "D:/.../.memlog");
      const [bStUrl, iStUrl] = field("状态接口 GET URL", cfg.status_url, "http://127.0.0.1:8080/status");
      const [bSrUrl, iSrUrl] = field("检索接口 POST URL", cfg.search_url, "http://127.0.0.1:8080/search");
      const [bSyUrl, iSyUrl] = field("整理接口 POST URL (可选)", cfg.sync_url, "http://127.0.0.1:8080/sync");

      const toggleFields = () => {
        const isHttp = iType.value === "http";
        bExe.hidden = isHttp;
        bDir.hidden = isHttp;
        bStUrl.hidden = !isHttp;
        bSrUrl.hidden = !isHttp;
        bSyUrl.hidden = !isHttp;
      };
      iType.onchange = toggleFields;
      toggleFields();

      grid.append(bName, bType, bExe, bDir, bStUrl, bSrUrl, bSyUrl);

      const foot = h("div", "ml-actions");
      foot.style.cssText = "justify-content:flex-end;margin-top:12px;";
      const btnCancel = h("button", "ml-btn", "收起");
      btnCancel.type = "button";
      btnCancel.onclick = () => { cfgOpen = false; cfgCard.hidden = true; };
      const btnSave = h("button", "ml-btn primary", "保存并重连");
      btnSave.type = "button";
      btnSave.onclick = async () => {
        btnSave.disabled = true;
        try {
          await req("/api/memlog/config", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              name: iName.value.trim() || iType.value,
              type: iType.value,
              exe_path: iExe.value.trim(),
              data_dir: iDir.value.trim(),
              status_url: iStUrl.value.trim(),
              search_url: iSrUrl.value.trim(),
              sync_url: iSyUrl.value.trim(),
            }),
          });
          cfgOpen = false;
          cfgCard.hidden = true;
          await load(true);
        } catch (err) {
          alert("保存失败: " + err.message);
        } finally {
          btnSave.disabled = false;
        }
      };
      foot.append(btnCancel, btnSave);
      cfgCard.append(grid, foot);
    }

    function drawOverview(data) {
      statusBox.replaceChildren();
      const cfg = data.config || {};
      ttl.textContent = cfg.name ? `长期记忆 · ${cfg.name}` : "长期记忆";
      badge.className = "ml-badge " + (data.healthy ? "ok" : "err");
      badge.textContent = data.healthy ? "● 正常" : "● 异常";
      sub.textContent = data.subtitle || "";

      btnSync.hidden = !data.can_sync;
      if (data.sync_label) btnSync.textContent = data.sync_label;

      const grid = h("div", "ml-grid");
      for (const m of data.metrics || []) {
        const c = h("div", "ml-card");
        c.append(
          h("div", "ml-m-label", m.label),
          h("div", "ml-m-val", m.value),
          h("div", "ml-m-note", m.note || "")
        );
        if (typeof m.progress_pct === "number") {
          const b = h("div", "ml-bar");
          const fill = document.createElement("i");
          const col = m.tone === "warn" ? "#f59e0b" : m.tone === "ok" ? "#10b981" : "#3b82f6";
          fill.style.cssText = `width:${Math.max(0, Math.min(100, m.progress_pct)).toFixed(1)}%;background:${col};`;
          b.append(fill);
          c.append(b);
        }
        grid.append(c);
      }
      statusBox.append(grid);

      if ((data.notices || []).length) {
        const wBox = h("div", "ml-notice");
        for (const w of data.notices) wBox.append(h("div", "", "• " + w));
        statusBox.append(wBox);
      }
      drawProfile(data);
      drawConfigForm(cfg);
    }

    function drawProfile(data) {
      if (!data.profile_title && !data.profile_text) {
        profileCard.hidden = true;
        return;
      }
      profileCard.hidden = false;
      profileCard.replaceChildren();
      const pHead = h("div", "ml-s-head");
      pHead.append(
        h("span", "ml-s-title", data.profile_title || "全局记忆画像"),
        h("span", "ml-s-hint", data.profile_meta || "")
      );
      const pText = document.createElement("textarea");
      pText.className = "ml-textarea";
      pText.value = data.profile_text || "";
      const pFoot = h("div", "ml-actions");
      pFoot.style.cssText = "justify-content:flex-end;margin-top:8px;";
      const pMsg = h("span", "ml-sub", "");
      pMsg.style.marginRight = "auto";
      const pSave = h("button", "ml-btn primary", "保存画像");
      pSave.type = "button";
      pSave.onclick = async () => {
        pSave.disabled = true;
        pMsg.textContent = "保存中...";
        try {
          await req("/api/memlog/profile", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ content: pText.value }),
          });
          pMsg.textContent = "已保存";
          await load(true);
        } catch (err) {
          pMsg.textContent = "保存失败: " + err.message;
        } finally {
          pSave.disabled = false;
        }
      };
      pFoot.append(pMsg, pSave);
      profileCard.append(pHead, pText, pFoot);
    }

    function drawSearch(res) {
      sOut.replaceChildren();
      if (!res) return;
      if (res.meta) {
        const meta = h("div", "ml-sub", res.meta);
        meta.style.marginTop = "10px";
        sOut.append(meta);
      }
      const hits = res.hits || [];
      if (!hits.length) {
        const empty = h("div", "ml-sub", "无匹配结果");
        empty.style.marginTop = "10px";
        sOut.append(empty);
        return;
      }
      const list = h("div", "ml-hits");
      for (const item of hits) {
        const row = h("div", "ml-hit");
        const top = h("div", "ml-hit-top");
        const left = h("span", "ml-hit-id", `${item.id || ""}${item.scope ? " · " + item.scope : ""}`);
        for (const b of item.badges || []) {
          const cls = b === "tool" ? "ml-tag tool" : b === "stale" ? "ml-tag stale" : "ml-tag";
          left.append(h("span", cls, b));
        }
        const right = h("div", "ml-actions");
        right.append(h("span", "ml-hit-score", `${item.score ? "得分 " + item.score : ""}${item.meta ? " · " + item.meta : ""}`));
        if (item.id) {
          const btnRet = h("button", "ml-btn danger sm", "撤回");
          btnRet.type = "button";
          btnRet.onclick = async () => {
            btnRet.disabled = true;
            btnRet.textContent = "撤回中...";
            try {
              await req("/api/memlog/retract", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ event_id: item.id, reason: "retracted from magpie UI" }),
              });
              row.remove();
            } catch (err) {
              alert("撤回失败: " + err.message);
              btnRet.disabled = false;
              btnRet.textContent = "撤回";
            }
          };
          right.append(btnRet);
        }
        top.append(left, right);
        row.append(top, h("div", "ml-hit-body", item.content || "(无内容预览)"));
        if (item.detail) {
          const det = h("details", "ml-hit-det");
          det.append(h("summary", "", "诊断详情"), h("div", "", item.detail));
          row.append(det);
        }
        list.append(row);
      }
      sOut.append(list);
    }

    async function load(force) {
      if (!force && cache) {
        drawOverview(cache);
        if (lastSearch) drawSearch(lastSearch);
        return;
      }
      statusBox.textContent = "正在连接记忆引擎...";
      try {
        cache = await req("/api/memlog/status");
        drawOverview(cache);
      } catch (err) {
        badge.className = "ml-badge err";
        badge.textContent = "● 未连接";
        statusBox.textContent = "连接记忆引擎失败: " + err.message;
        try { drawConfigForm(await req("/api/memlog/config")); } catch {}
      }
    }

    btnCfg.onclick = () => {
      cfgOpen = !cfgOpen;
      cfgCard.hidden = !cfgOpen;
    };
    btnRefresh.onclick = () => load(true);
    btnSync.onclick = async () => {
      const orig = btnSync.textContent;
      btnSync.disabled = true;
      btnSync.textContent = "执行中...";
      try {
        await req("/api/memlog/sleep", { method: "POST" });
        await load(true);
      } catch (err) {
        alert("执行失败: " + err.message);
      } finally {
        btnSync.disabled = false;
        btnSync.textContent = orig;
      }
    };

    sForm.onsubmit = async (e) => {
      e.preventDefault();
      const q = sInput.value.trim();
      if (!q) return;
      lastQuery = q;
      sOut.textContent = "正在检索...";
      try {
        lastSearch = await req("/api/memlog/explain", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ query: q, limit: 8 }),
        });
        drawSearch(lastSearch);
      } catch (err) {
        sOut.textContent = "检索失败: " + err.message;
      }
    };

    load(false);
  };
})();
