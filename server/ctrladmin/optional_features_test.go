package ctrladmin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"go.senan.xyz/gonic/db"
	"go.senan.xyz/gonic/server/ctrladmin/adminui"
)

func TestPodcastControlsOptional(t *testing.T) {
	t.Parallel()
	render := respHandler(adminui.TemplatesFS, func(p string) string { return p })
	for _, enabled := range []bool{false, true} {
		r := httptest.NewRequest(http.MethodGet, "/home", nil)
		r = r.WithContext(context.WithValue(r.Context(), CtxUser, &db.User{IsAdmin: true}))
		w := httptest.NewRecorder()
		render(func(*http.Request) *Response {
			return &Response{template: "home.tmpl", data: &templateData{PodcastsEnabled: enabled}}
		}).ServeHTTP(w, r)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		if enabled {
			require.Contains(t, w.Body.String(), `action="/admin/add_podcast_do"`)
		} else {
			require.NotContains(t, w.Body.String(), `action="/admin/add_podcast_do"`)
		}
	}
}

func TestDisabledPodcastRoutes(t *testing.T) {
	t.Parallel()
	c, err := New(nil, nil, nil, nil, nil, func(p string) string { return p })
	require.NoError(t, err)
	for _, path := range []string{"/add_podcast_do", "/delete_podcast_do", "/download_podcast_do", "/update_podcast_do"} {
		_, pattern := c.Handler(httptest.NewRequest(http.MethodPost, path, nil))
		require.Equal(t, "/", pattern)
	}
}
