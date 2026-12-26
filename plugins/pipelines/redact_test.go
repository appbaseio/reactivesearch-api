package pipelines

import (
	"strings"
	"testing"

	"github.com/appbaseio/reactivesearch-api/util"
)

func TestRedactContext(t *testing.T) {
	previous := cachedVars
	defer func() { cachedVars = previous }()
	key, value := "OPENAI", "s3cret-var"
	cachedVars = []PipelineVar{{Key: &key, Value: &value}}

	before := []byte(`{"request":{"headers":{"Authorization":"Basic s3cret","Accept":"*/*"},"body":"a"},"response":{"headers":{}},"envs":{"OPENAI":"s3cret-var","openAIApiKey":"s3cret-env","openAIConfig":{"model":"m","open_ai_key":"s3cret-ai"},"index":["products"],"maxTokens":300}}`)
	after := []byte(strings.Replace(string(before), `"body":"a"`, `"body":"<b>changed</b>"`, 1))

	redactedBefore, redactedAfter := redactContext(before), redactContext(after)
	for _, redacted := range [][]byte{redactedBefore, redactedAfter} {
		if strings.Contains(string(redacted), "s3cret") {
			t.Errorf("a secret is still there: %s", redacted)
		}
		for _, kept := range []string{`"Accept":"*/*"`, `"products"`, `"maxTokens":300`, `"model":"m"`} {
			if !strings.Contains(string(redacted), kept) {
				t.Errorf("%s should be kept: %s", kept, redacted)
			}
		}
	}

	// What a stage changed has to be readable from the logs again
	delta := getStageContextDiff(redactedBefore, redactedAfter)
	restored, err := util.ApplyDelta(string(redactedBefore), delta)
	if err != nil || restored != string(redactedAfter) {
		t.Errorf("the change can't be restored: %v", err)
	}
}
