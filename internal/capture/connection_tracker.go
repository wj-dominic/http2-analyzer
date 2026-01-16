package capture

import (
	"fmt"
	"sync"
	"time"
)

// ConnectionInfo holds information about a tracked TCP connection.
type ConnectionInfo struct {
	Key           TCPStreamKey
	ClientRandom  [32]byte
	SeenHandshake bool
	CreatedAt     time.Time
	
	// Separate sequence numbers for each direction
	ClientSeqNum uint64 // Client -> Server (outgoing from client)
	ServerSeqNum uint64 // Server -> Client (incoming to client)
}

// ConnectionTracker tracks TCP connections and their associated Client Random values.
// This is used to map network flows to TLS session keys for decryption.
type ConnectionTracker struct {
	connections map[string]*ConnectionInfo
	mu          sync.RWMutex
}

// NewConnectionTracker creates a new connection tracker.
func NewConnectionTracker() *ConnectionTracker {
	return &ConnectionTracker{
		connections: make(map[string]*ConnectionInfo),
	}
}

// RegisterHandshake registers a ClientHello handshake for a connection.
// This associates the Client Random with the TCP stream for future lookups.
func (t *ConnectionTracker) RegisterHandshake(key TCPStreamKey, clientRandom [32]byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	keyStr := key.String()
	
	if conn, exists := t.connections[keyStr]; exists {
		// Update existing connection
		conn.ClientRandom = clientRandom
		conn.SeenHandshake = true
		return nil
	}

	// Create new connection
	t.connections[keyStr] = &ConnectionInfo{
		Key:           key,
		ClientRandom:  clientRandom,
		SeenHandshake: true,
		CreatedAt:     time.Now(),
		ClientSeqNum:  0,
		ServerSeqNum:  0,
	}

	return nil
}

// GetClientRandom retrieves the Client Random for a given TCP stream.
// Returns an error if the handshake hasn't been seen for this connection.
func (t *ConnectionTracker) GetClientRandom(key TCPStreamKey) ([32]byte, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		var zero [32]byte
		return zero, fmt.Errorf("connection not found: %s", keyStr)
	}

	if !conn.SeenHandshake {
		var zero [32]byte
		return zero, fmt.Errorf("handshake not seen for connection: %s", keyStr)
	}

	return conn.ClientRandom, nil
}

// GetConnectionInfo retrieves full connection info for a TCP stream.
func (t *ConnectionTracker) GetConnectionInfo(key TCPStreamKey) (*ConnectionInfo, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		return nil, fmt.Errorf("connection not found: %s", keyStr)
	}

	// Return a copy to avoid race conditions
	connCopy := *conn
	return &connCopy, nil
}

// GetClientSeqNum returns the current client sequence number without incrementing.
func (t *ConnectionTracker) GetClientSeqNum(key TCPStreamKey) uint64 {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		return 0
	}

	return conn.ClientSeqNum
}

// IncrementClientSeqNum increments the client sequence number for a connection.
// This is used to track the TLS record sequence number for Client -> Server traffic.
// Returns the value BEFORE increment (the one that should be used for current record).
func (t *ConnectionTracker) IncrementClientSeqNum(key TCPStreamKey) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		// Auto-create if not exists
		conn = &ConnectionInfo{
			Key:       key,
			CreatedAt: time.Now(),
		}
		t.connections[keyStr] = conn
	}

	seqNum := conn.ClientSeqNum
	conn.ClientSeqNum++
	return seqNum
}

// GetServerSeqNum returns the current server sequence number without incrementing.
func (t *ConnectionTracker) GetServerSeqNum(key TCPStreamKey) uint64 {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		return 0
	}

	return conn.ServerSeqNum
}

// IncrementServerSeqNum increments the server sequence number for a connection.
// This is used to track the TLS record sequence number for Server -> Client traffic.
func (t *ConnectionTracker) IncrementServerSeqNum(key TCPStreamKey) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	if !exists {
		// Auto-create if not exists
		conn = &ConnectionInfo{
			Key:       key,
			CreatedAt: time.Now(),
		}
		t.connections[keyStr] = conn
	}

	seqNum := conn.ServerSeqNum
	conn.ServerSeqNum++
	return seqNum
}

// ConnectionCount returns the number of tracked connections.
func (t *ConnectionTracker) ConnectionCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.connections)
}

// HasHandshake returns true if a handshake has been seen for this connection.
func (t *ConnectionTracker) HasHandshake(key TCPStreamKey) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()

	keyStr := key.String()
	conn, exists := t.connections[keyStr]
	
	return exists && conn.SeenHandshake
}

// Clear removes all tracked connections.
func (t *ConnectionTracker) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.connections = make(map[string]*ConnectionInfo)
}
