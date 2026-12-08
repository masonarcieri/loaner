const $ = (id) => document.getElementById(id)

let showQR = false
let wasConnected = false
let quitting = false
let last = null

function post(path, body) {
  return fetch(path, {
    method: "POST",
    headers: { "X-Loaner": "1", "Content-Type": "application/json" },
    body: body ? JSON.stringify(body) : undefined,
  })
}

function bar(kind, title, text, button) {
  const el = $("bar")
  if (!kind) {
    el.hidden = true
    return
  }
  el.hidden = false
  el.className = "infobar " + (kind === "busy" ? "" : kind)
  $("barIcon").hidden = kind === "busy"
  $("barRing").hidden = kind !== "busy"
  $("barIcon").firstElementChild.setAttribute("href", "/static/icons.svg#" + (kind === "bad" ? "error" : kind === "good" ? "ok" : "info"))
  $("barTitle").textContent = title
  $("barText").textContent = text
  $("install").hidden = !button
  if (button) $("install").textContent = button
}

function hero(title, text) {
  $("heroTitle").textContent = title
  $("heroText").textContent = text
}

function value(id, text, on) {
  $(id).textContent = text
  $(id).classList.toggle("on", !!on)
}

function render(s) {
  last = s
  $("main").hidden = false
  $("gone").hidden = true

  const phone = s.phone
  const connected = !!phone
  if (connected && !wasConnected) showQR = false
  wasConnected = connected

  const live = connected && !showQR
  $("hero").classList.toggle("live", live)
  $("qr").hidden = live
  $("preview").hidden = !live
  $("urlBox").hidden = live
  $("certNote").hidden = live || connected
  $("swap").hidden = !connected
  $("swap").textContent = showQR ? "Show picture" : "Show QR code"
  if (live && !$("preview").src) $("preview").src = "/preview.mjpg"
  if (!live && $("preview").src) $("preview").removeAttribute("src")
  $("url").textContent = s.url

  if (!connected) hero("Scan with your phone", "Point your phone's camera at the code. It needs to be on the same Wi-Fi as this PC.")
  else if (phone.paused) hero("Phone paused", "Your phone stopped sending. Open loaner on it again to pick back up.")
  else if (s.inUse) hero("You're live", "An app is using the camera. Keep loaner open on your phone.")
  else hero("Phone connected", "Pick loaner as the camera in Discord, Zoom, OBS or your browser.")

  const cam = phone && phone.facing ? (phone.facing === "user" ? " · Front camera" : " · Back camera") : ""
  value("phone", connected ? phone.device + cam : "Not connected", connected)
  value("picture", !connected ? "Waiting for a phone" : phone.paused ? "Paused" : `1280 × 720 · ${Math.round(s.fps)} fps`)
  value("inUse", s.inUse ? "An app is using it" : "Not in use", s.inUse)

  $("fill").checked = s.fit === "fill"
  $("startupRow").hidden = !s.canStartup
  $("startup").checked = s.startup
  $("camRow").hidden = !s.supported || !s.installed
  $("install").disabled = s.installing

  if (!s.supported) bar("info", "Test mode.", "The virtual camera only works on Windows. Everything else runs so you can try it.")
  else if (s.installing) bar("busy", "Waiting for Windows.", "Click Yes on the permission prompt.")
  else if (s.problem) bar("bad", "Something went wrong.", s.problem, s.installed ? "" : "Try again")
  else if (!s.installed) bar("info", "Add the camera.", "loaner needs to add a camera to Windows once. Windows will ask for permission.", "Add camera")
  else bar(null)
}

function gone(text) {
  $("main").hidden = true
  $("gone").hidden = false
  if (text) $("goneText").textContent = text
}

const events = new EventSource("/events")
events.onmessage = (e) => render(JSON.parse(e.data))
events.onerror = () => {
  if (quitting) {
    events.close()
    return gone("You can close this window.")
  }
  gone()
}

fetch("/qr.svg")
  .then((r) => r.text())
  .then((svg) => ($("qr").innerHTML = svg))

$("install").onclick = () => post("/api/install")
$("remove").onclick = () => $("removeDialog").showModal()
$("removeDialog").onclose = () => {
  if ($("removeDialog").returnValue === "remove") post("/api/uninstall")
}
$("fill").onchange = (e) => post("/api/fit", { fit: e.target.checked ? "fill" : "fit" })
$("startup").onchange = (e) => post("/api/startup", { on: e.target.checked })
$("swap").onclick = () => {
  showQR = !showQR
  wasConnected = true
  if (last) render(last)
}
$("copy").onclick = () => navigator.clipboard.writeText($("url").textContent)
$("quit").onclick = () => {
  quitting = true
  post("/api/quit").then(() => {
    document.querySelector("#gone h1").textContent = "loaner has quit"
    gone("You can close this window.")
  })
}
