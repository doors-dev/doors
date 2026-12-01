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

package door

import (
	"strconv"
	"testing"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/doors/internal/test"
	"github.com/doors-dev/gox"
	"github.com/go-rod/rod"
)

func bodyShape(page *rod.Page) string {
	return page.MustEval(`() => {
		const tags = Array.from(document.documentElement.children).map(el => el.localName)
		const stubs = document.querySelectorAll("d0-b").length
		return tags.join(" ") + " stubs=" + stubs
	}`).Str()
}

func expectBodyShape(t *testing.T, page *rod.Page, want string) {
	t.Helper()
	if got := bodyShape(page); got != want {
		t.Fatalf("document shape %q, want %q", got, want)
	}
}

func TestDoorBodyEffect(t *testing.T) {
	bro := test.NewPathBro(browser, func(test.PathLens) gox.Comp {
		return &BodyEffectPage{count: doors.NewSource(0)}
	})
	page := bro.Page(t, "/")
	defer bro.Close()
	defer page.Close()

	expectBodyShape(t, page, "head body stubs=0")
	test.TestContent(t, page, "#count", "0")
	for i := range 3 {
		test.Click(t, page, "#count")
		want := strconv.Itoa(i + 1)
		test.TestContent(t, page, "body > #count", want)
		test.TestContent(t, page, "body #bind", want)
		test.TestClass(t, page, "body", "app")
		test.TestAttr(t, page, "body", "data-quote", `a "b" <c>`)
		expectBodyShape(t, page, "head body stubs=0")
	}
}

func TestDoorBodySwap(t *testing.T) {
	bro := test.NewPathBro(browser, func(test.PathLens) gox.Comp {
		return &BodySwapPage{}
	})
	page := bro.Page(t, "/")
	defer bro.Close()
	defer page.Close()

	test.TestContent(t, page, "body > #in-body", "body")
	for range 2 {
		for _, to := range []struct{ name, shape string }{
			{"tag", "head main stubs=0"},
			{"plain", "head d0-r stubs=0"},
		} {
			test.Click(t, page, "#to-"+to.name)
			test.TestContent(t, page, "#in-"+to.name, to.name)
			expectBodyShape(t, page, to.shape)
			test.Click(t, page, "#to-body")
			test.TestContent(t, page, "body > #in-body", "body")
			test.TestClass(t, page, "body", "app")
			expectBodyShape(t, page, "head body stubs=0")
		}
	}
}
