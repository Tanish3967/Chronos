// @ts-check
/** @typedef {{taskId:string,type:"FS"|"SS"|"FF"|"SF",lag:number}} Dependency */
/** @typedef {{id:string,parentId?:string,name:string,durationDays:number,progress:number,predecessors:Dependency[]}} Task */
/** @typedef {Task & {earlyStart:number,earlyFinish:number,float:number,critical:boolean}} ScheduledTask */

/** @type {Task[]} */
const storageKey = "chronos.plan.v1";
const starterTasks = [
  { id: "brief", name: "Project brief", durationDays: 2, progress: 100, predecessors: [] },
  { id: "design", name: "Design system", durationDays: 4, progress: 65, predecessors: [{ taskId: "brief", type: "FS", lag: 0 }] },
  { id: "build", name: "Build planner", durationDays: 6, progress: 20, predecessors: [{ taskId: "design", type: "FS", lag: 0 }] },
  { id: "qa", name: "Quality review", durationDays: 3, progress: 0, predecessors: [{ taskId: "build", type: "FS", lag: 0 }] },
  { id: "launch", name: "Launch milestone", durationDays: 0, progress: 0, predecessors: [{ taskId: "qa", type: "FS", lag: 0 }] },
];
/** @type {Task[]} */
let tasks = loadTasks();
let selectedTaskID = tasks[0]?.id || null;

const rows = document.querySelector("#task-rows");
const template = document.querySelector("#task-row");
const message = document.querySelector("#message");

function loadTasks() {
  try {
    const stored = localStorage.getItem(storageKey);
    if (stored) {
      const parsed = JSON.parse(stored);
      if (Array.isArray(parsed)) return parsed;
    }
  } catch { /* A corrupt draft should never stop a new plan opening. */ }
  return structuredClone(starterTasks);
}

function saveTasks() { localStorage.setItem(storageKey, JSON.stringify(tasks)); }

function selectedTask() { return tasks.find((task) => task.id === selectedTaskID) || null; }

function taskLevel(task) {
  let level = 0, parentID = task.parentId, seen = new Set([task.id]);
  while (parentID) {
    if (seen.has(parentID)) return 0;
    seen.add(parentID); level++;
    parentID = tasks.find((candidate) => candidate.id === parentID)?.parentId;
  }
  return level;
}

function selectTask(id) { selectedTaskID = id; renderTable(); }

function parsePredecessors(value) {
  if (!value.trim()) return [];
  return value.split(",").map((item) => {
    const match = item.trim().match(/^([a-zA-Z0-9_-]+):(FS|SS|FF|SF)([+-]\d+)?$/);
    if (!match) throw new Error(`Invalid predecessor “${item.trim()}”. Use task-id:FS+0.`);
    return { taskId: match[1], type: match[2], lag: Number(match[3] || 0) };
  });
}

function predecessorText(predecessors) { return predecessors.map((d) => `${d.taskId}:${d.type}${d.lag >= 0 ? "+" : ""}${d.lag}`).join(", "); }

function renderTable() {
  rows.replaceChildren();
  tasks.forEach((task, index) => {
    const fragment = template.content.cloneNode(true);
    const row = fragment.querySelector("tr");
    row.dataset.id = task.id;
    row.classList.toggle("selected", task.id === selectedTaskID);
    row.addEventListener("click", () => selectTask(task.id));
    row.children[0].style.paddingLeft = `${6 + taskLevel(task) * 18}px`;
    for (const input of row.querySelectorAll("input")) {
      const field = input.dataset.field;
      input.value = field === "predecessors" ? predecessorText(task.predecessors) : String(task[field]);
      input.addEventListener("change", () => {
        try {
          if (field === "predecessors") task.predecessors = parsePredecessors(input.value);
          else if (field === "durationDays" || field === "progress") task[field] = Number(input.value);
          else task.name = input.value;
          saveTasks(); message.textContent = "Saved locally — recalculate to update the timeline.";
        } catch (error) { message.textContent = error instanceof Error ? error.message : "Invalid input"; input.focus(); }
      });
    }
    row.querySelector(".remove").addEventListener("click", (event) => { event.stopPropagation(); deleteTask(index); });
    rows.append(fragment);
  });
}

function renderTimeline(schedule) {
  const timeline = document.querySelector("#timeline");
  timeline.replaceChildren();
  const days = Math.max(schedule.finishDay, 1);
  timeline.style.setProperty("--days", String(days));
  const header = document.createElement("div"); header.className = "axis";
  for (let day = 0; day <= days; day++) { const label = document.createElement("span"); label.textContent = `D${day}`; label.style.gridColumn = String(day + 1); header.append(label); }
  timeline.append(header);
  for (const task of schedule.tasks) {
    const row = document.createElement("div"); row.className = "gantt-row";
    const label = document.createElement("span"); label.className = "gantt-label"; label.textContent = task.name;
    const bar = document.createElement("div"); bar.className = `gantt-bar${task.critical ? " critical" : ""}`;
    bar.style.gridColumn = `${task.earlyStart + 1} / span ${Math.max(task.durationDays, 1)}`;
    bar.textContent = `${task.durationDays}d`;
    row.append(label, bar); timeline.append(row);
  }
}

async function calculate() {
	  saveTasks();
  message.textContent = "Calculating critical path…";
  try {
    const response = await fetch("/api/schedule", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ tasks }) });
    const body = await response.json();
    if (!response.ok) throw new Error(body.error || "Unable to calculate schedule.");
    document.querySelector("#finish-day").textContent = `Day ${body.finishDay}`;
    document.querySelector("#task-count").textContent = String(body.tasks.length);
    document.querySelector("#critical-count").textContent = String(body.criticalIds.length);
    renderTimeline(body); message.textContent = `Schedule updated. Critical path: ${body.criticalIds.join(" → ")}.`;
  } catch (error) { message.textContent = error instanceof Error ? error.message : "Unexpected scheduling error."; }
}

function newTaskID() { let number = tasks.length + 1; while (tasks.some((task) => task.id === `task-${number}`)) number++; return `task-${number}`; }

function deleteTask(index) {
  const task = tasks[index];
  if (!task) return;
  const children = tasks.filter((candidate) => candidate.parentId === task.id);
  for (const child of children) child.parentId = task.parentId;
  tasks.splice(index, 1);
  for (const candidate of tasks) candidate.predecessors = candidate.predecessors.filter((dependency) => dependency.taskId !== task.id);
  selectedTaskID = tasks[Math.max(0, index - 1)]?.id || null;
  saveTasks(); renderTable(); calculate();
}

function indentSelected() {
  const index = tasks.findIndex((task) => task.id === selectedTaskID);
  if (index <= 0) { message.textContent = "Select a task below another task to indent it."; return; }
  const task = tasks[index], parent = tasks[index - 1];
  if (parent.id === task.id || parent.parentId === task.id) { message.textContent = "That hierarchy would create a cycle."; return; }
  task.parentId = parent.id; saveTasks(); renderTable(); message.textContent = `${task.name} is now a child of ${parent.name}.`;
}

function outdentSelected() {
  const task = selectedTask();
  if (!task?.parentId) { message.textContent = "Selected task is already at the top level."; return; }
  task.parentId = ""; saveTasks(); renderTable(); message.textContent = `${task.name} moved to the top level.`;
}

function makeMilestone() {
  const task = selectedTask();
  if (!task) { message.textContent = "Select a task to turn it into a milestone."; return; }
  task.durationDays = 0;
  if (!/milestone/i.test(task.name)) task.name += " milestone";
  saveTasks(); renderTable(); calculate();
}

document.querySelector("#add-task").addEventListener("click", () => {
  const parent = selectedTask(); const task = { id: newTaskID(), parentId: parent?.parentId || "", name: "New task", durationDays: 1, progress: 0, predecessors: [] };
  const position = Math.max(0, tasks.findIndex((item) => item.id === selectedTaskID) + 1);
  tasks.splice(position, 0, task); selectedTaskID = task.id; saveTasks(); renderTable();
});
document.querySelectorAll("[data-action]").forEach((button) => button.addEventListener("click", () => {
  const action = button.dataset.action;
  if (action === "indent") indentSelected();
  if (action === "outdent") outdentSelected();
  if (action === "milestone") makeMilestone();
  if (action === "delete") deleteTask(tasks.findIndex((task) => task.id === selectedTaskID));
  if (action === "baseline") { localStorage.setItem("chronos.baseline.v1", JSON.stringify(tasks)); message.textContent = "Baseline snapshot saved locally."; }
}));
document.querySelector("#recalculate").addEventListener("click", calculate);
renderTable(); calculate();
