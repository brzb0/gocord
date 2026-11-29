package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

// Handler is a typed event handler.
type Handler[T any] func(ctx context.Context, e *T) error

// group shares one JSON decode across all handlers of the same event
// whose payload type is identical.
type group struct {
	typ    reflect.Type
	fresh  func() any
	decode func(json.RawMessage) (any, error)
	fns    []func(context.Context, any) error
}

// Dispatcher routes dispatch events to typed handlers.
//
// dispatch runs synchronously on the gateway read loop: handlers must not
// block (no network I/O without tight timeouts). A slow handler delays the
// next ReadMessage, heartbeat processing and ACK tracking.
//
// Coverage is partial: only types with a RegisterEvent entry can be used
// with On[T]; unregistered types panic. Add registrations as needed.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string][]*group
	errMu    sync.RWMutex
	onError  func(event string, err error)
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{handlers: map[string][]*group{}}
}

func (d *Dispatcher) OnError(fn func(event string, err error)) {
	d.errMu.Lock()
	defer d.errMu.Unlock()
	d.onError = fn
}

func (d *Dispatcher) report(event string, err error) {
	d.errMu.RLock()
	fn := d.onError
	d.errMu.RUnlock()
	if fn != nil {
		fn(event, err)
	}
}

// OnFunc registers a handler for the gateway event name (e.g. MESSAGE_CREATE).
// Use the generic helper in the root package for type safety.
func OnFunc[T any](d *Dispatcher, event string, fn Handler[T]) {
	elem := reflect.TypeOf((*T)(nil)).Elem()
	if elem.Kind() == reflect.Ptr {
		elem = elem.Elem()
	}
	call := func(ctx context.Context, v any) error {
		if e, ok := v.(*T); ok {
			return fn(ctx, e)
		}
		// T is itself a pointer type (e.g. On[*MessageCreate]): v holds
		// *Elem while Handler[T] takes **Elem. Wrap one level and
		// invoke via reflect (rare path; value-T stays allocation-free).
		want := reflect.TypeOf((*T)(nil)) // *T
		fv := reflect.ValueOf(v)
		if !fv.IsValid() || !fv.Type().AssignableTo(want.Elem()) {
			return fmt.Errorf("gateway: handler type mismatch for %s", event)
		}
		pv := reflect.New(fv.Type()) // **Elem == *T
		pv.Elem().Set(fv)
		out := reflect.ValueOf(fn).Call([]reflect.Value{reflect.ValueOf(ctx), pv})
		if len(out) == 1 && !out[0].IsNil() {
			if err, ok := out[0].Interface().(error); ok {
				return err
			}
		}
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, g := range d.handlers[event] {
		if g.typ == elem {
			g.fns = append(g.fns, call)
			return
		}
	}
	// Zero-reflect fast path for value types; pointer-T registrations
	// allocate the element type via reflect (rare).
	var fresh func() any
	if reflect.TypeOf((*T)(nil)).Elem().Kind() == reflect.Ptr {
		fresh = func() any { return reflect.New(elem).Interface() }
	} else {
		fresh = func() any { return new(T) }
	}
	d.handlers[event] = append(d.handlers[event], &group{
		typ:   elem,
		fresh: fresh,
		decode: func(raw json.RawMessage) (any, error) {
			v := fresh()
			if err := json.Unmarshal(raw, v); err != nil {
				return nil, err
			}
			return v, nil
		},
		fns: []func(context.Context, any) error{call},
	})
}

func (d *Dispatcher) dispatch(ctx context.Context, event string, raw json.RawMessage) {
	d.mu.RLock()
	groups := append([]*group(nil), d.handlers[event]...)
	d.mu.RUnlock()
	for _, g := range groups {
		v, err := g.decode(raw)
		if err != nil {
			d.report(event, err)
			continue
		}
		for _, fn := range g.fns {
			func() {
				defer func() {
					if r := recover(); r != nil {
						d.report(event, fmt.Errorf("handler panic: %v", r))
					}
				}()
				if err := fn(ctx, v); err != nil {
					d.report(event, err)
				}
			}()
		}
	}
}

// eventNames maps a Go type to its gateway event name.
// The root package registers these automatically via On[T].
var eventNames = map[reflect.Type]string{}

func RegisterEvent[T any](name string) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	eventNames[t] = name
}

func init() {
	RegisterEvent[MessageCreate]("MESSAGE_CREATE")
	RegisterEvent[MessageUpdate]("MESSAGE_UPDATE")
	RegisterEvent[MessageDelete]("MESSAGE_DELETE")
	RegisterEvent[MessageDeleteBulk]("MESSAGE_DELETE_BULK")
	RegisterEvent[GuildCreate]("GUILD_CREATE")
	RegisterEvent[GuildUpdate]("GUILD_UPDATE")
	RegisterEvent[GuildDelete]("GUILD_DELETE")
	RegisterEvent[GuildMemberAdd]("GUILD_MEMBER_ADD")
	RegisterEvent[GuildMemberRemove]("GUILD_MEMBER_REMOVE")
	RegisterEvent[GuildMemberUpdate]("GUILD_MEMBER_UPDATE")
	RegisterEvent[GuildRoleCreate]("GUILD_ROLE_CREATE")
	RegisterEvent[GuildRoleUpdate]("GUILD_ROLE_UPDATE")
	RegisterEvent[GuildRoleDelete]("GUILD_ROLE_DELETE")
	RegisterEvent[ChannelCreate]("CHANNEL_CREATE")
	RegisterEvent[ChannelUpdate]("CHANNEL_UPDATE")
	RegisterEvent[ChannelDelete]("CHANNEL_DELETE")
	RegisterEvent[ThreadCreate]("THREAD_CREATE")
	RegisterEvent[InteractionCreate]("INTERACTION_CREATE")
	RegisterEvent[VoiceStateUpdate]("VOICE_STATE_UPDATE")
	RegisterEvent[PresenceUpdate]("PRESENCE_UPDATE")
	RegisterEvent[Ready]("READY")
	RegisterEvent[GuildBanAdd]("GUILD_BAN_ADD")
	RegisterEvent[GuildBanRemove]("GUILD_BAN_REMOVE")
	RegisterEvent[MessageReactionAdd]("MESSAGE_REACTION_ADD")
	RegisterEvent[TypingStart]("TYPING_START")
	RegisterEvent[AutoModRuleCreate]("AUTO_MODERATION_RULE_CREATE")
	RegisterEvent[ScheduledEventCreate]("GUILD_SCHEDULED_EVENT_CREATE")
}

// On registers a typed handler, resolving the event name from T.
func On[T any](d *Dispatcher, fn Handler[T]) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	name, ok := eventNames[t]
	if !ok {
		panic("gateway: no event name registered for type " + t.String())
	}
	OnFunc(d, name, fn)
}
