package capture

import (
	"sync"
	"testing"
)

func TestNewConnectionTracker(t *testing.T) {
	tracker := NewConnectionTracker()
	if tracker == nil {
		t.Fatal("NewConnectionTracker returned nil")
	}
	
	if tracker.ConnectionCount() != 0 {
		t.Errorf("Expected 0 connections, got %d", tracker.ConnectionCount())
	}
}

func TestRegisterHandshake(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "192.168.1.1",
		SrcPort: 12345,
		DstIP:   "10.0.0.1",
		DstPort: 443,
	}
	
	clientRandom := [32]byte{}
	for i := 0; i < 32; i++ {
		clientRandom[i] = byte(i)
	}
	
	err := tracker.RegisterHandshake(key, clientRandom)
	if err != nil {
		t.Fatalf("RegisterHandshake failed: %v", err)
	}
	
	if tracker.ConnectionCount() != 1 {
		t.Errorf("Expected 1 connection, got %d", tracker.ConnectionCount())
	}
	
	if !tracker.HasHandshake(key) {
		t.Error("HasHandshake should return true after registration")
	}
}

func TestGetClientRandom(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "1.1.1.1",
		SrcPort: 1111,
		DstIP:   "2.2.2.2",
		DstPort: 443,
	}
	
	expectedRandom := [32]byte{}
	for i := 0; i < 32; i++ {
		expectedRandom[i] = byte(0xAA + i)
	}
	
	// Register handshake
	tracker.RegisterHandshake(key, expectedRandom)
	
	// Retrieve Client Random
	random, err := tracker.GetClientRandom(key)
	if err != nil {
		t.Fatalf("GetClientRandom failed: %v", err)
	}
	
	if random != expectedRandom {
		t.Error("Client Random mismatch")
	}
}

func TestGetClientRandom_NotFound(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "3.3.3.3",
		SrcPort: 3333,
		DstIP:   "4.4.4.4",
		DstPort: 443,
	}
	
	_, err := tracker.GetClientRandom(key)
	if err == nil {
		t.Error("Expected error for non-existent connection, got nil")
	}
}

func TestIncrementSeqNum(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "10.0.0.1",
		SrcPort: 5000,
		DstIP:   "10.0.0.2",
		DstPort: 443,
	}
	
	// Test client sequence number
	seq1 := tracker.IncrementClientSeqNum(key)
	if seq1 != 0 {
		t.Errorf("Expected first client seqnum 0, got %d", seq1)
	}
	
	seq2 := tracker.IncrementClientSeqNum(key)
	if seq2 != 1 {
		t.Errorf("Expected second client seqnum 1, got %d", seq2)
	}
	
	seq3 := tracker.IncrementClientSeqNum(key)
	if seq3 != 2 {
		t.Errorf("Expected third client seqnum 2, got %d", seq3)
	}
	
	// Test server sequence number (independent counter)
	seqS1 := tracker.IncrementServerSeqNum(key)
	if seqS1 != 0 {
		t.Errorf("Expected first server seqnum 0, got %d", seqS1)
	}
	
	seqS2 := tracker.IncrementServerSeqNum(key)
	if seqS2 != 1 {
		t.Errorf("Expected second server seqnum 1, got %d", seqS2)
	}
}

func TestGetConnectionInfo(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "1.2.3.4",
		SrcPort: 1234,
		DstIP:   "5.6.7.8",
		DstPort: 443,
	}
	
	clientRandom := [32]byte{0x01, 0x02, 0x03}
	tracker.RegisterHandshake(key, clientRandom)
	
	// Increment some sequence numbers
	tracker.IncrementClientSeqNum(key)
	tracker.IncrementClientSeqNum(key)
	tracker.IncrementServerSeqNum(key)
	
	info, err := tracker.GetConnectionInfo(key)
	if err != nil {
		t.Fatalf("GetConnectionInfo failed: %v", err)
	}
	
	if info.Key != key {
		t.Error("Key mismatch in ConnectionInfo")
	}
	
	if info.ClientRandom != clientRandom {
		t.Error("ClientRandom mismatch in ConnectionInfo")
	}
	
	if !info.SeenHandshake {
		t.Error("SeenHandshake should be true")
	}
	
	if info.ClientSeqNum != 2 {
		t.Errorf("Expected ClientSeqNum 2, got %d", info.ClientSeqNum)
	}
	
	if info.ServerSeqNum != 1 {
		t.Errorf("Expected ServerSeqNum 1, got %d", info.ServerSeqNum)
	}
}

func TestConcurrentAccess(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "192.168.1.100",
		SrcPort: 54321,
		DstIP:   "8.8.8.8",
		DstPort: 443,
	}
	
	clientRandom := [32]byte{0xFF}
	tracker.RegisterHandshake(key, clientRandom)
	
	// Concurrent increments
	var wg sync.WaitGroup
	increments := 100
	
	for i := 0; i < increments; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tracker.IncrementClientSeqNum(key)
		}()
	}
	
	wg.Wait()
	
	info, _ := tracker.GetConnectionInfo(key)
	if info.ClientSeqNum != uint64(increments) {
		t.Errorf("Expected ClientSeqNum %d after concurrent increments, got %d", 
			increments, info.ClientSeqNum)
	}
	
	t.Logf("✅ Concurrent access test passed: %d increments", increments)
}

func TestClear(t *testing.T) {
	tracker := NewConnectionTracker()
	
	// Add some connections
	for i := 0; i < 5; i++ {
		key := TCPStreamKey{
			SrcIP:   "1.1.1.1",
			SrcPort: uint16(1000 + i),
			DstIP:   "2.2.2.2",
			DstPort: 443,
		}
		tracker.RegisterHandshake(key, [32]byte{})
	}
	
	if tracker.ConnectionCount() != 5 {
		t.Fatalf("Expected 5 connections before clear, got %d", tracker.ConnectionCount())
	}
	
	tracker.Clear()
	
	if tracker.ConnectionCount() != 0 {
		t.Errorf("Expected 0 connections after clear, got %d", tracker.ConnectionCount())
	}
}

func TestRegisterHandshake_UpdateExisting(t *testing.T) {
	tracker := NewConnectionTracker()
	
	key := TCPStreamKey{
		SrcIP:   "10.10.10.10",
		SrcPort: 9999,
		DstIP:   "20.20.20.20",
		DstPort: 443,
	}
	
	random1 := [32]byte{0x01}
	random2 := [32]byte{0x02}
	
	// Register first time
	tracker.RegisterHandshake(key, random1)
	retrieved1, _ := tracker.GetClientRandom(key)
	
	if retrieved1 != random1 {
		t.Error("First random mismatch")
	}
	
	// Register again with different random (e.g., session resumption)
	tracker.RegisterHandshake(key, random2)
	retrieved2, _ := tracker.GetClientRandom(key)
	
	if retrieved2 != random2 {
		t.Error("Updated random mismatch")
	}
	
	// Should still be only 1 connection
	if tracker.ConnectionCount() != 1 {
		t.Errorf("Expected 1 connection after update, got %d", tracker.ConnectionCount())
	}
}
