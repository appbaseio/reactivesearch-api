package openai

import "testing"

func TestBuildChatGPTBodyForModel(t *testing.T) {
	limit := 300
	tests := map[string]struct {
		limitField string
		effort     interface{}
	}{
		"gpt-6-luna":         {"max_completion_tokens", "none"},
		"gpt-5.6-terra":      {"max_completion_tokens", "none"},
		"gpt-6.2-sol":        {"max_completion_tokens", nil},
		"gpt-5-mini":         {"max_completion_tokens", nil},
		"o3":                 {"max_completion_tokens", nil},
		"ft:gpt-5-mini:org":  {"max_completion_tokens", nil},
		"gpt-4.1-mini":       {"max_tokens", nil},
		"gpt-4o":             {"max_tokens", nil},
		"gpt-35-turbo":       {"max_tokens", nil},
		"my-deployment":      {"max_tokens", nil},
		"mistral-large-2512": {"max_tokens", nil},
	}
	for model, want := range tests {
		t.Run(model, func(t *testing.T) {
			body := BuildChatGPTBody(model, nil, &limit, nil, false, OpenAIType)
			for _, field := range []string{"max_tokens", "max_completion_tokens"} {
				_, isSent := body[field]
				if isSent != (field == want.limitField) {
					t.Errorf("%s sent: %v", field, isSent)
				}
			}
			if body["reasoning_effort"] != want.effort {
				t.Errorf("reasoning_effort = %v, want %v", body["reasoning_effort"], want.effort)
			}
		})
	}
}

func TestGetModelReplacesRetiredDefault(t *testing.T) {
	retired, chosen, azure := retiredDefaultModel, "gpt-4o", AzureType

	if got := (OpenAIConfig{Model: &retired}).GetModel(); got != DefaultModel() {
		t.Errorf("the saved old default gives %s, want %s", got, DefaultModel())
	}
	if got := (OpenAIConfig{Model: &chosen}).GetModel(); got != chosen {
		t.Errorf("a chosen model gives %s, want %s", got, chosen)
	}
	if got := (OpenAIConfig{Model: &retired, APIType: &azure}).GetModel(); got != retired {
		t.Errorf("an Azure deployment gives %s, want %s", got, retired)
	}
}

func TestLimitsForNewerAndUnknownModels(t *testing.T) {
	if got := LimitForModel(DefaultModel()); got != 1050000 {
		t.Errorf("limit of the default model = %d", got)
	}

	instance := Instance()
	previous := instance.GetConfig()
	defer instance.SetConfig(previous)
	model := "model-behind-a-gateway"
	instance.SetConfig(OpenAIConfig{Model: &model})

	messages := []map[string]interface{}{{"role": "system", "content": "a"}, {"role": "system", "content": "b"}, {"role": "user", "content": "c"}}
	trimmed, maxTokens, err := instance.TrimContextAsPerLimits(messages, 300, 100, false)
	if err != nil || len(trimmed) != 3 || maxTokens != 300 {
		t.Errorf("a model with an unknown limit should not be trimmed: %d messages, %d tokens, %v", len(trimmed), maxTokens, err)
	}
}
