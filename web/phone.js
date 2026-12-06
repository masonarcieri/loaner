const key = new URLSearchParams(location.search).get("k") || ""
const video = document.getElementById("video")
const canvas = document.getElementById("canvas")
const ctx = canvas.getContext("2d", { alpha: false })
let ws = null

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

function draw() {
  const vw = video.videoWidth
  const vh = video.videoHeight
  const scale = Math.min(1280 / vw, 720 / vh)
  const dw = vw * scale
  const dh = vh * scale
  ctx.fillStyle = "#000"
  ctx.fillRect(0, 0, 1280, 720)
  ctx.drawImage(video, (1280 - dw) / 2, (720 - dh) / 2, dw, dh)
}

async function pump() {
  while (true) {
    const started = performance.now()
    if (ws && ws.readyState === 1 && ws.bufferedAmount < 512 * 1024 && video.readyState >= 2) {
      draw()
      const blob = await new Promise((r) => canvas.toBlob(r, "image/jpeg", 0.72))
      if (blob) ws.send(blob)
    }
    await sleep(Math.max(4, 33 - (performance.now() - started)))
  }
}

document.getElementById("lend").onclick = async () => {
  const stream = await navigator.mediaDevices.getUserMedia({
    audio: false,
    video: { facingMode: "environment", width: { ideal: 1920 }, height: { ideal: 1080 } },
  })
  video.srcObject = stream
  await video.play()
  ws = new WebSocket(`wss://${location.host}/ws?k=${encodeURIComponent(key)}`)
  pump()
}
