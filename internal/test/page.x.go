// Managed by GoX v0.4.0

//line page.gox:1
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

package test

import (
	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

type NoBeam struct{}

type PathLens = doors.Source[Path]

func (f NoBeam) setBeam(_ PathLens) {}

type Beam struct {
	B PathLens
}

func (f *Beam) setBeam(b PathLens) {
	f.B = b
}

type Path struct {
	V Variant `/:" | s | s/:P"`
	P string
}

type Variant int

const (
	Vh Variant = iota
	Vs
	Vp
)

type Fragment interface {
	setBeam(b PathLens)
	gox.Comp
}

type Page struct {
	Source PathLens
	F Fragment
	H func(PathLens) gox.Elem
	Header string
}

func (p *Page) h1() string {
	return p.Header
}

func (p *Page) head() gox.Elem {
	if p.H == nil {
		return nil
	}
	return p.H(p.Source)
}

//line page.gox:72
func (p *Page) content() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line page.gox:73
		if p.F != nil {
//line page.gox:75
			p.F.setBeam(p.Source)

//line page.gox:77
			__e = __c.Any(p.F); if __e != nil { return }
		}
	return })
//line page.gox:79
}

//line page.gox:81
func (p *Page) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line page.gox:82
		__e = __c.Any(Document(p)); if __e != nil { return }
	return })
//line page.gox:83
}
