const $ = (id) => document.getElementById(id)

let showQR = false
let wasConnected = false
let last = null

function bar(kind, title, text) {
  const el = $("bar")
  if (!kind) {
    el.hidden = true
    return
  }
  el.hidden = false
  el.className = "infobar " + kind
  $("barIcon").firstElementChild.setAttribute("href", "/static/icons.svg#" + (kind === "bad" ? "error" : kind === "good" ? "ok" : "info"))
  $("barTitle").textContent = title
  $("barText").textContent = text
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

  if (!s.supported) bar("info", "Test mode.", "The virtual camera only works on Windows. Everything else runs so you can try it.")
  else if (s.problem) bar("bad", "Something went wrong.", s.problem)
  else bar(null)
}

function gone(text) {
  $("main").hidden = true
  $("gone").hidden = false
  if (text) $("goneText").textContent = text
}

const events = new EventSource("/events")
events.onmessage = (e) => render(JSON.parse(e.data))
events.onerror = () => gone()

fetch("/qr.svg")
  .then((r) => r.text())
  .then((svg) => ($("qr").innerHTML = svg))

$("swap").onclick = () => {
  showQR = !showQR
  wasConnected = true
  if (last) render(last)
}
$("copy").onclick = () => navigator.clipboard.writeText($("url").textContent)
