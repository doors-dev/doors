// Managed by GoX v0.4.0

//line body_fragments.gox:1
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
	"context"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

type BodyEffectPage struct {
	count doors.Source[int]
}

func (p *BodyEffectPage) inc(ctx context.Context, _ doors.RequestEvent[doors.PointerEvent]) bool {
	p.count.Mutate(ctx, func(n int) int {
		return n + 1
	})
	return false
}

//line body_fragments.gox:35
func (p *BodyEffectPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Raw("<!doctype html>"); if __e != nil { return }
		__e = __c.Init("html"); if __e != nil { return }
		{
//line body_fragments.gox:37
			__e = __c.Set("lang", "en"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("head"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("title"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Text("body"); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line body_fragments.gox:41
			__e = (new(doors.Door)).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
				ctx := __c.Context(); _ = ctx
				__e = __c.Init("body"); if __e != nil { return }
				{
//line body_fragments.gox:41
					__e = __c.Set("class", "app"); if __e != nil { return }
//line body_fragments.gox:41
					__e = __c.Set("data-quote", `a "b" <c>`); if __e != nil { return }
//line body_fragments.gox:41
					__e = __c.Modify(doors.AClick{On: p.inc}); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line body_fragments.gox:43
					n, _ := p.count.Effect(ctx)

					__e = __c.Init("p"); if __e != nil { return }
					{
//line body_fragments.gox:45
						__e = __c.Set("id", "count"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line body_fragments.gox:45
						__e = __c.Any(n); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
//line body_fragments.gox:46
					__e = __c.Any(p.count.Bind(func(n int) gox.Elem {
				return gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("p"); if __e != nil { return }
					{
//line body_fragments.gox:47
						__e = __c.Set("id", "bind"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line body_fragments.gox:47
						__e = __c.Any(n); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })
//line body_fragments.gox:48
			})); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			return })); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line body_fragments.gox:51
}

type BodySwapPage struct {
	door doors.Door
}

func (p *BodySwapPage) swap(to func() gox.Elem) doors.AClick {
	return doors.AClick{
		On: func(ctx context.Context, _ doors.RequestEvent[doors.PointerEvent]) bool {
			p.door.Outer(ctx, to())
			return false
		},
	}
}

//line body_fragments.gox:66
func (p *BodySwapPage) body() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("body"); if __e != nil { return }
		{
//line body_fragments.gox:67
			__e = __c.Set("class", "app"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("p"); if __e != nil { return }
			{
//line body_fragments.gox:68
				__e = __c.Set("id", "in-body"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("body"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("button"); if __e != nil { return }
			{
//line body_fragments.gox:69
				__e = __c.Set("id", "to-tag"); if __e != nil { return }
//line body_fragments.gox:69
				__e = __c.Modify(p.swap(p.tag)); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("tag"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("button"); if __e != nil { return }
			{
//line body_fragments.gox:70
				__e = __c.Set("id", "to-plain"); if __e != nil { return }
//line body_fragments.gox:70
				__e = __c.Modify(p.swap(p.plain)); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("plain"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line body_fragments.gox:72
}

//line body_fragments.gox:74
func (p *BodySwapPage) tag() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("main"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("p"); if __e != nil { return }
			{
//line body_fragments.gox:76
				__e = __c.Set("id", "in-tag"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("tag"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
			__e = __c.Init("button"); if __e != nil { return }
			{
//line body_fragments.gox:77
				__e = __c.Set("id", "to-body"); if __e != nil { return }
//line body_fragments.gox:77
				__e = __c.Modify(p.swap(p.body)); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Text("body"); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line body_fragments.gox:79
}

//line body_fragments.gox:81
func (p *BodySwapPage) plain() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
		__e = __c.Init("p"); if __e != nil { return }
		{
//line body_fragments.gox:82
			__e = __c.Set("id", "in-plain"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Text("plain"); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("button"); if __e != nil { return }
		{
//line body_fragments.gox:83
			__e = __c.Set("id", "to-body"); if __e != nil { return }
//line body_fragments.gox:83
			__e = __c.Modify(p.swap(p.body)); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Text("body"); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line body_fragments.gox:84
}

//line body_fragments.gox:86
func (p *BodySwapPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line body_fragments.gox:88
		p.door.Outer(ctx, p.body())

		__e = __c.Raw("<!doctype html>"); if __e != nil { return }
		__e = __c.Init("html"); if __e != nil { return }
		{
//line body_fragments.gox:91
			__e = __c.Set("lang", "en"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("head"); if __e != nil { return }
			{
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("title"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
					__e = __c.Text("body"); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line body_fragments.gox:95
			__e = __c.Any(&p.door); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line body_fragments.gox:97
}
