package openai

import (
	"regexp"
	"strconv"
	"strings"
)

// retiredDefaultModel is the default that earlier versions wrote to the saved
// settings when no model was chosen. OpenAI no longer serves it.
const retiredDefaultModel = "gpt-3.5-turbo"

// DefaultModel returns the model used when none is configured.
func DefaultModel() string {
	return defaultModel
}

// openAIModelFamily matches the generation of an OpenAI model name, like the
// 5 in `gpt-5.6-terra` or `ft:gpt-5-mini:org`, and o-series names like `o3`.
var openAIModelFamily = regexp.MustCompile(`^(?:ft:)?(?:gpt-(\d+)|o\d)`)

// models that can answer without reasoning first.
var modelsWithoutReasoningNeed = []string{
	"gpt-5.6-sol",
	"gpt-5.6-terra",
	"gpt-5.6-luna",
	"gpt-6-sol",
	"gpt-6-luna",
	"gpt-6.1-terra",
}

// usesMaxCompletionTokens reports whether the model takes its output limit as
// `max_completion_tokens`. The GPT-5 and later and o-series models reject
// `max_tokens`. Names that aren't OpenAI's, such as Azure deployments or
// models behind a gateway, keep `max_tokens`. So does `gpt-35-turbo`, which is how
// Azure writes GPT-3.5.
func usesMaxCompletionTokens(model string) bool {
	match := openAIModelFamily.FindStringSubmatch(model)
	if match == nil {
		return false
	}
	if match[1] == "" {
		return true
	}
	generation, err := strconv.Atoi(match[1])
	return err == nil && generation >= 5 && generation != 35
}

// canSkipReasoning reports whether the model accepts a reasoning effort of
// `none`. Reasoning tokens count towards the output limit, so with a limit
// sized for the answer alone a model that reasons can return no text.
func canSkipReasoning(model string) bool {
	model = strings.TrimPrefix(model, "ft:")
	for _, prefix := range modelsWithoutReasoningNeed {
		if strings.HasPrefix(model, prefix) {
			return true
		}
	}
	return false
}
