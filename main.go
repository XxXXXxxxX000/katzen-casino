// Katzen-Casino – kleines Glücksspiel für Windows.
//
// Man stellt die Chance ein (1 zu N), wählt eine Zahl und dreht.
//
//	Modus "Roulette": Trifft die gezogene Zahl deine Zahl  -> Strafe, sonst Katze.
//	Modus "Raten":    Triffst du die gezogene Zahl nicht   -> Strafe, sonst Katze.
//
// Strafen (zufällig aus den angehakten): Ton stumm, Lautstärke 100 %, alle Fenster minimieren,
// Maus wegteleportieren.
// Bei Gewinn erscheint die Daumen-hoch-Katze und das Spiel fängt von vorne an.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"
)

//go:embed katze.png
var katzePNG []byte

//go:embed scare.png
var scarePNG []byte

// version wird beim Build per -ldflags "-X main.version=v1.2.3" gesetzt.
var version = "dev"

func init() { runtime.LockOSThread() }

// ---------------------------------------------------------------- Win32 ---

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	procShellExecuteW = shell32.NewProc("ShellExecuteW")

	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procIsDialogMessageW    = user32.NewProc("IsDialogMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procShowWindow          = user32.NewProc("ShowWindow")
	procUpdateWindow        = user32.NewProc("UpdateWindow")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procSetWindowTextW      = user32.NewProc("SetWindowTextW")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
	procLoadImageW          = user32.NewProc("LoadImageW")
	procBeginPaint          = user32.NewProc("BeginPaint")
	procEndPaint            = user32.NewProc("EndPaint")
	procGetClientRect       = user32.NewProc("GetClientRect")
	procDrawTextW           = user32.NewProc("DrawTextW")
	procSetTimer            = user32.NewProc("SetTimer")
	procKillTimer           = user32.NewProc("KillTimer")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procKeybdEvent          = user32.NewProc("keybd_event")
	procMessageBeep         = user32.NewProc("MessageBeep")
	procSetFocus            = user32.NewProc("SetFocus")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
	procGetSysColor         = user32.NewProc("GetSysColor")
	procGetSysColorBrush    = user32.NewProc("GetSysColorBrush")
	procAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	procInvalidateRect      = user32.NewProc("InvalidateRect")
	procEnableWindow        = user32.NewProc("EnableWindow")
	procSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	procSetCursorPos        = user32.NewProc("SetCursorPos")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procMoveWindow          = user32.NewProc("MoveWindow")
	procFlashWindowEx       = user32.NewProc("FlashWindowEx")

	procCreateFontW       = gdi32.NewProc("CreateFontW")
	procStretchDIBits     = gdi32.NewProc("StretchDIBits")
	procSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")
	procSetBrushOrgEx     = gdi32.NewProc("SetBrushOrgEx")
	procSetBkMode         = gdi32.NewProc("SetBkMode")
	procSetTextColor      = gdi32.NewProc("SetTextColor")
	procSetBkColor        = gdi32.NewProc("SetBkColor")
	procGetDeviceCaps     = gdi32.NewProc("GetDeviceCaps")
	procSelectObject      = gdi32.NewProc("SelectObject")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procBeep             = kernel32.NewProc("Beep")

	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	procInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
)

const (
	WS_OVERLAPPED       = 0x00000000
	WS_CAPTION          = 0x00C00000
	WS_SYSMENU          = 0x00080000
	WS_MINIMIZEBOX      = 0x00020000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_TABSTOP          = 0x00010000
	WS_GROUP            = 0x00020000
	WS_BORDER           = 0x00800000
	WS_POPUP            = 0x80000000
	WS_EX_CLIENTEDGE    = 0x00000200
	WS_EX_TOPMOST       = 0x00000008
	WS_EX_TOOLWINDOW    = 0x00000080
	WS_EX_CONTROLPARENT = 0x00010000

	ES_CENTER = 0x0001
	ES_NUMBER = 0x2000

	BS_DEFPUSHBUTTON   = 0x0001
	BS_AUTOCHECKBOX    = 0x0003
	BS_AUTORADIOBUTTON = 0x0009

	SS_LEFT   = 0x0000
	SS_CENTER = 0x0001

	WM_DESTROY        = 0x0002
	WM_PAINT          = 0x000F
	WM_SETFONT        = 0x0030
	WM_KEYDOWN        = 0x0100
	WM_COMMAND        = 0x0111
	WM_TIMER          = 0x0113
	WM_CTLCOLORSTATIC = 0x0138
	WM_LBUTTONUP      = 0x0202
	WM_RBUTTONUP      = 0x0205
	WM_APP            = 0x8000
	wmAppNewRound     = WM_APP + 1

	BM_GETCHECK     = 0x00F0
	BM_SETCHECK     = 0x00F1
	BST_CHECKED     = 1
	EM_SETSEL       = 0x00B1
	EM_SETLIMITTEXT = 0x00C5
	BN_CLICKED      = 0
	EN_CHANGE       = 0x0300

	SW_SHOW    = 5
	SW_RESTORE = 9

	COLOR_WINDOW = 5
	IDC_ARROW    = 32512
	IDC_HAND     = 32649

	IMAGE_ICON     = 1
	LR_DEFAULTSIZE = 0x0040
	LR_SHARED      = 0x8000

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1
	SM_CXSMICON = 49
	SM_CYSMICON = 50
	// virtueller Bildschirm = alle Monitore zusammen
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77
	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79
	LOGPIXELSX         = 88

	DT_CENTER     = 0x01
	DT_VCENTER    = 0x04
	DT_SINGLELINE = 0x20
	TRANSPARENT   = 1
	HALFTONE      = 4
	SRCCOPY       = 0x00CC0020

	KEYEVENTF_EXTENDEDKEY = 0x1
	KEYEVENTF_KEYUP       = 0x2
	VK_VOLUME_MUTE        = 0xAD
	VK_VOLUME_UP          = 0xAF
	VK_LWIN               = 0x5B
	MB_ICONEXCLAMATION    = 0x30
	MB_ICONHAND           = 0x10

	CLSCTX_ALL               = 0x17
	COINIT_APARTMENTTHREADED = 0x2

	// Control-IDs (IDOK = 1 für den Dreh-Button, damit Enter ihn auslöst)
	idSpin   = 1
	idOdds   = 101
	idGuess  = 102
	idHide   = 120
	idChaos  = 121
	idStatic = 0xFFFF

	timerSpin    = 10
	timerRestore = 11
	timerMouse   = 12
	timerScare   = 13
	timerShake   = 14
	timerPopup   = 1
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ x, y int32 }

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type rect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type bitmapInfo struct {
	header bitmapInfoHeader
	colors [1]uint32
}

type guid struct {
	d1 uint32
	d2 uint16
	d3 uint16
	d4 [8]byte
}

type initCommonControlsEx struct{ size, icc uint32 }

var (
	clsidMMDeviceEnumerator = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioEndpointVolume = guid{0x5CDF2C82, 0x841E, 0x4546, [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
)

//go:uintptrescapes
func call(p *syscall.LazyProc, args ...uintptr) uintptr {
	r, _, _ := p.Call(args...)
	return r
}

// comCall ruft Methode Nr. idx aus der vtable eines COM-Objekts auf.
//
//go:uintptrescapes
func comCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	all := append([]uintptr{obj}, args...)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

func w(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

// ---------------------------------------------------------------- Zustand -

var (
	hInst uintptr
	dpi   = 96

	mainHwnd, popupHwnd uintptr

	hTitle, hSub, hOdds, hOddsHint, hGuess, hGuessHint uintptr
	hRadioRoulette, hRadioRaten                        uintptr
	hChkMute, hChkLoud, hChkMin, hChkMouse, hChkTube   uintptr
	hChkScare, hChkChaos                               uintptr
	hStrafenLabel, hChkHide, hHiddenLabel              uintptr
	hBtn, hNumber, hStatus                             uintptr

	// youtubeURL ist die Strafen-Seite, die im Standardbrowser geöffnet wird.
	youtubeURL = "https://www.youtube.com/watch?v=iDLmYZ5HqgM"

	// Jumpscare-Bild als DIB.
	scarePix       []byte
	scareBmi       bitmapInfo
	scareW, scareH int
	scareHwnd      uintptr

	lossStreak                     int // Pech-Strähne im Chaos-Modus
	shakeTicks                     int
	shakeX, shakeY, shakeW, shakeH int32

	fontNormal, fontBold, fontTitle, fontBig, fontButton uintptr
	whiteBrush                                           uintptr

	colRed     = rgb(205, 40, 40)
	colGreen   = rgb(25, 145, 70)
	colNeutral = rgb(55, 55, 55)
	colGray    = rgb(120, 120, 120)
	colTitle   = rgb(150, 55, 135)

	statusColor = colNeutral
	numberColor = colNeutral

	pix        []byte
	bmi        bitmapInfo
	imgW, imgH int

	spinning                    bool
	spinTicks, spinN, spinGuess int
	mouseJumps                  int
	popupCaption                string
)

func S(v int) int { return v * dpi / 96 }

// ---------------------------------------------------------------- Hilfen --

func setText(h uintptr, s string) {
	call(procSetWindowTextW, h, uintptr(unsafe.Pointer(w(s))))
}

func getText(h uintptr) string {
	buf := make([]uint16, 64)
	call(procGetWindowTextW, h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func isChecked(h uintptr) bool { return call(procSendMessageW, h, BM_GETCHECK, 0, 0) == BST_CHECKED }

func setCheck(h uintptr) { call(procSendMessageW, h, BM_SETCHECK, BST_CHECKED, 0) }

func setStatus(s string, c uint32) {
	statusColor = c
	setText(hStatus, s)
	call(procInvalidateRect, hStatus, 0, 1)
}

func setNumber(s string, c uint32) {
	numberColor = c
	setText(hNumber, s)
	call(procInvalidateRect, hNumber, 0, 1)
}

func focusGuess() {
	call(procSetFocus, hGuess)
	call(procSendMessageW, hGuess, EM_SETSEL, 0, ^uintptr(0))
}

func mkFont(px, weight int) uintptr {
	return call(procCreateFontW, uintptr(-S(px)), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(w("Segoe UI"))))
}

func ctl(exStyle uintptr, class, text string, style uintptr, x, y, wd, ht, id int, font uintptr) uintptr {
	h := call(procCreateWindowExW, exStyle,
		uintptr(unsafe.Pointer(w(class))), uintptr(unsafe.Pointer(w(text))),
		style|WS_CHILD|WS_VISIBLE,
		uintptr(S(x)), uintptr(S(y)), uintptr(S(wd)), uintptr(S(ht)),
		mainHwnd, uintptr(id), hInst, 0)
	call(procSendMessageW, h, WM_SETFONT, font, 1)
	return h
}

func key(vk uintptr, flags uintptr) {
	call(procKeybdEvent, vk, 0, flags, 0)
	call(procKeybdEvent, vk, 0, flags|KEYEVENTF_KEYUP, 0)
}

// ---------------------------------------------------------------- Strafen -

// endpointVolume liefert IAudioEndpointVolume des Standard-Wiedergabegeräts (oder 0).
func endpointVolume() uintptr {
	var enum uintptr
	hr := call(procCoCreateInstance,
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, CLSCTX_ALL,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum)))
	if int32(hr) < 0 || enum == 0 {
		return 0
	}
	defer comCall(enum, 2) // Release

	var dev uintptr
	// GetDefaultAudioEndpoint(eRender=0, eConsole=0, &dev)
	hr = comCall(enum, 4, 0, 0, uintptr(unsafe.Pointer(&dev)))
	if int32(hr) < 0 || dev == 0 {
		return 0
	}
	defer comCall(dev, 2)

	var vol uintptr
	// Activate(IID_IAudioEndpointVolume, CLSCTX_ALL, NULL, &vol)
	hr = comCall(dev, 3, uintptr(unsafe.Pointer(&iidIAudioEndpointVolume)), CLSCTX_ALL, 0, uintptr(unsafe.Pointer(&vol)))
	if int32(hr) < 0 {
		return 0
	}
	return vol
}

func muteSound() {
	if vol := endpointVolume(); vol != 0 {
		comCall(vol, 14, 1, 0) // SetMute(TRUE, NULL)
		comCall(vol, 2)
		return
	}
	key(VK_VOLUME_MUTE, KEYEVENTF_EXTENDEDKEY) // Fallback: Mute-Taste
}

// volMaxQuiet dreht die Lautstärke auf 100 % und hebt die Stummschaltung auf.
func volMaxQuiet() bool {
	if vol := endpointVolume(); vol != 0 {
		comCall(vol, 14, 0, 0)                             // SetMute(FALSE, NULL)
		comCall(vol, 7, uintptr(math.Float32bits(1.0)), 0) // SetMasterVolumeLevelScalar(1.0, NULL)
		comCall(vol, 2)
		return true
	}
	return false
}

func maxVolume() {
	if volMaxQuiet() {
		key(VK_VOLUME_UP, KEYEVENTF_EXTENDEDKEY) // zeigt die Lautstärke-Anzeige von Windows
	} else {
		for i := 0; i < 50; i++ { // Fallback: 50x Lauter-Taste
			key(VK_VOLUME_UP, KEYEVENTF_EXTENDEDKEY)
		}
	}
	call(procMessageBeep, MB_ICONEXCLAMATION)
}

// beepAsync spielt eine Tonfolge im Hintergrund, ohne die Oberfläche zu blockieren.
func beepAsync(pairs [][2]int) {
	go func() {
		for _, p := range pairs {
			call(procBeep, uintptr(p[0]), uintptr(p[1]))
		}
	}()
}

// buzzer: harter Summ-Ton, wird mit der Pech-Strähne länger.
func buzzer() {
	n := 2 + lossStreak
	if n > 6 {
		n = 6
	}
	var seq [][2]int
	for i := 0; i < n; i++ {
		seq = append(seq, [2]int{170, 110}, [2]int{90, 110})
	}
	beepAsync(seq)
}

// flashNow lässt das Fenster/Taskleisten-Symbol blinken.
func flashNow() {
	var fi struct {
		cbSize  uint32
		_       uint32
		hwnd    uintptr
		flags   uint32
		count   uint32
		timeout uint32
		_       uint32
	}
	fi.cbSize = uint32(unsafe.Sizeof(fi))
	fi.hwnd = mainHwnd
	fi.flags = 3 // FLASHW_ALL
	fi.count = uint32(6 + lossStreak*2)
	call(procFlashWindowEx, uintptr(unsafe.Pointer(&fi)))
}

// shakeWindow lässt das Spielfenster kurz zittern und setzt es zurück.
func shakeWindow() {
	if shakeTicks > 0 {
		return // läuft schon
	}
	var rc rect
	call(procGetWindowRect, mainHwnd, uintptr(unsafe.Pointer(&rc)))
	shakeX, shakeY = rc.left, rc.top
	shakeW, shakeH = rc.right-rc.left, rc.bottom-rc.top
	shakeTicks = 14 + lossStreak*2
	if shakeTicks > 50 {
		shakeTicks = 50
	}
	call(procSetTimer, mainHwnd, timerShake, 24, 0)
}

func shakeTick() {
	shakeTicks--
	if shakeTicks <= 0 {
		call(procKillTimer, mainHwnd, timerShake)
		call(procMoveWindow, mainHwnd, uintptr(shakeX), uintptr(shakeY), uintptr(shakeW), uintptr(shakeH), 1)
		return
	}
	amp := 7 + lossStreak*2
	if amp > 28 {
		amp = 28
	}
	dx := rand.IntN(amp*2+1) - amp
	dy := rand.IntN(amp*2+1) - amp
	call(procMoveWindow, mainHwnd,
		uintptr(int(shakeX)+dx), uintptr(int(shakeY)+dy), uintptr(shakeW), uintptr(shakeH), 1)
}

// chaosFire: im Chaos-Modus geht bei einer Niederlage alles gleichzeitig los.
func chaosFire() {
	flashNow()
	shakeWindow()
	buzzer()
	if isChecked(hChkLoud) {
		maxVolume()
	} else if isChecked(hChkMute) {
		muteSound()
	}
	if isChecked(hChkMin) {
		minimizeAll()
	}
	if isChecked(hChkMouse) {
		teleportMouse()
	}
	if isChecked(hChkTube) {
		openYoutube()
	}
	if isChecked(hChkScare) {
		showScare()
	}
}

// showScare: Vollbild-Schreck mit dem Bild und einem lauten Ton.
func showScare() {
	if scareHwnd != 0 || len(scarePix) == 0 {
		return
	}
	volMaxQuiet()
	beepAsync([][2]int{{900, 90}, {140, 160}, {900, 90}})
	call(procMessageBeep, MB_ICONHAND)

	x0 := int(int32(call(procGetSystemMetrics, SM_XVIRTUALSCREEN)))
	y0 := int(int32(call(procGetSystemMetrics, SM_YVIRTUALSCREEN)))
	cx := int(call(procGetSystemMetrics, SM_CXVIRTUALSCREEN))
	cy := int(call(procGetSystemMetrics, SM_CYVIRTUALSCREEN))
	if cx <= 0 || cy <= 0 {
		cx = int(call(procGetSystemMetrics, SM_CXSCREEN))
		cy = int(call(procGetSystemMetrics, SM_CYSCREEN))
		x0, y0 = 0, 0
	}
	scareHwnd = call(procCreateWindowExW, WS_EX_TOPMOST|WS_EX_TOOLWINDOW,
		uintptr(unsafe.Pointer(w("KatzenCasinoScare"))), 0,
		WS_POPUP|WS_VISIBLE, uintptr(x0), uintptr(y0), uintptr(cx), uintptr(cy), 0, 0, hInst, 0)
	if scareHwnd == 0 {
		return
	}
	call(procSetForegroundWindow, scareHwnd)
	call(procSetTimer, scareHwnd, timerScare, 1300, 0)
}

func minimizeAll() {
	tray := call(procFindWindowW, uintptr(unsafe.Pointer(w("Shell_TrayWnd"))), 0)
	if tray != 0 {
		call(procPostMessageW, tray, WM_COMMAND, 419 /*MIN_ALL*/, 0)
	} else { // Fallback: Win+M
		call(procKeybdEvent, VK_LWIN, 0, KEYEVENTF_EXTENDEDKEY, 0)
		key('M', 0)
		call(procKeybdEvent, VK_LWIN, 0, KEYEVENTF_EXTENDEDKEY|KEYEVENTF_KEYUP, 0)
	}
	// Das Spiel selbst kommt nach kurzer Zeit wieder hoch.
	call(procSetTimer, mainHwnd, timerRestore, 1500, 0)
}

// jumpMouse setzt den Mauszeiger an eine zufällige Stelle (über alle Monitore).
func jumpMouse() {
	x0 := int(int32(call(procGetSystemMetrics, SM_XVIRTUALSCREEN)))
	y0 := int(int32(call(procGetSystemMetrics, SM_YVIRTUALSCREEN)))
	cx := int(call(procGetSystemMetrics, SM_CXVIRTUALSCREEN))
	cy := int(call(procGetSystemMetrics, SM_CYVIRTUALSCREEN))
	if cx <= 0 || cy <= 0 {
		cx = int(call(procGetSystemMetrics, SM_CXSCREEN))
		cy = int(call(procGetSystemMetrics, SM_CYSCREEN))
		x0, y0 = 0, 0
	}
	x := x0 + rand.IntN(cx)
	y := y0 + rand.IntN(cy)
	call(procSetCursorPos, uintptr(x), uintptr(y))
}

// teleportMouse lässt die Maus ein paar Mal wild springen; sie bleibt am letzten Ort.
func teleportMouse() {
	mouseJumps = 8
	jumpMouse()
	call(procSetTimer, mainHwnd, timerMouse, 90, 0)
}

// openYoutube dreht auf 100 % auf und öffnet das Video im Standardbrowser.
func openYoutube() {
	maxVolume()
	call(procShellExecuteW, 0,
		uintptr(unsafe.Pointer(w("open"))),
		uintptr(unsafe.Pointer(w(youtubeURL))), 0, 0, SW_SHOW)
}

// setHidden blendet die angehakten Strafen ein oder aus (Überraschungsmodus).
func setHidden(hide bool) {
	show := uintptr(SW_SHOW)
	if hide {
		show = 0 // SW_HIDE
	}
	for _, h := range []uintptr{hStrafenLabel, hChkMute, hChkLoud, hChkMin, hChkMouse, hChkTube, hChkScare} {
		call(procShowWindow, h, show)
	}
	ph := uintptr(0) // SW_HIDE
	if hide {
		ph = SW_SHOW
	}
	call(procShowWindow, hHiddenLabel, ph)
}

// ---------------------------------------------------------------- Spiel ---

func updateHint() {
	n, err := strconv.Atoi(getText(hOdds))
	if err == nil && n >= 2 && n <= 1000 {
		setText(hGuessHint, "(1 bis "+strconv.Itoa(n)+")")
	} else {
		setText(hGuessHint, "(Chance ungültig)")
	}
}

func startSpin() {
	if spinning || popupHwnd != 0 {
		return
	}
	n, err := strconv.Atoi(getText(hOdds))
	if err != nil || n < 2 || n > 1000 {
		setStatus("Die Chance muss zwischen 1 zu 2 und 1 zu 1000 liegen.", colRed)
		call(procSetFocus, hOdds)
		return
	}
	g, err := strconv.Atoi(getText(hGuess))
	if err != nil || g < 1 || g > n {
		setStatus("Gib als deine Zahl etwas von 1 bis "+strconv.Itoa(n)+" ein.", colRed)
		focusGuess()
		return
	}
	anyStrafe := isChecked(hChkMute) || isChecked(hChkLoud) || isChecked(hChkMin) ||
		isChecked(hChkMouse) || isChecked(hChkTube) || isChecked(hChkScare)
	if !anyStrafe && !isChecked(hChkChaos) {
		setStatus("Hak mindestens eine Strafe an (oder den Chaos-Modus).", colRed)
		return
	}
	spinN, spinGuess, spinTicks = n, g, 0
	spinning = true
	call(procEnableWindow, hBtn, 0)
	setText(hBtn, "Dreht …")
	setStatus("Rien ne va plus …", colNeutral)
	call(procSetTimer, mainHwnd, timerSpin, 40, 0)
}

func spinTick() {
	spinTicks++
	setNumber(strconv.Itoa(rand.IntN(spinN)+1), colGray)
	if spinTicks < 18 {
		// wird immer langsamer, wie ein auslaufendes Rad
		call(procSetTimer, mainHwnd, timerSpin, uintptr(30+spinTicks*8), 0)
		return
	}
	call(procKillTimer, mainHwnd, timerSpin)
	spinning = false
	resolve()
}

func resolve() {
	rolled := rand.IntN(spinN) + 1
	hit := rolled == spinGuess
	roulette := isChecked(hRadioRoulette)
	punish := hit == roulette // Roulette: Treffer = Strafe. Raten: kein Treffer = Strafe.

	r, g := strconv.Itoa(rolled), strconv.Itoa(spinGuess)
	setText(hBtn, "Drehen!")

	head := "Daneben! Gezogen wurde die " + r + ", du hattest die " + g + "."
	if roulette {
		head = "Erwischt! Die " + r + " war genau deine Zahl."
	}

	if punish {
		setNumber(r, colRed)
		call(procEnableWindow, hBtn, 1)
		focusGuess()

		// Chaos-Modus: alles auf einmal, mit steigender Pech-Strähne.
		if isChecked(hChkChaos) {
			lossStreak++
			setStatus(head+"\r\n💥 CHAOS! Pech-Strähne: "+strconv.Itoa(lossStreak), colRed)
			chaosFire()
			return
		}

		// Sonst: eine zufällige der angehakten Strafen.
		var opts []int
		if isChecked(hChkMute) {
			opts = append(opts, 0)
		}
		if isChecked(hChkLoud) {
			opts = append(opts, 1)
		}
		if isChecked(hChkMin) {
			opts = append(opts, 2)
		}
		if isChecked(hChkMouse) {
			opts = append(opts, 3)
		}
		if isChecked(hChkTube) {
			opts = append(opts, 4)
		}
		if isChecked(hChkScare) {
			opts = append(opts, 5)
		}
		p := opts[rand.IntN(len(opts))]

		what := [...]string{"Ton aus.", "Lautstärke auf 100 %!", "Alle Fenster werden minimiert!", "Deine Maus wird wegteleportiert!", "Ein Video wird dir um die Ohren gehauen!", "JUMPSCARE!"}[p]
		if isChecked(hChkHide) {
			what = "Überraschung! 🙈" // im Verborgen-Modus nicht verraten, welche Strafe kommt
		}
		setStatus(head+"\r\nStrafe: "+what, colRed)

		switch p {
		case 0:
			muteSound()
		case 1:
			maxVolume()
		case 2:
			minimizeAll()
		case 3:
			teleportMouse()
		case 4:
			openYoutube()
		case 5:
			showScare()
		}
		return
	}

	// Gewonnen -> Pech-Strähne zurücksetzen, Katze zeigen, neue Runde
	lossStreak = 0
	setNumber(r, colGreen)
	if roulette {
		setStatus("Glück gehabt! Gezogen wurde die "+r+", nicht deine "+g+".", colGreen)
		popupCaption = "Glück gehabt! Es geht von vorne los …"
	} else {
		setStatus("Richtig! Es war die "+r+".", colGreen)
		popupCaption = "Richtig geraten! Es geht von vorne los …"
	}
	showPopup()
}

func newRound() {
	popupHwnd = 0
	setText(hGuess, "")
	setNumber("?", colNeutral)
	setStatus("Neue Runde! Zahl eingeben und nochmal drehen.", colNeutral)
	call(procEnableWindow, hBtn, 1)
	call(procSetForegroundWindow, mainHwnd)
	focusGuess()
}

func showPopup() {
	if len(pix) == 0 {
		newRound()
		return
	}
	cw, ch := S(imgW*5/4), S(imgH*5/4)+S(52)
	style := uintptr(WS_POPUP | WS_BORDER | WS_VISIBLE)
	ex := uintptr(WS_EX_TOPMOST | WS_EX_TOOLWINDOW)
	r := rect{0, 0, int32(cw), int32(ch)}
	call(procAdjustWindowRectEx, uintptr(unsafe.Pointer(&r)), style, 0, ex)
	ww, wh := int(r.right-r.left), int(r.bottom-r.top)
	x := (int(call(procGetSystemMetrics, SM_CXSCREEN)) - ww) / 2
	y := (int(call(procGetSystemMetrics, SM_CYSCREEN)) - wh) / 2

	call(procEnableWindow, hBtn, 0)
	popupHwnd = call(procCreateWindowExW, ex,
		uintptr(unsafe.Pointer(w("KatzenCasinoPopup"))), uintptr(unsafe.Pointer(w("Gewonnen!"))),
		style, uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), mainHwnd, 0, hInst, 0)
	if popupHwnd == 0 {
		newRound()
		return
	}
	call(procSetForegroundWindow, popupHwnd)
	call(procSetTimer, popupHwnd, timerPopup, 3000, 0)
}

// ---------------------------------------------------------------- Fenster -

func mainProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_COMMAND:
		id, code := wParam&0xFFFF, (wParam>>16)&0xFFFF
		switch {
		case id == idSpin && code == BN_CLICKED:
			startSpin()
		case id == idOdds && code == EN_CHANGE:
			updateHint()
		case id == idHide && code == BN_CLICKED:
			setHidden(isChecked(hChkHide))
		}
		return 0 // auch IDCANCEL (Esc) ignorieren
	case WM_TIMER:
		switch wParam {
		case timerSpin:
			spinTick()
		case timerMouse:
			mouseJumps--
			jumpMouse()
			if mouseJumps <= 0 {
				call(procKillTimer, hwnd, timerMouse)
			}
		case timerShake:
			shakeTick()
		case timerRestore:
			call(procKillTimer, hwnd, timerRestore)
			call(procShowWindow, hwnd, SW_RESTORE)
			call(procSetForegroundWindow, hwnd)
		}
		return 0
	case WM_CTLCOLORSTATIC:
		c := colNeutral
		switch lParam {
		case hTitle:
			c = colTitle
		case hStatus:
			c = statusColor
		case hNumber:
			c = numberColor
		case hSub, hOddsHint, hGuessHint:
			c = colGray
		}
		call(procSetTextColor, wParam, uintptr(c))
		call(procSetBkColor, wParam, call(procGetSysColor, COLOR_WINDOW))
		return whiteBrush
	case wmAppNewRound:
		newRound()
		return 0
	case WM_DESTROY:
		call(procPostQuitMessage, 0)
		return 0
	}
	return call(procDefWindowProcW, hwnd, msg, wParam, lParam)
}

func popupProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		var ps paintStruct
		hdc := call(procBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		call(procGetClientRect, hwnd, uintptr(unsafe.Pointer(&rc)))
		ih := int(rc.bottom) - S(52)
		call(procSetStretchBltMode, hdc, HALFTONE)
		call(procSetBrushOrgEx, hdc, 0, 0, 0)
		call(procStretchDIBits, hdc, 0, 0, uintptr(rc.right), uintptr(ih),
			0, 0, uintptr(imgW), uintptr(imgH),
			uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bmi)), 0 /*DIB_RGB_COLORS*/, SRCCOPY)
		capRect := rect{0, int32(ih), rc.right, rc.bottom}
		call(procSetBkMode, hdc, TRANSPARENT)
		old := call(procSelectObject, hdc, fontBold)
		call(procSetTextColor, hdc, uintptr(colGreen))
		call(procDrawTextW, hdc, uintptr(unsafe.Pointer(w(popupCaption))), ^uintptr(0),
			uintptr(unsafe.Pointer(&capRect)), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		call(procSelectObject, hdc, old)
		call(procEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_LBUTTONUP, WM_KEYDOWN, WM_TIMER:
		call(procDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		call(procKillTimer, hwnd, timerPopup)
		call(procPostMessageW, mainHwnd, wmAppNewRound, 0, 0)
		return 0
	}
	return call(procDefWindowProcW, hwnd, msg, wParam, lParam)
}

func loadImage() {
	img, err := png.Decode(bytes.NewReader(katzePNG))
	if err != nil {
		return
	}
	b := img.Bounds()
	imgW, imgH = b.Dx(), b.Dy()
	pix = make([]byte, imgW*imgH*4)
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			pix[i], pix[i+1], pix[i+2], pix[i+3] = byte(bl>>8), byte(g>>8), byte(r>>8), 255
			i += 4
		}
	}
	bmi.header = bitmapInfoHeader{biSize: 40, biWidth: int32(imgW), biHeight: -int32(imgH), biPlanes: 1, biBitCount: 32}

	if si, err := png.Decode(bytes.NewReader(scarePNG)); err == nil {
		sb := si.Bounds()
		scareW, scareH = sb.Dx(), sb.Dy()
		scarePix = make([]byte, scareW*scareH*4)
		j := 0
		for y := sb.Min.Y; y < sb.Max.Y; y++ {
			for x := sb.Min.X; x < sb.Max.X; x++ {
				r, g, bl, _ := si.At(x, y).RGBA()
				scarePix[j], scarePix[j+1], scarePix[j+2], scarePix[j+3] = byte(bl>>8), byte(g>>8), byte(r>>8), 255
				j += 4
			}
		}
		scareBmi.header = bitmapInfoHeader{biSize: 40, biWidth: int32(scareW), biHeight: -int32(scareH), biPlanes: 1, biBitCount: 32}
	}
}

// scareProc zeichnet das Jumpscare-Bild bildschirmfüllend (Cover-Skalierung).
func scareProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		var ps paintStruct
		hdc := call(procBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		call(procGetClientRect, hwnd, uintptr(unsafe.Pointer(&rc)))
		sw, sh := int(rc.right), int(rc.bottom)
		scale := float64(sw) / float64(scareW)
		if s2 := float64(sh) / float64(scareH); s2 > scale {
			scale = s2 // Cover: größere Skalierung füllt den ganzen Bildschirm
		}
		dw, dh := int(float64(scareW)*scale), int(float64(scareH)*scale)
		dx, dy := (sw-dw)/2, (sh-dh)/2
		call(procSetStretchBltMode, hdc, HALFTONE)
		call(procSetBrushOrgEx, hdc, 0, 0, 0)
		call(procStretchDIBits, hdc, uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh),
			0, 0, uintptr(scareW), uintptr(scareH),
			uintptr(unsafe.Pointer(&scarePix[0])), uintptr(unsafe.Pointer(&scareBmi)), 0, SRCCOPY)
		call(procEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_LBUTTONUP, WM_RBUTTONUP, WM_KEYDOWN, WM_TIMER:
		call(procDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		call(procKillTimer, hwnd, timerScare)
		scareHwnd = 0
		call(procSetForegroundWindow, mainHwnd)
		return 0
	}
	return call(procDefWindowProcW, hwnd, msg, wParam, lParam)
}

func buildControls() {
	const lblX, fldX, hintX = 30, 160, 252
	edit := uintptr(WS_TABSTOP | ES_NUMBER | ES_CENTER)

	hTitle = ctl(0, "STATIC", "Katzen-Casino", SS_CENTER, 0, 14, 460, 38, idStatic, fontTitle)
	hSub = ctl(0, "STATIC", "Chance einstellen, Zahl wählen, drehen. Viel Glück!", SS_CENTER, 0, 54, 460, 22, idStatic, fontNormal)

	ctl(0, "STATIC", "Chance:  1 zu", SS_LEFT, lblX, 96, 125, 24, idStatic, fontNormal)
	hOdds = ctl(WS_EX_CLIENTEDGE, "EDIT", "6", edit, fldX, 92, 80, 28, idOdds, fontNormal)
	hOddsHint = ctl(0, "STATIC", "(2 bis 1000)", SS_LEFT, hintX, 96, 190, 24, idStatic, fontNormal)

	ctl(0, "STATIC", "Deine Zahl:", SS_LEFT, lblX, 134, 125, 24, idStatic, fontNormal)
	hGuess = ctl(WS_EX_CLIENTEDGE, "EDIT", "", edit, fldX, 130, 80, 28, idGuess, fontNormal)
	hGuessHint = ctl(0, "STATIC", "", SS_LEFT, hintX, 134, 200, 24, idStatic, fontNormal)
	call(procSendMessageW, hOdds, EM_SETLIMITTEXT, 4, 0)
	call(procSendMessageW, hGuess, EM_SETLIMITTEXT, 4, 0)

	ctl(0, "STATIC", "Modus:", SS_LEFT, lblX, 176, 125, 24, idStatic, fontNormal)
	hRadioRoulette = ctl(0, "BUTTON", "Roulette – gleiche Zahl = Strafe", BS_AUTORADIOBUTTON|WS_GROUP|WS_TABSTOP, fldX, 174, 290, 24, 104, fontNormal)
	hRadioRaten = ctl(0, "BUTTON", "Raten – falsche Zahl = Strafe", BS_AUTORADIOBUTTON, fldX, 200, 290, 24, 105, fontNormal)
	setCheck(hRadioRoulette)

	hStrafenLabel = ctl(0, "STATIC", "Strafen:", SS_LEFT, lblX, 242, 125, 24, idStatic, fontNormal)
	hChkMute = ctl(0, "BUTTON", "Ton stumm schalten", BS_AUTOCHECKBOX|WS_GROUP|WS_TABSTOP, fldX, 240, 290, 24, 106, fontNormal)
	hChkLoud = ctl(0, "BUTTON", "Lautstärke auf 100 %", BS_AUTOCHECKBOX|WS_TABSTOP, fldX, 266, 290, 24, 107, fontNormal)
	hChkMin = ctl(0, "BUTTON", "Alle Fenster minimieren", BS_AUTOCHECKBOX|WS_TABSTOP, fldX, 292, 290, 24, 108, fontNormal)
	hChkMouse = ctl(0, "BUTTON", "Maus wegteleportieren", BS_AUTOCHECKBOX|WS_TABSTOP, fldX, 318, 290, 24, 111, fontNormal)
	hChkTube = ctl(0, "BUTTON", "Video abspielen (laut)", BS_AUTOCHECKBOX|WS_TABSTOP, fldX, 344, 290, 24, 112, fontNormal)
	hChkScare = ctl(0, "BUTTON", "Jumpscare (Bild + Schreck-Ton)", BS_AUTOCHECKBOX|WS_TABSTOP, fldX, 370, 290, 24, 113, fontNormal)
	setCheck(hChkMute)
	setCheck(hChkLoud)
	setCheck(hChkMin)
	setCheck(hChkMouse)
	setCheck(hChkTube)
	setCheck(hChkScare)
	// Platzhalter für den Verborgen-Modus (liegt über den Checkboxen, anfangs versteckt).
	hHiddenLabel = ctl(0, "STATIC", "Strafen: verborgen 🙈 – du weißt nicht, was kommt.", SS_LEFT, lblX, 242, 390, 24, idStatic, fontNormal)
	call(procShowWindow, hHiddenLabel, 0)

	hChkHide = ctl(0, "BUTTON", "Aktive Strafen verbergen (Überraschungsmodus)", BS_AUTOCHECKBOX|WS_GROUP|WS_TABSTOP, lblX, 402, 420, 24, idHide, fontNormal)
	hChkChaos = ctl(0, "BUTTON", "CHAOS-Modus – alles gleichzeitig, immer schlimmer", BS_AUTOCHECKBOX|WS_TABSTOP, lblX, 428, 420, 24, idChaos, fontNormal)

	hBtn = ctl(0, "BUTTON", "Drehen!", BS_DEFPUSHBUTTON|WS_GROUP|WS_TABSTOP, lblX, 462, 400, 46, idSpin, fontButton)
	hNumber = ctl(0, "STATIC", "?", SS_CENTER, lblX, 518, 400, 60, idStatic, fontBig)
	hStatus = ctl(0, "STATIC", "Zahl eingeben und auf Drehen drücken (oder Enter).", SS_CENTER, lblX, 582, 400, 48, idStatic, fontNormal)

	updateHint()
}

func main() {
	if procSetProcessDPIAware.Find() == nil {
		call(procSetProcessDPIAware)
	}
	icc := initCommonControlsEx{8, 0x4000 | 0xFF}
	if procInitCommonControlsEx.Find() == nil {
		call(procInitCommonControlsEx, uintptr(unsafe.Pointer(&icc)))
	}
	call(procCoInitializeEx, 0, COINIT_APARTMENTTHREADED)

	hdc := call(procGetDC, 0)
	if d := int(call(procGetDeviceCaps, hdc, LOGPIXELSX)); d > 0 {
		dpi = d
	}
	call(procReleaseDC, 0, hdc)

	loadImage()
	hInst = call(procGetModuleHandleW, 0)

	fontNormal = mkFont(16, 400)
	fontBold = mkFont(18, 700)
	fontTitle = mkFont(30, 700)
	fontBig = mkFont(44, 700)
	fontButton = mkFont(20, 700)
	whiteBrush = call(procGetSysColorBrush, COLOR_WINDOW)

	icon := call(procLoadImageW, hInst, 1, IMAGE_ICON, 0, 0, LR_DEFAULTSIZE|LR_SHARED)
	iconSm := call(procLoadImageW, hInst, 1, IMAGE_ICON,
		call(procGetSystemMetrics, SM_CXSMICON), call(procGetSystemMetrics, SM_CYSMICON), LR_SHARED)

	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(mainProc),
		hInstance:     hInst,
		hIcon:         icon,
		hCursor:       call(procLoadCursorW, 0, IDC_ARROW),
		hbrBackground: COLOR_WINDOW + 1,
		lpszClassName: w("KatzenCasinoMain"),
		hIconSm:       iconSm,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	call(procRegisterClassExW, uintptr(unsafe.Pointer(&wc)))

	pc := wc
	pc.lpfnWndProc = syscall.NewCallback(popupProc)
	pc.hCursor = call(procLoadCursorW, 0, IDC_HAND)
	pc.lpszClassName = w("KatzenCasinoPopup")
	call(procRegisterClassExW, uintptr(unsafe.Pointer(&pc)))

	sc := wc
	sc.lpfnWndProc = syscall.NewCallback(scareProc)
	sc.hCursor = call(procLoadCursorW, 0, IDC_ARROW)
	sc.hbrBackground = 0 // Cover-Skalierung füllt alles, kein Hintergrund nötig
	sc.lpszClassName = w("KatzenCasinoScare")
	call(procRegisterClassExW, uintptr(unsafe.Pointer(&sc)))

	style := uintptr(WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX)
	r := rect{0, 0, int32(S(460)), int32(S(644))}
	call(procAdjustWindowRectEx, uintptr(unsafe.Pointer(&r)), style, 0, WS_EX_CONTROLPARENT)
	ww, wh := int(r.right-r.left), int(r.bottom-r.top)
	x := (int(call(procGetSystemMetrics, SM_CXSCREEN)) - ww) / 2
	y := (int(call(procGetSystemMetrics, SM_CYSCREEN)) - wh) / 2

	mainHwnd = call(procCreateWindowExW, WS_EX_CONTROLPARENT,
		uintptr(unsafe.Pointer(w("KatzenCasinoMain"))), uintptr(unsafe.Pointer(w("Katzen-Casino "+version))),
		style, uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), 0, 0, hInst, 0)
	buildControls()
	call(procShowWindow, mainHwnd, SW_SHOW)
	call(procUpdateWindow, mainHwnd)
	focusGuess()

	var m msgT
	for {
		if int32(call(procGetMessageW, uintptr(unsafe.Pointer(&m)), 0, 0, 0)) <= 0 {
			break
		}
		if call(procIsDialogMessageW, mainHwnd, uintptr(unsafe.Pointer(&m))) != 0 {
			continue
		}
		call(procTranslateMessage, uintptr(unsafe.Pointer(&m)))
		call(procDispatchMessageW, uintptr(unsafe.Pointer(&m)))
	}
}
