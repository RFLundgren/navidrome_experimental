package subsonic

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
)

// pipeResponseWriter streams what the handler writes to a reader, like a live HTTP connection.
type pipeResponseWriter struct {
	header http.Header
	pw     *io.PipeWriter
}

func (p *pipeResponseWriter) Header() http.Header         { return p.header }
func (p *pipeResponseWriter) Write(b []byte) (int, error) { return p.pw.Write(b) }
func (p *pipeResponseWriter) WriteHeader(int)             {}
func (p *pipeResponseWriter) Flush()                      {}

type sseEvent struct {
	name string
	data string
}

// readEvent returns the next event, skipping keep-alive comments.
func readEvent(r *bufio.Reader) sseEvent {
	GinkgoHelper()
	var ev sseEvent
	for {
		line, err := r.ReadString('\n')
		Expect(err).ToNot(HaveOccurred())
		line = strings.TrimRight(line, "\n")
		switch {
		case strings.HasPrefix(line, "event: "):
			ev.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			ev.data = strings.TrimPrefix(line, "data: ")
		case line == "" && ev.name != "":
			return ev
		}
	}
}

var _ = Describe("Cirque Connect", func() {
	var router *Router
	alice := model.User{ID: "u1", UserName: "alice"}
	bob := model.User{ID: "u2", UserName: "bob"}

	BeforeEach(func() {
		router = &Router{connect: newConnectHub()}
	})

	userRequest := func(ctx context.Context, user model.User, query string) *http.Request {
		r := newGetRequest(query)
		ctx = request.WithUser(ctx, user)
		ctx = request.WithClient(ctx, "Cirque")
		return r.WithContext(ctx)
	}

	// openStream starts connectEvents for a device and returns a reader of its events and a stop function.
	openStream := func(user model.User, query string) (*bufio.Reader, context.CancelFunc) {
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		pr, pw := io.Pipe()
		w := &pipeResponseWriter{header: http.Header{}, pw: pw}
		go func() {
			defer GinkgoRecover()
			_, err := router.ConnectEvents(w, userRequest(ctx, user, query))
			Expect(err).ToNot(HaveOccurred())
			_ = pw.Close()
		}()
		stop := func() {
			cancel()
			_ = pr.Close()
		}
		DeferCleanup(stop)
		return bufio.NewReader(pr), stop
	}

	deviceNames := func(ev sseEvent) []string {
		GinkgoHelper()
		Expect(ev.name).To(Equal("devices"))
		var payload struct {
			Devices []responses.ConnectDevice `json:"devices"`
		}
		Expect(json.Unmarshal([]byte(ev.data), &payload)).To(Succeed())
		names := make([]string, 0, len(payload.Devices))
		for _, d := range payload.Devices {
			names = append(names, d.Name)
		}
		return names
	}

	Describe("connectEvents", func() {
		It("says hello, then lists the user's online devices", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel%208&type=phone")
			Expect(readEvent(phone)).To(Equal(sseEvent{name: "hello", data: `{"id":"p1"}`}))
			Expect(deviceNames(readEvent(phone))).To(Equal([]string{"Pixel 8"}))

			desk, _ := openStream(alice, "id=d1&name=Office&type=desktop")
			Expect(readEvent(desk).name).To(Equal("hello"))
			Expect(deviceNames(readEvent(desk))).To(Equal([]string{"Office", "Pixel 8"}))
			Expect(deviceNames(readEvent(phone))).To(Equal([]string{"Office", "Pixel 8"}))
		})

		It("tells the other devices when one goes offline", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel&type=phone")
			readEvent(phone)
			readEvent(phone)
			desk, stopDesk := openStream(alice, "id=d1&name=Office&type=desktop")
			readEvent(desk)
			Expect(deviceNames(readEvent(phone))).To(HaveLen(2))

			stopDesk()
			Eventually(func() []string { return deviceNames(readEvent(phone)) }).Should(Equal([]string{"Pixel"}))
		})

		It("keeps users apart", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel&type=phone")
			readEvent(phone)
			readEvent(phone)
			other, _ := openStream(bob, "id=x1&name=Bob%20phone&type=phone")
			readEvent(other)
			Expect(deviceNames(readEvent(other))).To(Equal([]string{"Bob phone"}))
			Expect(router.connect.list(alice.ID)).To(HaveLen(1))
		})

		It("replaces an earlier stream with the same id", func() {
			first, _ := openStream(alice, "id=p1&name=Old&type=phone")
			readEvent(first)
			readEvent(first)
			second, _ := openStream(alice, "id=p1&name=New&type=phone")
			readEvent(second)
			Expect(deviceNames(readEvent(second))).To(Equal([]string{"New"}))
			_, err := first.ReadString('\n')
			Expect(err).To(MatchError(io.EOF))
			Expect(router.connect.list(alice.ID)).To(HaveLen(1))
		})

		It("needs an id and a name", func() {
			w := &pipeResponseWriter{header: http.Header{}}
			_, err := router.ConnectEvents(w, userRequest(GinkgoT().Context(), alice, "name=Pixel"))
			Expect(err).To(HaveOccurred())
			_, err = router.ConnectEvents(w, userRequest(GinkgoT().Context(), alice, "id=p1"))
			Expect(err).To(HaveOccurred())
		})

		It("refuses when the server turned Cirque Connect off", func() {
			conf.Update(func(c *conf.Options) { c.Subsonic.CirqueConnect = false })
			w := &pipeResponseWriter{header: http.Header{}}
			_, err := router.ConnectEvents(w, userRequest(GinkgoT().Context(), alice, "id=p1&name=Pixel"))
			Expect(err).To(MatchError(ContainSubstring("turned off")))
		})
	})

	Describe("getConnectDevices", func() {
		It("lists the user's online devices", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel&type=phone")
			readEvent(phone)
			readEvent(phone)

			res, err := router.GetConnectDevices(userRequest(GinkgoT().Context(), alice, ""))
			Expect(err).ToNot(HaveOccurred())
			Expect(res.ConnectDevices.Device).To(HaveLen(1))
			Expect(res.ConnectDevices.Device[0]).To(MatchFields(IgnoreExtras, Fields{
				"ID": Equal("p1"), "Name": Equal("Pixel"), "Type": Equal("phone"), "Client": Equal("Cirque"),
			}))

			res, err = router.GetConnectDevices(userRequest(GinkgoT().Context(), bob, ""))
			Expect(err).ToNot(HaveOccurred())
			Expect(res.ConnectDevices.Device).To(BeEmpty())
		})
	})

	Describe("connectCommand", func() {
		It("delivers a transfer to the target with the sender's name", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel&type=phone")
			readEvent(phone)
			readEvent(phone)
			desk, _ := openStream(alice, "id=d1&name=Office&type=desktop")
			readEvent(desk)
			readEvent(desk)
			readEvent(phone) // devices list now includes Office

			_, err := router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=transfer&from=p1"))
			Expect(err).ToNot(HaveOccurred())

			ev := readEvent(desk)
			Expect(ev.name).To(Equal("command"))
			Expect(ev.data).To(MatchJSON(`{"command":"transfer","from":{"id":"p1","name":"Pixel"}}`))
		})

		It("fails with data not found when the target is offline or another user's", func() {
			other, _ := openStream(bob, "id=x1&name=Bob&type=phone")
			readEvent(other)
			readEvent(other)

			_, err := router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=x1&command=transfer"))
			var subErr subError
			Expect(errors.As(err, &subErr)).To(BeTrue())
			Expect(subErr.code).To(Equal(responses.ErrorDataNotFound))
		})

		It("carries the seek position and the volume, clamped", func() {
			desk, _ := openStream(alice, "id=d1&name=Office&type=desktop")
			readEvent(desk)
			readEvent(desk)

			_, err := router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=seek&position=-5"))
			Expect(err).ToNot(HaveOccurred())
			Expect(readEvent(desk).data).To(MatchJSON(`{"command":"seek","from":{"id":""},"position":0}`))

			_, err = router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=volume&volume=140"))
			Expect(err).ToNot(HaveOccurred())
			Expect(readEvent(desk).data).To(MatchJSON(`{"command":"volume","from":{"id":""},"volume":100}`))

			_, err = router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=pause"))
			Expect(err).ToNot(HaveOccurred())
			Expect(readEvent(desk).data).To(MatchJSON(`{"command":"pause","from":{"id":""}}`))
		})

		It("needs a position for seek and a volume for volume", func() {
			_, err := router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=seek"))
			Expect(err).To(HaveOccurred())
			_, err = router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=volume"))
			Expect(err).To(HaveOccurred())
		})

		It("rejects unknown commands", func() {
			_, err := router.ConnectCommand(userRequest(GinkgoT().Context(), alice, "target=d1&command=explode"))
			Expect(err).To(MatchError(ContainSubstring("unknown command")))
		})
	})

	Describe("connectState", func() {
		It("passes a device's playback on to the user's other devices and lists it", func() {
			phone, _ := openStream(alice, "id=p1&name=Pixel&type=phone")
			readEvent(phone)
			readEvent(phone)
			desk, _ := openStream(alice, "id=d1&name=Office&type=desktop")
			readEvent(desk)
			readEvent(desk)
			readEvent(phone)

			_, err := router.ConnectState(userRequest(GinkgoT().Context(), alice,
				"id=d1&state=playing&songId=s1&title=Song&artist=Band&album=LP&coverArt=al-1&position=1500&duration=200000&volume=70"))
			Expect(err).ToNot(HaveOccurred())

			ev := readEvent(phone)
			Expect(ev.name).To(Equal("state"))
			var payload struct {
				ID    string                 `json:"id"`
				State responses.ConnectState `json:"state"`
			}
			Expect(json.Unmarshal([]byte(ev.data), &payload)).To(Succeed())
			Expect(payload.ID).To(Equal("d1"))
			Expect(payload.State).To(MatchFields(IgnoreExtras, Fields{
				"State": Equal("playing"), "SongID": Equal("s1"), "Title": Equal("Song"), "Artist": Equal("Band"),
				"Album": Equal("LP"), "CoverArt": Equal("al-1"), "Position": Equal(int64(1500)),
				"Duration": Equal(int64(200000)), "Volume": PointTo(Equal(70)),
			}))

			res, err := router.GetConnectDevices(userRequest(GinkgoT().Context(), alice, ""))
			Expect(err).ToNot(HaveOccurred())
			for _, d := range res.ConnectDevices.Device {
				if d.ID == "d1" {
					Expect(d.State).ToNot(BeNil())
					Expect(d.State.Title).To(Equal("Song"))
				} else {
					Expect(d.State).To(BeNil())
				}
			}
		})

		It("leaves the volume out when the device doesn't send one", func() {
			desk, _ := openStream(alice, "id=d1&name=Office&type=desktop")
			readEvent(desk)
			readEvent(desk)
			_, err := router.ConnectState(userRequest(GinkgoT().Context(), alice, "id=d1&state=paused"))
			Expect(err).ToNot(HaveOccurred())
			Expect(router.connect.list(alice.ID)[0].State.Volume).To(BeNil())
		})

		It("fails with data not found when the device is not online", func() {
			_, err := router.ConnectState(userRequest(GinkgoT().Context(), alice, "id=zz&state=playing"))
			var subErr subError
			Expect(errors.As(err, &subErr)).To(BeTrue())
			Expect(subErr.code).To(Equal(responses.ErrorDataNotFound))
		})

		It("rejects an unknown state", func() {
			_, err := router.ConnectState(userRequest(GinkgoT().Context(), alice, "id=d1&state=dancing"))
			Expect(err).To(MatchError(ContainSubstring("state must be")))
		})
	})

	It("sends keep-alives more often than the usual 30 s proxy timeout", func() {
		Expect(connectKeepAliveFrequency).To(BeNumerically("<", 30*time.Second))
	})
})
