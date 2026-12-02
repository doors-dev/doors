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
	"net/url"
	"reflect"
	"strings"

	"github.com/doors-dev/doors/internal/common"
)

type pathField struct {
	marker   int
	prefix   string
	variants []string
}

type adapterBuilder struct {
	sample     any
	path       []pathField
	fields     map[string]field
	queryField int
}

func (a adapterBuilder) build() (adapter, error) {
	if err := a.scanFields(); err != nil {
		return adapter{}, err
	}
	if len(a.path) == 0 {
		return adapter{}, fmt.Errorf("%w: no path patterns provided in the path model struct", common.ErrPathModel)
	}
	groups := make([]pathGroup, 0, len(a.path))
	for _, path := range a.path {
		branches := make([]branch, 0, len(path.variants))
		for _, variant := range path.variants {
			branch, err := newFieldBranch(variant, a.fields)
			if err != nil {
				return adapter{}, err
			}
			branches = append(branches, branch)
		}
		var prefix *branch
		if path.prefix != "" {
			branch, err := newPrefixBranch(path.prefix, a.fields)
			if err != nil {
				return adapter{}, err
			}
			prefix = &branch
		}
		groups = append(groups, pathGroup{
			marker:   path.marker,
			prefix:   prefix,
			branches: branches,
		})
	}
	return adapter{
		groups:     groups,
		queryField: a.queryField,
	}, nil
}

func (a *adapterBuilder) scanFields() error {
	t := reflect.TypeOf(a.sample)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("%w: not a struct", common.ErrPathModel)
	}
	hasQuery := false
	for i := range t.NumField() {
		f := t.Field(i)
		pathTag := false
		queryTag := false
		for name, value := range common.IterTags(f.Tag) {
			if name == "query" {
				queryTag = true
				continue
			}
			if name == "path" {
				name = "/"
			}
			if !strings.Contains(name, "/") {
				continue
			}
			if pathTag {
				return fmt.Errorf("%w: path field %q must have only one path tag", common.ErrPathModel, f.Name)
			}
			if !f.IsExported() {
				return fmt.Errorf("%w: path field %q must be exported", common.ErrPathModel, f.Name)
			}
			if f.Type.Kind() != reflect.Int {
				return fmt.Errorf("%w: path field %q must have type int", common.ErrPathModel, f.Name)
			}
			a.addPath(f, name, value)
			pathTag = true
		}
		if pathTag {
			continue
		}
		if queryTag {
			hasQuery = true
			if !f.IsExported() {
				return fmt.Errorf("%w: query field %q must be exported", common.ErrPathModel, f.Name)
			}
		}
		if f.Type == reflect.TypeFor[url.Values]() {
			if !f.IsExported() {
				return fmt.Errorf("%w: query values field %q must be exported", common.ErrPathModel, f.Name)
			}
			a.queryField = i
			continue
		}
		a.addField(f, i)
	}
	if hasQuery && a.queryField != -1 {
		return fmt.Errorf("%w: url.Values field and `query` tagged fields cannot be combined", common.ErrPathModel)
	}
	return nil
}

func (a *adapterBuilder) addField(f reflect.StructField, index int) {
	if !f.IsExported() {
		return
	}
	var kind fieldKind
	switch f.Type.Kind() {
	case reflect.Slice:
		if f.Type != reflect.TypeFor[[]string]() {
			return
		}
		a.fields[f.Name] = newMultiField(index)
		return
	case reflect.Pointer:
		switch f.Type.Elem().Kind() {
		case reflect.String:
			kind = kindStringPtr
		case reflect.Int, reflect.Int64:
			kind = kindIntPtr
		case reflect.Float64:
			kind = kindFloatPtr
		case reflect.Uint, reflect.Uint64:
			kind = kindUintPtr
		default:
			return
		}
	case reflect.String:
		kind = kindString
	case reflect.Int, reflect.Int64:
		kind = kindInt
	case reflect.Float64:
		kind = kindFloat
	case reflect.Uint, reflect.Uint64:
		kind = kindUint
	default:
		return
	}
	a.fields[f.Name] = newSingleField(index, kind)
}

func (a *adapterBuilder) addPath(f reflect.StructField, prefix string, path string) {
	var variants []string
	for variant := range strings.SplitSeq(path, "|") {
		variants = append(variants, trim(variant))
	}
	a.path = append(a.path, pathField{
		marker:   f.Index[0],
		prefix:   trim(prefix),
		variants: variants,
	})
}

func trim(path string) string {
	path = strings.TrimSpace(path)
	return strings.Trim(path, "/")
}
