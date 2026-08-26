const state = {};

async function call(path, params) {
  const url = params
    ? path + "?" + new URLSearchParams(params).toString()
    : path;
  const res = await fetch(url, { method: "POST", headers: { Accept: "application/json" } });
  const data = await res.json();
  if (!data.ok) {
    throw new Error(data.error || "request failed");
  }
  return data;
}

async function fetchJSON(path) {
  const res = await fetch(path, { headers: { Accept: "application/json" } });
  return res.json();
}

function render(st) {
  const badge = document.getElementById("phase");
  badge.textContent = st.phase || "idle";
  badge.className = "badge " + (st.phase === "fault" ? "fault" : "running");
  document.getElementById("coil").textContent = st.coil || "-";
  document.getElementById("head").textContent = st.head != null ? st.head.toFixed(1) : "0";
  document.getElementById("aligned").textContent = st.aligned ? "已确认" : "未确认";
  document.getElementById("track").textContent = st.strip ? st.strip.track.toFixed(1) : "0";
  document.getElementById("tension").textContent = st.tension ? st.tension.setpoint.toFixed(1) : "0";
  document.getElementById("level").textContent = st.pickle ? st.pickle.level.toFixed(2) : "0";
  document.getElementById("rinsing").textContent = st.pickle && st.pickle.rinsing ? "开" : "关";
  document.getElementById("pump").textContent = st.pump && st.pump.running ? "运行" : "停";
  document.getElementById("dry").textContent = st.dry && st.dry.heating ? "升温" : "停";
  document.getElementById("tail").textContent = st.strip && st.strip.tailDirty ? "脏" : "净";
  const list = document.getElementById("alarmList");
  list.innerHTML = "";
  (st.alarms || []).forEach(function (id) {
    const li = document.createElement("li");
    li.textContent = id;
    list.appendChild(li);
  });
  if (!list.children.length) {
    const li = document.createElement("li");
    li.textContent = "无";
    li.style.background = "#e6ffed";
    li.style.borderLeftColor = "#1f9d55";
    list.appendChild(li);
  }
}

function renderAudit(events) {
  const list = document.getElementById("auditList");
  list.innerHTML = "";
  events.slice(-30).reverse().forEach(function (ev) {
    const li = document.createElement("li");
    const when = ev.At ? new Date(ev.At).toLocaleTimeString() : "";
    li.textContent = when + " [" + ev.Kind + "] " + (ev.Message || "");
    list.appendChild(li);
  });
}

async function refresh() {
  try {
    const data = await fetchJSON("/api/state");
    render(data.state || {});
    const audit = await fetchJSON("/api/audit");
    renderAudit(audit.events || []);
  } catch (err) {
    console.error(err);
  }
}

document.querySelectorAll("button[data-op]").forEach(function (btn) {
  btn.addEventListener("click", async function () {
    try {
      switch (btn.dataset.op) {
        case "weld-confirm":
          await call("/api/weld/confirm");
          break;
        case "pump-start":
          await call("/api/pump/start", { level: 4.0 });
          break;
        case "dry-heat":
          await call("/api/dry/heat");
          break;
        case "stop":
          await call("/api/stop");
          break;
      }
      await refresh();
    } catch (err) {
      alert(err.message);
    }
  });
});

refresh();
setInterval(refresh, 3000);
