package websocket_transporter

import (
	"context"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/Liphium/neoroute/v2"
	"github.com/coder/websocket"
)

var _ neoroute.Adapter = &WebSocketAdapter{}

type WebSocketAdapter struct {
	conn            *websocket.Conn
	mutex           sync.Mutex
	sendMutex       *sync.Mutex
	ctx             context.Context
	transporterType string
	eventRegistries []neoroute.IEventRegistry
	removeFunc      func()
	closed          bool
	removeOnce      sync.Once
}

// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (a *WebSocketAdapter) Send(bufs net.Buffers) error {
	a.sendMutex.Lock()
	defer a.sendMutex.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*20)
	defer cancel()

	return writeBuffers(ctx, a.conn, bufs)
}

// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (a *WebSocketAdapter) IsEventRegistered(name string) bool {
	for _, eventRegistry := range a.eventRegistries {
		if slices.Contains(eventRegistry.GetEvents(), name) {
			return true
		}
	}
	return false
}

// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (a *WebSocketAdapter) GetTransportType() string {
	return a.transporterType
}

// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (a *WebSocketAdapter) SetRemoveFunc(removeFunc func()) {
	if removeFunc == nil {
		return
	}

	a.mutex.Lock()
	a.removeFunc = removeFunc
	closed := a.closed
	a.mutex.Unlock()

	if closed {
		a.removeOnce.Do(removeFunc)
	}
}

// ONLY USE THIS WHEN IMPLEMENTING A TRANSPORTER.
func (a *WebSocketAdapter) Disconnect() {
	a.mutex.Lock()
	a.conn.CloseNow()
	a.mutex.Unlock()
}

func (a *WebSocketAdapter) waitClosed() {
	if a.conn == nil {
		return
	}

	<-a.ctx.Done()

	a.mutex.Lock()
	a.closed = true
	removeFunc := a.removeFunc
	a.mutex.Unlock()

	if removeFunc != nil {
		a.removeOnce.Do(removeFunc)
	}
}
