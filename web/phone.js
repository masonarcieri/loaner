const $ = (id) => document.getElementById(id)

const key = new URLSearchParams(location.search).get("k") || ""
const video = $("video")
const canvas = $("canvas")
const ctx = canvas.getContext("2d", { alpha: false })
const lend = $("lend")
const note = $("note")

let cfg = { fit: "fit", w: 1280, h: 720, q: 0.72, pc: "this PC" }
let facing = remembered("facing") || "environment"
let stream = null
let ws = null
let live = false
let run = 0
let retry = 0
let wake = null
let torchOn = false

function remembered(name) {
  try { return localStorage.getItem("loaner." + name) } catch { return null }
}

function remember(name, value) {
  try { localStorage.setItem("loaner." + name, value) } catch {}
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

function deviceName() {
  const ua = navigator.userAgent
  if (/iPhone/.test(ua)) return "iPhone"
  if (/iPad/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1)) return "iPad"
  const m = ua.match(/Android [\d.]+; ([^;)]+)/)
  if (m && m[1] !== "K") return m[1].trim()
  if (/Android/.test(ua)) return "Android phone"
  return "Phone"
}

async function betterName() {
  try {
    const hints = await navigator.userAgentData.getHighEntropyValues(["model"])
    if (hints.model) return hints.model
  } catch {}
  return deviceName()
}

function showStart(text, bad, button) {
  live = false
  document.body.classList.remove("on")
  $("live").hidden = true
  $("start").hidden = false
  note.textContent = text || "This phone shows up on your PC as a webcam called loaner. Keep this page open while you're on camera."
  note.classList.toggle("bad", !!bad)
  $("lendText").textContent = button || "Start camera"
  lend.disabled = false
}

function setPill(text, waiting) {
  $("pillText").textContent = text
  $("pill").classList.toggle("wait", !!waiting)
}

async function openCamera() {
  if (stream) stream.getTracks().forEach((t) => t.stop())
  stream = await navigator.mediaDevices.getUserMedia({
    audio: false,
    video: { facingMode: { ideal: facing }, width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30 } },
  })
  video.srcObject = stream
  video.classList.toggle("mirror", facing === "user")
  await video.play().catch(() => {})
  const track = stream.getVideoTracks()[0]
  const caps = track.getCapabilities ? track.getCapabilities() : {}
  $("torch").hidden = !caps.torch
  torchOn = false
  $("torch").setAttribute("aria-pressed", "false")
  track.onended = () => live && document.visibilityState === "visible" && openCamera().catch(cameraTrouble)
}

function cameraTrouble(err) {
  stop()
  if (err && err.name === "NotAllowedError") return showStart("Your browser blocked the camera. Allow it for this page in your browser settings, then try again.", true, "Try again")
  if (err && err.name === "NotReadableError") return showStart("Another app is using the camera. Close it and try again.", true, "Try again")
  showStart("Couldn't start the camera on this phone.", true, "Try again")
}

function connect() {
  const sock = new WebSocket(`wss://${location.host}/ws?k=${encodeURIComponent(key)}`)
  ws = sock
  setPill(`Connecting to ${cfg.pc}`, true)
  sock.onopen = async () => {
    retry = 0
    sock.send(JSON.stringify({ t: "hello", device: await betterName(), facing }))
    setPill(`Live on ${cfg.pc}`)
  }
  sock.onmessage = (e) => {
    if (typeof e.data !== "string") return
    const m = JSON.parse(e.data)
    if (m.t === "config") {
      cfg = { ...cfg, ...m }
      canvas.width = cfg.w
      canvas.height = cfg.h
      setPill(`Live on ${cfg.pc}`)
      sideways()
    } else if (m.t === "replaced") {
      ws = null
      stop()
      showStart("Another phone took over as the camera.", false, "Use this phone")
    }
  }
  sock.onclose = async () => {
    if (ws !== sock || !live) return
    ws = null
    setPill(`Reconnecting to ${cfg.pc}`, true)
    await sleep(Math.min(8000, 800 * 2 ** retry++))
    if (live && !ws) connect()
  }
}

function draw() {
  const vw = video.videoWidth
  const vh = video.videoHeight
  const { w, h } = cfg
  const scale = cfg.fit === "fill" ? Math.max(w / vw, h / vh) : Math.min(w / vw, h / vh)
  const dw = vw * scale
  const dh = vh * scale
  ctx.fillStyle = "#000"
  ctx.fillRect(0, 0, w, h)
  ctx.drawImage(video, (w - dw) / 2, (h - dh) / 2, dw, dh)
}

async function pump(id) {
  while (id === run) {
    const started = performance.now()
    const sock = ws
    if (sock && sock.readyState === 1 && sock.bufferedAmount < 512 * 1024 && video.readyState >= 2 && document.visibilityState === "visible") {
      draw()
      const blob = await new Promise((r) => canvas.toBlob(r, "image/jpeg", cfg.q))
      if (blob && sock.readyState === 1) sock.send(blob)
    }
    await sleep(Math.max(4, 33 - (performance.now() - started)))
  }
}

function sideways() {
  const tall = video.videoHeight > video.videoWidth
  $("turn").hidden = !(live && tall && cfg.fit === "fit")
}

async function keepAwake() {
  try { wake = await navigator.wakeLock.request("screen") } catch {}
}

async function start() {
  lend.disabled = true
  note.classList.remove("bad")
  note.textContent = "Starting the camera…"
  try {
    await openCamera()
  } catch (err) {
    return cameraTrouble(err)
  }
  live = true
  document.body.classList.add("on")
  $("start").hidden = true
  $("live").hidden = false
  keepAwake()
  connect()
  pump(++run)
}

function stop() {
  live = false
  run++
  const sock = ws
  ws = null
  if (sock) sock.close()
  if (stream) stream.getTracks().forEach((t) => t.stop())
  stream = null
  video.srcObject = null
  if (wake) wake.release().catch(() => {})
  wake = null
}

async function flip() {
  facing = facing === "user" ? "environment" : "user"
  remember("facing", facing)
  try {
    await openCamera()
  } catch (err) {
    return cameraTrouble(err)
  }
  if (ws && ws.readyState === 1) ws.send(JSON.stringify({ t: "hello", device: await betterName(), facing }))
}

async function torch() {
  const track = stream && stream.getVideoTracks()[0]
  if (!track) return
  torchOn = !torchOn
  try {
    await track.applyConstraints({ advanced: [{ torch: torchOn }] })
  } catch {
    torchOn = false
  }
  $("torch").setAttribute("aria-pressed", String(torchOn))
}

document.addEventListener("visibilitychange", async () => {
  if (!live) return
  const say = (t) => ws && ws.readyState === 1 && ws.send(JSON.stringify({ t }))
  if (document.visibilityState === "hidden") return say("pause")
  keepAwake()
  const track = stream && stream.getVideoTracks()[0]
  if (!track || track.readyState === "ended") {
    try { await openCamera() } catch (err) { return cameraTrouble(err) }
  }
  say("resume")
})

video.addEventListener("resize", sideways)
lend.onclick = start
$("return").onclick = () => {
  stop()
  showStart("Camera stopped.", false, "Start again")
}
$("flip").onclick = flip
$("torch").onclick = torch

fetch(`/who?k=${encodeURIComponent(key)}`)
  .then((r) => (r.ok ? r.json() : Promise.reject(r)))
  .then((who) => {
    cfg.pc = who.pc
    $("pcName").textContent = who.pc
  })
  .catch(() => {
    showStart("This link has expired. Scan the code on your PC again.", true)
    lend.disabled = true
  })

if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
  showStart("This browser can't share its camera. Try Chrome or Safari.", true)
  lend.disabled = true
}
