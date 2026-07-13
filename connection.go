package websocket

import (
	"io"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Connection wraps a gorilla websocket connection to make it safe for concurrent writes.
type Connection struct {
	ws        *websocket.Conn
	writeMu   sync.Mutex
	closeOnce sync.Once
}

// NewConnection creates a new Connection wrapper.
func NewConnection(ws *websocket.Conn) *Connection {
	return &Connection{ws: ws}
}

// WriteMessage writes a message to the connection.
func (c *Connection) WriteMessage(messageType int, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.ws.WriteMessage(messageType, data)
}

// WriteControl writes a control message to the connection.
func (c *Connection) WriteControl(messageType int, data []byte, deadline time.Time) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.ws.WriteControl(messageType, data, deadline)
}

// NextWriter returns a writer for the next message.
func (c *Connection) NextWriter(messageType int) (io.WriteCloser, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.ws.NextWriter(messageType)
}

// Close closes the connection.
func (c *Connection) Close() error {
	var err error
	c.closeOnce.Do(func() {
		if c.writeMu.TryLock() {
			_ = c.ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			c.writeMu.Unlock()
		}
		err = c.ws.Close()
	})
	return err
}