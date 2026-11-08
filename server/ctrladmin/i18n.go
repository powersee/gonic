package ctrladmin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"golang.org/x/text/language"

	"go.senan.xyz/gonic/server/ctrladmin/adminui"
)

const languageCookie = "gonic_language"

// English source strings are the keys and the fallback for missing translations.
//
//nolint:gochecknoglobals
var chineseMessages = loadMessages()

func loadMessages() map[string]string {
	data, err := adminui.LocalesFS.ReadFile("locales/zh-CN.json")
	if err != nil {
		panic(err)
	}
	var messages map[string]string
	if err := json.Unmarshal(data, &messages); err != nil {
		panic(err)
	}
	return messages
}

func requestLanguage(r *http.Request) string {
	if cookie, err := r.Cookie(languageCookie); err == nil {
		if cookie.Value == "en" || cookie.Value == "zh-CN" {
			return cookie.Value
		}
	}
	matcher := language.NewMatcher([]language.Tag{language.English, language.SimplifiedChinese})
	_, index := language.MatchStrings(matcher, r.Header.Get("Accept-Language"))
	if index == 1 {
		return "zh-CN"
	}
	return "en"
}

func translate(lang, message string, args ...any) string {
	if lang == "zh-CN" {
		if translated, ok := chineseMessages[message]; ok {
			message = translated
		}
	}
	if len(args) != 0 {
		return fmt.Sprintf(message, args...)
	}
	return message
}

func tr(r *http.Request, message string, args ...any) string {
	return translate(requestLanguage(r), message, args...)
}

func (c *Controller) ServeLanguage(w http.ResponseWriter, r *http.Request) {
	lang := r.PostFormValue("language")
	if lang != "en" && lang != "zh-CN" {
		http.Error(w, "unsupported language", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: languageCookie, Value: lang, Path: c.resolveProxyPath("/admin/"),
		MaxAge: 365 * 24 * 60 * 60, HttpOnly: true,
		Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, c.resolveProxyPath("/admin/home"), http.StatusSeeOther)
}

func localizedDate(lang string, in time.Time) string {
	if lang == "zh-CN" {
		return in.Format("2006-01-02 15:04")
	}
	return strings.ToLower(in.Format("Jan 02, 2006"))
}

func localizedTime(lang string, in time.Time) string {
	if lang == "zh-CN" {
		return localizedDate(lang, in)
	}
	return humanize.Time(in)
}
