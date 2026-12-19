package client

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	config MinifluxConfig = MinifluxConfig{
		ApiUrl:       "https://reader.miniflux.app/",
		Token:        "test01",
		CategoryName: "['daily']",
	}
)

func TestClient(t *testing.T) {
	c := NewClient(config)
	err := c.SetCategoryID(config.CategoryName)

	assert.Error(t, err)
}

func TestGetUnreadEntriesEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total": 0, "entries": []}`))
	}))
	defer server.Close()

	entries, err := NewClient(MinifluxConfig{ApiUrl: server.URL, Token: "test01"}).GetUnreadEntries(5)

	assert.NoError(t, err)
	assert.Equal(t, 0, entries.Total)
}

func TestGetUnreadEntriesServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := NewClient(MinifluxConfig{ApiUrl: server.URL, Token: "test01"}).GetUnreadEntries(5)

	assert.Error(t, err)
}
