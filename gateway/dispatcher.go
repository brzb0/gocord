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
// next ReadMessage, heartbeat processing and ACK tracking. Call SetAsync
// to opt into background delivery instead.
//
// Coverage is partial: only types with a RegisterEvent entry can be used
// with On[T]; unregistered types panic. Add registrations as needed.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string][]*group
	errMu    sync.RWMutex
	onError  func(event string, err error)

	asyncMu sync.RWMutex
	astate  *asyncState
}

// asyncState is immutable once published: workers only ever read the
// snapshot they were spawned with, so reconfiguring never races.
type asyncState struct {
	queue chan dispatchReq
	quit  chan struct{}
}

type dispatchReq struct {
	ctx   context.Context
	event string
	raw   json.RawMessage
}

// SetAsync moves handler delivery to worker goroutines.
// Ordering guarantees are lost and a slow consumer drops events (reported
// via OnError as queue full). Call with n<=0 to return to synchronous
// delivery. Prefer sync handlers unless the read loop is the bottleneck.
func (d *Dispatcher) SetAsync(workers, queue int) {
	d.asyncMu.Lock()
	defer d.asyncMu.Unlock()
	if d.astate != nil {
		close(d.astate.quit)
		d.astate = nil
	}
	if workers <= 0 || queue <= 0 {
		return
	}
	st := &asyncState{queue: make(chan dispatchReq, queue), quit: make(chan struct{})}
	d.astate = st
	for i := 0; i < workers; i++ {
		go d.worker(st)
	}
}

func (d *Dispatcher) worker(st *asyncState) {
	for {
		select {
		case <-st.quit:
			return
		case r := <-st.queue:
			d.dispatchSync(r.ctx, r.event, r.raw)
		}
	}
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
	d.asyncMu.RLock()
	st := d.astate
	d.asyncMu.RUnlock()
	if st != nil {
		select {
		case st.queue <- dispatchReq{context.WithoutCancel(ctx), event, raw}:
		default:
			d.report(event, fmt.Errorf("gateway: dispatch queue full, event dropped"))
		}
		return
	}
	d.dispatchSync(ctx, event, raw)
}

func (d *Dispatcher) dispatchSync(ctx context.Context, event string, raw json.RawMessage) {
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
	RegisterEvent[VoiceServerUpdate]("VOICE_SERVER_UPDATE")
	RegisterEvent[PresenceUpdate]("PRESENCE_UPDATE")
	RegisterEvent[Ready]("READY")
	RegisterEvent[GuildBanAdd]("GUILD_BAN_ADD")
	RegisterEvent[GuildBanRemove]("GUILD_BAN_REMOVE")
	RegisterEvent[MessageReactionAdd]("MESSAGE_REACTION_ADD")
	RegisterEvent[TypingStart]("TYPING_START")
	RegisterEvent[AutoModRuleCreate]("AUTO_MODERATION_RULE_CREATE")
	RegisterEvent[AutoModRuleUpdate]("AUTO_MODERATION_RULE_UPDATE")
	RegisterEvent[AutoModRuleDelete]("AUTO_MODERATION_RULE_DELETE")
	RegisterEvent[AutoModActionExecution]("AUTO_MODERATION_ACTION_EXECUTION")
	RegisterEvent[ScheduledEventCreate]("GUILD_SCHEDULED_EVENT_CREATE")
	RegisterEvent[ScheduledEventUpdate]("GUILD_SCHEDULED_EVENT_UPDATE")
	RegisterEvent[ScheduledEventDelete]("GUILD_SCHEDULED_EVENT_DELETE")
	RegisterEvent[ScheduledEventUserAdd]("GUILD_SCHEDULED_EVENT_USER_ADD")
	RegisterEvent[ScheduledEventUserRemove]("GUILD_SCHEDULED_EVENT_USER_REMOVE")
	RegisterEvent[ThreadUpdate]("THREAD_UPDATE")
	RegisterEvent[ThreadDelete]("THREAD_DELETE")
	RegisterEvent[ThreadListSync]("THREAD_LIST_SYNC")
	RegisterEvent[ThreadMemberUpdate]("THREAD_MEMBER_UPDATE")
	RegisterEvent[ThreadMembersUpdate]("THREAD_MEMBERS_UPDATE")
	RegisterEvent[ChannelPinsUpdate]("CHANNEL_PINS_UPDATE")
	RegisterEvent[GuildAuditLogEntryCreate]("GUILD_AUDIT_LOG_ENTRY_CREATE")
	RegisterEvent[GuildEmojisUpdate]("GUILD_EMOJIS_UPDATE")
	RegisterEvent[GuildStickersUpdate]("GUILD_STICKERS_UPDATE")
	RegisterEvent[GuildIntegrationsUpdate]("GUILD_INTEGRATIONS_UPDATE")
	RegisterEvent[GuildMembersChunk]("GUILD_MEMBERS_CHUNK")
	RegisterEvent[IntegrationCreate]("INTEGRATION_CREATE")
	RegisterEvent[IntegrationUpdate]("INTEGRATION_UPDATE")
	RegisterEvent[IntegrationDelete]("INTEGRATION_DELETE")
	RegisterEvent[InviteCreate]("INVITE_CREATE")
	RegisterEvent[InviteDelete]("INVITE_DELETE")
	RegisterEvent[UserUpdate]("USER_UPDATE")
	RegisterEvent[WebhooksUpdate]("WEBHOOKS_UPDATE")
	RegisterEvent[StageInstanceCreate]("STAGE_INSTANCE_CREATE")
	RegisterEvent[StageInstanceUpdate]("STAGE_INSTANCE_UPDATE")
	RegisterEvent[StageInstanceDelete]("STAGE_INSTANCE_DELETE")
	RegisterEvent[MessagePollVoteAdd]("MESSAGE_POLL_VOTE_ADD")
	RegisterEvent[MessagePollVoteRemove]("MESSAGE_POLL_VOTE_REMOVE")
	RegisterEvent[EntitlementCreate]("ENTITLEMENT_CREATE")
	RegisterEvent[EntitlementUpdate]("ENTITLEMENT_UPDATE")
	RegisterEvent[EntitlementDelete]("ENTITLEMENT_DELETE")
	RegisterEvent[MessageReactionRemove]("MESSAGE_REACTION_REMOVE")
	RegisterEvent[MessageReactionRemoveAll]("MESSAGE_REACTION_REMOVE_ALL")
	RegisterEvent[MessageReactionRemoveEmoji]("MESSAGE_REACTION_REMOVE_EMOJI")
	RegisterEvent[ApplicationCommandPermissionsUpdate]("APPLICATION_COMMAND_PERMISSIONS_UPDATE")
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
