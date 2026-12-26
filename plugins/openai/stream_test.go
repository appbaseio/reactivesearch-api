package openai

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func event(text string) string {
	return `data: {"model":"m","choices":[{"index":0,"delta":{"content":"` + text + `"}}]}` + "\n\n"
}

func TestReadEventStream(t *testing.T) {
	// Longer than one read, so that events don't line up with reads
	long := strings.Repeat("x", 5000)
	answer := new(partialAnswer)

	events, err := readEventStream(strings.NewReader(event("a")+event(long)+event("b")+"data: [DONE]\n\n"), answer.Append)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(answer.From(0), ""); got != "a"+long+"b" {
		t.Errorf("text was lost: got %d bytes", len(got))
	}
	_, text, parseErr := ParseGPT4Responses(events)
	if parseErr != nil || text != "a"+long+"b" {
		t.Errorf("stored text differs: %d bytes, %v", len(text), parseErr)
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestReadEventStreamErrors(t *testing.T) {
	answer := new(partialAnswer)
	if _, err := readEventStream(io.MultiReader(strings.NewReader(event("a")), brokenReader{}), answer.Append); err == nil {
		t.Error("a dropped connection should be returned as an error")
	}
	if strings.Join(answer.From(0), "") != "a" {
		t.Errorf("text before the drop should be kept: %q", answer.From(0))
	}

	_, err := readEventStream(strings.NewReader("data: {\"error\":{\"message\":\"overloaded\"}}\n\n"), answer.Append)
	if err == nil || !strings.Contains(err.Error(), "overloaded") {
		t.Errorf("an error in the stream should be returned: %v", err)
	}
}

// A dropped connection has to end the request, not the process.
func TestStreamingRequestSurvivesDroppedConnection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Content-Length", "5000")
		io.WriteString(w, event("a"))
	}))
	defer server.Close()

	_, _, _, _, _, _, err := MakeChatGPTRequestWithStream("m", nil, "key", nil, nil, func(string) {}, AzureType, server.URL, "v")
	if err == nil {
		t.Error("expected an error")
	}
}

func TestStoredRequestHasNoKey(t *testing.T) {
	sessions := &SessionIdToChatGPTResponse{storageMap: map[string]*InternalChatGPTResponse{}}
	sessions.RegisterResponse("s", "user", nil, nil)

	for _, name := range []string{"Authorization", "api-key"} {
		req, _ := http.NewRequest(http.MethodPost, "https://example.com", nil)
		req.Header.Set(name, "s3cret")
		sessions.SetResolvedAt("s", 1, req, 0, 0, []byte("{}"))

		stored := sessions.GetResponse("s").GetSession().ResponseResolution.AICallCurl
		if strings.Contains(stored, "s3cret") || !strings.Contains(stored, "example.com") {
			t.Errorf("%s: unexpected stored request: %s", name, stored)
		}
		if req.Header.Get(name) != "s3cret" {
			t.Errorf("%s: the request itself should not change", name)
		}
	}

	// The request is nil if it could not be created
	sessions.SetResolvedAt("s", 1, nil, 0, 0, nil)
}

func TestFollowUpKeepsOutputLimit(t *testing.T) {
	for _, field := range []string{"max_tokens", "max_completion_tokens"} {
		sessions := &SessionIdToChatGPTResponse{storageMap: map[string]*InternalChatGPTResponse{}}
		sessions.RegisterResponse("s", "user", nil, nil)
		sessions.SetRequest("s", []byte(`{"model":"gpt-6-luna","messages":[{"role":"user","content":"q"}],"`+field+`":42}`), 0)
		response := sessions.GetResponse("s")
		response.ResponseInBytes = []byte(`{"choices":[{"message":{"role":"assistant","content":"a"}}]}`)

		question := "and then?"
		body, err := BuildFollowUpBody(response, FollowUpRequest{Question: &question})
		if err != nil {
			t.Fatal(err)
		}
		if body.MaxTokens == nil || *body.MaxTokens != 42 {
			t.Errorf("%s: limit was not kept: %v", field, body.MaxTokens)
		}
	}
}

// Text that arrives before a client connects is sent as it was received, so
// that line breaks stay at the end of an event.
func TestStreamKeepsPiecesApart(t *testing.T) {
	answer := new(partialAnswer)
	for _, text := range []string{"First.", "\n\n", "", "Second."} {
		answer.Append(text)
	}

	recorder := httptest.NewRecorder()
	streamer := &answerStreamer{writer: recorder, flusher: recorder, answer: answer}
	streamer.writeNew()
	answer.Append(" Third.")
	streamer.finish()

	want := "data: First.\n\ndata: \n\n\n\ndata: Second.\n\ndata:  Third.\n\ndata: [DONE]\n\n"
	if got := recorder.Body.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
