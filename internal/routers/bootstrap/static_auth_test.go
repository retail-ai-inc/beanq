package bootstrap

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/ui"
)

func TestManagementUIComponentsRequireAuthentication(t *testing.T) {
	assets := fstest.MapFS{
		"ui/index.html":                           &fstest.MapFile{Data: []byte("index")},
		"ui/src/layout/main.vue":                  &fstest.MapFile{Data: []byte("main")},
		"ui/src/pages/login.vue":                  &fstest.MapFile{Data: []byte("login")},
		"ui/src/pages/home.vue":                   &fstest.MapFile{Data: []byte("home")},
		"ui/static/i18n.js":                       &fstest.MapFile{Data: []byte("i18n")},
		"ui/static/locales/zh.json":               &fstest.MapFile{Data: []byte("{}")},
		"ui/static/components/languageSelect.vue": &fstest.MapFile{Data: []byte("language select")},
	}
	now := time.Now()
	metadata := make(map[string]time.Time, len(assets))
	for name := range assets {
		metadata[name[len("ui"):]] = now
	}
	router := testRouter(t, fs.FS(assets), metadata, "beanq", ui.Ui{})
	for _, tc := range []struct {
		path string
		want int
	}{{"/", 200}, {"/src/layout/main.vue", 200}, {"/src/pages/login.vue", 200}, {"/src/pages/home.vue", 401}, {"/static/i18n.js", 200}, {"/static/locales/zh.json", 200}, {"/static/components/languageSelect.vue", 200}} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tc.path, nil)
			router.Mux.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
		})
	}
}
