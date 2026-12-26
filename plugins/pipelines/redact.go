package pipelines

import (
	"encoding/json"
	"strings"

	"github.com/appbaseio/reactivesearch-api/util"
	log "github.com/sirupsen/logrus"
)

// name endings of variables that hold credentials, in lower case
var credentialSuffixes = []string{"apikey", "api_key", "password", "secret", "token"}

// holdsCredential reports whether a variable holds a credential, going by its name.
func holdsCredential(name string) bool {
	name = strings.ToLower(name)
	for _, suffix := range credentialSuffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

// redactContext returns a copy of the script context that is safe to log or to
// return in debug details. It leaves out credentials in the headers and the
// values of the global pipeline variables, which often hold API keys.
//
// Contexts are compared with each other to log what a stage changed, so every
// context that is part of the same log has to go through this function.
func redactContext(contextInBytes []byte) []byte {
	contextAsMap := make(map[string]interface{})
	decoder := json.NewDecoder(strings.NewReader(string(contextInBytes)))
	decoder.UseNumber()
	if err := decoder.Decode(&contextAsMap); err != nil {
		log.Warnln(logTag, ": context can't be parsed, leaving it out of the logs: ", err)
		return []byte("{}")
	}

	for _, key := range []string{"request", "response"} {
		section, ok := contextAsMap[key].(map[string]interface{})
		if !ok {
			continue
		}
		headers, ok := section["headers"].(map[string]interface{})
		if !ok {
			continue
		}
		for name := range headers {
			if util.IsSensitiveHeader(name) {
				headers[name] = util.RedactedValue
			}
		}
	}

	if envs, ok := contextAsMap["envs"].(map[string]interface{}); ok {
		// The OpenAI settings, which are passed to every pipeline, hold a key
		util.RedactFields(envs)
		for name, value := range envs {
			if value != nil && holdsCredential(name) {
				envs[name] = util.RedactedValue
			}
		}
		for _, pipelineVar := range cachedVars {
			if pipelineVar.Key == nil || pipelineVar.Value == nil {
				continue
			}
			// A value passed with the request takes the place of the variable
			// and isn't a secret of the cluster.
			if value, isString := envs[*pipelineVar.Key].(string); isString && value == *pipelineVar.Value {
				envs[*pipelineVar.Key] = util.RedactedValue
			}
		}
	}

	redacted, err := util.MarshalWithoutEscape(contextAsMap)
	if err != nil {
		log.Warnln(logTag, ": context can't be marshalled, leaving it out of the logs: ", err)
		return []byte("{}")
	}
	return redacted
}
