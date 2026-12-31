// Standalone Token Usage Board — Bar Chart (7/30/90/All with Y-axis ticks) + Yearly Heatmap.
(function () {
  let days = 30;
  let selectedYear = 0; // 0 = auto current year from server clock (handles year rollover automatically)
  let lastData = null;

  function h(tag, cls, text) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text !== undefined && text !== null) n.textContent = String(text);
    return n;
  }

  function fmtTok(n) {
    if (!n) return "0";
    if (n >= 1e9) return (n / 1e9).toFixed(2).replace(/\.00$/, "") + "B";
    if (n >= 1e6) return (n / 1e6).toFixed(2).replace(/\.00$/, "") + "M";
    if (n >= 1e3) return (n / 1e3).toFixed(1).replace(/\.0$/, "") + "K";
    return String(n);
  }

  function fmtAxis(n) {
    if (n <= 0) return "0";
    if (n >= 1e9) return (n / 1e9).toFixed(n >= 1e10 ? 0 : 2).replace(/\.?0+$/, "") + "B";
    if (n >= 1e6) return (n / 1e6).toFixed(n >= 1e7 ? 0 : 1).replace(/\.0$/, "") + "M";
    if (n >= 1e3) return (n / 1e3).toFixed(0) + "K";
    return String(Math.round(n));
  }

  function niceCeiling(maxVal) {
    if (maxVal <= 0) return 4;
    const exp = Math.pow(10, Math.floor(Math.log10(maxVal)));
    const f = maxVal / exp;
    let nice = 10;
    if (f <= 1.2) nice = 1.2;
    else if (f <= 2) nice = 2;
    else if (f <= 2.5) nice = 2.5;
    else if (f <= 4) nice = 4;
    else if (f <= 5) nice = 5;
    else if (f <= 6) nice = 6;
    else if (f <= 8) nice = 8;
    return nice * exp;
  }

  function renderDailySVG(daily) {
    const W = 880, H = 210, padL = 52, padR = 12, padT = 14, padB = 26;
    const totals = daily.map((d) => d.input + d.output + d.cache_write + d.cache_read);
    const rawMax = Math.max(0, ...totals);
    const maxV = niceCeiling(rawMax);
    const n = Math.max(1, daily.length);
    const plotW = W - padL - padR;
    const plotH = H - padT - padB;
    const slotW = plotW / n;
    const barW = Math.max(2, Math.min(20, slotW * 0.64));

    let out = "";
    // Y-axis ticks & dashed grid lines (4 intervals: 0%, 25%, 50%, 75%, 100%)
    for (let k = 0; k <= 4; k++) {
      const val = (maxV * k) / 4;
      const y = H - padB - (k / 4) * plotH;
      out += `<line x1="${padL}" y1="${y.toFixed(1)}" x2="${W - padR}" y2="${y.toFixed(1)}" stroke="currentColor" stroke-opacity="${k === 0 ? "0.14" : "0.08"}" ${k === 0 ? "" : 'stroke-dasharray="3 3"'}/>`;
      out += `<text x="${padL - 8}" y="${(y + 3.5).toFixed(1)}" text-anchor="end" font-size="10.5" fill="currentColor" opacity="0.52">${fmtAxis(val)}</text>`;
    }

    // Bars + X-axis date ticks
    const tickCount = Math.min(7, n);
    const tickStep = Math.max(1, Math.floor((n - 1) / Math.max(1, tickCount - 1)));
    daily.forEach((d, i) => {
      const x = padL + i * slotW + (slotW - barW) / 2;
      let y = H - padB;
      const segs = [
        [d.input, "#3b82f6"],
        [d.output, "#10b981"],
        [d.cache_write, "#f59e0b"],
        [d.cache_read, "#93c5fd"],
      ];
      const tot = d.input + d.output + d.cache_write + d.cache_read;
      for (const [val, color] of segs) {
        if (!val) continue;
        const bh = (val / maxV) * plotH;
        y -= bh;
        out += `<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${barW.toFixed(1)}" height="${Math.max(1, bh).toFixed(1)}" rx="${barW >= 6 ? 2.5 : 1}" fill="${color}"><title>${d.date}\n总计: ${fmtTok(tot)}\n输入: ${fmtTok(d.input)} · 输出: ${fmtTok(d.output)}\n缓存写入: ${fmtTok(d.cache_write)} · 缓存读取: ${fmtTok(d.cache_read)}</title></rect>`;
      }
      const isLast = i === n - 1;
      const showTick = i === 0 || isLast || (i % tickStep === 0 && n - 1 - i >= Math.ceil(tickStep * 0.5));
      if (showTick) {
        const lbl = n > 120 ? d.date.slice(2, 7) : d.date.slice(5);
        out += `<text x="${(x + barW / 2).toFixed(1)}" y="${H - 7}" text-anchor="middle" font-size="10.5" fill="currentColor" opacity="0.52">${lbl}</text>`;
      }
    });

    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", `0 0 ${W} ${H}`);
    svg.style.cssText = "width:100%;height:210px;display:block;margin-top:14px;";
    svg.innerHTML = out;
    return svg;
  }

  function renderHeatmapSVG(heatmap, yr) {
    if (!heatmap || !heatmap.length) return h("div", "", "暂无热力图数据");
    const totals = heatmap.map((d) => d.input + d.output + d.cache_write + d.cache_read);
    const nonZero = totals.filter((v) => v > 0).sort((a, b) => a - b);
    const q = (p) => nonZero.length ? nonZero[Math.min(nonZero.length - 1, Math.floor(nonZero.length * p))] : 1;
    const t1 = q(0.25), t2 = q(0.5), t3 = q(0.75);
    const colors = ["rgba(127,127,127,0.11)", "#dbeafe", "#93c5fd", "#3b82f6", "#1d4ed8"];
    const level = (v) => v <= 0 ? 0 : (v <= t1 ? 1 : (v <= t2 ? 2 : (v <= t3 ? 3 : 4)));

    // Align Jan 1 to its real weekday (0=Sun..6=Sat)
    const firstWeekday = new Date(yr, 0, 1).getDay();
    const cell = 12, gap = 3.2, step = cell + gap;
    const padL = 26, padT = 18;
    const totalSlots = firstWeekday + heatmap.length;
    const cols = Math.ceil(totalSlots / 7);
    const W = padL + cols * step + 6;
    const H = padT + 7 * step + 4;

    let out = "";
    // Weekday labels on the left
    for (const [row, lbl] of [[1, "一"], [3, "三"], [5, "五"]]) {
      out += `<text x="0" y="${(padT + row * step + 9.5).toFixed(1)}" font-size="10" fill="currentColor" opacity="0.48">${lbl}</text>`;
    }

    let lastMonth = -1;
    heatmap.forEach((d, idx) => {
      const slot = firstWeekday + idx;
      const col = Math.floor(slot / 7);
      const row = slot % 7;
      const m = Number(d.date.slice(5, 7));
      if (m !== lastMonth && (idx === 0 || Number(d.date.slice(8, 10)) <= 7)) {
        lastMonth = m;
        out += `<text x="${(padL + col * step).toFixed(1)}" y="11" font-size="10" fill="currentColor" opacity="0.52">${m}月</text>`;
      }
      const tot = d.input + d.output + d.cache_write + d.cache_read;
      const c = colors[level(tot)];
      out += `<rect x="${(padL + col * step).toFixed(1)}" y="${(padT + row * step).toFixed(1)}" width="${cell}" height="${cell}" rx="2.5" fill="${c}"><title>${d.date}: ${fmtTok(tot)}</title></rect>`;
    });

    const wrap = h("div");
    wrap.style.cssText = "overflow-x:auto;padding-bottom:4px;";
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", `0 0 ${W} ${H}`);
    svg.style.cssText = "width:100%;max-width:" + Math.round(W) + "px;height:auto;display:block;";
    svg.innerHTML = out;
    wrap.append(svg);
    return wrap;
  }

  function makePillGroup(items, activeVal, onPick) {
    const box = h("div");
    box.style.cssText = "display:inline-flex;gap:3px;padding:3px;border-radius:9px;background:rgba(127,127,127,.1);";
    for (const [val, lbl] of items) {
      const on = val === activeVal;
      const b = h("button", "", lbl);
      b.type = "button";
      b.style.cssText = `border:0;cursor:pointer;font-size:12px;padding:4px 11px;border-radius:7px;font-weight:${on ? "600" : "500"};background:${on ? "var(--bg, #fff)" : "transparent"};color:inherit;opacity:${on ? "1" : ".68"};box-shadow:${on ? "0 1px 3px rgba(0,0,0,.08)" : "none"};`;
      b.onclick = () => onPick(val);
      box.append(b);
    }
    return box;
  }

  function draw(root, data, reload) {
    root.replaceChildren();
    const wrap = h("div", "tb-wrap");
    wrap.style.cssText = "display:flex;flex-direction:column;gap:14px;margin-bottom:18px;";

    // Card 1: Token Usage Bar Chart
    const cBar = h("div", "card");
    cBar.style.cssText = "padding:18px 20px;border-radius:16px;background:var(--panel, var(--card, #fff));border:1px solid var(--line, rgba(127,127,127,.16));";

    const bHead = h("div");
    bHead.style.cssText = "display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;";
    const bLeft = h("div");
    const bTitle = h("div", "", "Token 用量");
    bTitle.style.cssText = "font-size:15px;font-weight:700;";
    const bSub = h("div", "", `数据源: ${(data.scanned_sources || []).join(" · ") || "无"}`);
    bSub.style.cssText = "font-size:11px;opacity:.58;margin-top:2px;";
    bLeft.append(bTitle, bSub);

    const bRight = h("div");
    bRight.style.cssText = "display:flex;align-items:center;gap:8px;";
    const rangePills = makePillGroup(
      [[7, "7 天"], [30, "30 天"], [90, "90 天"], [0, "全部"]],
      days,
      (v) => { if (days !== v) { days = v; reload(false); } }
    );
    const btnRef = h("button", "ghost", "刷新");
    btnRef.type = "button";
    btnRef.style.cssText = "font-size:12px;padding:4px 10px;";
    btnRef.onclick = () => reload(true);
    bRight.append(rangePills, btnRef);
    bHead.append(bLeft, bRight);

    const rangeLabel = days === 0 ? "全部累计" : `近 ${days} 天`;
    const bStats = h("div");
    bStats.style.cssText = "display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-top:16px;";
    for (const [k, v] of [
      ["今日", fmtTok(data.today_tokens)],
      ["本月", fmtTok(data.month_tokens)],
      [rangeLabel, fmtTok(data.period_tokens)],
      ["日均（有用量的天）", fmtTok(data.daily_avg_tokens)],
    ]) {
      const cell = h("div");
      const lk = h("div", "", k);
      lk.style.cssText = "opacity:.62;font-size:12px;";
      const lv = h("div", "", v);
      lv.style.cssText = "font-weight:700;font-size:20px;margin-top:3px;letter-spacing:-0.3px;";
      cell.append(lk, lv);
      bStats.append(cell);
    }

    const legend = h("div");
    legend.style.cssText = "display:flex;gap:16px;font-size:11.5px;opacity:.72;margin-top:10px;flex-wrap:wrap;align-items:center;";
    for (const [lbl, col] of [["输入", "#3b82f6"], ["输出", "#10b981"], ["缓存写入", "#f59e0b"], ["缓存读取", "#93c5fd"]]) {
      const item = h("span");
      item.innerHTML = `<span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:${col};margin-right:5px;vertical-align:middle;"></span>${lbl}`;
      legend.append(item);
    }

    cBar.append(bHead, bStats, renderDailySVG(data.daily || []), legend);
    wrap.append(cBar);

    // Card 2: Yearly Activity Heatmap
    const cHeat = h("div", "card");
    cHeat.style.cssText = "padding:18px 20px;border-radius:16px;background:var(--panel, var(--card, #fff));border:1px solid var(--line, rgba(127,127,127,.16));";

    const hHead = h("div");
    hHead.style.cssText = "display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;margin-bottom:14px;";
    const hLeft = h("div");
    const hTitle = h("div", "", `${data.year} 年活跃热力图`);
    hTitle.style.cssText = "font-size:15px;font-weight:700;";
    const hSub = h("div", "", `全年累计 ${fmtTok(data.year_tokens)} · 活跃 ${data.year_active_days || 0} 天`);
    hSub.style.cssText = "font-size:11.5px;opacity:.62;margin-top:2px;";
    hLeft.append(hTitle, hSub);

    const hRight = h("div");
    hRight.style.cssText = "display:flex;align-items:center;gap:12px;flex-wrap:wrap;";
    const curY = new Date().getFullYear();
    const minY = Math.min(curY - 1, ...(data.available_years || [curY]));
    const maxY = Math.max(curY + 1, ...(data.available_years || [curY]));
    const yearCtrl = h("div");
    yearCtrl.style.cssText = "display:inline-flex;align-items:center;gap:4px;padding:2px 4px;border-radius:9px;background:rgba(127,127,127,.1);";
    const btnPrev = h("button", "", "‹");
    btnPrev.type = "button";
    btnPrev.title = "上一年";
    btnPrev.style.cssText = "border:0;background:transparent;color:inherit;cursor:pointer;padding:2px 7px;font-size:14px;border-radius:6px;";
    btnPrev.disabled = data.year <= minY;
    btnPrev.onclick = () => { selectedYear = data.year - 1; reload(false); };
    const selYear = document.createElement("select");
    selYear.style.cssText = "border:0;background:transparent;color:inherit;font-size:12px;font-weight:600;cursor:pointer;padding:3px 4px;outline:none;";
    for (let y = maxY; y >= minY; y--) {
      const opt = h("option", "", `${y} 年`);
      opt.value = String(y);
      if (y === data.year) opt.selected = true;
      selYear.append(opt);
    }
    selYear.onchange = () => { selectedYear = Number(selYear.value); reload(false); };
    const btnNext = h("button", "", "›");
    btnNext.type = "button";
    btnNext.title = "下一年";
    btnNext.style.cssText = "border:0;background:transparent;color:inherit;cursor:pointer;padding:2px 7px;font-size:14px;border-radius:6px;";
    btnNext.disabled = data.year >= maxY;
    btnNext.onclick = () => { selectedYear = data.year + 1; reload(false); };
    yearCtrl.append(btnPrev, selYear, btnNext);
    const hLeg = h("span");
    hLeg.style.cssText = "font-size:11px;opacity:.68;display:inline-flex;align-items:center;gap:4px;";
    hLeg.innerHTML = `少 <span style="display:inline-block;width:10px;height:10px;border-radius:2px;background:rgba(127,127,127,0.11)"></span><span style="display:inline-block;width:10px;height:10px;border-radius:2px;background:#dbeafe"></span><span style="display:inline-block;width:10px;height:10px;border-radius:2px;background:#93c5fd"></span><span style="display:inline-block;width:10px;height:10px;border-radius:2px;background:#3b82f6"></span><span style="display:inline-block;width:10px;height:10px;border-radius:2px;background:#1d4ed8"></span> 多`;
    hRight.append(yearCtrl, hLeg);
    hHead.append(hLeft, hRight);

    cHeat.append(hHead, renderHeatmapSVG(data.heatmap || [], data.year));
    wrap.append(cHeat);

    root.append(wrap);
  }

  window.mountTokenBoard = function mountTokenBoard(parent) {
    if (!parent) return;
    let host = parent.querySelector("#tokenBoardHost");
    if (!host) {
      host = h("div");
      host.id = "tokenBoardHost";
      parent.prepend(host);
    }
    async function load(force) {
      const reqYear = selectedYear;
      if (!force && lastData && lastData.days === days && (reqYear === 0 ? lastData.year === new Date().getFullYear() : lastData.year === reqYear)) {
        draw(host, lastData, load);
        return;
      }
      if (!lastData) host.textContent = "正在加载 Token 用量看板...";
      try {
        const r = await fetch(`/api/tokenboard/overview?days=${days}&year=${reqYear}${force ? "&refresh=1" : ""}`);
        if (!r.ok) throw new Error(await r.text());
        lastData = await r.json();
        draw(host, lastData, load);
      } catch (err) {
        host.textContent = "Token 看板加载失败: " + err.message;
      }
    }
    load(false);
  };
})();
