package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// /api/open opens a web link and no mailto: a mailto: link does nothing on
// a computer with no mail app set up.
func TestOpenRefusesMailto(t *testing.T) {
	sandboxHome(t)
	const link = "https://usemagpie.ai/#become-a-sponsor"
	w := &importWindows{}
	mux := http.NewServeMux()
	providerRoutes(mux, w)
	for _, u := range []string{link, "mailto:a@example.com", "mailto:a@example.com?subject=Sponsoring%20magpie", "MAILTO:a@example.com"} {
		w.opened = ""
		body, _ := json.Marshal(map[string]string{"url": u})
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/open", strings.NewReader(string(body))))
		if want := u == link; (w.opened == u) != want {
			t.Errorf("%s: opened %q", u, w.opened)
		}
	}
}
