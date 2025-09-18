package domain

import (
	"testing"
	"time"
)

func TestActorState_String(t *testing.T) {
	tests := []struct {
		state    ActorState
		expected string
	}{
		{ActorStateCreated, "Created"},
		{ActorStateStarting, "Starting"},
		{ActorStateRunning, "Running"},
		{ActorStateSuspending, "Suspending"},
		{ActorStateSuspended, "Suspended"},
		{ActorStateRestarting, "Restarting"},
		{ActorStateStopping, "Stopping"},
		{ActorStateStopped, "Stopped"},
		{ActorStateFailed, "Failed"},
		{ActorState(999), "Unknown"},
	}

	for _, test := range tests {
		result := test.state.String()
		if result != test.expected {
			t.Errorf("Expected %s, got %s", test.expected, result)
		}
	}
}

func TestActorInfo_IsRunning(t *testing.T) {
	tests := []struct {
		state    ActorState
		expected bool
	}{
		{ActorStateRunning, true},
		{ActorStateCreated, false},
		{ActorStateStarting, false},
		{ActorStateStopped, false},
		{ActorStateFailed, false},
	}

	for _, test := range tests {
		info := &ActorInfo{State: test.state}
		result := info.IsRunning()
		if result != test.expected {
			t.Errorf("Expected %v, got %v for state %s", test.expected, result, test.state.String())
		}
	}
}

func TestActorInfo_IsStopped(t *testing.T) {
	tests := []struct {
		state    ActorState
		expected bool
	}{
		{ActorStateStopped, true},
		{ActorStateFailed, true},
		{ActorStateRunning, false},
		{ActorStateCreated, false},
		{ActorStateStarting, false},
	}

	for _, test := range tests {
		info := &ActorInfo{State: test.state}
		result := info.IsStopped()
		if result != test.expected {
			t.Errorf("Expected %v, got %v for state %s", test.expected, result, test.state.String())
		}
	}
}

func TestActorInfo_IsHealthy(t *testing.T) {
	tests := []struct {
		state    ActorState
		error    error
		expected bool
	}{
		{ActorStateRunning, nil, true},
		{ActorStateRunning, &ActorError{Code: "TEST", Message: "test error"}, false},
		{ActorStateStopped, nil, false},
		{ActorStateFailed, nil, false},
		{ActorStateCreated, nil, false},
	}

	for _, test := range tests {
		info := &ActorInfo{
			State: test.state,
			Error: test.error,
		}
		result := info.IsHealthy()
		if result != test.expected {
			t.Errorf("Expected %v, got %v for state %s with error %v", test.expected, result, test.state.String(), test.error)
		}
	}
}

func TestSystemMessages(t *testing.T) {
	// Test StartMessage
	startMsg := &StartMessage{}
	if startMsg == nil {
		t.Fatal("StartMessage should not be nil")
	}

	// Test StopMessage
	stopMsg := &StopMessage{}
	if stopMsg == nil {
		t.Fatal("StopMessage should not be nil")
	}

	// Test PoisonPillMessage
	poisonMsg := &PoisonPillMessage{}
	if poisonMsg == nil {
		t.Fatal("PoisonPillMessage should not be nil")
	}

	// Test WatchMessage
	watcher := &mockActorRef{path: "/watcher"}
	watchMsg := &WatchMessage{Watcher: watcher}
	if watchMsg.Watcher != watcher {
		t.Fatal("WatchMessage should contain the watcher")
	}

	// Test UnwatchMessage
	unwatchMsg := &UnwatchMessage{Watcher: watcher}
	if unwatchMsg.Watcher != watcher {
		t.Fatal("UnwatchMessage should contain the watcher")
	}

	// Test TerminatedMessage
	actor := &mockActorRef{path: "/actor"}
	terminatedMsg := &TerminatedMessage{Actor: actor}
	if terminatedMsg.Actor != actor {
		t.Fatal("TerminatedMessage should contain the actor")
	}

	// Test AskMessage
	replyChan := make(chan Message, 1)
	askMsg := &AskMessage{
		Message:   "test",
		ReplyChan: replyChan,
		Timeout:   30 * time.Second,
	}
	if askMsg.Message != "test" {
		t.Fatal("AskMessage should contain the message")
	}
	if askMsg.ReplyChan != replyChan {
		t.Fatal("AskMessage should contain the reply channel")
	}
	if askMsg.Timeout != 30*time.Second {
		t.Fatal("AskMessage should contain the timeout")
	}

	// Test ResponseMessage
	responseMsg := &ResponseMessage{
		Message: "response",
		Error:   nil,
	}
	if responseMsg.Message != "response" {
		t.Fatal("ResponseMessage should contain the message")
	}
	if responseMsg.Error != nil {
		t.Fatal("ResponseMessage should not have an error")
	}

	// Test ActorFailureMessage
	failureMsg := &ActorFailureMessage{
		ActorPath: "/test/actor",
		Error:     &ActorError{Code: "TEST", Message: "test error"},
	}
	if failureMsg.ActorPath != "/test/actor" {
		t.Fatal("ActorFailureMessage should contain the actor path")
	}
	if failureMsg.Error == nil {
		t.Fatal("ActorFailureMessage should contain the error")
	}

	// Test HeartbeatMessage
	now := time.Now()
	heartbeatMsg := &HeartbeatMessage{Timestamp: now}
	if !heartbeatMsg.Timestamp.Equal(now) {
		t.Fatal("HeartbeatMessage should contain the timestamp")
	}

	// Test HeartbeatResponseMessage
	response := &HeartbeatResponseMessage{
		Timestamp: now,
		Status:    "healthy",
	}
	if !response.Timestamp.Equal(now) {
		t.Fatal("HeartbeatResponseMessage should contain the timestamp")
	}
	if response.Status != "healthy" {
		t.Fatal("HeartbeatResponseMessage should contain the status")
	}
}

func TestActorError(t *testing.T) {
	// Test error with cause
	cause := &ActorError{Code: "CAUSE", Message: "cause error"}
	err := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   cause,
	}

	if err.Error() == "" {
		t.Fatal("ActorError should have an error message")
	}

	if err.Unwrap() != cause {
		t.Fatal("ActorError should unwrap to the cause")
	}

	// Test error without cause
	errNoCause := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   nil,
	}

	if errNoCause.Error() == "" {
		t.Fatal("ActorError should have an error message")
	}

	if errNoCause.Unwrap() != nil {
		t.Fatal("ActorError without cause should unwrap to nil")
	}
}
