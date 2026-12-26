package util

import (
	"strings"
	"testing"
)

func TestRedactHeaders(t *testing.T) {
	headers := map[string][]string{
		"Authorization": {"Basic YWRtaW46c2VjcmV0"},
		"api-key":       {"secret"},
		"Content-Type":  {"application/json"},
	}
	redacted := RedactHeaders(headers)

	for _, name := range []string{"Authorization", "api-key"} {
		if redacted[name][0] != RedactedValue {
			t.Errorf("%s was not redacted: %v", name, redacted[name])
		}
	}
	if redacted["Content-Type"][0] != "application/json" {
		t.Errorf("Content-Type should be kept: %v", redacted["Content-Type"])
	}
	if headers["Authorization"][0] == RedactedValue {
		t.Error("the passed headers should not be modified")
	}
}

func TestRedactBody(t *testing.T) {
	tests := map[string]struct {
		body  string
		extra []string
		keeps string
	}{
		"json":              {body: `{"username":"bob","password":"s3cret"}`, keeps: `"username":"bob"`},
		"nested json":       {body: `[{"stages":[{"use":"openAIEmbeddings","inputs":{"apiKey":"s3cret"}}]}]`, keeps: "openAIEmbeddings"},
		"json in a string":  {body: `{"content":"{\"inputs\":{\"apiKey\":\"s3cret\",\"model\":\"m\"}}"}`, keeps: "model"},
		"yaml":              {body: "stages:\n  - inputs:\n      apiKey: s3cret\n      model: m\n", keeps: "model: m"},
		"pipeline variable": {body: `{"key":"K","value":"s3cret","label":"mine"}`, extra: []string{"value"}, keeps: `"label":"mine"`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			redacted := RedactBody(test.body, test.extra...)
			if strings.Contains(redacted, "s3cret") {
				t.Errorf("the secret is still there: %s", redacted)
			}
			if !strings.Contains(redacted, test.keeps) {
				t.Errorf("expected %q to be kept: %s", test.keeps, redacted)
			}
		})
	}

	if got := RedactBody(`{"size":12345678901234567890,"q":"<b>"}`); got != `{"q":"<b>","size":12345678901234567890}` {
		t.Errorf("other values should not change: %s", got)
	}
}
