package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ministryofjustice/opg-sirius-supervision-deputy-hub/internal/sirius"
	"github.com/ministryofjustice/opg-sirius-supervision-deputy-hub/internal/util"
	"github.com/stretchr/testify/assert"
)

type mockManageDeputyType struct {
	count       int
	lastCtx     sirius.Context
	lastDeputy  int
	lastType    string
	updateError error
}

func (m *mockManageDeputyType) UpdateDeputyType(ctx sirius.Context, deputyID int, deputyType string) error {
	m.count++
	m.lastCtx = ctx
	m.lastDeputy = deputyID
	m.lastType = deputyType
	return m.updateError
}

func TestGetManageDeputyType(t *testing.T) {
	client := &mockManageDeputyType{}
	template := &mockTemplates{}
	app := AppVars{
		DeputyDetails: sirius.DeputyDetails{ID: 123},
		PageName:      "Manage deputy type",
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/123/manage-deputy-type", nil)

	err := renderTemplateForManageDeputyType(client, template)(app, w, r)

	assert.NoError(t, err)
	assert.Equal(t, 1, template.count)
	assert.Equal(t, "page", template.lastName)
	assert.Equal(t, ManageDeputyTypeVars{AppVars: app}, template.lastVars)
	assert.Zero(t, client.count)
}

func TestPostManageDeputyType(t *testing.T) {
	testCases := map[string]struct {
		deputyType string
		redirect   Redirect
	}{
		"lay deputy": {
			deputyType: "LAY",
			redirect:   Redirect("/lay/123"),
		},
		"non-lay deputy": {
			deputyType: "PRO",
			redirect:   Redirect("/123"),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			client := &mockManageDeputyType{}
			template := &mockTemplates{}
			app := AppVars{DeputyDetails: sirius.DeputyDetails{ID: 123}}

			form := url.Values{"deputy-type": {tc.deputyType}}
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/123/manage-deputy-type", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.SetPathValue("id", "123")

			returnedError := renderTemplateForManageDeputyType(client, template)(app, w, r)

			assert.Equal(t, tc.redirect, returnedError)
			assert.Equal(t, 1, client.count)
			assert.Equal(t, 123, client.lastDeputy)
			assert.Equal(t, tc.deputyType, client.lastType)
		})
	}
}

func TestManageDeputyTypeValidationErrors(t *testing.T) {
	validationErrors := sirius.ValidationErrors{
		"deputyType": {
			"isEmpty": "Deputy type is required",
		},
	}
	client := &mockManageDeputyType{
		updateError: sirius.ValidationError{Errors: validationErrors},
	}
	template := &mockTemplates{}
	app := AppVars{
		DeputyDetails: sirius.DeputyDetails{ID: 123},
	}

	form := url.Values{"deputy-type": {""}}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/123/manage-deputy-type", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetPathValue("id", "123")

	returnedError := renderTemplateForManageDeputyType(client, template)(app, w, r)

	assert.NoError(t, returnedError)
	assert.Equal(t, 1, client.count)
	assert.Equal(t, 1, template.count)
	assert.Equal(t, "page", template.lastName)
	assert.Equal(t, ManageDeputyTypeVars{
		AppVars: AppVars{
			DeputyDetails: sirius.DeputyDetails{ID: 123},
			Errors:        util.RenameErrors(validationErrors),
			PageName:      "Manage deputy type",
		},
	}, template.lastVars)
}

func TestManageDeputyTypeHandlesUpdateError(t *testing.T) {
	updateError := sirius.StatusError{Code: http.StatusGatewayTimeout}
	client := &mockManageDeputyType{updateError: updateError}
	template := &mockTemplates{}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/123/manage-deputy-type", strings.NewReader(""))
	r.SetPathValue("id", "123")

	returnedError := renderTemplateForManageDeputyType(client, template)(AppVars{}, w, r)

	assert.Equal(t, updateError, returnedError)
}

func TestManageDeputyTypeMethodNotAllowed(t *testing.T) {
	client := &mockManageDeputyType{}
	template := &mockTemplates{}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/123/manage-deputy-type", nil)

	returnedError := renderTemplateForManageDeputyType(client, template)(AppVars{}, w, r)

	assert.Equal(t, StatusError(http.StatusMethodNotAllowed), returnedError)
	assert.Zero(t, client.count)
}
