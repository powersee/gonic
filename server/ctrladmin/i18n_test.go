package ctrladmin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"go.senan.xyz/gonic/db"
	"go.senan.xyz/gonic/server/ctrladmin/adminui"
)

func TestRequestLanguage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ header, cookie, want string }{
		{"", "", "en"}, {"zh-CN,zh;q=0.9,en;q=0.8", "", "zh-CN"},
		{"en-US,en;q=0.9,zh;q=0.2", "", "en"}, {"fr", "", "en"},
		{"zh-CN", "en", "en"}, {"en", "zh-CN", "zh-CN"}, {"en", "invalid", "en"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/login", nil)
		r.Header.Set("Accept-Language", tc.header)
		if tc.cookie != "" {
			r.AddCookie(&http.Cookie{Name: languageCookie, Value: tc.cookie})
		}
		require.Equal(t, tc.want, requestLanguage(r))
	}
}

func TestTranslate(t *testing.T) {
	t.Parallel()
	require.Equal(t, "login", translate("en", "login"))
	require.Equal(t, "登录", translate("zh-CN", "login"))
	require.Equal(t, "missing", translate("zh-CN", "missing"))
	require.Equal(t, "修改 Alice 的密码", translate("zh-CN", "changing %s's password", "Alice"))
}

func TestLocalizedValidation(t *testing.T) {
	t.Parallel()
	c := &Controller{}
	for _, lang := range []string{"en", "zh-CN"} {
		r := httptest.NewRequest(http.MethodPost, "/create_user_do", nil)
		r.AddCookie(&http.Cookie{Name: languageCookie, Value: lang})
		resp := c.ServeCreateUserDo(r)
		require.Equal(t, []string{translate(lang, "please enter a username")}, resp.flashW)
	}
}

func TestLanguageCookie(t *testing.T) {
	t.Parallel()
	c := &Controller{resolveProxyPath: func(p string) string { return "/gonic" + p }}
	for _, lang := range []string{"en", "zh-CN", "invalid"} {
		r := httptest.NewRequest(http.MethodPost, "/language", strings.NewReader(url.Values{"language": {lang}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		c.ServeLanguage(w, r)
		if lang == "invalid" {
			require.Equal(t, http.StatusBadRequest, w.Code)
			continue
		}
		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "/gonic/admin/home", w.Header().Get("Location"))
		cookie := w.Result().Cookies()[0]
		require.Equal(t, lang, cookie.Value)
		require.Equal(t, "/gonic/admin/", cookie.Path)
		require.True(t, cookie.HttpOnly)
	}
}

func TestLocalizedTemplates(t *testing.T) {
	t.Parallel()
	resolver := func(p string) string { return "/gonic" + p }
	render := respHandler(adminui.TemplatesFS, resolver)
	for _, lang := range []string{"en", "zh-CN"} {
		for _, page := range []string{"login", "home", "change_avatar", "change_password", "change_username", "create_user", "delete_user", "update_lastfm_api_key", "not_found"} {
			t.Run(lang+"/"+page, func(t *testing.T) {
				t.Parallel()
				r := httptest.NewRequest(http.MethodGet, "/"+page, nil)
				r.AddCookie(&http.Cookie{Name: languageCookie, Value: lang})
				user := &db.User{Name: "Alice", IsAdmin: true}
				r = r.WithContext(context.WithValue(r.Context(), CtxUser, user))
				w := httptest.NewRecorder()
				render(func(*http.Request) *Response {
					return &Response{template: page + ".tmpl", data: &templateData{SelectedUser: user, AllUsers: []*db.User{user}}}
				}).ServeHTTP(w, r)
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				require.Contains(t, w.Body.String(), `lang="`+lang+`"`)
				require.Contains(t, w.Body.String(), `action="/gonic/admin/language"`)
				require.Equal(t, lang, w.Header().Get("Content-Language"))
				if page == "login" {
					require.Contains(t, w.Body.String(), translate(lang, "login"))
				}
			})
		}
	}
}
