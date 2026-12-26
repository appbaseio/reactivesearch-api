package util

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

// RedactedValue replaces a value that should not be stored.
const RedactedValue = "[redacted]"

// headers whose values are never stored, in canonical form.
var sensitiveHeaders = map[string]bool{
	"Authorization":        true,
	"Proxy-Authorization":  true,
	"Cookie":               true,
	"Set-Cookie":           true,
	"Api-Key":              true,
	"X-Api-Key":            true,
	"X-Auth-Token":         true,
	"X-Amz-Security-Token": true,
}

// body fields whose values are never stored, in lower case.
var sensitiveFields = map[string]bool{
	"password":    true,
	"apikey":      true,
	"api_key":     true,
	"open_ai_key": true,
}

// sensitiveFieldInText finds the same fields in text that is not JSON, such as
// a YAML pipeline definition.
var sensitiveFieldInText = regexp.MustCompile(`(?i)(\b(?:password|api_?key|open_ai_key)["']?\s*[:=]\s*)("(?:[^"\\]|\\.)*"|'[^']*'|[^\s,}"']+)`)

// IsSensitiveHeader reports whether the value of the header should be left
// out of logs and stored records.
func IsSensitiveHeader(name string) bool {
	return sensitiveHeaders[http.CanonicalHeaderKey(name)]
}

// RedactHeaders returns a copy of the headers with sensitive values replaced.
// The passed headers are not modified.
func RedactHeaders(headers map[string][]string) map[string][]string {
	if headers == nil {
		return nil
	}
	redacted := make(map[string][]string, len(headers))
	for name, values := range headers {
		if IsSensitiveHeader(name) {
			redacted[name] = []string{RedactedValue}
			continue
		}
		redacted[name] = values
	}
	return redacted
}

// RedactBody returns the body with the values of sensitive fields replaced.
// extraFields adds to the default list of field names.
func RedactBody(body string, extraFields ...string) string {
	if strings.TrimSpace(body) == "" {
		return body
	}

	fields := sensitiveFields
	if len(extraFields) > 0 {
		fields = make(map[string]bool, len(sensitiveFields)+len(extraFields))
		for name := range sensitiveFields {
			fields[name] = true
		}
		for _, name := range extraFields {
			fields[strings.ToLower(name)] = true
		}
	}

	var parsed interface{}
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed); err != nil || decoder.More() {
		return redactText(body)
	}

	marshalled, err := MarshalWithoutEscape(redactValue(parsed, fields))
	if err != nil {
		return RedactedValue
	}
	return string(marshalled)
}

// MarshalWithoutEscape marshals a value and keeps `<`, `>` and `&` readable.
func MarshalWithoutEscape(value interface{}) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

// RedactFields replaces the values of sensitive fields in a parsed JSON value.
// Maps and lists are changed in place.
func RedactFields(value interface{}) interface{} {
	return redactValue(value, sensitiveFields)
}

func redactText(text string) string {
	return sensitiveFieldInText.ReplaceAllString(text, `${1}"`+RedactedValue+`"`)
}

func redactValue(value interface{}, fields map[string]bool) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		for name, nested := range typed {
			if fields[strings.ToLower(name)] && nested != nil {
				typed[name] = RedactedValue
				continue
			}
			typed[name] = redactValue(nested, fields)
		}
	case []interface{}:
		for position, nested := range typed {
			typed[position] = redactValue(nested, fields)
		}
	case string:
		return redactText(typed)
	}
	return value
}
