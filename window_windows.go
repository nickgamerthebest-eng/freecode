//go:build windows

package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

// openAppWindow abre a interface numa janela própria do FreeCode usando o
// Microsoft Edge WebView2 (runtime que já vem no Windows 10/11) — não é o
// navegador: sem barra de endereço, sem abas, ícone e título do app.
// Fechar a janela encerra o programa.
func openAppWindow(url string) error {
	dataPath := homeDir() + "\\webview2"
	_ = os.MkdirAll(dataPath, 0o700)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "FreeCode",
			Width:  1180,
			Height: 800,
			IconId: 2, // recurso de ícone do .exe (logo do FreeCode, assets/freecode.ico)
			Center: true,
		},
	})
	if w == nil {
		return errors.New("WebView2 não disponível")
	}
	defer w.Destroy()
	applyDarkTitleBar(w.Window())
	w.SetTitle("FreeCode")
	w.SetSize(1180, 800, webview2.HintNone)
	w.Navigate(url)
	w.Run() // bloqueia até fechar a janela
	return nil
}

// attachConsole: o .exe é compilado como app de janela (sem console preto
// atrás). Nos modos cli/reset/version, conecta no terminal de quem chamou
// (ou cria um) pra entrada/saída funcionarem.
func attachConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attach := kernel32.NewProc("AttachConsole")
	alloc := kernel32.NewProc("AllocConsole")
	const attachParentProcess = ^uintptr(0) // (DWORD)-1
	if r, _, _ := attach.Call(attachParentProcess); r == 0 {
		alloc.Call()
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = f
		os.Stderr = f
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
		os.Stdin = f
	}
	_ = unsafe.Pointer(nil)
}

// applyDarkTitleBar deixa a barra de título escura, combinando com a GUI
// (sem a faixa branca padrão do Windows):
//   - DWMWA_USE_IMMERSIVE_DARK_MODE (20; 19 nas builds antigas do Win10)
//   - DWMWA_CAPTION_COLOR (35) e DWMWA_TEXT_COLOR (36) no Win11
//   - DWMWA_BORDER_COLOR (34)
//
// Também reforça o ícone da janela/barra de tarefas com a logo embutida
// no .exe (WM_SETICON), além do IconId da criação da janela.
func applyDarkTitleBar(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	dwm := syscall.NewLazyDLL("dwmapi.dll")
	setAttr := dwm.NewProc("DwmSetWindowAttribute")
	one := uint32(1)
	setAttr.Call(uintptr(hwnd), 20, uintptr(unsafe.Pointer(&one)), 4) // immersive dark
	setAttr.Call(uintptr(hwnd), 19, uintptr(unsafe.Pointer(&one)), 4) // fallback Win10 antigo
	caption := uint32(0x00141414)                                     // COLORREF BGR: #141414
	setAttr.Call(uintptr(hwnd), 35, uintptr(unsafe.Pointer(&caption)), 4)
	border := uint32(0x00262626) // #262626
	setAttr.Call(uintptr(hwnd), 34, uintptr(unsafe.Pointer(&border)), 4)
	text := uint32(0x00F2F2F2) // #F2F2F2
	setAttr.Call(uintptr(hwnd), 36, uintptr(unsafe.Pointer(&text)), 4)

	// Ícone próprio na barra de título e na barra de tarefas
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	hinst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	loadImage := user32.NewProc("LoadImageW")
	const imageIcon, lrDefaultSize, lrShared = 1, 0x40, 0x8000
	icon, _, _ := loadImage.Call(hinst, 2, imageIcon, 0, 0, lrDefaultSize|lrShared)
	if icon != 0 {
		send := user32.NewProc("SendMessageW")
		const wmSetIcon, iconSmall, iconBig = 0x0080, 0, 1
		send.Call(uintptr(hwnd), wmSetIcon, iconSmall, icon)
		send.Call(uintptr(hwnd), wmSetIcon, iconBig, icon)
	}
}
