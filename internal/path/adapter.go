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
	"fmt"
	"log/slog"
	"net/url"
	"reflect"
	"sync"

	"github.com/doors-dev/doors/internal/common"
	"github.com/go-playground/form/v4"
)

type modelAdapters sync.Map

var adapters modelAdapters

func (a *modelAdapters) get(t reflect.Type) (adapter, bool) {
	entry, ok := (*sync.Map)(a).Load(t)
	if !ok {
		return adapter{}, false
	}
	return entry.(adapter), true
}

func (a *modelAdapters) set(t reflect.Type, ad adapter) {
	(*sync.Map)(a).Store(t, ad)
}

func Encode(m any) (Location, error) {
	switch m := (any)(m).(type) {
	case Location:
		return m, nil
	case Encoder:
		return m.Encode()
	}
	adapter, err := get(m)
	if err != nil {
		return Location{}, err
	}
	return adapter.encode(m)
}

func GetModelAdapter[M any]() (ModelAdapter[M], error) {
	adapter, err := get(new(M))
	if err != nil {
		return ModelAdapter[M]{}, err
	}
	return (ModelAdapter[M])(adapter), nil
}

func get(sample any) (adapter, error) {
	t := reflect.TypeOf(sample)
	if t == nil {
		return adapter{}, fmt.Errorf("%w: not a struct", common.ErrPathModel)
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return adapter{}, fmt.Errorf("%w: not a struct", common.ErrPathModel)
	}
	adapter, ok := adapters.get(t)
	if ok {
		return adapter, nil
	}
	adapter, err := adapterBuilder{
		sample:     sample,
		fields:     make(map[string]field),
		queryField: -1,
	}.build()
	if err != nil {
		return adapter, err
	}
	adapters.set(t, adapter)
	return adapter, nil
}

type Encoder interface {
	// Encode returns the location the model points to.
	Encode() (Location, error)
}

type AnyModelAdapter interface {
	EncodeAny(any) (Location, error, bool)
}

type ModelAdapter[M any] adapter

func (ma ModelAdapter[M]) Decode(l Location) (*M, bool) {
	m := new(M)
	ok := (adapter)(ma).decode(l, m)
	return m, ok
}

func (ma ModelAdapter[M]) Encode(m *M) (Location, error) {
	return (adapter)(ma).encode(m)
}

type adapter struct {
	groups     []pathGroup
	queryField int
}

type pathGroup struct {
	marker   int
	prefix   *branch
	branches []branch
}

func (a adapter) decode(l Location, ref any) bool {
	v := reflect.ValueOf(ref).Elem()
	for _, g := range a.groups {
		v.Field(g.marker).SetInt(-1)
	}
	for _, g := range a.groups {
		segments := l.Segments
		var prefixMutations []func()
		if g.prefix != nil {
			var ok bool
			if prefixMutations, ok = g.prefix.decode(v, segments); !ok {
				continue
			}
			segments = segments[g.prefix.len():]
		}
		for i, branch := range g.branches {
			mutations, ok := branch.decode(v, segments)
			if !ok {
				continue
			}
			mutations = append(mutations, func() {
				v.Field(g.marker).SetInt(int64(i))
			})
			if a.queryField == -1 {
				mutations = append(mutations, func() {
					if err := queryDecoder.Decode(ref, l.Query); err != nil {
						slog.Error("Query decoding error", "error", err)
					}
				})
			} else {
				query := cloneQuery(l.Query)
				mutations = append(mutations, func() {
					v.Field(a.queryField).Set(reflect.ValueOf(query))
				})
			}
			for _, mutation := range prefixMutations {
				mutation()
			}
			for _, mutation := range mutations {
				mutation()
			}
			return true
		}
	}
	return false
}

func (a adapter) encode(m any) (Location, error) {
	v := reflect.ValueOf(m)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	for _, g := range a.groups {
		i := int(v.Field(g.marker).Int())
		if i == -1 {
			continue
		}
		if i < 0 || i >= len(g.branches) {
			break
		}
		var prefixSegments []string
		if g.prefix != nil {
			var err error
			if prefixSegments, err = g.prefix.encode(v); err != nil {
				return Location{}, err
			}
		}
		segments, err := g.branches[i].encode(v)
		if err != nil {
			return Location{}, err
		}
		if len(prefixSegments) != 0 {
			segments = append(prefixSegments, segments...)
		}
		var query url.Values
		if a.queryField == -1 {
			query, err = queryEncoder.Encode(m)
			if err != nil {
				return Location{}, fmt.Errorf("%w: query: %w", common.ErrPathEncode, err)
			}
		} else {
			query = v.Field(a.queryField).Interface().(url.Values)
		}
		return Location{
			Segments: segments,
			Query:    query,
		}, nil
	}
	return Location{}, fmt.Errorf("%w: no path variant selected", common.ErrPathEncode)
}

var queryDecoder *form.Decoder
var queryEncoder *form.Encoder

func init() {
	queryDecoder = form.NewDecoder()
	queryDecoder.SetMode(form.ModeExplicit)
	queryDecoder.SetTagName("query")
	queryEncoder = form.NewEncoder()
	queryEncoder.SetMode(form.ModeExplicit)
	queryEncoder.SetTagName("query")
}
