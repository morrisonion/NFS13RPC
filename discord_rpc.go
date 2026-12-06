//go:build windows

package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
	"time"
)

const (
	ipcOpHandshake      = 0
	ipcOpFrame          = 1
	ipcOpPing           = 3
	ipcOpPong           = 4
	ipcHandshakeTimeout = 3 * time.Second
	genericRead         = 0x80000000
	genericWrite        = 0x40000000
	openExisting        = 3
	fileAttributeNormal = 0x80
)

type rpcTimestamps struct {
	Start int64 `json:"start,omitempty"`
	End   int64 `json:"end,omitempty"`
}
type rpcAssets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeText  string `json:"large_text,omitempty"`
	SmallImage string `json:"small_image,omitempty"`
	SmallText  string `json:"small_text,omitempty"`
}
type rpcActivity struct {
	State      string         `json:"state,omitempty"`
	Details    string         `json:"details,omitempty"`
	Timestamps *rpcTimestamps `json:"timestamps,omitempty"`
	Assets     *rpcAssets     `json:"assets,omitempty"`
	Type       int            `json:"type"`
}
type rpcMessage struct {
	Cmd   string          `json:"cmd,omitempty"`
	Args  interface{}     `json:"args,omitempty"`
	Nonce string          `json:"nonce,omitempty"`
	Evt   string          `json:"evt,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}
type discordRPC struct {
	appID   string
	mu      sync.Mutex
	conn    *os.File
	ready   bool
	closed  bool
	writeMu sync.Mutex
}

func connectDiscord(appID string) (*discordRPC, error) {
	c := &discordRPC{appID: appID}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}
func openPipe(path string) (*os.File, error) {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(
		pathPtr,
		genericRead|genericWrite,
		0,
		nil,
		openExisting,
		fileAttributeNormal,
		0,
	)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}
func (c *discordRPC) connect() error {
	var lastErr error
	for i := 0; i < 10; i++ {
		path := fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i)
		f, err := openPipe(path)
		if err != nil {
			lastErr = err
			continue
		}
		if err := c.handshake(f); err != nil {
			lastErr = err
			f.Close()
			continue
		}
		c.mu.Lock()
		c.conn = f
		c.ready = true
		c.closed = false
		c.mu.Unlock()
		go c.readLoop(f)
		return nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no Discord IPC pipe found")
	}
	return lastErr
}
func (c *discordRPC) handshake(f *os.File) error {
	payload := map[string]interface{}{
		"v":         1,
		"client_id": c.appID,
	}
	if err := c.writeJSON(f, ipcOpHandshake, payload); err != nil {
		return err
	}
	result := make(chan error, 1)
	go func() {
		for i := 0; i < 20; i++ {
			op, data, err := readFrame(f)
			if err != nil {
				result <- err
				return
			}
			if op != ipcOpFrame {
				continue
			}
			var msg rpcMessage
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}
			if msg.Evt == "READY" {
				result <- nil
				return
			}
		}
		result <- fmt.Errorf("Discord did not send READY")
	}()
	select {
	case err := <-result:
		return err
	case <-time.After(ipcHandshakeTimeout):
		f.Close()
		return fmt.Errorf("Discord handshake timed out")
	}
}
func (c *discordRPC) readLoop(f *os.File) {
	for {
		op, data, err := readFrame(f)
		if err != nil {
			c.mu.Lock()
			if c.conn == f {
				c.ready = false
			}
			c.mu.Unlock()
			return
		}
		if op == ipcOpPing {
			_ = c.writeRaw(f, ipcOpPong, data)
		}
	}
}
func (c *discordRPC) setActivity(pid int, activity rpcActivity) error {
	return c.sendCommand(map[string]interface{}{
		"cmd":   "SET_ACTIVITY",
		"nonce": nextNonce(),
		"args": map[string]interface{}{
			"pid":      pid,
			"activity": activity,
		},
	})
}
func (c *discordRPC) clearActivity(pid int) error {
	return c.sendCommand(map[string]interface{}{
		"cmd":   "SET_ACTIVITY",
		"nonce": nextNonce(),
		"args": map[string]interface{}{
			"pid": pid,
		},
	})
}
func (c *discordRPC) sendCommand(v interface{}) error {
	c.mu.Lock()
	f := c.conn
	ready := c.ready
	c.mu.Unlock()
	if f == nil || !ready {
		return fmt.Errorf("Discord is not connected")
	}
	return c.writeJSON(f, ipcOpFrame, v)
}
func (c *discordRPC) close() {
	c.mu.Lock()
	f := c.conn
	c.conn = nil
	c.ready = false
	c.closed = true
	c.mu.Unlock()
	if f != nil {
		f.Close()
	}
}
func (c *discordRPC) writeJSON(f *os.File, op int, v interface{}) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.writeRaw(f, op, payload)
}
func (c *discordRPC) writeRaw(f *os.File, op int, payload []byte) error {
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header[0:4], uint32(op))
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(payload)))
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if _, err := f.Write(header); err != nil {
		return err
	}
	if _, err := f.Write(payload); err != nil {
		return err
	}
	return nil
}
func readFrame(f *os.File) (int, []byte, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(f, header); err != nil {
		return 0, nil, err
	}
	op := int(binary.LittleEndian.Uint32(header[0:4]))
	length := binary.LittleEndian.Uint32(header[4:8])
	if length > 1<<20 {
		return 0, nil, fmt.Errorf("Discord frame too large: %d", length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(f, payload); err != nil {
		return 0, nil, err
	}
	return op, payload, nil
}

var nonceMu sync.Mutex
var nonceCounter uint64

func nextNonce() string {
	nonceMu.Lock()
	nonceCounter++
	n := nonceCounter
	nonceMu.Unlock()
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), n)
}
