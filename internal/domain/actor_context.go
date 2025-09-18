package domain

import "sync"

// ActorContext provides context information to actors.
type ActorContext struct {
	Self     ActorRef
	Parent   ActorRef
	Children map[string]ActorRef
	Sender   ActorRef
	mu       sync.RWMutex
}

// NewActorContext creates a new actor context.
func NewActorContext(self ActorRef, parent ActorRef) *ActorContext {
	return &ActorContext{
		Self:     self,
		Parent:   parent,
		Children: make(map[string]ActorRef),
		Sender:   nil,
	}
}

// AddChild adds a child actor to the context.
func (ac *ActorContext) AddChild(name string, child ActorRef) {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	ac.Children[name] = child
}

// RemoveChild removes a child actor from the context.
func (ac *ActorContext) RemoveChild(name string) {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	delete(ac.Children, name)
}

// GetChild retrieves a child actor by name.
func (ac *ActorContext) GetChild(name string) (ActorRef, bool) {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	child, exists := ac.Children[name]
	return child, exists
}

// SetSender sets the sender of the current message.
func (ac *ActorContext) SetSender(sender ActorRef) {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	ac.Sender = sender
}

// GetSender returns the sender of the current message.
func (ac *ActorContext) GetSender() ActorRef {
	ac.mu.RLock()
	defer ac.mu.RUnlock()
	return ac.Sender
}
