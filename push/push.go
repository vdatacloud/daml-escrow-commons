// Package push is the platform's one standard for streaming from a server to
// a client: server-sent events (SSE), read in the browser with fetch so the
// bearer token travels in a header (daml-escrow PLAN.md 112.0.8). The browser
// listener is @vdatacloud/cx-commons sdk/push.ts; both keep to the wire
// format in testdata/push.
//
// Two modes share one event format, ids and heartbeat:
//
//   - a topic subscription (Serve): a client follows a topic such as
//     "operation:op_..." and reconnects with Last-Event-ID without losing an
//     event, because the Source replays what it missed;
//   - a streamed response (NewStream and Send): a request's own reply is the
//     stream, e.g. an AI chat turn streaming its answer.
//
// Authorization stays with the caller: check that the person may read a
// topic before calling Serve. Events carry ids and states, never request
// bodies or personal data.
package push

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Event is one server-sent event.
type Event struct {
	// Seq orders a topic's events; it is the SSE id. 0 sends no id (a
	// streamed response that can't be resumed).
	Seq uint64
	// Type is the SSE event name ("operation", "delta", ...). Empty is the
	// default "message".
	Type string
	// Data is the payload, usually JSON. It may span lines.
	Data []byte
}

// ErrInvalidEvent is an event that can't be written as SSE.
var ErrInvalidEvent = errors.New("push: invalid event")

var typePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{0,63}$`)

// Encode writes e in the SSE wire format: "id:", "event:", one "data:" line
// per line of Data, then a blank line.
func Encode(w io.Writer, e Event) error {
	if e.Type != "" && !typePattern.MatchString(e.Type) {
		return fmt.Errorf("%w: type %q", ErrInvalidEvent, e.Type)
	}
	var b bytes.Buffer
	if e.Seq != 0 {
		b.WriteString("id: ")
		b.WriteString(strconv.FormatUint(e.Seq, 10))
		b.WriteByte('\n')
	}
	if e.Type != "" {
		b.WriteString("event: ")
		b.WriteString(e.Type)
		b.WriteByte('\n')
	}
	data := strings.ReplaceAll(string(e.Data), "\r\n", "\n")
	data = strings.ReplaceAll(data, "\r", "\n")
	for _, line := range strings.Split(data, "\n") {
		b.WriteString("data: ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	if _, err := w.Write(b.Bytes()); err != nil {
		return fmt.Errorf("push: writing an event: %w", err)
	}
	return nil
}

// Heartbeat is an SSE comment line: it keeps proxies from closing an idle
// stream and is ignored by every client.
const Heartbeat = ": ping\n\n"

// Topic names what a subscription follows: "<kind>:<id>", e.g.
// "operation:op_3f..." or "escrow:00ab...". Kind is lower-case letters.
type Topic string

var topicPattern = regexp.MustCompile(`^[a-z][a-z-]{0,31}:[A-Za-z0-9._:-]{1,200}$`)

// ErrInvalidTopic is a topic that isn't "<kind>:<id>".
var ErrInvalidTopic = errors.New("push: invalid topic")

// ParseTopic checks s is a well-formed topic.
func ParseTopic(s string) (Topic, error) {
	if !topicPattern.MatchString(s) {
		return "", ErrInvalidTopic
	}
	return Topic(s), nil
}

// Kind is the part before the first colon.
func (t Topic) Kind() string { k, _, _ := strings.Cut(string(t), ":"); return k }

// ID is the part after the first colon.
func (t Topic) ID() string { _, id, _ := strings.Cut(string(t), ":"); return id }

// ParseLastEventID reads a Last-Event-ID header value: the Seq of the last
// event the client saw, 0 when absent or malformed (replay from the start).
func ParseLastEventID(v string) uint64 {
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
	if err != nil {
		return 0
	}
	return n
}
