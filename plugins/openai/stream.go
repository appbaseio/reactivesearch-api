package openai

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/buger/jsonparser"
)

// streamPollInterval is how often a streaming request looks for new text.
const streamPollInterval = 50 * time.Millisecond

var streamDone = []byte("data: [DONE]\n\n")

// partialAnswer holds the pieces of an answer while it is being received, so
// that any number of requests can follow it.
type partialAnswer struct {
	mu     sync.Mutex
	pieces []string
}

// Append adds a piece of text to the answer.
func (p *partialAnswer) Append(text string) {
	if text == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pieces = append(p.pieces, text)
}

// Reset clears the answer before a new one is received.
func (p *partialAnswer) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pieces = nil
}

// From returns the pieces received after the first `position` ones.
func (p *partialAnswer) From(position int) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if position >= len(p.pieces) {
		return nil
	}
	return p.pieces[position:len(p.pieces):len(p.pieces)]
}

// readEventStream reads server-sent events until `[DONE]` or the end of the
// stream and returns them. The text of each one is passed to onText as it
// arrives. An error is returned if the stream breaks or reports an error.
func readEventStream(body io.Reader, onText func(string)) ([][]byte, error) {
	reader := bufio.NewReader(body)
	events := make([][]byte, 0)

	for {
		line, readErr := reader.ReadBytes('\n')
		data := bytes.TrimSpace(line)
		// The space after the colon is optional
		if bytes.HasPrefix(data, []byte("data:")) {
			data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte("data:")))
			if bytes.Equal(data, []byte("[DONE]")) {
				break
			}
			if errorValue, valueType, _, err := jsonparser.Get(data, "error"); err == nil && valueType == jsonparser.Object {
				return events, fmt.Errorf("%s", string(errorValue))
			}
			if len(data) > 0 {
				events = append(events, []byte(fmt.Sprintf("data: %s\n\n", data)))
				if text, err := jsonparser.GetString(data, "choices", "[0]", "delta", "content"); err == nil {
					onText(text)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return events, fmt.Errorf("error while reading the response body from ChatGPT, %s", readErr.Error())
		}
	}

	return append(events, streamDone), nil
}

// answerStreamer writes an answer to a client as server-sent events.
type answerStreamer struct {
	writer         http.ResponseWriter
	flusher        http.Flusher
	answer         *partialAnswer
	position       int
	started        bool
	firstWrittenAt int64
}

func (a *answerStreamer) start() {
	if a.started {
		return
	}
	a.started = true
	a.writer.Header().Set("Content-Type", "text/event-stream")
	a.writer.Header().Set("Cache-Control", "no-cache")
	a.writer.Header().Set("Connection", "keep-alive")
	a.writer.WriteHeader(http.StatusOK)
	a.flusher.Flush()
}

// writeNew sends the text received since the last call. Each piece is an event
// of its own, as the provider sent it: joining them would put line breaks in the
// middle of an event, and clients drop what follows those.
func (a *answerStreamer) writeNew() {
	for _, text := range a.answer.From(a.position) {
		a.start()
		a.position++
		if a.firstWrittenAt == 0 {
			a.firstWrittenAt = time.Now().Unix()
		}
		fmt.Fprintf(a.writer, "data: %s\n\n", text)
		a.flusher.Flush()
	}
}

// finish sends what is left of the text and ends the stream.
func (a *answerStreamer) finish() {
	a.writeNew()
	a.start()
	a.writer.Write(streamDone)
	a.flusher.Flush()
}
