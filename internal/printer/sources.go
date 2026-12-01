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

package printer

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/doors-dev/doors/internal/resources"
	"github.com/doors-dev/gox"
)

// SourceHandler is app-owned content that Doors serves under a generated src or
// href URL.
type SourceHandler interface {
	gox.Modify
	Handler() HandlerFunc
}

// SourceStatic is content Doors reads up front.
type SourceStatic interface {
	SourceHandler
	StaticEntry(key string) resources.StaticEntry
	scriptEntry(inline bool, ts bool, key string) resources.ScriptEntry
	styleEntry(key string) resources.StyleEntry
}

// SourceFS serves the file at Entry from FS.
type SourceFS struct {
	FS    fs.FS
	Entry string
}

func (s SourceFS) Handler() HandlerFunc {
	return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
		http.ServeFileFS(w, r, s.FS, s.Entry)
		return false
	}
}

func (s SourceFS) StaticEntry(key string) resources.StaticEntry {
	return resources.StaticFS{
		FS:   s.FS,
		Path: s.Entry,
		Key:  key,
	}
}

func (s SourceFS) scriptEntry(inline bool, ts bool, key string) resources.ScriptEntry {
	if inline {
		return resources.ScriptInlineFS{
			FS:   s.FS,
			Path: s.Entry,
			Key:  key,
		}
	}
	return resources.ScriptFS{
		FS:   s.FS,
		Path: s.Entry,
		Key:  key,
	}
}

func (s SourceFS) styleEntry(key string) resources.StyleEntry {
	return resources.StyleFS{
		FS:   s.FS,
		Path: s.Entry,
		Key:  key,
	}
}

func (s SourceFS) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceStatic = SourceFS{}

// SourceLocalFS serves one file from the local filesystem by path.
type SourceLocalFS string

func (s SourceLocalFS) Handler() HandlerFunc {
	return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
		http.ServeFile(w, r, string(s))
		return false
	}
}

func (s SourceLocalFS) StaticEntry(key string) resources.StaticEntry {
	return resources.StaticPath{
		Path: string(s),
		Key:  key,
	}
}

func (s SourceLocalFS) scriptEntry(inline bool, ts bool, key string) resources.ScriptEntry {
	if inline {
		return resources.ScriptInlinePath{
			Path: string(s),
			Key:  key,
		}
	}
	return resources.ScriptPath{
		Path: string(s),
		Key:  key,
	}
}

func (s SourceLocalFS) styleEntry(key string) resources.StyleEntry {
	return resources.StylePath{
		Path: string(s),
		Key:  key,
	}
}

func (s SourceLocalFS) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceStatic = SourceLocalFS("")

// SourceBytes serves bytes held in memory.
type SourceBytes []byte

func (s SourceBytes) Handler() HandlerFunc {
	return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
		_, _ = w.Write(s)
		return false
	}
}

func (s SourceBytes) StaticEntry(key string) resources.StaticEntry {
	return resources.StaticBytes{
		Content: s,
		Key:     key,
	}
}

func (s SourceBytes) scriptEntry(inline bool, ts bool, key string) resources.ScriptEntry {
	kind := resources.KindJS
	if ts {
		kind = resources.KindTS
	}
	if inline {
		return resources.ScriptInlineBytes{
			Content: s,
			Kind:    kind,
			Key:     key,
		}
	}
	return resources.ScriptBytes{
		Content: s,
		Kind:    kind,
		Key:     key,
	}
}

func (s SourceBytes) styleEntry(key string) resources.StyleEntry {
	return resources.StyleBytes{
		Content: s,
		Key:     key,
	}
}

func (s SourceBytes) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceStatic = SourceBytes(nil)

// SourceHook serves a resource from a handler.
//
// Requests are handled concurrently. Return true to stop serving the resource
// after that request, false to keep it available. The request body is not
// limited by ServerRequestBodyLimit.
type SourceHook func(ctx context.Context, w http.ResponseWriter, r *http.Request) bool

func (s SourceHook) Handler() HandlerFunc {
	return HandlerFunc(s)
}

func (s SourceHook) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceHandler = SourceHook(nil)

// SourceProxy serves a resource by reverse-proxying requests to a URL.
//
// If the URL cannot be parsed, requests fail with status 500.
type SourceProxy string

func (s SourceProxy) Handler() HandlerFunc {
	target, err := url.Parse(string(s))
	if err != nil {
		return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
			http.Error(w, "invalid proxy source", http.StatusInternalServerError)
			return false
		}
	}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			outURL := *target
			r.Out.URL = &outURL
			r.Out.Host = target.Host
		},
	}
	return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
		proxy.ServeHTTP(w, r)
		return false
	}
}

func (s SourceProxy) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceHandler = SourceProxy("")

// SourceString serves string content held in memory.
type SourceString string

func (s SourceString) Handler() HandlerFunc {
	return func(_ context.Context, w http.ResponseWriter, r *http.Request) bool {
		_, _ = w.Write([]byte(s))
		return false
	}
}

func (s SourceString) StaticEntry(key string) resources.StaticEntry {
	return resources.StaticString{
		Content: string(s),
		Key:     key,
	}
}

func (s SourceString) scriptEntry(inline bool, ts bool, key string) resources.ScriptEntry {
	kind := resources.KindJS
	if ts {
		kind = resources.KindTS
	}
	if inline {
		return resources.ScriptInlineString{
			Content: string(s),
			Kind:    kind,
			Key:     key,
		}
	}
	return resources.ScriptString{
		Content: string(s),
		Kind:    kind,
		Key:     key,
	}
}

func (s SourceString) styleEntry(key string) resources.StyleEntry {
	return resources.StyleString{
		Content: string(s),
		Key:     key,
	}
}

func (s SourceString) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

var _ SourceStatic = SourceString("")

// SourceExternal is a URL the browser loads directly from another host.
//
// Doors writes the URL unchanged. It adds the host to the generated
// Content-Security-Policy only for script tags and stylesheet or modulepreload
// links.
type SourceExternal string

func (s SourceExternal) Output(w io.Writer) error {
	_, err := io.WriteString(w, string(s))
	return err
}

var _ gox.Output = SourceExternal("")

func (s SourceExternal) Modify(_ context.Context, tag string, attrs gox.Attrs) error {
	return ModifySource(tag, attrs, s)
}

// HandlerFunc serves a resource request. Returning true stops serving the
// resource after that request.
type HandlerFunc = func(ctx context.Context, w http.ResponseWriter, r *http.Request) bool

// HandlerSimpleFunc serves a resource request and keeps the resource available
// for later requests.
type HandlerSimpleFunc = func(w http.ResponseWriter, r *http.Request)

// ModifySource sets src or href on tag to src.
func ModifySource(tag string, attrs gox.Attrs, src any) error {
	switch true {
	case strings.EqualFold(tag, "a"),
		strings.EqualFold(tag, "area"),
		strings.EqualFold(tag, "base"),
		strings.EqualFold(tag, "link"):
		attrs.Get("href").Set(src)
		return nil
	case strings.EqualFold(tag, "audio"),
		strings.EqualFold(tag, "embed"),
		strings.EqualFold(tag, "iframe"),
		strings.EqualFold(tag, "img"),
		strings.EqualFold(tag, "input"),
		strings.EqualFold(tag, "script"),
		strings.EqualFold(tag, "source"),
		strings.EqualFold(tag, "track"),
		strings.EqualFold(tag, "video"):
		attrs.Get("src").Set(src)
		return nil
	default:
		return fmt.Errorf("resource sources are not supported on <%s>", tag)
	}
}
