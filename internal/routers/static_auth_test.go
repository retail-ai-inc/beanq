package routers

import (
	"context"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

func TestManagementUIComponentsRequireAuthentication(t *testing.T) {
	assets := fstest.MapFS{
		"ui/index.html":          &fstest.MapFile{Data: []byte("index")},
		"ui/src/layout/main.vue": &fstest.MapFile{Data: []byte("main")},
		"ui/src/pages/login.vue": &fstest.MapFile{Data: []byte("login")},
		"ui/src/pages/home.vue":  &fstest.MapFile{Data: []byte("home")},
	}
	now := time.Now()
	router := RouterList(fs.FS(assets), map[string]time.Time{"/index.html": now, "/src/layout/main.vue": now, "/src/pages/login.vue": now, "/src/pages/home.vue": now}, nil, nil, nil, "beanq", ui.Ui{})
	for _, tc := range []struct {
		path string
		want int
	}{{"/", 200}, {"/src/layout/main.vue", 200}, {"/src/pages/login.vue", 200}, {"/src/pages/home.vue", 401}} {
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
