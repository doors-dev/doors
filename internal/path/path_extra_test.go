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

package path

import (
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/doors-dev/doors/internal/common"
	"github.com/doors-dev/doors/internal/resources"
	"github.com/evanw/esbuild/pkg/api"
)

type stubProfiles struct{}

func (stubProfiles) Options(string) api.BuildOptions {
	return api.BuildOptions{}
}

type stubSettings struct{}

func (stubSettings) Conf() *common.Conf {
	return &common.Conf{ServerCacheControl: common.DefaultCacheControl}
}

func (stubSettings) ESProfile(string) api.BuildOptions {
	return api.BuildOptions{}
}

func (stubSettings) Logger() *slog.Logger {
	return slog.Default()
}

func TestEncodeLocationValues(t *testing.T) {
	loc := Location{
		Segments: []string{"a b", "c"},
		Query:    url.Values{"tag": {"x"}},
	}
	got, err := Encode(loc)
	if err != nil {
		t.Fatal(err)
	}
	if !EqualLocation(got, loc) {
		t.Fatalf("unexpected encoded location: %#v", got)
	}

	if _, err = Encode(&loc); err == nil {
		t.Fatal("expected pointer location to use struct adapter path and fail")
	}
}

func TestGenericAdapterHelpers(t *testing.T) {
	type page struct {
		Section int `/:" | posts/:ID"`
		ID      int
		Tag     *string `query:"tag"`
	}

	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	tag := "go"
	model := page{Section: 1, ID: 42, Tag: &tag}

	loc, err := adapter.Encode(&model)
	if err != nil || loc.String() != "/posts/42?tag=go" {
		t.Fatalf("unexpected Encode result: %#v %v", loc, err)
	}
	decoded, ok := adapter.Decode(loc)
	if !ok || decoded.Section != 1 || decoded.ID != 42 {
		t.Fatalf("expected adapter to decode locations, got %#v %v", decoded, ok)
	}
}

func TestPrefixIntPathVariants(t *testing.T) {
	type Section int
	const (
		SectionView Section = iota
		SectionEdit
	)
	type page struct {
		Section Section `"/post/:ID":"view | edit"`
		ID      int
	}

	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/post/42/view"))
	if !ok {
		t.Fatal("expected prefixed view path to decode")
	}
	if decoded.Section != SectionView || decoded.ID != 42 {
		t.Fatalf("unexpected decoded view model: %#v", decoded)
	}
	decoded, ok = adapter.Decode(NewLocationFromEscapedURI("/post/42/edit"))
	if !ok {
		t.Fatal("expected prefixed edit path to decode")
	}
	if decoded.Section != SectionEdit || decoded.ID != 42 {
		t.Fatalf("unexpected decoded edit model: %#v", decoded)
	}
	encoded, err := adapter.Encode(&page{Section: SectionEdit, ID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "/post/42/edit" {
		t.Fatalf("unexpected encoded prefixed path: %q", encoded.String())
	}
	if _, ok := adapter.Decode(NewLocationFromEscapedURI("/post/42/delete")); ok {
		t.Fatal("expected unknown prefixed variant to reject")
	}
	if _, ok := adapter.Decode(NewLocationFromEscapedURI("/post/bad/view")); ok {
		t.Fatal("expected incompatible prefix parameter to reject")
	}
}

func TestUnquotedRootPrefixPathVariant(t *testing.T) {
	type page struct {
		Section int `/:"view"`
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/view"))
	if !ok {
		t.Fatal("expected unquoted root prefix path to decode")
	}
	if decoded.Section != 0 {
		t.Fatalf("unexpected decoded section: %#v", decoded)
	}
	encoded, err := adapter.Encode(&page{})
	if err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "/view" {
		t.Fatalf("unexpected encoded path: %q", encoded.String())
	}
}

func TestPrefixIntPathVariantsWithEmptyVariant(t *testing.T) {
	type page struct {
		Section int `"/post/:ID":" | edit"`
		ID      int
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/post/42"))
	if !ok {
		t.Fatal("expected empty prefixed variant to decode")
	}
	if decoded.Section != 0 || decoded.ID != 42 {
		t.Fatalf("unexpected decoded empty variant model: %#v", decoded)
	}
	encoded, err := adapter.Encode(&page{ID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "/post/42" {
		t.Fatalf("unexpected encoded empty variant path: %q", encoded.String())
	}
	encoded, err = adapter.Encode(&page{Section: 1, ID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "/post/42/edit" {
		t.Fatalf("unexpected encoded edit variant path: %q", encoded.String())
	}
}

func TestUnquotedPrefixIntPathVariants(t *testing.T) {
	type page struct {
		Section int `/users:"all | :ID/settings"`
		ID      int
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	for uri, want := range map[string]page{
		"/users/all":        {Section: 0},
		"/users/7/settings": {Section: 1, ID: 7},
	} {
		decoded, ok := adapter.Decode(NewLocationFromEscapedURI(uri))
		if !ok || *decoded != want {
			t.Fatalf("decoded %q as %#v %v, want %#v", uri, decoded, ok, want)
		}
		encoded, err := adapter.Encode(&want)
		if err != nil || encoded.String() != uri {
			t.Fatalf("encoded %#v as %q %v, want %q", want, encoded.String(), err, uri)
		}
	}
}

func TestURLValuesField(t *testing.T) {
	type page struct {
		View  int `/:"docs/:ID"`
		ID    string
		Query url.Values
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	loc := NewLocationFromEscapedURI("/docs/intro?tag=go&tag=doors&page=1")
	decoded, ok := adapter.Decode(loc)
	if !ok {
		t.Fatal("expected adapter to decode raw query values")
	}
	if decoded.View != 0 || decoded.ID != "intro" || !EqualLocation(Location{Segments: loc.Segments, Query: decoded.Query}, loc) {
		t.Fatalf("unexpected decoded model: %#v", decoded)
	}
	encoded, err := adapter.Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !EqualLocation(encoded, loc) {
		t.Fatalf("unexpected encoded location: %#v", encoded)
	}

	type mixed struct {
		View  int `/:""`
		Query url.Values
		Tag   string `query:"tag"`
	}
	if _, err := GetModelAdapter[mixed](); err == nil {
		t.Fatal("expected raw query values and query tags to conflict")
	}
}

func TestDecodeBranchFallbackDoesNotLeakMutations(t *testing.T) {
	type page struct {
		Section int `/posts:":ID/edit | :Slug"`
		ID      int
		Slug    string
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/posts/42"))
	if !ok {
		t.Fatal("expected slug branch to decode after id branch rejects the missing edit segment")
	}
	if decoded.Section != 1 || decoded.ID != 0 || decoded.Slug != "42" {
		t.Fatalf("unexpected decoded fallback model: %#v", decoded)
	}
}

func TestMultiplePathFieldsDecode(t *testing.T) {
	type page struct {
		Post int `"/posts/:ID":"view | edit"`
		List int `/:"posts | posts/:Slug | posts/:Slug/edit"`
		ID   int
		Slug string
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/posts/42/edit"))
	if !ok || decoded.Post != 1 || decoded.List != -1 || decoded.ID != 42 || decoded.Slug != "" {
		t.Fatalf("expected first matching path field to win, got %#v %v", decoded, ok)
	}
	decoded, ok = adapter.Decode(NewLocationFromEscapedURI("/posts/hello"))
	if !ok || decoded.Post != -1 || decoded.List != 1 || decoded.Slug != "hello" {
		t.Fatalf("expected second path field to decode, got %#v %v", decoded, ok)
	}
	decoded, ok = adapter.Decode(NewLocationFromEscapedURI("/posts/42"))
	if !ok || decoded.Post != -1 || decoded.List != 1 || decoded.ID != 0 || decoded.Slug != "42" {
		t.Fatalf("expected fallthrough to second path field without first prefix capture, got %#v %v", decoded, ok)
	}
	decoded, ok = adapter.Decode(NewLocationFromEscapedURI("/users/7"))
	if ok || decoded.Post != -1 || decoded.List != -1 {
		t.Fatalf("expected unmatched path to reject with every path field -1, got %#v %v", decoded, ok)
	}
}

func TestMultiplePathFieldsEncode(t *testing.T) {
	type page struct {
		Docs    int `/docs:"intro | :Slug"`
		License int `/license:"mit | apache"`
		Slug    string
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	for uri, model := range map[string]page{
		"/license/apache": {Docs: -1, License: 1},
		"/docs/guide":     {Docs: 1, License: 0, Slug: "guide"},
		"/docs/intro":     {License: 1},
	} {
		encoded, err := adapter.Encode(&model)
		if err != nil || encoded.String() != uri {
			t.Fatalf("encoded %#v as %q %v, want %q", model, encoded.String(), err, uri)
		}
	}
	if _, err := adapter.Encode(&page{Docs: -1, License: -1}); err == nil {
		t.Fatal("expected model with every path field -1 to fail encoding")
	}
	if _, err := adapter.Encode(&page{Docs: 2}); err == nil {
		t.Fatal("expected missing variant to fail encoding instead of falling through")
	}
	if _, err := adapter.Encode(&page{Docs: -2}); err == nil {
		t.Fatal("expected negative variant to fail encoding")
	}
}

func TestDecodeSwallowsQueryErrors(t *testing.T) {
	type page struct {
		View int `/:""`
		Page int `query:"page"`
	}
	adapter, err := GetModelAdapter[page]()
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := adapter.Decode(NewLocationFromEscapedURI("/?page=bad"))
	if !ok {
		t.Fatal("expected path decode to succeed despite bad query value")
	}
	if decoded.View != 0 || decoded.Page != 0 {
		t.Fatalf("unexpected decoded model with bad query: %#v", decoded)
	}
}

func TestLocationHelpers(t *testing.T) {
	loc := Location{
		Segments: []string{"docs", "hello world"},
		Query:    url.Values{"tag": {"x", "y"}},
	}
	if loc.Path() != "/docs/hello%20world" {
		t.Fatalf("unexpected path: %q", loc.Path())
	}
	if loc.String() != "/docs/hello%20world?tag=x&tag=y" {
		t.Fatalf("unexpected location string: %q", loc.String())
	}
	if !EqualLocation(loc, loc) {
		t.Fatal("expected location to equal itself")
	}
	if EqualLocation(loc, Location{Segments: []string{"docs"}}) {
		t.Fatal("expected different locations to compare false")
	}

	decoded := NewLocationFromEscapedURI("/docs/hello%20world?tag=x")
	if decoded.Segments[1] != "hello world" || decoded.Query.Get("tag") != "x" {
		t.Fatalf("unexpected decoded location: %#v", decoded)
	}

	invalid := NewLocationFromEscapedURI("/%zz")
	if len(invalid.Segments) != 0 {
		t.Fatalf("expected invalid URI parse to return empty location, got %#v", invalid)
	}
}

func TestLocationJSONRoundTrip(t *testing.T) {
	loc := Location{
		Segments: []string{"docs", "hello world"},
		Query:    url.Values{"tag": {"x", "y"}},
	}
	b, err := json.Marshal(loc)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"segments":["docs","hello world"],"query":{"tag":["x","y"]}}` {
		t.Fatalf("unexpected json: %s", b)
	}
	var decoded Location
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if !EqualLocation(loc, decoded) {
		t.Fatalf("round trip mismatch: %#v", decoded)
	}

	b, err = json.Marshal(Location{})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"segments":[],"query":{}}` {
		t.Fatalf("unexpected zero location json: %s", b)
	}
	var zero Location
	if err := json.Unmarshal(b, &zero); err != nil {
		t.Fatal(err)
	}
	if !EqualLocation(Location{}, zero) {
		t.Fatalf("zero round trip mismatch: %#v", zero)
	}
}

func TestPathMakerAndMatch(t *testing.T) {
	pm := NewPathMaker("__Host-", "blue", "")
	if pm.ID() != "blue" {
		t.Fatalf("unexpected id: %q", pm.ID())
	}
	if pm.Prefix() != "/~/blue" {
		t.Fatalf("unexpected prefix: %q", pm.Prefix())
	}
	if pm.SessionCookie() != "__Host-blue" {
		t.Fatalf("unexpected session cookie: %q", pm.SessionCookie())
	}

	hookPath := pm.Hook("inst1", 20, "file.txt")
	req := httptest.NewRequest("GET", hookPath, nil)
	req.Header.Set("D0-Track", "7")
	match, ok := pm.Match(req)
	if !ok {
		t.Fatal("expected hook path to match")
	}
	hook, ok := match.Hook()
	if !ok || hook.Instance != "inst1" || hook.Hook != 20 || hook.Track != 7 {
		t.Fatalf("unexpected hook match: %#v", hook)
	}

	registry := resources.NewRegistry(stubSettings{})
	res, err := registry.Static(resources.StaticBytes{Content: []byte("hello")}, "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	resourcePath := pm.Resource(res, "hello.txt")
	match, ok = pm.Match(httptest.NewRequest("GET", resourcePath, nil))
	if !ok {
		t.Fatal("expected resource path to match")
	}
	id, ok := match.Resource()
	if !ok || id != res.ID() {
		t.Fatalf("unexpected resource match: %q", id)
	}

	match, ok = pm.Match(httptest.NewRequest("GET", pm.Prefix()+"/s/inst1", nil))
	if !ok {
		t.Fatal("expected sync path to match")
	}
	instanceID, ok := match.Sync()
	if !ok || instanceID != "inst1" {
		t.Fatalf("unexpected sync match: %q", instanceID)
	}

	match, ok = pm.Match(httptest.NewRequest("GET", pm.Prefix()+"/u/inst1/docs/guide?tag=x", nil))
	if !ok {
		t.Fatal("expected undo path to match")
	}
	undo, ok := match.Undo()
	if !ok || undo.Instance != "inst1" || undo.Location.String() != "/docs/guide?tag=x" {
		t.Fatalf("unexpected undo match: %#v", undo)
	}

	match, ok = pm.Match(httptest.NewRequest("POST", pm.Prefix()+"/t/inst1", nil))
	if !ok {
		t.Fatal("expected tab state path to match")
	}
	instanceID, ok = match.TabState()
	if !ok || instanceID != "inst1" {
		t.Fatalf("unexpected tab state match: %q", instanceID)
	}
	if _, ok := match.Hook(); ok {
		t.Fatal("expected tab state match not to be a hook match")
	}
	if _, ok := pm.Match(httptest.NewRequest("POST", pm.Prefix()+"/t/inst1/extra", nil)); ok {
		t.Fatal("expected tab state path with trailing segment to fail matching")
	}

	badTrack := httptest.NewRequest("GET", hookPath, nil)
	badTrack.Header.Set("D0-Track", "bad")
	if _, ok := pm.Match(badTrack); ok {
		t.Fatal("expected bad hook track to fail matching")
	}
	match, ok = pm.Match(httptest.NewRequest("GET", hookPath+"?t=7", nil))
	if !ok {
		t.Fatal("expected hook path with query to match")
	}
	hook, ok = match.Hook()
	if !ok || hook.Track != 0 {
		t.Fatalf("expected query not to set hook track: %#v", hook)
	}
	if _, ok := pm.Match(httptest.NewRequest("GET", "/not-system/h/inst1/20", nil)); ok {
		t.Fatal("expected non-system prefix to fail matching")
	}

	altHook := httptest.NewRequest("GET", "/~/other/h/inst1/20", nil)
	altHook.Header.Set("D0-Track", "3")
	match, ok = pm.Match(altHook)
	if !ok {
		t.Fatal("expected hook path with alternate server segment to match")
	}
	hook, ok = match.Hook()
	if !ok || hook.Instance != "inst1" || hook.Hook != 20 || hook.Track != 3 {
		t.Fatalf("unexpected hook match with alternate segment: %#v", hook)
	}
}

func TestHookMatchPath(t *testing.T) {
	pm := NewPathMaker("__Host-", "blue", "")
	cases := []struct {
		name    string
		target  string
		path    string
		rawPath string
	}{
		{"no tail", pm.Prefix() + "/h/inst1/20", "/", ""},
		{"query only", pm.Prefix() + "/h/inst1/20?x=1", "/", ""},
		{"trailing slash", pm.Prefix() + "/h/inst1/20/", "/", ""},
		{"nested tail", pm.Prefix() + "/h/inst1/20/a/b", "/a/b", ""},
		{"tail with query", pm.Prefix() + "/h/inst1/20/a/b?x=1&y=2", "/a/b", ""},
		{"escaped segment", pm.Prefix() + "/h/inst1/20/a%2Fb/c", "/a/b/c", "/a%2Fb/c"},
		{"double slash tail", pm.Prefix() + "/h/inst1/20//users/42", "//users/42", ""},
		{"double slash only", pm.Prefix() + "/h/inst1/20//", "//", ""},
		{"inner double slash", pm.Prefix() + "/h/inst1/20/a//b", "/a//b", ""},
		{"dot segments", pm.Prefix() + "/h/inst1/20/a/../x", "/a/../x", ""},
		{"named hook", pm.Hook("inst1", 20, "report.pdf"), "/report.pdf", ""},
		{"named hook with space", pm.Hook("inst1", 20, "my report.pdf"), "/my report.pdf", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			match, ok := pm.Match(httptest.NewRequest("GET", c.target, nil))
			if !ok {
				t.Fatalf("expected %q to match", c.target)
			}
			hook, ok := match.Hook()
			if !ok {
				t.Fatalf("expected %q to be a hook match", c.target)
			}
			if hook.Instance != "inst1" || hook.Hook != 20 || hook.Track != 0 {
				t.Fatalf("unexpected hook match: %#v", hook)
			}
			if want := pm.Prefix() + "/h/inst1/20"; hook.Prefix != want {
				t.Fatalf("unexpected hook prefix: got %q, want %q", hook.Prefix, want)
			}
			if hook.Path != c.path || hook.RawPath != c.rawPath {
				t.Fatalf("unexpected hook path: got (%q, %q), want (%q, %q)", hook.Path, hook.RawPath, c.path, c.rawPath)
			}
		})
	}
	if _, ok := pm.Match(httptest.NewRequest("GET", pm.Prefix()+"/h/inst1/20a", nil)); ok {
		t.Fatal("expected hook id with trailing letters to fail matching")
	}
}

func TestPathValidationErrors(t *testing.T) {
	type boolPath struct {
		Home bool `/:"home"`
	}
	if _, err := GetModelAdapter[boolPath](); err == nil {
		t.Fatal("expected bool path field to fail")
	}

	type twoPathTags struct {
		Section int `/docs:"intro" /license:"mit"`
	}
	if _, err := GetModelAdapter[twoPathTags](); err == nil {
		t.Fatal("expected two path tags on one field to fail")
	}

	type stringPath struct {
		Section string `path:"/docs | /license"`
	}
	if _, err := GetModelAdapter[stringPath](); err == nil {
		t.Fatal("expected non-int path field to fail")
	}

	type unexportedPath struct {
		view int `/:""`
	}
	if _, err := GetModelAdapter[unexportedPath](); err == nil {
		t.Fatal("expected unexported path field to fail")
	}

	type markerCaptureCollision struct {
		Section int `path:"/:Section"`
	}
	if _, err := GetModelAdapter[markerCaptureCollision](); err == nil {
		t.Fatal("expected path marker field to not be available as a path capture")
	}

	type optionalNotLast struct {
		V  int `/:"docs/:ID?/tail"`
		ID *string
	}
	if _, err := GetModelAdapter[optionalNotLast](); err == nil {
		t.Fatal("expected optional non-last segment error")
	}

	type multiNotLast struct {
		V    int `/:"docs/:Rest+/tail"`
		Rest []string
	}
	if _, err := GetModelAdapter[multiNotLast](); err == nil {
		t.Fatal("expected multi non-last segment error")
	}

	type optionalNonPtr struct {
		V  int `/:"docs/:ID?"`
		ID string
	}
	if _, err := GetModelAdapter[optionalNonPtr](); err == nil {
		t.Fatal("expected optional non-pointer error")
	}

	type requiredPtr struct {
		V  int `/:"docs/:ID"`
		ID *string
	}
	if _, err := GetModelAdapter[requiredPtr](); err == nil {
		t.Fatal("expected required pointer error")
	}

	type tailStar struct {
		V    int `/:"docs/:Rest*"`
		Rest []string
	}
	decoded, _ := testPath[tailStar](t, "/docs", true)
	if len(decoded.Rest) != 0 {
		t.Fatalf("expected empty optional tail, got %#v", decoded.Rest)
	}
	decoded, _ = testPath[tailStar](t, "/docs/a/b", true)
	if len(decoded.Rest) != 2 || decoded.Rest[0] != "a" || decoded.Rest[1] != "b" {
		t.Fatalf("unexpected optional tail capture: %#v", decoded.Rest)
	}
}
