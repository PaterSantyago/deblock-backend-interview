package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// ActorCommand defines the interface for actor commands using Command pattern
type ActorCommand interface {
	// Execute executes the command
	Execute(ctx context.Context) error

	// Undo undoes the command (if supported)
	Undo(ctx context.Context) error

	// CanUndo returns true if the command can be undone
	CanUndo() bool

	// GetDescription returns a description of the command
	GetDescription() string
}

// BaseActorCommand provides a base implementation for actor commands
type BaseActorCommand struct {
	description string
	canUndo     bool
}

// NewBaseActorCommand creates a new base actor command
func NewBaseActorCommand(description string, canUndo bool) *BaseActorCommand {
	return &BaseActorCommand{
		description: description,
		canUndo:     canUndo,
	}
}

// GetDescription returns the command description
func (bac *BaseActorCommand) GetDescription() string {
	return bac.description
}

// CanUndo returns whether the command can be undone
func (bac *BaseActorCommand) CanUndo() bool {
	return bac.canUndo
}

// Undo provides a default implementation that returns an error
func (bac *BaseActorCommand) Undo(ctx context.Context) error {
	return fmt.Errorf("command cannot be undone")
}

// StartActorCommand represents a command to start an actor
type StartActorCommand struct {
	*BaseActorCommand
	actorRef domain.ActorRef
}

// NewStartActorCommand creates a new start actor command
func NewStartActorCommand(actorRef domain.ActorRef) *StartActorCommand {
	return &StartActorCommand{
		BaseActorCommand: NewBaseActorCommand("start actor", false),
		actorRef:         actorRef,
	}
}

// Execute starts the actor
func (sac *StartActorCommand) Execute(ctx context.Context) error {
	// This would need to be implemented based on the actor system
	return fmt.Errorf("start actor command not implemented")
}

// StopActorCommand represents a command to stop an actor
type StopActorCommand struct {
	*BaseActorCommand
	actorRef domain.ActorRef
}

// NewStopActorCommand creates a new stop actor command
func NewStopActorCommand(actorRef domain.ActorRef) *StopActorCommand {
	return &StopActorCommand{
		BaseActorCommand: NewBaseActorCommand("stop actor", false),
		actorRef:         actorRef,
	}
}

// Execute stops the actor
func (sac *StopActorCommand) Execute(ctx context.Context) error {
	return sac.actorRef.Stop(ctx)
}

// SendMessageCommand represents a command to send a message to an actor
type SendMessageCommand struct {
	*BaseActorCommand
	actorRef domain.ActorRef
	message  domain.Message
}

// NewSendMessageCommand creates a new send message command
func NewSendMessageCommand(actorRef domain.ActorRef, message domain.Message) *SendMessageCommand {
	return &SendMessageCommand{
		BaseActorCommand: NewBaseActorCommand("send message", false),
		actorRef:         actorRef,
		message:          message,
	}
}

// Execute sends the message to the actor
func (smc *SendMessageCommand) Execute(ctx context.Context) error {
	return smc.actorRef.Tell(ctx, smc.message)
}

// AskMessageCommand represents a command to ask a message to an actor
type AskMessageCommand struct {
	*BaseActorCommand
	actorRef domain.ActorRef
	message  domain.Message
	response domain.Message
	timeout  time.Duration
}

// NewAskMessageCommand creates a new ask message command
func NewAskMessageCommand(actorRef domain.ActorRef, message domain.Message, timeout time.Duration) *AskMessageCommand {
	return &AskMessageCommand{
		BaseActorCommand: NewBaseActorCommand("ask message", false),
		actorRef:         actorRef,
		message:          message,
		timeout:          timeout,
	}
}

// Execute asks the message to the actor
func (amc *AskMessageCommand) Execute(ctx context.Context) error {
	response, err := amc.actorRef.Ask(ctx, amc.message)
	if err != nil {
		return err
	}
	amc.response = response
	return nil
}

// GetResponse returns the response from the ask command
func (amc *AskMessageCommand) GetResponse() domain.Message {
	return amc.response
}

// CreateActorCommand represents a command to create an actor
type CreateActorCommand struct {
	*BaseActorCommand
	actorSystem domain.ActorSystem
	name        string
	actor       domain.Actor
	actorRef    domain.ActorRef
}

// NewCreateActorCommand creates a new create actor command
func NewCreateActorCommand(actorSystem domain.ActorSystem, name string, actor domain.Actor) *CreateActorCommand {
	return &CreateActorCommand{
		BaseActorCommand: NewBaseActorCommand("create actor", true),
		actorSystem:      actorSystem,
		name:             name,
		actor:            actor,
	}
}

// Execute creates the actor
func (cac *CreateActorCommand) Execute(ctx context.Context) error {
	actorRef, err := cac.actorSystem.Spawn(ctx, cac.name, cac.actor)
	if err != nil {
		return err
	}
	cac.actorRef = actorRef
	return nil
}

// Undo removes the actor (if possible)
func (cac *CreateActorCommand) Undo(ctx context.Context) error {
	if cac.actorRef != nil {
		return cac.actorRef.Stop(ctx)
	}
	return nil
}

// GetActorRef returns the created actor reference
func (cac *CreateActorCommand) GetActorRef() domain.ActorRef {
	return cac.actorRef
}

// BatchCommand represents a command that executes multiple commands
type BatchCommand struct {
	*BaseActorCommand
	commands []ActorCommand
}

// NewBatchCommand creates a new batch command
func NewBatchCommand(commands []ActorCommand) *BatchCommand {
	return &BatchCommand{
		BaseActorCommand: NewBaseActorCommand("batch command", true),
		commands:         commands,
	}
}

// Execute executes all commands in the batch
func (bc *BatchCommand) Execute(ctx context.Context) error {
	for _, command := range bc.commands {
		if err := command.Execute(ctx); err != nil {
			return fmt.Errorf("batch command failed: %w", err)
		}
	}
	return nil
}

// Undo undoes all commands in the batch (in reverse order)
func (bc *BatchCommand) Undo(ctx context.Context) error {
	for i := len(bc.commands) - 1; i >= 0; i-- {
		command := bc.commands[i]
		if command.CanUndo() {
			if err := command.Undo(ctx); err != nil {
				return fmt.Errorf("batch undo failed: %w", err)
			}
		}
	}
	return nil
}

// DelayedCommand represents a command that executes after a delay
type DelayedCommand struct {
	*BaseActorCommand
	command  ActorCommand
	delay    time.Duration
	executed bool
}

// NewDelayedCommand creates a new delayed command
func NewDelayedCommand(command ActorCommand, delay time.Duration) *DelayedCommand {
	return &DelayedCommand{
		BaseActorCommand: NewBaseActorCommand("delayed command", command.CanUndo()),
		command:          command,
		delay:            delay,
	}
}

// Execute executes the command after the delay
func (dc *DelayedCommand) Execute(ctx context.Context) error {
	select {
	case <-time.After(dc.delay):
		err := dc.command.Execute(ctx)
		dc.executed = true
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Undo undoes the command if it was executed
func (dc *DelayedCommand) Undo(ctx context.Context) error {
	if !dc.executed {
		return nil
	}
	return dc.command.Undo(ctx)
}

// CommandInvoker manages command execution using Command pattern
type CommandInvoker struct {
	history []ActorCommand
	mu      sync.RWMutex
}

// NewCommandInvoker creates a new command invoker
func NewCommandInvoker() *CommandInvoker {
	return &CommandInvoker{
		history: make([]ActorCommand, 0),
	}
}

// Execute executes a command and adds it to history
func (ci *CommandInvoker) Execute(ctx context.Context, command ActorCommand) error {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	err := command.Execute(ctx)
	if err != nil {
		return err
	}

	ci.history = append(ci.history, command)
	return nil
}

// UndoLast undoes the last command
func (ci *CommandInvoker) UndoLast(ctx context.Context) error {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	if len(ci.history) == 0 {
		return fmt.Errorf("no commands to undo")
	}

	lastCommand := ci.history[len(ci.history)-1]
	if !lastCommand.CanUndo() {
		return fmt.Errorf("last command cannot be undone")
	}

	err := lastCommand.Undo(ctx)
	if err != nil {
		return err
	}

	ci.history = ci.history[:len(ci.history)-1]
	return nil
}

// UndoAll undoes all commands in reverse order
func (ci *CommandInvoker) UndoAll(ctx context.Context) error {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	for i := len(ci.history) - 1; i >= 0; i-- {
		command := ci.history[i]
		if command.CanUndo() {
			if err := command.Undo(ctx); err != nil {
				return fmt.Errorf("undo failed at command %d: %w", i, err)
			}
		}
	}

	ci.history = ci.history[:0]
	return nil
}

// GetHistory returns the command history
func (ci *CommandInvoker) GetHistory() []ActorCommand {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	// Return a copy to avoid race conditions
	history := make([]ActorCommand, len(ci.history))
	copy(history, ci.history)
	return history
}

// ClearHistory clears the command history
func (ci *CommandInvoker) ClearHistory() {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	ci.history = ci.history[:0]
}

// CommandBuilder provides a fluent interface for building commands
type CommandBuilder struct {
	commands []ActorCommand
}

// NewCommandBuilder creates a new command builder
func NewCommandBuilder() *CommandBuilder {
	return &CommandBuilder{
		commands: make([]ActorCommand, 0),
	}
}

// StartActor adds a start actor command
func (cb *CommandBuilder) StartActor(actorRef domain.ActorRef) *CommandBuilder {
	cb.commands = append(cb.commands, NewStartActorCommand(actorRef))
	return cb
}

// StopActor adds a stop actor command
func (cb *CommandBuilder) StopActor(actorRef domain.ActorRef) *CommandBuilder {
	cb.commands = append(cb.commands, NewStopActorCommand(actorRef))
	return cb
}

// SendMessage adds a send message command
func (cb *CommandBuilder) SendMessage(actorRef domain.ActorRef, message domain.Message) *CommandBuilder {
	cb.commands = append(cb.commands, NewSendMessageCommand(actorRef, message))
	return cb
}

// AskMessage adds an ask message command
func (cb *CommandBuilder) AskMessage(actorRef domain.ActorRef, message domain.Message, timeout time.Duration) *CommandBuilder {
	cb.commands = append(cb.commands, NewAskMessageCommand(actorRef, message, timeout))
	return cb
}

// CreateActor adds a create actor command
func (cb *CommandBuilder) CreateActor(actorSystem domain.ActorSystem, name string, actor domain.Actor) *CommandBuilder {
	cb.commands = append(cb.commands, NewCreateActorCommand(actorSystem, name, actor))
	return cb
}

// BuildBatch builds a batch command
func (cb *CommandBuilder) BuildBatch() *BatchCommand {
	return NewBatchCommand(cb.commands)
}

// BuildSingle builds a single command (if only one command was added)
func (cb *CommandBuilder) BuildSingle() ActorCommand {
	if len(cb.commands) == 1 {
		return cb.commands[0]
	}
	return NewBatchCommand(cb.commands)
}
