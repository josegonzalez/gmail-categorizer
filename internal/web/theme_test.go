package web

import (
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/josegonzalez/gmail-categorizer/internal/imap"
)

func (e *testEnv) getWithTheme(t *testing.T, target, theme string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if theme != "" {
		req.AddCookie(&http.Cookie{Name: themeCookie, Value: theme})
	}
	return e.do(t, req).Body.String()
}

func TestTheme_RenderedFromCookie(t *testing.T) {
	env := newTestEnv(t, &mockClient{
		messages: testInbox(),
		bodies:   map[uint32]*imap.MessageBody{4: {HTML: "<p>hi</p>"}},
	})
	tests := []struct{ cookie, theme, next string }{
		{"", "system", "light"},
		{"system", "system", "light"},
		{"light", "light", "dark"},
		{"dark", "dark", "system"},
		{"purple", "system", "light"},
	}

	for _, target := range []string{"/", "/groupings/receipts@example.com", "/groupings/receipts@example.com/messages/4", "/nope"} {
		for _, tt := range tests {
			body := env.getWithTheme(t, target, tt.cookie)
			assert.Contains(t, body, `<html lang="en" data-theme="`+tt.theme+`">`, "%s with cookie %q", target, tt.cookie)
			assert.Contains(t, body, `name="theme" value="`+tt.next+`"`, "%s with cookie %q", target, tt.cookie)
		}
	}
}

func TestTheme_SetsCookieAndReturns(t *testing.T) {
	env := defaultEnv(t)

	for _, theme := range []string{"light", "dark"} {
		rec := env.post(t, "/theme", url.Values{"theme": {theme}, "return": {"/?filter=by-sender"}})

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Equal(t, "/?filter=by-sender", rec.Header().Get("Location"))
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, themeCookie, cookies[0].Name)
		assert.Equal(t, theme, cookies[0].Value)
		assert.Equal(t, "/", cookies[0].Path)
		assert.Positive(t, cookies[0].MaxAge)
		assert.True(t, cookies[0].HttpOnly)
		assert.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
	}
}

func TestTheme_SystemClearsCookie(t *testing.T) {
	rec := defaultEnv(t).post(t, "/theme", url.Values{"theme": {"system"}})

	assert.Equal(t, http.StatusSeeOther, rec.Code)
	assert.Equal(t, "/", rec.Header().Get("Location"))
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Negative(t, cookies[0].MaxAge)
}

func TestTheme_Rejected(t *testing.T) {
	env := defaultEnv(t)

	rec := env.post(t, "/theme", url.Values{"theme": {"purple"}})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, rec.Result().Cookies())

	rec = env.get(t, "/theme")
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Equal(t, http.MethodPost, rec.Header().Get("Allow"))

	req := httptest.NewRequest(http.MethodPost, "/theme?theme=dark", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	assert.Equal(t, http.StatusForbidden, env.do(t, req).Code)
}

func TestTheme_ReturnPath(t *testing.T) {
	env := defaultEnv(t)

	assert.Contains(t, env.get(t, "/groupings/receipts@example.com?sort=date-asc").Body.String(),
		`name="return" value="/groupings/receipts@example.com?sort=date-asc"`)
	assert.Contains(t, env.post(t, "/theme", url.Values{"theme": {"purple"}}).Body.String(),
		`name="return" value="/"`, "a page answered to a POST cannot be reloaded")
}

func TestLocalPath(t *testing.T) {
	tests := map[string]string{
		"/":                            "/",
		"/?filter=by-sender":           "/?filter=by-sender",
		"/groupings/a@example.com":     "/groupings/a@example.com",
		"/groupings/a%2Fb@example.com": "/groupings/a%2Fb@example.com",
		"":                             "/",
		"groupings":                    "/",
		"https://evil.example/":        "/",
		"//evil.example/":              "/",
		`/\evil.example/`:              "/",
		"/\t/evil.example/":            "/",
		"javascript:alert(1)":          "/",
	}
	for target, want := range tests {
		assert.Equal(t, want, localPath(target), "%q", target)
	}
}

// stylesheetColors returns the light and dark value of each color variable.
func stylesheetColors(t *testing.T) (css string, colors map[string][2]string) {
	t.Helper()
	data, err := staticFS.ReadFile("static/app.css")
	require.NoError(t, err)

	colors = make(map[string][2]string)
	for _, m := range regexp.MustCompile(`--([\w-]+): light-dark\((#\w{6}), (#\w{6})\);`).FindAllStringSubmatch(string(data), -1) {
		colors[m[1]] = [2]string{m[2], m[3]}
	}
	return string(data), colors
}

func TestStylesheet_ColorsHaveDarkValues(t *testing.T) {
	css, colors := stylesheetColors(t)

	for _, m := range regexp.MustCompile(`var\(--([\w-]+)\)`).FindAllStringSubmatch(css, -1) {
		if m[1] != "mono" {
			assert.Contains(t, colors, m[1])
		}
	}
	// Only the HTML mail frame has a fixed color.
	rest := regexp.MustCompile(`light-dark\([^)]*\)`).ReplaceAllString(css, "")
	assert.Equal(t, []string{"#ffffff"}, regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindAllString(rest, -1))
}

func TestStylesheet_TextContrast(t *testing.T) {
	_, colors := stylesheetColors(t)
	pairs := map[string][]string{
		"text":       {"bg", "hover", "button-hover", "selected"},
		"text-2":     {"bg", "hover", "selected"},
		"muted":      {"bg", "hover", "selected"},
		"accent":     {"bg", "hover", "selected"},
		"badge-text": {"badge-bg"},
		"flash-text": {"flash-bg"},
		"error":      {"flash-bg"},
		"on-accent":  {"accent", "accent-hover"},
	}

	for fg, backgrounds := range pairs {
		for _, bg := range backgrounds {
			for i, theme := range []string{"light", "dark"} {
				ratio := contrast(t, colors[fg][i], colors[bg][i])
				assert.GreaterOrEqual(t, ratio, 4.5, "%s on %s in the %s theme", fg, bg, theme)
			}
		}
	}
}

// contrast returns the WCAG contrast ratio of two #rrggbb colors.
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func luminance(t *testing.T, color string) float64 {
	t.Helper()
	require.Len(t, color, 7)
	var sum float64
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		n, err := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
		require.NoError(t, err)
		c := float64(n) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		sum += weight * c
	}
	return sum
}
