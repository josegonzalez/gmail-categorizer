package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShotsRender(t *testing.T) {
	server, err := newSampleServer(context.Background())
	require.NoError(t, err)
	handler := server.Handler()

	for _, s := range shots {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, s.path, nil))
		assert.Equal(t, http.StatusOK, rec.Code, s.file)
	}
}

func TestSampleGroupsHaveDistinctSizes(t *testing.T) {
	seen := make(map[int]string)
	for _, group := range sampleGroups {
		size := len(group.subjects)
		assert.NotContains(t, seen, size, "%s is the same size as %s", group.from.Name, seen[size])
		seen[size] = group.from.Name
	}
}

func TestSampleMessagesUseReservedDomains(t *testing.T) {
	for _, msg := range sampleMessages() {
		for _, address := range append(msg.From, msg.To...) {
			assert.True(t, address.Host == "example.com" || strings.HasSuffix(address.Host, ".example"), address.String())
		}
	}
}
