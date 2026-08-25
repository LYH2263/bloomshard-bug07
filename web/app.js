async function loadHealth() {
  const h = await fetch("/api/health").then(r => r.json());
  document.getElementById("health").textContent =
    "node=" + h.NodeID + " ok=" + h.OK;
}

async function loadShards() {
  const shards = await fetch("/api/shards").then(r => r.json());
  const stats = await fetch("/api/stats").then(r => r.json());
  const tbody = document.querySelector("#shards tbody");
  tbody.innerHTML = "";
  shards.forEach(s => {
    const tr = document.createElement("tr");
    const fill = stats.BitCount > 0
      ? ((s.Inserted / (s.BitCount || 1)) * 100).toFixed(2) + "%"
      : "0%";
    tr.innerHTML = "<td>" + s.ID + "</td><td>" + s.BitCount +
      "</td><td>" + s.HashCount + "</td><td>" + s.Inserted +
      "</td><td>" + fill + "</td>";
    tbody.appendChild(tr);
  });
}

document.getElementById("refresh").onclick = async () => {
  await loadHealth();
  await loadShards();
};

document.getElementById("insertBtn").onclick = async () => {
  const shard_id = document.getElementById("shardIn").value.trim();
  const key = document.getElementById("keyIn").value;
  const res = await fetch("/api/insert", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({shard_id, key})
  }).then(r => r.json());
  document.getElementById("probeOut").textContent = JSON.stringify(res, null, 2);
  await loadShards();
};

document.getElementById("containsBtn").onclick = async () => {
  const shard = document.getElementById("shardIn").value.trim();
  const key = document.getElementById("keyIn").value;
  const q = new URLSearchParams({shard, key});
  const res = await fetch("/api/contains?" + q).then(r => r.json());
  document.getElementById("probeOut").textContent = JSON.stringify(res, null, 2);
};

document.getElementById("mergeBtn").onclick = async () => {
  const target = document.getElementById("targetShard").value.trim();
  const source = document.getElementById("sourceShard").value.trim();
  const res = await fetch("/api/merge", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({target, source})
  }).then(r => r.text());
  document.getElementById("estimateOut").textContent = res;
  await loadShards();
};

document.getElementById("estimateBtn").onclick = async () => {
  const est = await fetch("/api/estimate").then(r => r.json());
  document.getElementById("estimateOut").textContent =
    JSON.stringify(est, null, 2);
};

loadHealth();
loadShards();
