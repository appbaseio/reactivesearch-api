package openai

import (
	"context"
	"net/http"
	"testing"

	"github.com/appbaseio/reactivesearch-api/model/category"
	"github.com/appbaseio/reactivesearch-api/model/credential"
	"github.com/appbaseio/reactivesearch-api/model/op"
	"github.com/appbaseio/reactivesearch-api/model/permission"
	"github.com/appbaseio/reactivesearch-api/model/user"
)

func contextForPermission(categories []category.Category, ops []op.Operation) context.Context {
	ctx := credential.NewContext(context.Background(), credential.Permission)
	return permission.NewContext(ctx, &permission.Permission{Categories: categories, Ops: ops})
}

func TestValidateFollowUp(t *testing.T) {
	search := contextForPermission([]category.Category{category.Search, category.ReactiveSearch}, []op.Operation{op.Read})
	aiReadOnly := contextForPermission([]category.Category{category.AI}, []op.Operation{op.Read})
	ai := contextForPermission([]category.Category{category.AI}, []op.Operation{op.Read, op.Write})
	admin := user.NewContext(credential.NewContext(context.Background(), credential.User), &user.User{Categories: []category.Category{category.AI}})

	withRequest := FollowUpRequest{Request: &ChatGPTRequest{Model: "any"}}
	tests := map[string]struct {
		ctx      context.Context
		followUp FollowUpRequest
		enabled  bool
		expired  bool
		code     int
	}{
		"search key continues a session":          {search, FollowUpRequest{}, true, false, 0},
		"search key passes its own request":       {search, withRequest, true, false, http.StatusForbidden},
		"search key makes up a session":           {search, withRequest, true, true, http.StatusBadRequest},
		"search key while AI is disabled":         {search, FollowUpRequest{}, false, false, http.StatusBadRequest},
		"read-only AI key passes its own request": {aiReadOnly, withRequest, true, false, http.StatusForbidden},
		"AI key passes its own request":           {ai, withRequest, true, true, 0},
		"admin passes their own request":          {admin, withRequest, true, true, 0},
		"no credential":                           {context.Background(), withRequest, true, false, http.StatusForbidden},
	}

	instance := Instance()
	previous := instance.GetConfig()
	defer instance.SetConfig(previous)

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			instance.SetConfig(OpenAIConfig{Enable: &test.enabled})
			code := 0
			if err := instance.validateFollowUp(test.ctx, test.followUp, test.expired); err != nil {
				code = err.Code
			}
			if code != test.code {
				t.Errorf("code = %d, want %d", code, test.code)
			}
		})
	}
}
