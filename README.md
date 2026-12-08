<p align="center"><img src="docs/hero.png" alt="loaner on windows with a phone streaming to it" width="860"></p>

# loaner

use your phone as a webcam on windows. scan a qr code, tap start, and your phone shows up as a camera called **loaner** in discord, zoom, obs, teams adn your browser.

no app to install on your phone, no account, and the video never leaves your wifi.

## setup

<img src="docs/phone.png" alt="the phone page" width="230" align="right">

1. grab `loaner.exe` from [releases](../../releases/latest) and open it
2. click **Add camera** and say yes to the windows prompt. this registers the camera, it's the only thing that needs admin and you only do it once
3. scan the qr code with your phone (same wifi as your pc) and tap **Start camera**
4. pick **loaner** as your camera in whatever app you're using

the first time your phone opens the page it warns you about the certificate. that's expected: loaner makes its own certificate for your pc because phones only allow the camera on https. tap advanced and continue.

windows might also ask about the firewall the first time you open it. allow it on private networks or your phone won't be able to connect.

## what it does

- 1280×720 at up to 30 fps
- front or back camera, plus the flashlight if your phone has one
- fill the frame (crop) or fit it (black bars)
- start with windows so it's always ready
- if a second phone scans the code it takes over
- when no phone is connected, apps see a "waiting for your phone" screen instead of a frozen frame
- follows your windows light or dark theme

## how it works

the phone page opens the camera, draws each frame to a canvas and sends it as a jpeg over a websocket to loaner on your pc. loaner decodes it and hands it to a directshow virtual camera built on [softcam](https://github.com/tshino/softcam). the phone side is https on port 47801, and the window on your pc is a small page on 127.0.0.1:47800 that only your pc can open.

## good to know

- the camera only works on windows. on mac or linux it runs in a test mode so you can try the pages
- it's a directshow camera, so it works in discord, zoom, obs, teams, chrome and edge, but not the built-in windows camera app (that one only lists media foundation cameras)
- keep the page open on your phone. if you switch apps the phone stops sending until you come back
- you can remove the camera any time under settings → virtual camera → remove

## building

needs go 1.23 or newer.

```
go build -ldflags "-H windowsgui -s -w" -o loaner.exe .
```

the camera dll in `cam/` is already built. to rebuild it you need mingw-w64, then run `sh cam/build.sh`.

## credits

- [softcam](https://github.com/tshino/softcam) by tshino, MIT
- directshow base classes from microsoft's windows-classic-samples, MIT
- [fluent ui system icons](https://github.com/microsoft/fluentui-system-icons) by microsoft, MIT
- [coder/websocket](https://github.com/coder/websocket) (ISC), [rsc.io/qr](https://github.com/rsc/qr) (BSD), [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) (BSD)

MIT, made by mason arcieri
