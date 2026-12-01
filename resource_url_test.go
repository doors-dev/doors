// Copyright 2026 doors dev LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package doors

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/doors-dev/gox"
)

var resourceURLRegexp = regexp.MustCompile(`res:([^;]+);same:(\w+);err:(\w+)`)

func newResourceURLApp() App {
	return NewApp(func(context.Context, Request) gox.Comp {
		return gox.Elem(func(cur gox.Cursor) error {
			ctx := cur.Context()
			url, err := ResourceBytes([]byte("export const a = 1")).ContentType("text/javascript").Cache().URL(ctx)
			if err != nil {
				return err
			}
			again, err := ResourceBytes([]byte("export const a = 1")).ContentType("text/javascript").Cache().URL(ctx)
			if err != nil {
				return err
			}
			_, missing := ResourceLocalFS("no/such/file.js").ContentType("text/javascript").Cache().URL(ctx)
			return headTag(cur, "html", func() error {
				return headTag(cur, "body", func() error {
					return cur.Text(fmt.Sprintf("res:%s;same:%t;err:%t", url, url == again, missing != nil))
				})
			})
		})
	},
		WithConf(Conf{ServerSessionCookieNoSecure: true, InstanceConnectTimeout: time.Minute, ServerCacheControl: "public, max-age=60"}),
		WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
	)
}

// TestResourceCacheURL serves a static resource from a cached URL that any client can load.
func TestResourceCacheURL(t *testing.T) {
	srv := headServer(t, newResourceURLApp(), false)
	_, body := headDo(t, headClient(t, srv, true), http.MethodGet, srv.URL+"/", false)
	m := resourceURLRegexp.FindSubmatch(body)
	if m == nil {
		t.Fatalf("no resource URL in page body %q", body)
	}
	url := string(m[1])
	if string(m[2]) != "true" {
		t.Fatal("expected the same content to give the same URL")
	}
	if string(m[3]) != "true" {
		t.Fatal("expected an error for a missing file")
	}
	c := headClient(t, srv, false)
	for _, uri := range []string{url, url + ".app.js"} {
		resp, got := headDo(t, c, http.MethodGet, srv.URL+uri, false)
		if resp.StatusCode != http.StatusOK || string(got) != "export const a = 1" {
			t.Fatalf("%s: status %d, body %q", uri, resp.StatusCode, got)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "text/javascript" {
			t.Fatalf("%s: content type %q", uri, ct)
		}
		if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=60" {
			t.Fatalf("%s: cache control %q", uri, cc)
		}
	}
}

type countFS struct {
	fs.FS
	opens *atomic.Int32
}

func (c countFS) Open(name string) (fs.File, error) {
	c.opens.Add(1)
	return c.FS.Open(name)
}

// With a Key, a file is read for its first build only, and the key alone tells apart two contents of one kind.
func TestResourceKey(t *testing.T) {
	files := fstest.MapFS{
		"a.js":  {Data: []byte("console.log(1)")},
		"a.css": {Data: []byte("a { color: red }")},
	}
	chains := map[string]func(ResourceStatic, string) ServedResource{
		"asset":   func(r ResourceStatic, k string) ServedResource { return r.Key(k).ContentType("text/css").Cache() },
		"script":  func(r ResourceStatic, k string) ServedResource { return r.Script().Key(k).Module() },
		"private": func(r ResourceStatic, k string) ServedResource { return r.Script().Key(k).Private() },
		"raw":     func(r ResourceStatic, k string) ServedResource { return r.Script().Key(k).Raw() },
		"style":   func(r ResourceStatic, k string) ServedResource { return r.Style().Key(k) },
		"rawkey":  func(r ResourceStatic, k string) ServedResource { return r.Style().Raw().Key(k) },
	}
	check := func(ctx context.Context, name string, chain func(ResourceStatic, string) ServedResource) error {
		var opens atomic.Int32
		file, one, two := "a.css", "a{top:1px}", "a{top:2px}"
		if name == "script" || name == "private" || name == "raw" {
			file, one, two = "a.js", "console.log(1)", "console.log(2)"
		}
		keyed := chain(ResourceFS(countFS{files, &opens}, file), name)
		if _, err := keyed.URL(ctx); err != nil {
			return err
		}
		built := opens.Load()
		for range 3 {
			if _, err := keyed.URL(ctx); err != nil {
				return err
			}
		}
		if built == 0 || opens.Load() != built {
			return fmt.Errorf("expected reads for the first build only, got %d then %d", built, opens.Load())
		}
		if name == "private" {
			return nil
		}
		var urls []string
		for _, c := range [][2]string{{one, "s"}, {two, "s"}, {two, "t"}, {two, ""}} {
			url, err := chain(ResourceString(c[0]), c[1]).URL(ctx)
			if err != nil {
				return err
			}
			urls = append(urls, url)
		}
		if urls[0] != urls[1] || urls[0] == urls[2] || urls[2] != urls[3] {
			return fmt.Errorf("unexpected URLs %q", urls)
		}
		return nil
	}
	for name, chain := range chains {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			app := NewApp(func(ctx context.Context, _ Request) gox.Comp {
				return gox.Elem(func(cur gox.Cursor) error {
					done <- check(cur.Context(), name, chain)
					return headTag(cur, "html", func() error { return nil })
				})
			}, WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
			srv := headServer(t, app, false)
			headDo(t, headClient(t, srv, true), http.MethodGet, srv.URL+"/", false)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
	t.Run("UseResource", func(t *testing.T) {
		var opens atomic.Int32
		app := newResourceURLApp()
		app.Use(UseResource("/a.css", ResourceFS(countFS{files, &opens}, "a.css").Style().Key("k")))
		srv := headServer(t, app, false)
		for range 3 {
			if resp, body := headDo(t, headClient(t, srv, false), http.MethodGet, srv.URL+"/a.css", false); resp.StatusCode != http.StatusOK || string(body) != "a{color:red}" {
				t.Fatalf("status %d, body %q", resp.StatusCode, body)
			}
		}
		if n := opens.Load(); n != 1 {
			t.Fatalf("expected one read, got %d", n)
		}
	})
}
