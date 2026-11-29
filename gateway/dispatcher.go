package gateway

import (
	"context"
	"encoding/json"
	"reflect"
	"sync"
)

// Handler is a typed event handler.
type Handler[T any] func(ctx context.Context, e *T) error

// Dispatcher routes dispatch events to typed handlers.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string][]reflect.Value
	onError  func(event string, err error)
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{handlers: map[string][]reflect.Value{}}
}

func (d *Dispatcher) OnError(fn func(event string, err error)) { d.onError = fn }

// On registers a handler for the gateway event name (e.g. MESSAGE_CREATE).
// Use the generic helper in the root package for type safety.
func (d *Dispatcher) on(event string, fn reflect.Value) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[event] = append(d.handlers[event], fn)
}

// OnFunc registers a handler with a custom decode function.
func OnFunc[T any](d *Dispatcher, event string, fn Handler[T]) {
	d.on(event, reflect.ValueOf(func(ctx context.Context, raw json.RawMessage) {
		var e T
		if err := json.Unmarshal(raw, &e); err != nil {
			if d.onError != nil {
				d.onError(event, err)
			}
			return
		}
		if err := fn(ctx, &e); err != nil {
			if d.onError != nil {
				d.onError(event, err)
			}
		}
	}))
}

func (d *Dispatcher) dispatch(ctx context.Context, event string, raw json.RawMessage) {
	d.mu.RLock()
	handlers := append([]reflect.Value(nil), d.handlers[event]...)
	d.mu.RUnlock()
	for _, h := range handlers {
		h.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(raw)})
	}
}

// EventFor maps a Go type to its gateway event name.
// The root package registers these automatically via On[T].
var eventNames = map[reflect.Type]string{}

func RegisterEvent[T any](name string) {
	var zero T
	eventNames[reflect.TypeOf(zero)] = name
}

func init() {
	RegisterEvent[MessageCreate]("MESSAGE_CREATE")
	RegisterEvent[MessageUpdate]("MESSAGE_UPDATE")
	RegisterEvent[MessageDelete]("MESSAGE_DELETE")
	RegisterEvent[MessageDeleteBulk]("MESSAGE_DELETE_BULK")
	RegisterEvent[GuildCreate]("GUILD_CREATE")
	RegisterEvent[GuildUpdate]("GUILD_UPDATE")
	RegisterEvent[GuildDelete]("GUILD_DELETE")
	RegisterEvent[ChannelCreate]("CHANNEL_CREATE")
	RegisterEvent[ChannelUpdate]("CHANNEL_UPDATE")
	RegisterEvent[ChannelDelete]("CHANNEL_DELETE")
	RegisterEvent[ThreadCreate]("THREAD_CREATE")
	RegisterEvent[InteractionCreate]("INTERACTION_CREATE")
	RegisterEvent[VoiceStateUpdate]("VOICE_STATE_UPDATE")
	RegisterEvent[PresenceUpdate]("PRESENCE_UPDATE")
	RegisterEvent[GuildMemberAdd]("GUILD_MEMBER_ADD")
	RegisterEvent[GuildMemberRemove]("GUILD_MEMBER_REMOVE")
	RegisterEvent[Ready]("READY")
	RegisterEvent[GuildBanAdd]("GUILD_BAN_ADD")
	RegisterEvent[GuildBanRemove]("GUILD_BAN_REMOVE")
	RegisterEvent[MessageReactionAdd]("MESSAGE_REACTION_ADD")
	RegisterEvent[TypingStart]("TYPING_START")
}

// On registers a typed handler, resolving the event name from T.
func On[T any](d *Dispatcher, fn Handler[T]) {
	var zero T
	t := reflect.TypeOf(zero)
	// Support both T and *T registrations pointing at the same event.
	name, ok := eventNames[t]
	if !ok {
		if t.Kind() == reflect.Ptr {
			name, ok = eventNames[t.Elem()]
		}
	}
	if !ok {
		// Fallback: pointer-element struct name uppercased is not reliable;
		// require explicit registration for custom events.
		panic("gateway: no event name registered for type " + t.String())
	}
	OnFunc(d, name, fn)
}
