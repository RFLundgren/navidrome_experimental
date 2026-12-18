package subsonic

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/req"
)

// Cirque Connect (OpenSubsonic extension cirqueConnect, version 1). See CONNECT_CLIENT_INTEGRATION.md.
// Each running client with Connect on keeps an event stream open (connectEvents); while it is open the
// device is online. Devices are kept in memory, per user. A device can ask another device of the same
// user to take over playback (connectCommand, command=transfer).

const (
	connectKeepAliveFrequency = 15 * time.Second
	connectMaxIDLength        = 64
	connectMaxNameLength      = 60
	connectMessageBuffer      = 8
)

var connectDeviceTypes = []string{"phone", "tv", "desktop", "other"}

type connectDevicesPayload struct {
	Devices []responses.ConnectDevice `json:"devices"`
}

type connectHelloPayload struct {
	ID string `json:"id"`
}

type connectCommandFrom struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

type connectCommandPayload struct {
	Command string             `json:"command"`
	From    connectCommandFrom `json:"from"`
}

type connectMessage struct {
	event string
	data  string
}

type connectDevice struct {
	id          string
	name        string
	kind        string
	client      string
	connectedAt time.Time
	msgC        chan connectMessage
	done        chan struct{}
	closeOnce   sync.Once
}

func (d *connectDevice) close() {
	d.closeOnce.Do(func() { close(d.done) })
}

func (d *connectDevice) toResponse() responses.ConnectDevice {
	return responses.ConnectDevice{
		ID:          d.id,
		Name:        d.name,
		Type:        d.kind,
		Client:      d.client,
		ConnectedAt: d.connectedAt,
	}
}

// connectHub holds the online devices of every user.
type connectHub struct {
	mu    sync.Mutex
	users map[string]map[string]*connectDevice
}

func newConnectHub() *connectHub {
	return &connectHub{users: map[string]map[string]*connectDevice{}}
}

// register adds the device, closing any earlier stream with the same id.
func (h *connectHub) register(userID string, d *connectDevice) {
	h.mu.Lock()
	devices := h.users[userID]
	if devices == nil {
		devices = map[string]*connectDevice{}
		h.users[userID] = devices
	}
	previous := devices[d.id]
	devices[d.id] = d
	h.mu.Unlock()
	if previous != nil {
		previous.close()
	}
	h.broadcastDevices(userID)
}

// unregister removes the device, unless a newer stream with the same id has replaced it.
func (h *connectHub) unregister(userID string, d *connectDevice) {
	h.mu.Lock()
	devices := h.users[userID]
	removed := false
	if devices != nil && devices[d.id] == d {
		delete(devices, d.id)
		removed = true
		if len(devices) == 0 {
			delete(h.users, userID)
		}
	}
	h.mu.Unlock()
	d.close()
	if removed {
		h.broadcastDevices(userID)
	}
}

func (h *connectHub) list(userID string) []responses.ConnectDevice {
	h.mu.Lock()
	defer h.mu.Unlock()
	result := make([]responses.ConnectDevice, 0, len(h.users[userID]))
	for _, d := range h.users[userID] {
		result = append(result, d.toResponse())
	}
	slices.SortFunc(result, func(a, b responses.ConnectDevice) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return result
}

func (h *connectHub) device(userID, deviceID string) *connectDevice {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.users[userID][deviceID]
}

// send queues a message for one device; false when the device is not online or its buffer is full.
func (h *connectHub) send(userID, deviceID string, msg connectMessage) bool {
	d := h.device(userID, deviceID)
	if d == nil {
		return false
	}
	select {
	case d.msgC <- msg:
		return true
	default:
		return false
	}
}

func (h *connectHub) broadcastDevices(userID string) {
	payload, err := json.Marshal(connectDevicesPayload{Devices: h.list(userID)})
	if err != nil {
		log.Error("Cirque Connect: could not encode device list", "user", userID, err)
		return
	}
	msg := connectMessage{event: "devices", data: string(payload)}
	h.mu.Lock()
	targets := make([]*connectDevice, 0, len(h.users[userID]))
	for _, d := range h.users[userID] {
		targets = append(targets, d)
	}
	h.mu.Unlock()
	for _, d := range targets {
		select {
		case d.msgC <- msg:
		default: // a slow device catches up with the next list
		}
	}
}

func connectEnabled() bool {
	return conf.Server().Subsonic.CirqueConnect
}

// ConnectEvents opens a device's event stream and keeps it online until the stream closes.
func (api *Router) ConnectEvents(w http.ResponseWriter, r *http.Request) (*responses.Subsonic, error) {
	if !connectEnabled() {
		return nil, newError(responses.ErrorGeneric, "Cirque Connect is turned off on this server")
	}
	p := req.Params(r)
	deviceID, err := p.String("id")
	if err != nil {
		return nil, err
	}
	name, err := p.String("name")
	if err != nil {
		return nil, err
	}
	deviceID = strings.TrimSpace(deviceID)
	name = strings.TrimSpace(name)
	if deviceID == "" || len(deviceID) > connectMaxIDLength {
		return nil, newError(responses.ErrorGeneric, "id must be 1 to %d characters", connectMaxIDLength)
	}
	if name == "" {
		return nil, newError(responses.ErrorGeneric, "name is required")
	}
	if runes := []rune(name); len(runes) > connectMaxNameLength {
		name = string(runes[:connectMaxNameLength])
	}
	kind := strings.ToLower(p.StringOr("type", "other"))
	if !slices.Contains(connectDeviceTypes, kind) {
		kind = "other"
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, newError(responses.ErrorGeneric, "streaming is not supported")
	}

	ctx := r.Context()
	user, _ := request.UserFrom(ctx)
	client, _ := request.ClientFrom(ctx)
	device := &connectDevice{
		id:          deviceID,
		name:        name,
		kind:        kind,
		client:      client,
		connectedAt: time.Now().UTC().Truncate(time.Second),
		msgC:        make(chan connectMessage, connectMessageBuffer),
		done:        make(chan struct{}),
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	hello, err := json.Marshal(connectHelloPayload{ID: deviceID})
	if err != nil {
		log.Error(ctx, "Cirque Connect: could not encode hello", err)
		return nil, nil
	}
	if err := writeConnectEvent(w, flusher, connectMessage{event: "hello", data: string(hello)}); err != nil {
		return nil, nil
	}

	api.connect.register(user.ID, device)
	defer api.connect.unregister(user.ID, device)
	log.Debug(ctx, "Cirque Connect device online", "user", user.UserName, "device", name, "type", kind)

	keepAlive := time.NewTicker(connectKeepAliveFrequency)
	defer keepAlive.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, nil
		case <-device.done:
			return nil, nil
		case msg := <-device.msgC:
			if err := writeConnectEvent(w, flusher, msg); err != nil {
				return nil, nil
			}
		case <-keepAlive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return nil, nil
			}
			flusher.Flush()
		}
	}
}

func writeConnectEvent(w http.ResponseWriter, flusher http.Flusher, msg connectMessage) error {
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", msg.event, msg.data); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}

// GetConnectDevices lists the user's online devices.
func (api *Router) GetConnectDevices(r *http.Request) (*responses.Subsonic, error) {
	if !connectEnabled() {
		return nil, newError(responses.ErrorGeneric, "Cirque Connect is turned off on this server")
	}
	user, _ := request.UserFrom(r.Context())
	response := newResponse()
	response.ConnectDevices = &responses.ConnectDevices{Device: api.connect.list(user.ID)}
	return response, nil
}

// ConnectCommand sends a command (version 1: transfer) to one of the user's online devices.
func (api *Router) ConnectCommand(r *http.Request) (*responses.Subsonic, error) {
	if !connectEnabled() {
		return nil, newError(responses.ErrorGeneric, "Cirque Connect is turned off on this server")
	}
	p := req.Params(r)
	target, err := p.String("target")
	if err != nil {
		return nil, err
	}
	command, err := p.String("command")
	if err != nil {
		return nil, err
	}
	if command != "transfer" {
		return nil, newError(responses.ErrorGeneric, "unknown command %q", command)
	}
	user, _ := request.UserFrom(r.Context())
	from := connectCommandFrom{ID: p.StringOr("from", "")}
	if sender := api.connect.device(user.ID, from.ID); sender != nil {
		from.Name = sender.name
	}
	payload, err := json.Marshal(connectCommandPayload{Command: command, From: from})
	if err != nil {
		return nil, err
	}
	if !api.connect.send(user.ID, target, connectMessage{event: "command", data: string(payload)}) {
		return nil, newError(responses.ErrorDataNotFound, "device %q is not online", target)
	}
	return newResponse(), nil
}
