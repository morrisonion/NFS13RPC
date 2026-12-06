//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	applicationID        = "1560274580315177031"
	gameExe              = "NFS13.exe"
	gameTitle            = "Need for Speed: Most Wanted 2012"
	largeImageKey        = "wnfsmw2012"
	largeImageTxt        = "Need for Speed: Most Wanted 2012"
	statusMenu           = "In menu"
	statusDriving        = "Driving"
	statusPlaying        = "Playing"
	mbIconError          = 0x00000010
	mbYesNo              = 0x00000004
	mbIconQuestion       = 0x00000020
	idYes                = 6
	processVMOperation   = 0x0008
	processVMRead        = 0x0010
	processVMWrite       = 0x0020
	processQueryInfo     = 0x0400
	processQueryLimited  = 0x1000
	stillActive          = 259
	th32csSnapModule     = 0x00000008
	th32csSnapModule32   = 0x00000010
	memCommitReserve     = 0x3000
	memRelease           = 0x8000
	pageExecuteReadWrite = 0x40
	controlHookRVA       = 0x2BDC15
	controlHookLength    = 8
	vehicleIDOffset      = 0x780
	caveSize             = 0x1000
	caveCodeOffset       = 0x10
	maxHookAttempts      = 60
	heartbeatTimeout     = 2 * time.Second
	pollInterval         = time.Second
	presenceRefresh      = 10 * time.Second
	errorAlreadyExist    = 183
	splashDuration       = 2500 * time.Millisecond
)

var controlHookOriginal = []byte{0xF3, 0x0F, 0x10, 0x80, 0xD8, 0x03, 0x00, 0x00}
var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcess           = kernel32.NewProc("OpenProcess")
	procReadProcessMemory     = kernel32.NewProc("ReadProcessMemory")
	procWriteProcessMemory    = kernel32.NewProc("WriteProcessMemory")
	procVirtualAllocEx        = kernel32.NewProc("VirtualAllocEx")
	procVirtualFreeEx         = kernel32.NewProc("VirtualFreeEx")
	procVirtualProtectEx      = kernel32.NewProc("VirtualProtectEx")
	procFlushInstructionCache = kernel32.NewProc("FlushInstructionCache")
	procModule32FirstW        = kernel32.NewProc("Module32FirstW")
	procModule32NextW         = kernel32.NewProc("Module32NextW")
	procGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW          = kernel32.NewProc("CreateMutexW")
	procGetExitCodeProcess    = kernel32.NewProc("GetExitCodeProcess")
	vehicleNames              = map[uint32]string{
		122627:  "Aston Martin V12 Vantage",
		122672:  "Aston Martin V12 Vantage",
		122675:  "Audi R8 GT",
		122682:  "BMW M3 E92",
		122692:  "Bugatti Veyron Supersports 16.4",
		122699:  "Chevrolet Corvette Z06",
		122701:  "Chevrolet Corvette ZR1",
		122704:  "Dodge Challenger SRT8",
		122706:  "Dodge Charger SRT8",
		122713:  "Ford Police Interceptor Crown Victoria",
		122714:  "Ford GT",
		122716:  "Ford Mustang Boss 302 '12",
		122757:  "Maserati Granturismo Stradale",
		122765:  "Mclaren MP4-12C",
		122769:  "Mercedes-Benz SL64 AMG",
		122773:  "Mercedes-Benz SLS AMG",
		122814:  "Subaru Impreza WRX STI",
		122816:  "Audi A3",
		122819:  "Chevrolet GMC 2500 Express",
		122821:  "Dodge Caliber",
		122822:  "Dodge Grand Caravan",
		122824:  "Dodge Ram 1500",
		122827:  "Chevrolet Cobalt LT",
		122828:  "Infiniti G35",
		122829:  "Nissan Frontier SE",
		122830:  "Nissan Versa SL",
		300097:  "Ford Raptor F-150 SVT",
		392074:  "Lamborghini Aventador LP 700-4",
		392322:  "GMC Topkick C5500",
		393001:  "Caterham Seven Superlight R500",
		393276:  "BMW M3 E46",
		435169:  "Nissan GT-R R35 Egoist",
		410072:  "Ford Explorer 2011",
		510072:  "Ford Explorer 2011",
		535435:  "Pagani Huayra",
		535621:  "Porsche Panamera Turbo S",
		621053:  "Chevrolet Camaro ZL1",
		866774:  "Bentley Continental Supersports ISR",
		866832:  "Mitsubishi Lancer Evolution X",
		1085007: "Porsche 911 Carrera S",
		1085091: "Lamborghini Countach 5000 Quattrovalvole",
		1085186: "Porsche 911 Turbo 3.0",
		1085511: "Lexus LFA",
		1085576: "Shelby Cobra 427",
		1085633: "Lamborghini Gallardo LP 570-4 Spider",
		1085698: "Alfa Romeo 8C Concept",
		1085764: "Tesla Roadster Sport",
		1085830: "Porsche 918 Spyder Concept",
		1085958: "Range Rover Evoque",
		1097100: "Lancia Delta HF Integrale Evoluzione 2",
		1160025: "BAC Mono",
		1160082: "Ariel Atom V8",
		1160139: "Audi A1 Clubsport Quattro",
		1160350: "Dodge Viper Gts Srt",
		1160480: "Ford Focus RS500",
		1399322: "Dodge Charger SRT8",
		1399539: "Ford Focus ST 2012",
		1399602: "Jaguar Xkr",
		1467156: "Caterham Seven Superlight R500",
		1467164: "Ford Raptor F-150 SVT",
		1467172: "Maserati Granturismo Stradale",
		1467179: "Mercedes-Benz SL65 AMG",
		1467186: "Porsche 911 Carrera S",
		1467242: "Fairhaven City SWAT",
		1551590: "Marussia B2",
		2076005: "Bugatti Veyron Supersports Vitesse",
		2076070: "Mclaren F1 Lm",
		2076137: "Hennessey Venom GT Spider",
		2076203: "Lamborghini Aventador J",
		2076266: "Pagani Zonda R",
		2076339: "Lamborghini Diablo Sv",
		2076399: "Porsche 911 GT2",
		2076462: "Nissan 350Z",
		2076524: "Nissan GT-R R34",
		2196000: "Porsche 918 Spyder",
		2196065: "BMW M1",
		2196131: "Audi RS3 Sportback",
		2196197: "Ford Fiesta ST",
		2196263: "Alfa Romeo Mito",
		2196334: "Shelby GT500",
		2196399: "Pontiac Firebird Trans-Am",
		2196466: "Dodge Charger R/T",
		2196529: "Aston Martin DB5",
		2196595: "Aston Martin DB9",
		2255901: "Nissan GT-R R34",
		2255912: "Nissan GT-R R34",
		2255923: "Nissan GT-R R34",
		2255934: "Nissan GT-R R34",
		2255945: "Nissan 350Z",
		2255956: "Nissan 350Z",
		2255967: "Nissan 350Z",
		2255978: "Nissan 350Z",
		2277210: "BMW M3 E46",
		2277224: "BMW M3 E46",
		2277238: "BMW M3 E46",
		2277252: "BMW M3 E46",
		2277332: "Porsche 911 GT2",
		2277344: "Porsche 911 GT2",
		2277356: "Porsche 911 GT2",
		2277368: "Porsche 911 GT2",
		2277456: "Lamborghini Diablo Sv",
		2277467: "Lamborghini Diablo Sv",
		2277478: "Lamborghini Diablo Sv",
		2277489: "Lamborghini Diablo Sv",
		589261:  "Koenigsegg Agera R",
	}
)

type moduleEntry32 struct {
	Size         uint32
	ModuleID     uint32
	ProcessID    uint32
	GlblcntUsage uint32
	ProccntUsage uint32
	ModBaseAddr  uintptr
	ModBaseSize  uint32
	HModule      uintptr
	Module       [256]uint16
	ExePath      [260]uint16
}
type gameProcess struct {
	pid           uint32
	handle        syscall.Handle
	base          uintptr
	slot          uintptr
	hooked        bool
	adopted       bool
	hookAttempts  int
	lastHookErr   string
	lastCount     uint32
	lastBeat      time.Time
	lastVehicleID uint32
	hasVehicleID  bool
}
type app struct {
	rpcEnabled  atomic.Bool
	startTime   time.Time
	quitCh      chan struct{}
	restartCh   chan struct{}
	quitOnce    sync.Once
	restartOnce sync.Once
	tray        *tray
	clientMu    sync.Mutex
	client      *discordRPC
	pidMu       sync.Mutex
	pid         uint32
	statusMu    sync.Mutex
	status      string
}

func newApp() *app {
	a := &app{
		startTime: time.Now(),
		quitCh:    make(chan struct{}),
		restartCh: make(chan struct{}),
		status:    statusPlaying,
	}
	a.rpcEnabled.Store(true)
	return a
}
func (a *app) setPID(pid uint32) {
	a.pidMu.Lock()
	a.pid = pid
	a.pidMu.Unlock()
}
func (a *app) gamePID() uint32 {
	a.pidMu.Lock()
	defer a.pidMu.Unlock()
	return a.pid
}
func (a *app) setStatus(s string) {
	a.statusMu.Lock()
	a.status = s
	a.statusMu.Unlock()
}
func (a *app) currentStatus() string {
	a.statusMu.Lock()
	defer a.statusMu.Unlock()
	return a.status
}
func (a *app) getClient() *discordRPC {
	a.clientMu.Lock()
	defer a.clientMu.Unlock()
	return a.client
}
func (a *app) setClient(c *discordRPC) {
	a.clientMu.Lock()
	a.client = c
	a.clientMu.Unlock()
}
func (a *app) dropClient() {
	a.clientMu.Lock()
	c := a.client
	a.client = nil
	a.clientMu.Unlock()
	if c != nil {
		c.close()
	}
}
func (a *app) stopPresence() {
	a.clientMu.Lock()
	c := a.client
	a.client = nil
	a.clientMu.Unlock()
	if c == nil {
		return
	}
	pid := int(a.gamePID())
	if pid == 0 {
		pid = os.Getpid()
	}
	_ = c.clearActivity(pid)
	c.close()
}
func (a *app) toggleRPC() {
	enabled := !a.rpcEnabled.Load()
	a.rpcEnabled.Store(enabled)
	if a.tray != nil {
		if enabled {
			a.tray.setTip("NFS13RPC - RPC enabled")
		} else {
			a.tray.setTip("NFS13RPC - RPC disabled")
		}
	}
	log.Printf("Rich presence toggled: %v", enabled)
}
func (a *app) requestQuit() {
	a.quitOnce.Do(func() { close(a.quitCh) })
}
func (a *app) requestRestart() {
	a.restartOnce.Do(func() { close(a.restartCh) })
}
func (a *app) finishQuit() {
	a.stopPresence()
	if a.tray != nil {
		a.tray.remove()
	}
	procPostQuitMessage.Call(0)
}
func (a *app) finishRestart() {
	a.stopPresence()
	if a.tray != nil {
		a.tray.remove()
	}
	releaseInstance()
	spawnReplacement()
	procPostQuitMessage.Call(0)
}

var instanceMutex syscall.Handle

func acquireInstance(waitForOld bool) bool {
	name, _ := syscall.UTF16PtrFromString(`Local\NFS13RPC-Launcher`)
	deadline := time.Now().Add(8 * time.Second)
	for {
		h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
		if h == 0 {
			log.Printf("CreateMutex failed: %v", err)
			return false
		}
		if errno, ok := err.(syscall.Errno); ok && errno == errorAlreadyExist {
			syscall.CloseHandle(syscall.Handle(h))
			if waitForOld && time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			return false
		}
		instanceMutex = syscall.Handle(h)
		return true
	}
}
func releaseInstance() {
	if instanceMutex != 0 {
		syscall.CloseHandle(instanceMutex)
		instanceMutex = 0
	}
}
func spawnReplacement() {
	exe, err := os.Executable()
	if err != nil {
		log.Printf("Restart: cannot find own exe: %v", err)
		return
	}
	cmd := exec.Command(exe, "--restart")
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		log.Printf("Restart failed: %v", err)
		return
	}
	_ = cmd.Process.Release()
	log.Printf("Restart spawned")
}
func findProcessID(name string) (uint32, bool) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, false
	}
	defer syscall.CloseHandle(snap)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := syscall.Process32First(snap, &entry); err != nil {
		return 0, false
	}
	for {
		if strings.EqualFold(syscall.UTF16ToString(entry.ExeFile[:]), name) {
			return entry.ProcessID, true
		}
		if err := syscall.Process32Next(snap, &entry); err != nil {
			return 0, false
		}
	}
}
func processAlive(pid uint32) bool {
	h, _, _ := procOpenProcess.Call(processQueryLimited, 0, uintptr(pid))
	if h == 0 {
		_, ok := findProcessID(gameExe)
		return ok
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	var code uint32
	ret, _, _ := procGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
	return ret != 0 && code == stillActive
}
func findModuleBase(pid uint32, name string) (uintptr, error) {
	snap, err := syscall.CreateToolhelp32Snapshot(th32csSnapModule|th32csSnapModule32, pid)
	if err != nil {
		return 0, err
	}
	defer syscall.CloseHandle(snap)
	var entry moduleEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, callErr := procModule32FirstW.Call(uintptr(snap), uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0, callErr
	}
	for {
		if strings.EqualFold(syscall.UTF16ToString(entry.Module[:]), name) {
			return entry.ModBaseAddr, nil
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		ret, _, _ := procModule32NextW.Call(uintptr(snap), uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			return 0, fmt.Errorf("module %s not found", name)
		}
	}
}
func ensureGameRunning(gamePath string) (uint32, bool, error) {
	if pid, ok := findProcessID(gameExe); ok {
		return pid, false, nil
	}
	cmd := exec.Command(gamePath)
	cmd.Dir = filepath.Dir(gamePath)
	if err := cmd.Start(); err != nil {
		return 0, false, err
	}
	pid := uint32(cmd.Process.Pid)
	_ = cmd.Process.Release()
	return pid, true, nil
}
func attachToGame(pid uint32) (*gameProcess, error) {
	access := uintptr(processVMOperation | processVMRead | processVMWrite | processQueryInfo)
	h, _, callErr := procOpenProcess.Call(access, 0, uintptr(pid))
	if h == 0 {
		return nil, fmt.Errorf("OpenProcess failed: %v", callErr)
	}
	base, err := findModuleBase(pid, gameExe)
	if err != nil {
		syscall.CloseHandle(syscall.Handle(h))
		return nil, err
	}
	return &gameProcess{pid: pid, handle: syscall.Handle(h), base: base}, nil
}
func (g *gameProcess) close() {
	if g.handle != 0 {
		syscall.CloseHandle(g.handle)
		g.handle = 0
	}
}
func (g *gameProcess) read(addr uintptr, buf []byte) bool {
	if len(buf) == 0 {
		return true
	}
	var n uintptr
	ret, _, _ := procReadProcessMemory.Call(
		uintptr(g.handle),
		addr,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&n)),
	)
	return ret != 0 && int(n) == len(buf)
}
func (g *gameProcess) write(addr uintptr, data []byte) bool {
	if len(data) == 0 {
		return true
	}
	var n uintptr
	ret, _, _ := procWriteProcessMemory.Call(
		uintptr(g.handle),
		addr,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&n)),
	)
	return ret != 0 && int(n) == len(data)
}
func (g *gameProcess) readU32(addr uintptr) (uint32, bool) {
	var buf [4]byte
	if !g.read(addr, buf[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(buf[:]), true
}
func (g *gameProcess) installOrAdoptHook() error {
	target := g.base + controlHookRVA
	current := make([]byte, controlHookLength)
	if !g.read(target, current) {
		return fmt.Errorf("cannot read hook address 0x%X", target)
	}
	if bytes.Equal(current, controlHookOriginal) {
		return g.installControlHook(target)
	}
	if current[0] == 0xE9 {
		rel := int32(binary.LittleEndian.Uint32(current[1:5]))
		codeAddr := uintptr(int64(target+5) + int64(rel))
		cave := codeAddr - caveCodeOffset
		var probe [4]byte
		if !g.read(cave, probe[:]) {
			return fmt.Errorf("existing hook at 0x%X points to unreadable memory", target)
		}
		g.slot = cave
		g.adopted = true
		g.hooked = true
		return nil
	}
	return fmt.Errorf("unexpected bytes at hook address: % X", current)
}
func (g *gameProcess) installControlHook(target uintptr) error {
	cave, _, callErr := procVirtualAllocEx.Call(
		uintptr(g.handle),
		0,
		caveSize,
		memCommitReserve,
		pageExecuteReadWrite,
	)
	if cave == 0 {
		return fmt.Errorf("VirtualAllocEx failed: %v", callErr)
	}
	if uint64(cave)+caveSize > 0xFFFFFFFF {
		procVirtualFreeEx.Call(uintptr(g.handle), cave, 0, memRelease)
		return fmt.Errorf("allocated memory outside 32-bit address space")
	}
	codeAddr := cave + caveCodeOffset
	code := []byte{
		0x9C,
		0xFF, 0x05, 0x00, 0x00, 0x00, 0x00,
		0x9D,
		0xA3, 0x00, 0x00, 0x00, 0x00,
		0xF3, 0x0F, 0x10, 0x80, 0xD8, 0x03, 0x00, 0x00,
		0xE9, 0x00, 0x00, 0x00, 0x00,
	}
	binary.LittleEndian.PutUint32(code[3:], uint32(cave))
	binary.LittleEndian.PutUint32(code[9:], uint32(cave)+4)
	jumpBack := int64(target+controlHookLength) - int64(codeAddr+uintptr(len(code)))
	binary.LittleEndian.PutUint32(code[22:], uint32(int32(jumpBack)))
	if !g.write(codeAddr, code) {
		procVirtualFreeEx.Call(uintptr(g.handle), cave, 0, memRelease)
		return fmt.Errorf("could not write hook code")
	}
	patch := []byte{0xE9, 0x00, 0x00, 0x00, 0x00, 0x90, 0x90, 0x90}
	jumpTo := int64(codeAddr) - int64(target+5)
	binary.LittleEndian.PutUint32(patch[1:], uint32(int32(jumpTo)))
	var oldProtect uint32
	ret, _, callErr := procVirtualProtectEx.Call(
		uintptr(g.handle),
		target,
		controlHookLength,
		pageExecuteReadWrite,
		uintptr(unsafe.Pointer(&oldProtect)),
	)
	if ret == 0 {
		procVirtualFreeEx.Call(uintptr(g.handle), cave, 0, memRelease)
		return fmt.Errorf("VirtualProtectEx failed: %v", callErr)
	}
	written := g.write(target, patch)
	var ignored uint32
	procVirtualProtectEx.Call(
		uintptr(g.handle),
		target,
		controlHookLength,
		uintptr(oldProtect),
		uintptr(unsafe.Pointer(&ignored)),
	)
	procFlushInstructionCache.Call(uintptr(g.handle), target, controlHookLength)
	if !written {
		procVirtualFreeEx.Call(uintptr(g.handle), cave, 0, memRelease)
		return fmt.Errorf("could not write hook patch")
	}
	g.slot = cave
	g.hooked = true
	return nil
}
func (g *gameProcess) tryHook() {
	if g.hooked || g.hookAttempts >= maxHookAttempts {
		return
	}
	g.hookAttempts++
	if err := g.installOrAdoptHook(); err != nil {
		msg := err.Error()
		if msg != g.lastHookErr || g.hookAttempts == maxHookAttempts {
			log.Printf("Heartbeat hook attempt %d failed: %v", g.hookAttempts, err)
			g.lastHookErr = msg
		}
		return
	}
	if g.adopted {
		log.Printf("Adopted existing heartbeat hook (slot 0x%X)", g.slot)
	} else {
		log.Printf("Heartbeat hook installed (PID %d, base 0x%X, slot 0x%X)", g.pid, g.base, g.slot)
	}
}
func (g *gameProcess) heartbeatAlive() bool {
	count, ok := g.readU32(g.slot)
	if !ok {
		return false
	}
	if count != g.lastCount {
		g.lastCount = count
		g.lastBeat = time.Now()
	}
	return !g.lastBeat.IsZero() && time.Since(g.lastBeat) <= heartbeatTimeout
}
func (g *gameProcess) vehicleID() (uint32, bool) {
	ptr, ok := g.readU32(g.slot + 4)
	if !ok || ptr == 0 {
		return 0, false
	}
	return g.readU32(uintptr(ptr) + vehicleIDOffset)
}
func (g *gameProcess) status() string {
	g.tryHook()
	if !g.hooked {
		return statusPlaying
	}
	if !g.heartbeatAlive() {
		return statusMenu
	}
	id, ok := g.vehicleID()
	if !ok {
		return statusDriving
	}
	name, found := vehicleNames[id]
	if !g.hasVehicleID || id != g.lastVehicleID {
		g.hasVehicleID = true
		g.lastVehicleID = id
		if found {
			log.Printf("Vehicle ID %d: %s", id, name)
		} else {
			log.Printf("Unknown vehicle ID: %d", id)
		}
	}
	if !found {
		return statusDriving
	}
	return statusDriving + " " + name
}
func buildActivity(state string, start time.Time) rpcActivity {
	activity := rpcActivity{
		Details:    gameTitle,
		Type:       0,
		Timestamps: &rpcTimestamps{Start: start.Unix()},
		Assets: &rpcAssets{
			LargeImage: largeImageKey,
			LargeText:  largeImageTxt,
		},
	}
	if state != "" {
		activity.State = state
	}
	return activity
}
func (a *app) monitor() {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	var proc *gameProcess
	var lastState string
	var lastPush time.Time
	var lastAttachErr string
	var lastConnectErr string
	rpcWasEnabled := true
	defer func() {
		if proc != nil {
			proc.close()
		}
		a.stopPresence()
	}()
	for {
		select {
		case <-a.quitCh:
			if a.tray != nil {
				procPostMessageW.Call(a.tray.hwnd, wmAppQuit, 0, 0)
			}
			return
		case <-a.restartCh:
			if a.tray != nil {
				procPostMessageW.Call(a.tray.hwnd, wmAppRestart, 0, 0)
			}
			return
		case <-ticker.C:
		}
		enabled := a.rpcEnabled.Load()
		if !enabled {
			if rpcWasEnabled {
				a.stopPresence()
				rpcWasEnabled = false
				lastState = ""
				lastPush = time.Time{}
			}
			continue
		}
		if !rpcWasEnabled {
			rpcWasEnabled = true
			lastState = ""
			lastPush = time.Time{}
			log.Printf("Rich presence enabled")
		}
		pid := a.gamePID()
		if pid == 0 || !processAlive(pid) {
			log.Printf("Game process is gone; closing up shop")
			if a.tray != nil {
				procPostMessageW.Call(a.tray.hwnd, wmAppQuit, 0, 0)
			}
			return
		}
		if proc == nil {
			p, err := attachToGame(pid)
			if err != nil {
				if err.Error() != lastAttachErr {
					log.Printf("Waiting for the game: %v", err)
					lastAttachErr = err.Error()
				}
			} else {
				proc = p
				lastAttachErr = ""
				log.Printf("Attached to %s (PID %d, base 0x%X)", gameExe, p.pid, p.base)
			}
		}
		state := statusPlaying
		if proc != nil {
			state = proc.status()
		}
		a.setStatus(state)
		if a.tray != nil {
			a.tray.setTip("NFS13RPC - " + state)
		}
		client := a.getClient()
		if client == nil {
			c, err := connectDiscord(applicationID)
			if err != nil {
				if err.Error() != lastConnectErr {
					log.Printf("Discord unavailable: %v", err)
					lastConnectErr = err.Error()
				}
				continue
			}
			if err := c.setActivity(int(pid), buildActivity(state, a.startTime)); err != nil {
				log.Printf("Initial presence failed: %v", err)
				c.close()
				continue
			}
			a.setClient(c)
			lastConnectErr = ""
			lastState = state
			lastPush = time.Now()
			log.Printf("Discord connected, presence active")
			continue
		}
		if state != lastState || time.Since(lastPush) >= presenceRefresh {
			if err := client.setActivity(int(pid), buildActivity(state, a.startTime)); err != nil {
				log.Printf("Presence update failed: %v", err)
				a.dropClient()
				lastState = ""
				continue
			}
			lastState = state
			lastPush = time.Now()
			log.Printf("Presence: %s", state)
		}
	}
}
func main() {
	runtime.LockOSThread()
	setDPIAware()
	logFile, err := os.OpenFile("NFS13RPC.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}
	log.Printf("NFS13RPC starting")
	waitForOld := false
	for _, arg := range os.Args[1:] {
		if arg == "--restart" {
			waitForOld = true
		}
	}
	if !acquireInstance(waitForOld) {
		showError("NFS13RPC", "NFS13RPC is already running.\n\nLook for its icon in the system tray.")
		return
	}
	defer releaseInstance()
	if err := showSplash(startupPNG, splashDuration); err != nil {
		log.Printf("Splash screen failed: %v", err)
	}
	exePath, err := os.Executable()
	if err != nil {
		showError("NFS13RPC", "Could not determine the launcher path.")
		return
	}
	gamePath := filepath.Join(filepath.Dir(exePath), gameExe)
	if _, err := os.Stat(gamePath); err != nil {
		showError("NFS13RPC", "Could not find NFS13.exe next to this program.\n\nPut NFS13RPC.exe in the same folder as NFS13.exe.")
		return
	}
	a := newApp()
	a.tray = newTray(a)
	if c, err := connectDiscord(applicationID); err == nil {
		if err := c.setActivity(os.Getpid(), buildActivity(statusPlaying, a.startTime)); err != nil {
			log.Printf("Initial presence failed: %v", err)
			c.close()
		} else {
			a.setClient(c)
			log.Printf("Discord connected")
		}
	} else {
		log.Printf("Discord not running: %v", err)
		answer := messageBox(
			"Discord not running",
			"Discord is not running.\n\nStart the game without Rich Presence?\n\nYes = continue\nNo = cancel",
			mbYesNo|mbIconQuestion,
		)
		if answer != idYes {
			return
		}
	}
	pid, launched, err := ensureGameRunning(gamePath)
	if err != nil {
		log.Printf("Could not start the game: %v", err)
		showError("NFS13RPC", "Could not start NFS13.exe.\n\nMake sure the game is installed and the file is not blocked.")
		a.stopPresence()
		return
	}
	a.setPID(pid)
	if launched {
		a.startTime = time.Now()
		log.Printf("Launched %s (PID %d)", gameExe, pid)
	} else {
		log.Printf("Using running %s (PID %d)", gameExe, pid)
	}
	if err := a.tray.add(); err != nil {
		log.Printf("Could not create tray icon: %v", err)
		showError("NFS13RPC", "Could not create the system tray icon.")
		a.stopPresence()
		return
	}
	a.tray.setTip("NFS13RPC - starting")
	go a.monitor()
	a.tray.run()
	a.stopPresence()
	log.Printf("NFS13RPC stopped")
}
