package sirius

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateDeputyType(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, SupervisionAPIPath+"/v1/deputies/76/deputy-type", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body deputyTypeForm
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "LAY", body.DeputyType)

		w.WriteHeader(http.StatusOK)
	}))
	defer svr.Close()

	client, err := NewClient(http.DefaultClient, svr.URL)
	assert.NoError(t, err)

	err = client.UpdateDeputyType(getContext(nil), 76, "LAY")
	assert.NoError(t, err)
}

func TestUpdateDeputyTypeReturnsValidationError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"validation_errors":{"deputyType":{"isEmpty":"Deputy type is required"}}}`))
	}))
	defer svr.Close()

	client, err := NewClient(http.DefaultClient, svr.URL)
	assert.NoError(t, err)

	err = client.UpdateDeputyType(getContext(nil), 76, "")

	assert.Equal(t, ValidationError{
		Errors: ValidationErrors{
			"deputyType": {
				"isEmpty": "Deputy type is required",
			},
		},
	}, err)
}

func TestUpdateDeputyTypeReturnsNewStatusError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("{}"))
	}))
	defer svr.Close()

	client, err := NewClient(http.DefaultClient, svr.URL)
	assert.NoError(t, err)

	err = client.UpdateDeputyType(getContext(nil), 76, "PRO")

	assert.Equal(t, StatusError{
		Code:   http.StatusMethodNotAllowed,
		URL:    fmt.Sprintf("%v/v1/deputies/76/deputy-type", svr.URL+SupervisionAPIPath),
		Method: http.MethodPut,
	}, err)
}

func TestUpdateDeputyTypeReturnsUnauthorisedClientError(t *testing.T) {
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer svr.Close()

	client, err := NewClient(http.DefaultClient, svr.URL)
	assert.NoError(t, err)

	err = client.UpdateDeputyType(getContext(nil), 76, "PRO")

	assert.Equal(t, ErrUnauthorized, err)
}
