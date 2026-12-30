package web

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Theme values. themeSystem follows the browser's light or dark setting.
const (
	themeSystem = "system"
	themeLight  = "light"
	themeDark   = "dark"
)

// themeCookie remembers a light or dark choice. Browsers share cookies across
// ports, so the name says which app it belongs to. No cookie means the system
// theme.
const themeCookie = "gmail_categorizer_theme"

const themeCookieLifetime = 365 * 24 * time.Hour

// parseTheme returns the theme named by value, and whether it is a known one.
func parseTheme(value string) (string, bool) {
	switch value {
	case themeSystem, themeLight, themeDark:
		return value, true
	default:
		return themeSystem, false
	}
}

// requestTheme returns the theme chosen in the request's cookie.
func requestTheme(r *http.Request) string {
	cookie, err := r.Cookie(themeCookie)
	if err != nil {
		return themeSystem
	}
	theme, _ := parseTheme(cookie.Value)
	return theme
}

// nextTheme returns the theme the toggle switches to: system, light, dark.
func nextTheme(theme string) string {
	switch theme {
	case themeSystem:
		return themeLight
	case themeLight:
		return themeDark
	default:
		return themeSystem
	}
}

// handleTheme saves the chosen theme and returns to the page it came from. It
// needs no lock because it does not touch the inbox.
func (s *Server) handleTheme(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "Could not read the theme request.")
		return
	}
	theme, ok := parseTheme(r.PostForm.Get("theme"))
	if !ok {
		s.renderError(w, r, http.StatusBadRequest, "Unknown theme.")
		return
	}

	cookie := &http.Cookie{
		Name:     themeCookie,
		Value:    theme,
		Path:     "/",
		MaxAge:   int(themeCookieLifetime.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if theme == themeSystem {
		cookie.Value = ""
		cookie.MaxAge = -1
	}
	http.SetCookie(w, cookie)
	http.Redirect(w, r, localPath(r.PostForm.Get("return")), http.StatusSeeOther)
}

// returnPath is where the theme form goes back to. Pages answered to a POST,
// such as a failed archive, cannot be reloaded with a GET, so they go home.
func returnPath(r *http.Request) string {
	if r.Method != http.MethodGet {
		return "/"
	}
	return r.URL.RequestURI()
}

// localPath returns target if it is a path on this server, or "/" otherwise.
// Browsers treat a leading "//" or "/\" as another host.
func localPath(target string) string {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" || u.Host != "" ||
		!strings.HasPrefix(target, "/") ||
		strings.HasPrefix(target, "//") ||
		strings.Contains(target, `\`) {
		return "/"
	}
	return target
}
