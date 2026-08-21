"use strict";

const $ = (id) => document.getElementById(id);
const errorBox = $("errorBox");

function showError(msg) {
  errorBox.hidden = false;
  errorBox.textContent = msg;
}

function clearError() {
  errorBox.hidden = true;
  errorBox.textContent = "";
}

async function postJSON(url, body) {
  clearError();
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  let data = null;
  try {
    data = await res.json();
  } catch (e) {
    data = {};
  }
  if (!res.ok) {
    throw new Error((data && data.error) ? data.error : ("HTTP " + res.status));
  }
  return data;
}

function fmt(v) {
  return v.toFixed(2);
}

function phaseTable(phases) {
  const rows = ["a", "b", "c"].map((name) => {
    const p = phases[name];
    return `<tr><td>${name}</td><td>${fmt(p.mag)}</td><td>${fmt(p.ang_deg)}</td></tr>`;
  }).join("");
  return `<table class="tbl"><thead><tr><th>phase</th><th>mag</th><th>ang_deg</th></tr></thead><tbody>${rows}</tbody></table>`;
}

function seqTable(seq) {
  const rows = [
    ["zero", "V0"],
    ["positive", "V1"],
    ["negative", "V2"],
  ].map(([key, label]) => {
    const p = seq[key];
    return `<tr><td>${label}</td><td>${fmt(p.mag)}</td><td>${fmt(p.ang_deg)}</td></tr>`;
  }).join("");
  return `<table class="tbl"><thead><tr><th>sequence</th><th>mag</th><th>ang_deg</th></tr></thead><tbody>${rows}</tbody></table>`;
}

function drawPhasors(phasors, note) {
  const svg = $("phasorSvg");
  svg.innerHTML = "";
  const maxMag = Math.max(...phasors.map((p) => p.mag), 1);
  const scale = 180 / maxMag;
  const colors = ["#d33", "#29a", "#385"];
  const names = ["a", "b", "c"];
  const defs = document.createElementNS("http://www.w3.org/2000/svg", "defs");
  const marker = document.createElementNS("http://www.w3.org/2000/svg", "marker");
  marker.setAttribute("id", "arrow");
  marker.setAttribute("viewBox", "0 0 10 10");
  marker.setAttribute("refX", "8");
  marker.setAttribute("refY", "5");
  marker.setAttribute("markerWidth", "6");
  marker.setAttribute("markerHeight", "6");
  marker.setAttribute("orient", "auto-start-reverse");
  marker.innerHTML = '<path d="M0 0 L10 5 L0 10 z" fill="#222"></path>';
  defs.appendChild(marker);
  svg.appendChild(defs);

  const axis = (len) => {
    const l = document.createElementNS("http://www.w3.org/2000/svg", "line");
    l.setAttribute("x1", -len);
    l.setAttribute("y1", 0);
    l.setAttribute("x2", len);
    l.setAttribute("y2", 0);
    l.setAttribute("stroke", "#ccc");
    return l;
  };
  svg.appendChild(axis(210));
  const axisY = document.createElementNS("http://www.w3.org/2000/svg", "line");
  axisY.setAttribute("x1", 0);
  axisY.setAttribute("y1", -210);
  axisY.setAttribute("x2", 0);
  axisY.setAttribute("y2", 210);
  axisY.setAttribute("stroke", "#ccc");
  svg.appendChild(axisY);

  phasors.forEach((p, i) => {
    const rad = (p.ang_deg * Math.PI) / 180;
    const x = p.mag * Math.cos(rad) * scale;
    const y = -p.mag * Math.sin(rad) * scale;
    const line = document.createElementNS("http://www.w3.org/2000/svg", "line");
    line.setAttribute("x1", 0);
    line.setAttribute("y1", 0);
    line.setAttribute("x2", x);
    line.setAttribute("y2", y);
    line.setAttribute("stroke", colors[i]);
    line.setAttribute("stroke-width", "3");
    line.setAttribute("marker-end", "url(#arrow)");
    svg.appendChild(line);
    const tip = document.createElementNS("http://www.w3.org/2000/svg", "text");
    tip.setAttribute("x", x + 8);
    tip.setAttribute("y", y - 8);
    tip.setAttribute("fill", colors[i]);
    tip.textContent = names[i] + " " + fmt(p.mag) + "∠" + fmt(p.ang_deg) + "°";
    svg.appendChild(tip);
  });
  $("phasorNote").innerHTML = note;
}

function tripletToList(t) {
  return ["a", "b", "c"].map((k) => ({ mag: t[k].mag, ang_deg: t[k].ang_deg }));
}

$("loadExample").addEventListener("click", async () => {
  clearError();
  const name = $("exampleSelect").value;
  const res = await fetch("/api/examples");
  if (!res.ok) {
    showError("failed to load examples");
    return;
  }
  const all = await res.json();
  const data = all[name];
  if (!data) {
    showError("example not found");
    return;
  }
  $("toMode").value = data.mode || "phase";
  const p = data.phases;
  $("toMagA").value = p.a.mag;
  $("toAngA").value = p.a.ang_deg;
  $("toMagB").value = p.b.mag;
  $("toAngB").value = p.b.ang_deg;
  $("toMagC").value = p.c.mag;
  $("toAngC").value = p.c.ang_deg;
});

$("toSeqBtn").addEventListener("click", async () => {
  const body = {
    mode: $("toMode").value,
    phases: {
      a: { mag: Number($("toMagA").value), ang_deg: Number($("toAngA").value) },
      b: { mag: Number($("toMagB").value), ang_deg: Number($("toAngB").value) },
      c: { mag: Number($("toMagC").value), ang_deg: Number($("toAngC").value) },
    },
  };
  try {
    const data = await postJSON("/api/to-seq", body);
    const b = data.balance;
    $("toSeqResult").innerHTML =
      seqTable(data.seq) +
      `<p>|V1| = ${fmt(b.positive_mag)}, |V2| = ${fmt(b.negative_mag)}, |V0| = ${fmt(b.zero_mag)}, balanced = ${b.balanced}</p>`;
    drawPhasors(tripletToList(data.phases), "abc input drawn from /api/to-seq response");
  } catch (e) {
    showError(e.message);
  }
});

$("fromSeqBtn").addEventListener("click", async () => {
  const body = {
    mode: $("fromMode").value,
    seq: {
      zero: { mag: Number($("fromMag0").value), ang_deg: Number($("fromAng0").value) },
      positive: { mag: Number($("fromMag1").value), ang_deg: Number($("fromAng1").value) },
      negative: { mag: Number($("fromMag2").value), ang_deg: Number($("fromAng2").value) },
    },
  };
  try {
    const data = await postJSON("/api/from-seq", body);
    $("fromSeqResult").innerHTML = phaseTable(data.phases);
    drawPhasors(tripletToList(data.phases), "abc phases drawn from /api/from-seq response");
  } catch (e) {
    showError(e.message);
  }
});

$("slgBtn").addEventListener("click", async () => {
  const dto = (magId, angId) => ({ mag: Number($(magId).value), ang_deg: Number($(angId).value) });
  const body = {
    fault_phase: $("slgPhase").value,
    z1: dto("slgZ1Mag", "slgZ1Ang"),
    z2: dto("slgZ2Mag", "slgZ2Ang"),
    z0: dto("slgZ0Mag", "slgZ0Ang"),
    prefault_voltage: dto("slgVfMag", "slgVfAng"),
  };
  try {
    const data = await postJSON("/api/slg", body);
    const sc = data.sequence_currents;
    const names = ["zero", "positive", "negative"];
    const seqRows = names.map((k) => {
      const p = sc[k];
      return `<tr><td>${k}</td><td>${fmt(p.mag)}</td><td>${fmt(p.ang_deg)}</td></tr>`;
    }).join("");
    const labels = ["a", "b", "c"];
    const postRows = data.postfault_voltages.map((p, i) =>
      `<tr><td>${labels[i]}</td><td>${fmt(p.mag)}</td><td>${fmt(p.ang_deg)}</td></tr>`
    ).join("");
    $("slgResult").innerHTML =
      `<p>fault current ${labels.indexOf(data.fault_phase)}-phase: ${fmt(data.fault_current.mag)} ∠ ${fmt(data.fault_current.ang_deg)}°</p>` +
      `<p>fault phase voltage drop: ${fmt(data.fault_phase_voltage_drop.mag)} ∠ ${fmt(data.fault_phase_voltage_drop.ang_deg)}°</p>` +
      `<h3>sequence currents</h3><table class="tbl"><thead><tr><th>seq</th><th>mag</th><th>ang_deg</th></tr></thead><tbody>${seqRows}</tbody></table>` +
      `<h3>postfault phase voltages</h3><table class="tbl"><thead><tr><th>phase</th><th>mag</th><th>ang_deg</th></tr></thead><tbody>${postRows}</tbody></table>`;
    drawPhasors(data.postfault_voltages.map((p) => ({ mag: p.mag, ang_deg: p.ang_deg })), "postfault phase voltages drawn from /api/slg response");
  } catch (e) {
    showError(e.message);
  }
});
