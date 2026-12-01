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

package resources

import (
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/doors-dev/doors/internal/common"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/zeebo/xxh3"
)

type idWriter interface {
	io.Writer
	io.StringWriter
}

type idHash struct {
	h *xxh3.Hasher
}

func newIDHash() idHash {
	return idHash{h: xxh3.New()}
}

func (i idHash) Write(b []byte) (int, error) {
	i.h.Write(b)
	i.h.Write([]byte{0})
	return len(b), nil
}

func (i idHash) WriteString(s string) (int, error) {
	i.h.WriteString(s)
	i.h.Write([]byte{0})
	return len(s), nil
}

func (i idHash) Sum() [16]byte {
	return i.h.Sum128().Bytes()
}

type StaticEntry interface {
	Read() ([]byte, error)
	entryID(h idWriter)
}

type StaticFS struct {
	FS   fs.FS
	Path string
	Key  string
}

func (e StaticFS) Read() ([]byte, error) {
	return fs.ReadFile(e.FS, e.Path)
}

func (e StaticFS) entryID(w idWriter) {
	w.WriteString("fs")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
	var b []byte
	if e.Key == "" {
		b, _ = e.Read()
	}
	w.Write(b)
}

type StaticPath struct {
	Path string
	Key  string
}

func (e StaticPath) Read() ([]byte, error) {
	return os.ReadFile(e.Path)
}

func (e StaticPath) entryID(w idWriter) {
	w.WriteString("path")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
}

type StaticBytes struct {
	Content []byte
	Key     string
}

func (e StaticBytes) Read() ([]byte, error) {
	return e.Content, nil
}

func (e StaticBytes) entryID(w idWriter) {
	w.WriteString("content")
	w.WriteString(e.Key)
	if e.Key == "" {
		w.Write(e.Content)
	}
}

type StaticString struct {
	Content string
	Key     string
}

func (e StaticString) Read() ([]byte, error) {
	return common.AsBytes(e.Content), nil
}

func (e StaticString) entryID(w idWriter) {
	w.WriteString("content")
	w.WriteString(e.Key)
	if e.Key == "" {
		w.WriteString(e.Content)
	}
}

type ScriptEntry interface {
	Read() ([]byte, error)
	Apply(*api.BuildOptions) error
	entryID(h idWriter)
}

type ScriptFS struct {
	FS   fs.FS
	Path string
	Key  string
}

func (e ScriptFS) Read() ([]byte, error) {
	return fs.ReadFile(e.FS, e.Path)
}

func (e ScriptFS) Apply(opt *api.BuildOptions) error {
	opt.EntryPoints = []string{e.Path}
	opt.Plugins = append(opt.Plugins, fsPlugin(e.FS))
	return nil
}

func (e ScriptFS) entryID(w idWriter) {
	w.WriteString("fs")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
	var b []byte
	if e.Key == "" {
		b, _ = e.Read()
	}
	w.Write(b)
}

type ScriptInlineFS struct {
	FS   fs.FS
	Path string
	Key  string
}

func inlineScriptArgs(kind Kind) string {
	if kind != KindTS {
		return "$on, $data, $hook, $fetch, $G, $sys, HookErr"
	}
	return "$on: (name: string, handler: (arg: any, err?: Error) => any) => void, " +
		"$data: <T = any>(name: string) => T | Promise<ArrayBuffer>, " +
		"$hook: (name: string, arg?: any) => Promise<any>, " +
		"$fetch: (name: string, arg?: any) => Promise<Response>, " +
		"$G: {[key: string]: any}, " +
		"$sys: {ready:() => Promise<void>, clean: (handler: () => void | Promise<void>) => void, activateLinks: () => void, emit: (target: EventTarget, event: Event) => Promise<{ok: number, canceled: number, failed: Error[]}>}, " +
		"HookErr: new (...args: any[]) => Error"
}

func (e ScriptInlineFS) Read() ([]byte, error) {
	return fs.ReadFile(e.FS, e.Path)
}

func (e ScriptInlineFS) Apply(opt *api.BuildOptions) error {
	data, err := e.Read()
	if err != nil {
		return err
	}
	kind := KindJS
	if strings.HasSuffix(strings.ToLower(e.Path), ".ts") {
		kind = KindTS
	}
	opt.Stdin = &api.StdinOptions{
		Contents:   "_d0r(document.currentScript, async (" + inlineScriptArgs(kind) + ") => {\n" + string(data) + "\n})",
		Sourcefile: "index." + kind.String(),
		Loader:     kind.Loader(),
	}
	return nil
}

func (e ScriptInlineFS) entryID(w idWriter) {
	w.WriteString("inline_fs")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
	var b []byte
	if e.Key == "" {
		b, _ = e.Read()
	}
	w.Write(b)
}

type ScriptPath struct {
	Path string
	Key  string
}

func (e ScriptPath) Read() ([]byte, error) {
	return os.ReadFile(e.Path)
}

func (e ScriptPath) Apply(opt *api.BuildOptions) error {
	opt.EntryPoints = []string{e.Path}
	return nil
}

func (e ScriptPath) entryID(w idWriter) {
	w.WriteString("path")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
}

type Kind int

const (
	KindJS Kind = iota
	KindTS
)

func (e Kind) Loader() api.Loader {
	switch e {
	case KindJS:
		return api.LoaderJS
	case KindTS:
		return api.LoaderTS
	default:
		return api.LoaderJS
	}
}

func (e Kind) String() string {
	switch e {
	case KindJS:
		return "js"
	case KindTS:
		return "ts"
	default:
		return "unknown"
	}
}

type ScriptBytes struct {
	Content []byte
	Kind    Kind
	Key     string
}

func (e ScriptBytes) Read() ([]byte, error) {
	return e.Content, nil
}

func (e ScriptBytes) Apply(opt *api.BuildOptions) error {
	opt.Stdin = &api.StdinOptions{
		Contents:   common.AsString(&e.Content),
		Sourcefile: "index." + e.Kind.String(),
		Loader:     e.Kind.Loader(),
	}
	return nil
}

func (e ScriptBytes) entryID(w idWriter) {
	w.WriteString("content")
	w.WriteString(e.Kind.String())
	w.WriteString(e.Key)
	if e.Key == "" {
		w.Write(e.Content)
	}
}

type ScriptInlinePath struct {
	Path string
	Key  string
}

func (e ScriptInlinePath) Read() ([]byte, error) {
	return os.ReadFile(e.Path)
}

func (e ScriptInlinePath) Apply(opt *api.BuildOptions) error {
	data, err := e.Read()
	if err != nil {
		return err
	}
	kind := KindJS
	if strings.HasSuffix(strings.ToLower(e.Path), ".ts") {
		kind = KindTS
	}
	opt.Stdin = &api.StdinOptions{
		Contents:   "_d0r(document.currentScript, async (" + inlineScriptArgs(kind) + ") => {\n" + string(data) + "\n})",
		Sourcefile: "index." + kind.String(),
		Loader:     kind.Loader(),
	}
	return nil
}

func (e ScriptInlinePath) entryID(w idWriter) {
	w.WriteString("inline_path")
	w.WriteString(e.Path)
	w.WriteString(e.Key)
}

type ScriptInlineString struct {
	Content string
	Kind    Kind
	Key     string
}

func (e ScriptInlineString) Read() ([]byte, error) {
	return []byte(e.Content), nil
}

func (e ScriptInlineString) Apply(opt *api.BuildOptions) error {
	opt.Stdin = &api.StdinOptions{
		Contents:   "_d0r(document.currentScript, async (" + inlineScriptArgs(e.Kind) + ") => {\n" + e.Content + "\n})",
		Sourcefile: "index." + e.Kind.String(),
		Loader:     e.Kind.Loader(),
	}
	return nil
}

func (e ScriptInlineString) entryID(w idWriter) {
	w.WriteString("inline_content")
	w.WriteString(e.Kind.String())
	w.WriteString(e.Key)
	if e.Key == "" {
		w.WriteString(e.Content)
	}
}

type ScriptInlineBytes struct {
	Content []byte
	Kind    Kind
	Key     string
}

func (e ScriptInlineBytes) Read() ([]byte, error) {
	return e.Content, nil
}

func (e ScriptInlineBytes) Apply(opt *api.BuildOptions) error {
	opt.Stdin = &api.StdinOptions{
		Contents:   "_d0r(document.currentScript, async (" + inlineScriptArgs(e.Kind) + ") => {\n" + string(e.Content) + "\n})",
		Sourcefile: "index." + e.Kind.String(),
		Loader:     e.Kind.Loader(),
	}
	return nil
}

func (e ScriptInlineBytes) entryID(w idWriter) {
	w.WriteString("inline_content")
	w.WriteString(e.Kind.String())
	w.WriteString(e.Key)
	if e.Key == "" {
		w.Write(e.Content)
	}
}

type ScriptString struct {
	Content string
	Kind    Kind
	Key     string
}

func (e ScriptString) Read() ([]byte, error) {
	return common.AsBytes(e.Content), nil
}

func (e ScriptString) Apply(opt *api.BuildOptions) error {
	opt.Stdin = &api.StdinOptions{
		Contents:   e.Content,
		Sourcefile: "index." + e.Kind.String(),
		Loader:     e.Kind.Loader(),
	}
	return nil
}

func (e ScriptString) entryID(w idWriter) {
	w.WriteString("content")
	w.WriteString(e.Kind.String())
	w.WriteString(e.Key)
	if e.Key == "" {
		w.WriteString(e.Content)
	}
}

type ScriptFormat interface {
	Apply(*api.BuildOptions)
	formatID(w idWriter)
}

type FormatDefault struct{}

func (f FormatDefault) Apply(opt *api.BuildOptions) {
	_ = opt
}

func (f FormatDefault) formatID(w idWriter) {
	w.WriteString("auto")
}

type FormatModule struct {
	Bundle bool
}

func (f FormatModule) Apply(opt *api.BuildOptions) {
	opt.Format = api.FormatESModule
	opt.Bundle = f.Bundle
}

func (f FormatModule) formatID(w idWriter) {
	w.WriteString("module")
	w.WriteString(strconv.FormatBool(f.Bundle))
}

type FormatCommon struct {
	Bundle bool
}

func (f FormatCommon) Apply(opt *api.BuildOptions) {
	opt.Format = api.FormatCommonJS
	opt.Bundle = f.Bundle
}

func (f FormatCommon) formatID(w idWriter) {
	w.WriteString("common")
	w.WriteString(strconv.FormatBool(f.Bundle))
}

type FormatIIFE struct {
	Bundle     bool
	GlobalName string
}

func (f FormatIIFE) Apply(opt *api.BuildOptions) {
	opt.Format = api.FormatIIFE
	opt.Bundle = f.Bundle
	opt.GlobalName = f.GlobalName
}

func (f FormatIIFE) formatID(w idWriter) {
	w.WriteString("iife")
	w.WriteString(strconv.FormatBool(f.Bundle))
	w.WriteString(f.GlobalName)
}

type FormatRaw struct{}

func (f FormatRaw) Apply(opt *api.BuildOptions) {
	panic("raw format is not for use")
}

func (f FormatRaw) formatID(w idWriter) {
	w.WriteString("raw")
}
