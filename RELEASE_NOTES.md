# Doors `0.20` Release Notes

Doors `0.20` extends path models and routing, and reads the browser's language and time zone.

## Highlights

### Browser locale

`doors.BrowserLocale(ctx)` returns the browser's language and time zone as a `Beam[doors.Locale]`. Use it to translate content into the viewer's language and show times in their time zone. First shipped in `0.19.2`.

```gox
elem (o Order) Arrival() {
	~>(new(doors.Door)) <p>
		~~
		locale, _ := doors.BrowserLocale(ctx).Effect(ctx)
		p := message.NewPrinter(locale.Language)
		~~
		~(p.Sprintf("Arrives at %s", o.Arrives.In(locale.TimeZone).Format("15:04")))
	</p>
}
```

See [Browser Locale](./docs/07-state.md#browser-locale).

### Several path fields in one model

A path model can have several path fields, each with its own prefix and variants, so one model can cover areas with different prefixes:

```go
type Path struct {
	Shop  Shop  `/:" | catalog | catalog/:ID"`
	Admin Admin `/admin:"orders | orders/:ID"`
	ID    int
}
```

The first field that matches holds its variant, the others are `-1`. See [Several Path Fields](./docs/05-routing.md#several-path-fields).

### Path models outside routes

`doors.DeriveModel` and `doors.DeriveBeamModel` give you the decoded path model anywhere, for example in a header shown on every page:

```go
path := doors.DeriveBeamModel[Path](doors.Router(ctx))
```

See [Model Outside Routes](./docs/05-routing.md#model-outside-routes).

### RouteCallback

`doors.RouteCallback` is a route that renders nothing and calls your function when its branch is entered, for example to redirect. `doors.RouteCallbackBeam` is the read-only version. See [Callback](./docs/07-state.md#callback).

```go
doors.RouteCallback(func(ctx context.Context, path doors.Source[Path]) {
	path.Update(doors.HistoryReplaceContext(ctx), Path{Section: SectionDocs})
})
```

### Key for cached resources

By default, cached content is read and hashed on every render to find it in the cache. For heavy content, set a `Key` to skip that:

```gox
<img (doors.ResourceFS(assets, "hero.jpg").ContentType("image/jpeg").Key("hero-v1").Cache())>
```

See [Cache Key](./docs/14-resources.md#cache-key).

## Fixes

- Non-ASCII text in `After` actions arrived garbled.

## Breaking Changes

- **Bool path fields are removed.** A path field must be an `int` type, with its variants in one tag.
- **Invalid path models panic** in `RouteModel` and `RouteBeamModel`. Before, the error was logged and the route never matched.
- **A model source holds `-1` in its path field once the URL no longer decodes into the model.** Before, it held the zero value, which is the first variant.
- **A model with one variant must have `0` in its path field to encode.** Before, any value worked.

## Migration

```sh
go get github.com/doors-dev/doors@v0.20.0
```

Replace bool path fields with one `int` field:

```go
// Before
type Path struct {
	Home bool `path:"/"`
	Docs bool `path:"/docs/:ID"`
	ID   string
}

// After
type Path struct {
	Section Section `/:" | docs/:ID"`
	ID      string
}

type Section int

const (
	SectionHome Section = iota
	SectionDocs
)
```

`Path{Docs: true, ID: id}` becomes `Path{Section: SectionDocs, ID: id}`, and `p.Docs` becomes `p.Section == SectionDocs`.

**Doors** now uses GoX `v0.4.1`. Generated code does not change. With the new `gox` CLI, editors no longer report path model tags as invalid struct tags.

---

# Doors `0.19` Release Notes — "Reach"

Doors `0.19` lets you set up a resource in Go with the same settings its tag attributes take, use it in markup, and get its URL in code.

## Highlights

### Resource chains

Every resource attribute now has a method. A chain carries its settings with it, so you can define a resource once, pass it around, and use it in markup or turn it into a URL:

```gox
<script src=(doors.ResourceFS(web, "app.ts").Script().Module().Bundle())></script>

<script data:charts=({
	url, err := doors.ResourceFS(web, "charts.ts").Script().Module().Bundle().URL(ctx)
	if err != nil {
		return nil
	}
	return url
})>
	const url = $data("charts")
	if (url) {
		const { draw } = await import(url)
		draw()
	}
</script>
```

- `ResourceFS`, `ResourceLocalFS`, `ResourceBytes`, and `ResourceString` return a `ResourceStatic`: an asset by default (`Name`, `ContentType`, `Cache`, `Portable`), or a script or stylesheet through `Script()` and `Style()`.
- Script stages: `Raw`, `Bundle`, `Module`, `TypeScript`, `Profile`, `Name`, `NoCache`, `Private`, `Portable`. Style stages: `Raw`, `Name`, `NoCache`, `Private`, `Portable`.
- `ResourceHook`, `ResourceHandler`, and `ResourceProxy` return a `ResourceDynamic` with `Name` and `Portable`.

Defaults match the tags: scripts and stylesheets are cached at a public URL, assets are served through a hook unless you call `Cache()`, and handlers are always hooks. Any chain works as a `src`/`href` value or as a modifier. In markup the tag still decides the kind of a plain resource; a `Module()` chain on a `<script>` adds `type="module"`. In code a plain resource is an asset, so use `Script()` or `Style()` for a script or stylesheet URL. See [Builder API](./docs/14-resources.md#builder-api).

`URL(ctx)` returns the URL the matching tag would get, hosted or hook. It returns an error when the source cannot be read or built, and `context.Canceled` for a hook whose content has been cleared. See [Resources](./docs/14-resources.md#url-in-code). To build an app-wide URL once, keep it in a package-level store from `doors.NewStore()`, as in [App-Wide URL](./docs/14-resources.md#app-wide-url).

### Built scripts and styles at fixed paths

`UseResource` takes any cached chain, including bundled scripts and minified stylesheets:

```go
doors.UseResource("/embed/v2.js", doors.ResourceFS(web, "embed.ts").Script().Bundle())
```

Fixed paths are served with `ServerCacheControl`, by default `public, max-age=31536000, immutable`, so put a version in the path and change it when the content changes. See [App](./docs/04-app.md#useresource).

### RaceLatest

`doors.RaceLatest` is a new `Race` mode for handlers where only the newest input matters. It works like `RaceStrict`, and a call waiting for its turn is canceled once a newer call arrives, so calls that pile up while one runs are skipped and only the newest runs next. See [Race](./docs/08-events.md#race).

```gox
<input (doors.AInput{
	Race: doors.RaceLatest,
	On: func(ctx context.Context, r doors.RequestEvent[doors.InputEvent]) bool {
		return false
	},
})/>
```

### ScopeCheckpoint

`doors.ScopeCheckpoint` lets one action wait until related work settles without stopping that work. `cp.Scope(false)` runs at once; `cp.Scope(true)` runs once earlier checkpoints are done and no ordinary request is in flight. Checkpoints queue in arrival order and nothing is rejected. For example, inputs autosave as you type while `Submit` waits until the autosaves settle, including keystrokes typed while it waits. See [Checkpoint](./docs/10-scopes.md#checkpoint).

### Indicating the submit button

`doors.SelectorSubmitter()` and the `Submitter` helpers, such as `doors.IndicateContentSubmitter("Saving…")`, target the button that submitted the form, whether it was clicked, triggered by Enter in a field, or clicked by an emit. On other events they select nothing. See [Targets](./docs/11-indication.md#targets).

### Reading the configuration

`doors.AppConf(ctx)` returns the app's `Conf` with defaults filled in, for example to reuse `ServerCacheControl` in your own handlers. See [Configuration](./docs/21-configuration.md#options).

### ProxyMod in front of a Door

`doors.ProxyMod` and the proxies built on it, such as `doors.Class` and event attrs like `AClick`, now work in front of a Door. They modify the Door's container (your element or the generated `d0-r`), or the first element of static Door content:

```gox
~>(doors.Class("panel")) ~(&p.orders)
```

The modification belongs to the surrounding render: it stays across the Door's own `Inner` and `Outer` updates and is replaced when the Door is rendered somewhere else. The generated `d0-r` is identified by `data-d0r`, so a mod can set its `id`. See [Template Syntax](./docs/03-template-syntax.md#attribute-proxy-helpers).

## Behavior Changes

- **`ProxyMod` no longer fails the render** when text or other non-element output comes first. The mod is skipped and an error is logged.
- **`$sys.emit` and `Emitter` refuse disabled targets.** When a target is a disabled form control (including one inside a disabled `<fieldset>`) or sits inside an `inert` subtree, nothing is dispatched and the emit fails: `$sys.emit` rejects with a canceled `HookErr`, and an `Emitter` call fails with `ErrExecution`. An `Emitter` checks all its elements first, so one disabled element fails the call for all of them.
- **Quieter logs.** A failed browser call (`Call failed`) and an action requested from a canceled context are now logged at debug level, not error and warning. A call on a detached context still receives the error.

## Fixes

- Cached resources were gzipped even when gzip did not make them smaller, such as images and fonts. They are now served as is unless gzip saves at least 5%.
- The same bytes served with different content types shared one cached `/r/` URL.
- Minified and unminified builds of the same stylesheet shared one cached URL.
- A resource first rendered `private` was not reachable at its cached `/r/` URL when later rendered with `cache`.
- A `<link rel="stylesheet">` without `href` logged an error; it now passes through.
- `raw` scripts were cached once per `profile`, although `profile` does not apply to them.
- A `<script>` that **Doors** does not process, such as one with a `type` it does not handle, could have some of its `data:` attributes rewritten. It now passes through as written.
- `$sys.emit` and `Emitter` did not wait for hooks of events the emitted event triggers, such as the form submit that follows a click on a submit button. Those hooks are now awaited and counted, and their failures are reported.
- A `ScopeLatest` request that replaced one still running its `After` actions could hang. It now runs, and the replaced request completes normally.
- `ScopeRate` forgot its interval when a request finished before the interval ended, so the next event ran at once.
- An indicator on the event element did nothing when a scope, such as `ScopeDebounce`, delayed the request.
- Scopes shared by chains that feed each other could lose or double-run requests. A request released into `ScopeRate` or `ScopeLatest` while that scope was replacing its pending request was dropped, leaving the scope before it stuck for good, or ran untracked next to the newer one. `ScopeDebounce` could fire after its pending request was canceled the same way, throwing an error or starting the next request early.
- A scope that emptied while one of its own requests was being released could unregister a newer scope with the same id, so a checkpoint, serial, or blocking scope stopped tracking requests already inside it. A request canceled while its scopes were still being released was released twice.
- An invalid indicator, such as a bad selector, attribute name, or class token, could leave its request unsettled and its scopes stuck. The indicator is now logged and skipped, and anything it already applied is undone. Class names in an indicator are split on any whitespace.
- `Before` and `After` actions such as `ActionIndicate` targeted the clicked inner element, such as a `<span>` inside a button, instead of the element with the event attr.
- `ASubmit` and `ARawSubmit` did not send the `name` and `value` of the button that submitted the form. They are now sent, as in a native submit.

## Breaking Changes

**Doors** now requires GoX `v0.4.0`. Install the matching `gox` CLI and run `gox gen`. GoX `v0.4.0` removes the legacy `~{ ... }` and `func { ... }` forms (run `gox fmt` from `v0.3.5` first to convert them) and closes elements implicitly the way HTML does, so a `</p>` after a list or table no longer matches. See the [GoX release notes](https://github.com/doors-dev/gox/blob/main/RELEASE_NOTES.md).

| Old | New |
|---|---|
| `doors.NewHook(ctx, r)` returning `(string, bool)` | `r.URL(ctx)` returning `(string, error)` |
| `doors.NewResource(ctx, r, contentType)` | `r.ContentType(contentType).Cache().URL(ctx)`; for scripts and stylesheets `r.Script().URL(ctx)` or `r.Style().URL(ctx)` |
| `doors.UseResource(path, r, contentType)` | `doors.UseResource(path, r.ContentType(contentType).Cache())` |
| `ResourceHook`, `ResourceHandler`, `ResourceProxy` return `Resource` | They return `ResourceDynamic`, which is still a `Resource` |
| `$sys.emit` resolves to the number of triggered hooks and rejects when one fails; `Emitter` event methods return `ActionInto[int]` | `$sys.emit` resolves to `{ ok, canceled, failed }` once every triggered hook has settled; `Emitter` event methods return `ActionInto[EmitReport]` |

## Migration

```sh
go get github.com/doors-dev/doors@v0.19.0
```

- `url, ok := doors.NewHook(ctx, r)` becomes `url, err := r.URL(ctx)`. Where `ok` was `false`, `err` is `context.Canceled`.
- `$sys.emit` and `Emitter` calls no longer fail when a triggered hook fails or is canceled. Read the former count from `ok` (`OK`), and where you caught a failure, check `failed` (`Failed`) instead. Capture an `Emitter` result with `Into(&report)` into a `doors.EmitReport`. An `Emitter` call with no attached elements now fails instead of returning zero.
- For JavaScript or CSS passed to `NewResource`, prefer `.Script()` or `.Style()`: the URL is built and minified like the tag's, with the right content type. A cached asset without `ContentType` gets a sniffed type, which is wrong for JavaScript and CSS.

---

# Doors `0.18` Release Notes — "Grace"

Doors `0.18` brings two main things:

- **Call batching.** A view that changes in several places changes once. Mark a handler `Batch: true` and the browser applies its updates in one step, while rendering stays parallel and non-blocking.
- **Nested routing.** Sections, tabs, and variants fit in one route call and one container, however deep. Every route is complete as soon as it is written.

## Highlights

### Call batching

Every Door renders on its own and its update goes to the browser as soon as it is ready. That keeps pages responsive, and it shows when one action changes several places or replaces content that takes time to produce: the page changes piece by piece, a list refreshes before its counter, a view empties out and fills in.

Set `Batch: true` on a link (`ALink`) or on an event attr (`AClick`, `ASubmit`, `AKeyDown`, `AHook`, and the rest, next to `Race`), and the browser holds the handler's updates and applies them together when the handler finishes. The handler runs and renders exactly as before; only the paint is grouped. A link to a view that takes a moment to load keeps the current view intact until the new one is complete, then replaces it at once. A list, its counter, and its toolbar change in the same step:

```gox
~>doors.AClick{
	Batch: true,
	On: func(ctx context.Context, _ doors.RequestPointer) bool {
		p.list.Inner(ctx, OrderList{status: status})
		p.count.Inner(ctx, OrderCount{status: status})
		return false
	},
} <button>Show ~(status)</button>
```

The batch covers everything the handler starts with its context: Door updates, the state propagation they trigger, and path changes. Other calls are not held up by it unless they touch a Door the batch holds or content the batch is about to place; those land right after it, in order.

To batch updates yourself, anywhere, use `doors.OnBatch(ctx, on, ops...)`: the updates made in `ops` are applied at once, and `on` runs when the browser has applied them. In a handler with `Batch` set, `OnBatch` joins the handler's batch instead of opening a new one:

```gox
doors.OnBatch(ctx, func(ctx context.Context) {
	p.status.Inner(ctx, "Saved")
}, func(ctx context.Context) {
	p.form.Inner(ctx, OrderForm{order: order})
	p.list.Inner(ctx, OrderList{status: status})
})
```

Completion channels deliver a result only on a detached context (`DetachedContext`, `InstanceContext`, `Go`); on other contexts, including a handler ctx used from a goroutine, they close once the call is scheduled. `doors.Call` with `Into` needs the second value. To react after the batch, use `OnBatch`. Title and meta updates apply on arrival and are not batched; when held calls reach `SolitairePending`, the oldest batch is applied early. See [Core Concepts](./docs/02-core-concepts.md#runtime) and [Door](./docs/06-door.md#lifecycle-hooks).

### Nested routes in one container

A route call used to choose one branch, and each further level was another route call inside the branch content, with its own container. Now the levels nest in one call:

```gox
<>
	~(doors.Route(
		doors.RouteModel[Path](
			doors.RouteMatch(
				func(p Path) bool {
					return p.Section == SectionDashboard
				},
				doors.RouteComp[Path](Dashboard{}),
			),
			doors.RouteMatch(
				func(p Path) bool {
					return p.Section == SectionSettings
				},
				doors.RouteBeamDerive(
					func(path doors.Beam[Path]) doors.Beam[string] {
						return doors.DeriveBeam(
							path,
							func(p Path) string {
								return p.Tab
							},
						)
					},
					doors.RouteBeamValue("profile", doors.RouteComp[string](ProfileTab{})),
					doors.RouteBeamValue("team", doors.RouteComp[string](TeamTab{})),
				),
			),
		),
		doors.RouteComp[doors.Location](NotFound{}),
	))
</>
```

Going from `/dashboard` to `/settings/team`, or between tabs, replaces the container content once.

**Leaves** always match and act as the fallback of their list:

- `RouteComp[T](comp)` renders a fixed component
- `RouteBind(render)` renders from the value and again whenever it changes
- `RouteSource(render)` hands its content the writable source
- `RouteBeam(render)` hands its content a read-only beam

**Groups** match when their condition holds and one of their children matches:

- `RouteMatch(pred, routes...)` and `RouteValue(value, routes...)`
- `RouteDerive(derive, routes...)` routes its children on a derived source, usually inside a `RouteMatch`
- `RouteModel[M](routes...)` routes its children on a path model decoded from the `Location`

Each group has a read-only twin: `RouteBeamMatch`, `RouteBeamValue`, `RouteBeamDerive`, `RouteBeamModel`. See [State](./docs/07-state.md#routing) and [Routing](./docs/05-routing.md).

### Fall-through

A group whose children match nothing falls through to its next sibling. A URL that decodes into a path model but matches none of the routes inside its `RouteModel` reaches the 404 that follows.

### Equal derived values

While a `RouteDerive` value stays equal by its comparator, the routes below it are not checked again, the same rule beams use to suppress equal updates. A URL change that decodes into an equal model doesn't reach the routes inside a `RouteModel`.

### App-wide context values

`doors.WithValue(key, value)` makes `ctx.Value(key)` return the value in every context Doors creates: the page factory, renders, handlers, detached, instance and session contexts, and requests, including the `*http.Request` a hook or resource handler receives. A database pool or a service client reaches every component and handler without props. A value set for the same key inside Doors, with `context.WithValue` or `doors.Ctx`, still wins. `doors.WithFunc(f)` runs `f` once per app in `NewApp` and applies the option it returns, so one option passed to several apps creates a separate value for each.

```go
type dbKey struct{}

func DB(ctx context.Context) *sql.DB {
	return ctx.Value(dbKey{}).(*sql.DB)
}

app := doors.NewApp(page, doors.WithValue(dbKey{}, db))
```

See [Configuration](./docs/21-configuration.md#context-values).

### Cached resource URLs in code

`doors.NewResource(ctx, resource, contentType)` returns the cached URL of a static resource, the one the `cache` attribute produces, so scripts and islands can load stylesheets, images, or fonts by URL. See [Resources](./docs/14-resources.md#url-in-code).

### Portable resource URLs

Private resource URLs need the browser session cookie, so they fail when something other than the page fetches them: an Android WebView hands downloads to the system download manager, which sends no cookies, and apps or in-app browsers open links outside the page's cookie jar. The `portable` attribute gives a resource served through a hook (handler, hook, and proxy sources, `private` or `nocache` static resources, scripts and stylesheets) a URL that carries its own access:

```gox
<a href=(doors.ResourceHook(serveReport)) portable name="report.pdf" download>
	Download report
</a>
```

The URL is a bearer link: anyone holding it can load the resource while the content that rendered it lives; it stops working when that content is cleared, the page instance or session ends, or a one-shot hook returns `true`. Requests through it create no session, and the handler sees the page's session like any hook. `portable` works with `private` and `nocache`; with `cache` it is an error. Handler-backed sources also accept `private`, which changes nothing for them. See [Resources](./docs/14-resources.md#portable).

## Behavior Changes

- **One container per call.** `Source.Route`, `Beam.RouteBeam`, and `doors.Route` render a single Door however deep the routes nest, and `RouteBind` leaves no longer add a Door of their own. CSS that relied on the extra wrappers needs updating.
- **Branch selection across levels.** A chosen branch stays mounted while every condition on its path holds, even if an earlier route would now match too. When one condition fails, the whole tree selects again from the top, as on the first render. A showing leaf gives way to an earlier route that starts matching; a leaf inside a `RouteDerive` counts as the derive's fallback.
- **`RouteValue` uses the routed source's comparator** instead of `==` and accepts any `T`. A source with a nil comparator never matches a `RouteValue`; route it with `RouteMatch`.
- **Derive functions run once per render of the route container**, for every `RouteDerive` and `RouteBeamDerive` in the tree, shown or not.
- **Hook completion waits for the hook's own page updates.** The indicator release, the scope release, and the `$hook` promise now wait for updates the hook made if they are still queued in the browser.
- **`OnSettle` and hook completion track the handler's own instance only.** Updates the handler triggers in other instances, such as other tabs through shared state, are no longer awaited.
- **No goroutine per child context.** `context.WithCancel` and `context.AfterFunc` on a Doors context (handlers, detached and instance contexts, subscriptions) no longer start a goroutine each.
- **Hook handlers see the path after the hook URL.** For a `NewHook` URL or a handler resource, `r.URL.Path` is the part after the hook URL, starting with `/`, instead of the full `/~/...` path; `r.RequestURI` keeps the original and the `Doors-Hook-Prefix` header holds the hook URL. An `http.ServeMux` can route sub-paths of a hook, see [Custom Endpoints](./docs/23-custom-endpoints.md). Handlers that parsed the full path need updating.
- **Hook calls carry their order in the `D0-Track` header** instead of the `t` query parameter, so a `t` parameter of your own reaches the handler.
- **`$hook(name)` without an argument sends `null`.**
- **`OnSettle` and `OnBatch` accept a nil `on`.**

## Breaking Changes

| Old | New |
|---|---|
| `RouteDefaultComp[T](comp)` | `RouteComp[T](comp)` |
| `RouteDefault(render)` | `RouteSource(render)` |
| `RouteDefaultBeam(render)` | `RouteBeam(render)` |
| `RouteDefaultBind(render)` | `RouteBind(render)` |
| `RouteMatch(pred).Comp/.Source/.Beam/.Bind(...)` | `RouteMatch(pred, leaf)` |
| `RouteValue(v).Comp/.Source/.Beam/.Bind(...)` | `RouteValue(v, leaf)` |
| `RouteDerive(f).Source(set, render)` | `RouteMatch(pred, RouteDerive(derive, RouteSource(render)))`, with the lens built by `DeriveSource` |
| `RouteDerive(f).Beam(render)`, `.Bind(render)` | `RouteBeamMatch(pred, RouteBeamDerive(derive, leaf))`, with the beam built by `DeriveBeam` |
| `RouteDeriveEqual(f, equal)` | `DeriveSourceEqual` or `DeriveBeamEqual` inside the derive function |
| `RouteModel(render)` | `RouteModel[M](RouteSource(render))`, or routes on `M` inside it |
| `RouteModelBeam(render)` | `RouteBeamModel[M](RouteBeam(render))` |
| `RouteSource[T]`, `RouteBeam[T]` route types | `SourceRoute[T]`, `BeamRoute[T]` |
| `MatchRoute`, `DeriveRoute` builders | Removed |
| Render functions returning any `gox.Comp` type | Return `gox.Elem` |

## Migration

```sh
go get github.com/doors-dev/doors@v0.18.0
```

Batching is opt-in; handlers that do not set `Batch` behave as before. Routing needs the changes below.

Wrap each branch's content in a leaf and pass it to its group; the fallback becomes a plain leaf at the end:

```gox
<>
	~(doors.Route(
		doors.RouteModel[Path](doors.RouteSource(Page)),
		doors.RouteComp[doors.Location](NotFound{}),
	))
</>
```

A `RouteDerive` built from `func(T1) (T2, bool)` splits into a match for the `bool` and a derive for the value:

```gox
<>
	~(location.Route(
		doors.RouteMatch(
			func(l doors.Location) bool {
				_, ok := parseCustom(l)
				return ok
			},
			doors.RouteDerive(
				func(s doors.Source[doors.Location]) doors.Source[Custom] {
					return doors.DeriveSource(
						s,
						func(l doors.Location) Custom {
							c, _ := parseCustom(l)
							return c
						},
						setCustom,
					)
				},
				doors.RouteSource(CustomPage),
			),
		),
	))
</>
```

Two more things to check:

- **Routers inside pages.** A page that calls `Route` again inside its own content keeps working once its routes are converted. To render everything in one container instead, move those routes into the parent `Route` call as a group, as in the [example above](#nested-routes-in-one-container).
- **`RouteValue` on sources made with `NewSourceEqual`, `DeriveSourceEqual`, or `DeriveBeamEqual`.** `RouteValue` now matches whenever that comparator calls the values equal. With a nil comparator it never matches; use `RouteMatch` with `==` in the predicate instead.

---

# Doors `0.17` Release Notes

Doors `0.17` adds deferred Door operations: show a placeholder right away and replace it with slow content once it is rendered. With `doors.IsDocument`, the same code sends the slow content complete in the page response.

## Highlights

### Deferred operations

`DeferredInner`, `DeferredOuter`, and `DeferredStatic` work like `Inner`, `Outer`, and `Static`, but wait until the Door's current content is rendered and scheduled for delivery. Use them to show a placeholder first and replace it with content that is slow to render:

```gox
func (p *Page) showReport(ctx context.Context, period string) {
	p.report.Inner(ctx, <div class="skeleton">Loading report...</div>)
	p.report.DeferredInner(ctx, ReportTable{period: period})
}
```

Each is also a package function that targets the Door `ctx` renders in, so content in a `Bind` or route can defer its own slow part:

```gox
elem (p *Page) Main() {
	~(p.period.Bind(elem(period string) {
		<section class="report">
			~(if doors.IsDocument(ctx) {
				~ReportTable{period: period}
			} else {
				~~
				doors.DeferredInner(ctx, ReportTable{period: period})
				~~
				<div class="skeleton">Loading report...</div>
			})
		</section>
	}))
}
```

See [Door](./docs/06-door.md#deferred-operations).

### IsDocument

`doors.IsDocument(ctx)` is `true` only while rendering the page response: the initial page render and every Door placed during it. Use it, as above, to send slow content complete with the page instead of as a skeleton followed by an update.

## Behavior Changes

- **Door updates follow `SolitaireDisableGzip`.** It was documented to, but Door updates followed `ServerDisableGzip`. `ServerDisableGzip` now covers HTML and resources only.
- **A Door rendered in a new place leaves its old place once the new content is queued**, instead of at once.

## Fixes

- Equality functions (`NewSourceEqual`, `NewSourceEqualNoSkip`, `DeriveSourceEqual`, `DeriveBeamEqual`, `RouteDeriveEqual`, `TabStateEqual`) received `(new, old)` on updates, while internals used a different order. They now always get `(old, new)`.
- Door renders during the page render could race on CSP collection.
- A panic in cleanup code during a Door operation, such as in a beam watcher's `Cancel`, could leave the operation's channel open for good.
- Update stream:
  - Ending an instance while updates were being written could crash the process or leave an operation's channel open.
  - A result or gap report for a re-sent update that arrived while it was being written was lost, so the instance later ended with a sync timeout, or the stream panicked.
  - Navigation actions (`ActionLocation*`) were not re-sent after the frame carrying them was lost.
  - A late report of a lost update that had already been re-delivered could end the instance when many updates followed in between.
  - A new stream could not take over while the previous one was stuck writing to a client that stopped reading.
  - A request context canceled with a cause from outside **Doors**, such as a `BaseContext` from `signal.NotifyContext`, made the stream panic.
  - A panic in one call's result callback left the other calls answered in the same report unresolved.
  - The instance ended on reaching `SolitaireQueue` instead of on exceeding it.
- `ActionScroll` options that cannot be encoded to JSON failed inside the update stream; `Call` now reports the encoding error.

## Breaking Changes

| Old | New |
|---|---|
| `CSP.ScriptStrictDynamic` | Removed: `'strict-dynamic'` made browsers block the **Doors** client script, so pages did not work |
| `ServerDisableGzip` turns off gzip for Door updates | `SolitaireDisableGzip` does |
| `Keys:` on `AKeyDown` and `AKeyUp` | `Key:`, named like `Scope` and `Indicator` |

## Migration

```sh
go get github.com/doors-dev/doors@v0.17.0
```

Rename `Keys:` to `Key:` on `AKeyDown` and `AKeyUp`. Remove `ScriptStrictDynamic` from `doors.CSP`. If you turned off gzip with `ServerDisableGzip` and want Door updates uncompressed too, also set `SolitaireDisableGzip`.

---

# Doors `0.16` Release Notes

Doors `0.16` rebuilds the Door layer to close ordering edge cases and stop `Door.Static` append chains from growing memory. Door operations were already applied in order, with the calls they trigger queued after their markup, but rare races between overlapping operations, render errors, and parent re-renders could break that. Render errors no longer reach the browser. Also in this release: race modes for hook calls, joinable key filters, `doors.Once`, a client clock read, and HEAD support for pages.

## Highlights

### Door ordering edge cases

These cases broke the ordering in earlier versions and now hold:

- `Outer` (or `Reload` of an outer Door) followed immediately by `Inner`, before the `Outer` was sent: the update now lands in the new container instead of the old one.
- Calls made while rendering `Door.Static` content (Setter, Emitter, `doors.Call`, scroll) now reach the browser after the static markup.
- A render error that races a newer operation on the same Door can no longer overwrite the newer update, take down its handlers, or leave the Door unreachable (`door N not found`).
- Updating a Door while its parent is still being sent no longer fails the parent when the Door's content holds templ components. On the initial page this used to truncate the response and send the browser into a reload loop.

The rebuild also changes how render errors and a few lifecycle details behave; see [Behavior Changes](#behavior-changes).

### Flat memory for Static append chains

The [Growing Content](./docs/06-door.md#growing-content) pattern replaces the tail Door with `Static(ctx, <>{item}{~(&next)}</>)` on every append. Each `Door.Static` used to leave a context attached to the parent Door until the parent was cleared, so a long feed grew the heap with every item. A static render now leaves nothing behind on the parent except what the item content registers itself, such as hooks and subscriptions.

### Race modes

Requests to one handler can overlap, and they can overtake each other on the way to the server. The `Race` field on all event, form, and hook attrs sets how the backend handles that:

- `doors.RaceSerial` (default): calls run one at a time, in order of arrival
- `doors.RaceParallel`: calls run concurrently
- `doors.RaceStrict`: calls run one at a time, and out-of-order calls are canceled

`RaceStrict` is the new one: a call that arrives after a newer one is canceled instead of run, so an older call never overwrites the result of a newer one. Nothing is reordered, and calls that arrive in order all run. Made for handlers where only the newest input matters — live search, autosave, selection.

```gox
<input
	(doors.AInput{
		Race: doors.RaceStrict,
		On: func(ctx context.Context, r doors.RequestEvent[doors.InputEvent]) bool {
			return false
		},
	})/>
```

A canceled call is silent on event attrs; `$hook`, `$fetch`, and `$sys.emit` reject with a canceled `HookErr`. `ALink` hooks are strict.

See [Events](./docs/08-events.md#race).

### Joinable Keys

`Keys` on `AKeyDown` and `AKeyUp` joins the same way scopes, indicators, and actions do. A `doors.Key` is a `doors.Keys` value on its own; combine several with `.And(...)` or `doors.JoinKeys(...)`, and the handler fires when the event matches any of them.

```go
Keys: doors.Key{Key: "Enter"}.And(doors.Key{Key: "s", CtrlMod: doors.ModOn})
```

### Once

A Door stores its content until replaced, so a large value passed to `Inner` or `Outer` stays in memory while the Door holds it. `doors.Once(v)` renders `v` on the first render only and drops its reference. The trade-off: a Door rendered again comes back empty.

```go
door.Outer(ctx, doors.Once(&UserList{users: users}))
```

See [Door](./docs/06-door.md#once).

### Client clock

`doors.ActionTime` reads the browser's clock. The reading keeps the client's UTC offset, formatted the same way as event timestamps.

```go
var now time.Time
err := <-doors.Call(ctx, doors.ActionTime{}.Into(&now))
```

### HEAD requests

A HEAD request for a page renders the page in full to learn its final status, answers with the same headers as GET, and sends no body. The instance ends at once and is not tracked by the session, so it can't suspend live tabs. Static files and resources answer HEAD with an exact `Content-Length`.

`Conf.ServerDisableHead` answers page HEAD requests with 405 instead. Static files and resources always answer HEAD.

### Call sites in logs

The warning for an action requested from a canceled context carries a `caller` attribute: the file and line of the first frame outside Doors, with generated templates resolved to their `.gox` source. Door rendering errors are logged with the call site of the operation or render that failed.

## Behavior Changes

- **Render errors stay on the server.**
  - When an operation's render fails, nothing is sent. Its channel delivers the error, and the error is logged as `door rendering error`.
  - The page keeps the previous content, but that content is detached: its handlers and subscriptions no longer run. After a failed `Outer`, `Inner` fails until a new `Outer` succeeds or the parent renders the Door again.
  - A Door whose render fails while its parent renders it is left out of the parent's output. Operations on it fail with a placement error until the parent renders it again.
  - The `Component Error` element is gone. It also carried the raw error text in an HTML comment, which reached the browser.
- **`OnClean` of replaced content no longer waits for the replacement.** It can run as soon as the replacing operation starts, before the replacing content renders. The only ordering guarantee is per piece of content: its `OnClean` runs after its `OnReady` has run or been dropped.
- **`Door.Static` content belongs to the parent Door.** Callbacks, hooks, subscriptions, and calls it registers live with the parent, including when the static render fails.
- **`Door.Static` from a beam subscription renders current state.** The static content sees a consistent snapshot, which can be newer than the value that triggered the subscription. Pass the value in if the content must match it.
- **templ components render during the render pass.** Their output is buffered when the component renders, not when the page or update is printed, so a templ error is a render error. It costs one buffer per templ component.

## Fixes

Besides the [ordering edge cases](#door-ordering-edge-cases):

- A `Door.Static` issued from a beam subscription on its parent's content could stall beam updates on the parent for good, and on the whole page when the parent was the page.
- Beam: lock-order deadlocks between `Source` updates and Door or instance teardown, and a panic when a subscription started while its value was being cleaned up.
- A print error, such as a client disconnecting mid-page, could hand a render buffer still in use back to the pool.

## Breaking Changes

| Old | New |
|---|---|
| `Parallel: true` | `Race: doors.RaceParallel` |
| `Keys: []doors.Key{a, b}` | `Keys: a.And(b)` or `Keys: doors.JoinKeys(a, b)` |
| `door.Freeze(ctx)` | Removed: use `door.Static(ctx, content)` to make content final, or `door.Unmount(ctx)` to remove it |
| `Component Error` element for a failed render | Nothing is rendered; the error goes to the operation's channel and the log |

`Door.Freeze` could not be kept consistent with the ordering guarantees above.

## Migration

```sh
go get github.com/doors-dev/doors@v0.16.0
```

`Race`, `Keys`, and `Freeze` are mechanical. If you styled or tested for the `Component Error` element, watch the operation's channel or the log instead.

---

# Doors `0.15` Release Notes — "Solidity"

Doors `0.15` rebuilds the event and lifecycle machinery: server-driven synthetic events, precise lifecycle hooks, one unified action API, optimized memory usage, and the move to GoX v0.3.0.

> Most of the changes of this release are based on development and production feedback from a social platform with live feeds, comments, notifications, and moderation plus paid professional services. The services lean on what is unique to Doors: external systems integrate directly into the stateful session process — no API endpoints, no wrapping of stateful work into stateless logic.
>
> The other driver of this release is preparation for native agentic integration — stay tuned.

## Highlights

### Emitter — synthetic events from the server

`doors.Emitter` is a zero-value attribute handle that dispatches synthetic DOM events — pointer, keyboard, focus, input, change, submit — to its attached elements from server code. One emitter can attach to several elements, and one element can carry several emitters. Emitted events bubble, so event attrs on ancestor elements run too.

Each event method returns `ActionInto[int]`; `Into` captures how many hook requests the emitted events triggered (any failure fails the call). The completion channel delivers only after every triggered hook handler has finished — awaiting the emit means the handlers ran.

```go
var e doors.Emitter
// template: <button (&e) (doors.AClick{On: onClick})>Save</button>

var n int
err := <-doors.Call(ctx, e.Click(doors.PointerEmit{}).Into(&n))
// n = hook requests the emitted events triggered
```

Emit structs (`PointerEmit`, `KeyboardEmit`, `FocusEmit`, `InputEmit`, `ChangeEmit`, `SubmitEmit`) carry only fields that round-trip through dispatch and capture.

Related: the `On` callback on all event, form, and hook attrs is now optional. With nil `On` the request is still accepted (its body discarded unread) and the hook stays registered, so an attr can be attached purely for its client-side effects or as an Emitter round-trip target.

On the client, `$sys.emit(target, event)` is the counterpart: it dispatches a DOM event and resolves after every hook request it triggered has finished, with the request count.

See [Element Handles](./docs/17-element-handles.md).

### Lifecycle hooks: OnReady, OnSettle, OnClean

- `doors.OnReady(ctx, on)` fires at most once when the render cycle that produced the current content completes and its page/update is enqueued for the client. Best-effort: dropped if the cycle fails or is superseded. Use it to start work that must not outrun the markup it targets — e.g. launch the goroutine that streams live updates into freshly rendered content only once that content is on its way to the client.
- `doors.OnClean(ctx, f)` fires exactly once when the content is cleared, on any teardown path. On replacement, old content's `OnClean` runs before new content's `OnReady`.
- `doors.OnSettle(ctx, on, ops...)` runs ops within the current dispatch batch and fires once when everything the batch started — door updates, beam propagation — is processed and enqueued. In a handler, the batch spans the whole handler. Two practical uses: a reliable point to collect information gathered during render, and controlled batched UI updates — issuing the next batch from the `on` callback guarantees it lands after the previous one.

`doors.HoldSettle(ctx)` keeps the current dispatch batch open after the handler returns: `OnSettle` callbacks, indicators, scopes, and the `$hook` promise wait until the returned release func is called. Use it when a handler hands work to another goroutine or subsystem — loading indicators and the client's hook promise stay pending until the work actually finishes, not until the handler returns.

Callbacks execute inline on the goroutine firing the frame (or the calling goroutine when the frame already fired); the must-not-block rule is unchanged.

`doors.Go` now starts its function only after the surrounding render cycle is enqueued for delivery, so Door updates made inside always land after their host markup.

See [Door](./docs/06-door.md).

### Unified Call and completion channels

`doors.Call(ctx, action)` returns a plain `<-chan error`: nil on success, an error on failure, closed without a value on cancel. Client results are captured by arming the action with `Into` instead of a generic call variant.

```go
var res string
ch := doors.Call(ctx, doors.ActionEmit[string]{Name: "toast", Arg: msg}.Into(&res))
// res is valid once ch delivers nil
```

`$on(...)` action handlers may now return a `Promise` — the old `async actions are prohibited` error is gone.

In the same spirit, all mutating operations return their completion channel directly: door operations, `doors.Reload`, and `Source` updates now return `<-chan error`, optional to use; the `X*` variants are gone — see [Breaking Changes](#breaking-changes). The `Source` completion contract is refined: nil means propagated, `context.Canceled` means superseded by a newer update, closed without a value means suppressed (equal value or no subscribers).

### Setter — stateless attribute control

`doors.Setter` replaces the removed `AShared`: a zero-value attribute handle whose `Set(name, value)` returns an action that sets the attribute on every attached live element.

```go
var locked doors.Setter
// attach: <button (&locked)>Save</button> <button (&locked)>Publish</button>

doors.Call(ctx, locked.Set("disabled", true))
doors.Call(ctx, locked.Set("hidden", nil)) // removes the attribute
```

Values follow template attribute semantics (nil/false remove, true sets bare). Setter is stateless: a rerendered element returns to its template attributes. `Set(...).Into(&n)` captures the number of live elements reached.

### TabState — per-tab state that survives reload

`doors.TabState[T](ctx, key)` returns a `Source[*T]` kept by the browser tab: it survives reload and in-app navigation, back and forward keep the latest value, other tabs do not see it, and it never appears in the URL. Meant for small UI state that does not belong in the address bar: an open panel, a draft filter, a wizard step.

```gox
~~
step := doors.TabState[int](ctx, "step")
~~
~(step.Bind(elem(v *int) {
	~(if v == nil {
		<div class="skeleton"></div>
	} else {
		~(Steps{Current: *v})
	})
}))
```

The stored value reaches the server after the first render, so it is `nil` until then; after the sync a missing key reads as the zero value, and updating with `nil` removes the key. `doors.TabStateEqual` takes a custom comparator.

### Parallel hooks

Calls to one handler were always serialized. `AHook`, `ARawHook`, `ASubmit`, and others gain `Parallel bool`: with it, calls to the same handler overlap, and a `true` result stops new calls while the running ones finish. Resource hooks (`NewHook`, script and style sources) always run parallel. Leave it false unless overlapping calls are required.

### Door: Freeze and flexible Outer

- `Door.Freeze(ctx)` keeps the Door's current markup on the page while releasing hooks, subscriptions, and nested Doors on the server. Meant for feed-like content that goes final; the Door keeps its stored state and can be mounted again.
- `Door.Outer` accepts `any` renderable content instead of only `gox.Elem` — comps, strings, slices all work; nil leaves an empty live container, and a typed-nil `Elem` no longer panics.

### Context and sessions

`doors.Ctx(ctx)` propagates user `context.WithValue` values through the render subtree — visible in nested renders, event handlers, and later door updates — while cancelation, deadlines, and Doors ownership stay with the enclosing render:

```gox
~>(doors.Ctx(context.WithValue(ctx, themeKey{}, "dark"))) <>
    // subtree sees ctx.Value(themeKey{})
</>
```

- `doors.HasSession` / `doors.HasInstance` report which Doors API level a context supports.
- `Beam.Sub`, `Read`, `ReadAndSub`, and `Watch` now work outside an instance (e.g. on `SessionContext` or a background context); such subscriptions attach directly to the source and end when their context is canceled.
- `doors.Logger(ctx)` returns the configured `*slog.Logger`, falling back to `slog.Default`.
- `doors.IDNumber(ctx)` returns an instance-unique `uint64`.
- `WithSessionTracker` accumulates: repeating the option installs several observers, run in registration order.
- Sessions are created lazily on first actual touch — requests that never use the session (static resources, crawlers) allocate no session state. Cookies and expiry semantics are unchanged.

### App and platform

- `doors.WithPrinter(func(next gox.Printer) gox.Printer)` wraps the HTML output printer once per drain unit, after all framework transforms. See [Printer Middleware](./docs/22-printer-middleware.md).
- `App.Drain(migrate bool, callback)`: with `true`, live instances end on link navigation and history restore with a forced page load, and the server id cookie stops refreshing so sticky routing releases the browser to the new process; with `false`, instances end on their own. The callback runs on its own goroutine, so `server.Shutdown` inside it no longer deadlocks. `App.Migrating()` reports the state.
- `IndicatorAttr.Value` and the `IndicateAttr*` helpers take `any` with the same template attribute semantics as `Setter.Set`: nil and false remove the attribute for the duration, true sets it bare.
- `AHook`, `ARawHook`, `ASubmit`, and `ARawSubmit` gain `RequestTimeout time.Duration`, overriding `Conf.RequestTimeout` per hook.
- `ActionLocationRawReplace{URL}` replaces the current history entry with a literal URL, complementing `ActionLocationRawAssign`.
- Replace-instead-of-push navigation: `ALink.HistoryReplace` for links, `doors.HistoryReplaceContext(ctx)` for programmatic `Source` updates backed by the URL.
- Exported error sentinels for `errors.Is`: `ErrPathModel`, `ErrPathEncode`, `ErrExecution` (action reached the browser and failed there), `ErrTerminated` (instance ended first). Hook registration on a released door now yields `context.Canceled`.
- `Location` marshals to JSON with `segments`/`query` tags; nil encodes as `[]`/`{}` instead of null.
- The `doors.css` resource and its head `<link>` are removed: the `d0-r` rule is applied via a constructed stylesheet in the blocking head script, so it holds at first paint and a strict `style-src` CSP no longer needs the doors resource origin.

### Lower per-instance memory

Registered hooks no longer pin their attr structs: trigger closures capture only the handler and body limit, so serialized attribute config (scopes, indicators, actions) is garbage-collectable right after render. On top of that, pooled gzip writers are returned on finalize instead of held until client ack.

Real-life data from a heavy page with 500+ interactive elements: per-instance memory dropped from ~800 KB to ~300 KB.

### GoX v0.3.0

Doors now requires GoX v0.3.0, which merges `Editor`/`EditorComp` into `Comp`/`Elem`. `Door` is a plain `gox.Comp`; template usage `~(&doors.Door{})` is unchanged. Direct-render and signature changes are listed under [Breaking Changes](#breaking-changes).

### Documentation

Godocs across the public API were rewritten as contracts. `docs/17-shared-attr.md` became [docs/17-element-handles.md](./docs/17-element-handles.md), covering Setter and Emitter together. `ALink` docs no longer claim a nil `OnError` defaults to `ActionLocationReload`; a failed navigation reverts to the previous history entry.

## Fixes

- `doors.A` on a door's container element no longer overwrites the door's parent marker, which broke the door's next update on the client.
- `Setter.Set` rejects `gox.Mutate` values (such as `doors.Class`) instead of silently replacing the attribute; plain values like `Set("class", "hl")` remain the supported form.
- The client aborts its open long-poll and report stream when the connector pauses (pagehide, hidden-tab disconnect), freeing server connections immediately and unblocking back/forward cache.
- Closed an unlocked-read race in door container tracking.

## Breaking Changes

### GoX v0.3.0 (Editor merged into Comp)

| Old | New |
|---|---|
| `github.com/doors-dev/gox` v0.2.3 | `github.com/doors-dev/gox` v0.3.0 |
| `Door.Edit(cur gox.Cursor) error` | `Door.Main() gox.Elem` (or `cur.Comp(door)`) |
| `Beam.Bind(...) gox.EditorComp` | `Beam.Bind(...) gox.Elem` |
| `Beam.RouteBeam(...) gox.EditorComp` | `Beam.RouteBeam(...) gox.Elem` |
| `Source.Route(...) gox.EditorComp` | `Source.Route(...) gox.Elem` |
| `doors.Route(...) gox.EditorComp` | `doors.Route(...) gox.Elem` |
| `doors.Go(f) gox.Editor` | `doors.Go(f) gox.Elem` |
| `doors.Status(code) gox.Editor` | `doors.Status(code) gox.Elem` |

```go
// old
return door.Edit(cur)
// new
return cur.Comp(door)
```

### X* variants merged into base methods

All return `<-chan error`; ignore the channel for fire-and-forget.

| Old | New |
|---|---|
| `Door.XInner` / `XOuter` / `XStatic` / `XReload` / `XUnmount` | `Door.Inner` / `Outer` / `Static` / `Reload` / `Unmount` |
| `doors.XReload` | `doors.Reload` |
| `Source.XUpdate` / `Source.XMutate` | `Source.Update` / `Source.Mutate` |

### Call rework

| Old | New |
|---|---|
| `XCall[T](ctx, action) <-chan CallResult[T]` | `Call(ctx, action.Into(&dst)) <-chan error` |
| `Call(ctx, action)` (no return) | `Call(ctx, action) <-chan error` |
| `CallResult[T]` | removed |
| `ActionEmit{Name, Arg}` | `ActionEmit[T]{Name, Arg}` (`ActionEmit[any]` to ignore the result) |

### Renames

| Old | New |
|---|---|
| `doors.InstanceId` | `doors.InstanceID` |
| `doors.SessionId` | `doors.SessionID` |
| `App.Drain(callback)` | `App.Drain(migrate bool, callback)` |

### Removed APIs

| Old | New |
|---|---|
| `AShared` / `NewAShared` | `doors.Setter` |
| `AKeyDown.Filter` / `AKeyUp.Filter` | `AKeyDown.Keys` / `AKeyUp.Keys` |
| `Free` | `DetachedContext` |
| `FreeRoot` | `InstanceContext` |
| `Source.RouteSource` | `Source.Route` |
| `RouteLocationDefault{,Beam,Bind,Comp}` | `RouteDefault{,Beam,Bind,Comp}` |

## Migration

```sh
go get github.com/doors-dev/doors@v0.15.5
```

Update GoX to v0.3.0 alongside, then apply the renames in the tables above — all mechanical. The only behavioral shifts to review are the completion-channel contracts on `Call`, door operations, and `Source` updates.

---

# Doors `0.14` Release Notes — "Altitude"

Doors `0.14` is a focused ergonomics release. The changes are small in surface area, but they make daily Doors code feel more coherent for developers and users.

## Highlights

### GoX syntax coherence

Doors now uses GoX v0.2 syntax.

**Go snippets** used `~{ ... }` to switch from template mode into plain Go statements. The curly-brace delimiters were easy to confuse with regular Go blocks when scanning templates quickly, especially nested ones, and implied a scope boundary that doesn't actually exist.

```gox
<>
    ~// Old
    ~{
        user := db.Get(id)
        items := user.Items
    }

    ~// New
    ~~
    user := db.Get(id)
    items := user.Items
    ~~
</>
```

The new `~~ ... ~~` delimiters are visually distinct and don't create a scope that isn't actually there.

**Inline expressions** used `~func { ... }` for multi-statement blocks that evaluate at render time and return a value into the template. The form looked like a Go function literal but wasn't one - it was a GoX-specific construct.

```gox
    <>
    ~// Old
    ~func {
        user, err := db.Get(id)
        if err != nil { return <span>error</span> }
        return Card(user)
    }

    ~// New
    ~({
        user, err := db.Get(id)
        if err != nil { return <span>error</span> }
        return Card(user)
    })
</>
```

The new form is just a placeholder `~(...)` with `{ ... }` inside. In attribute values, the `~` is dropped as usual:

```gox
<input checked=({ return ok })>
```

Old syntax is still supported and compiles without issues. To migrate existing templates, make sure you have the latest GoX toolchain. The GoX LSP formatter and `gox fmt` both auto-convert the old syntax.

See [Template Syntax](./docs/03-template-syntax.md).

### Path model segments

Path models now support prefix tags: put the shared URL segment or prefix in the struct-tag key, then list variants under it in the tag value. This removes the repeated path segments that used to make local route groups noisy:

```go
// Old
type ArticlePath struct {
	Section ArticleSection `path:"/article/:ID | /article/:ID/edit | /article/:ID/settings"`
	ID      int
}

// New
type ArticlePath struct {
	Section ArticleSection `"/article/:ID":" | edit | settings"`
	ID      int
}
```

Variants describe only what changes inside that area, while the shared prefix lives in the tag key. This makes path models much easier to split by concern and keeps large applications from accumulating one oversized route model.

Old `path:"..."` tags and bool marker fields remain supported as compatibility syntax.

See [Routing](./docs/05-routing.md).

### Zero-delay reconnect

When the network drops, the sync client backs off with progressive reconnect delays, up to the maximum retry delay. Previously, if the network recovered while the browser was still waiting inside a long retry delay, the next user action could still appear delayed until the scheduled reconnect fired.

Now, user activity resets the pending sync reconnect delays and triggers an immediate reconnect attempt. After a long network interruption, a click, input, or navigation no longer waits behind an old backoff timer.

This closes the last visible gap where Doors' server-driven sync model could surface to the user after network recovery.

### Navigation error handling

Failed Doors link navigation no longer reloads the page by default.

Previously, a failed navigation behaved more like a traditional PHP-style server-rendered app: if the network was lost, the browser could leave the current page and show its own connection error page. That made sense as a conservative SSR fallback, but it is not how users expect a modern web app to behave.

Now there is no default error action. You can still specify your own `OnError` actions for fallback UI, notifications, or recovery behavior. If a Doors link optimistically changes the URL and the navigation hook fails, the URL change is reverted instead of turning into a full browser-level failure page.

## Other improvements

### ⚡ Claude Fable codebase audit

Doors completed a Claude Fable audit covering the entire codebase, including the reactive state layer, Door engine, instance/session HTTP handling, routing/path models, printing/resources, TypeScript client, and public hook APIs. The audit used parallel subsystem reviews, then each finding was re-verified by hand against the actual source.

All findings were fixed. The follow-up work tightened sync and screen cleanup, path decoding/encoding edge cases, form and hook error handling, resource build failures, request-body limits, client recovery paths, and several race/leak-prone lifecycle edges. Regression coverage was added around the fixes so these cases stay closed.

### Ecosystem level-up: official Caddy plugin

[`doors-caddy`](https://github.com/doors-dev/doors-caddy) is the official Caddy plugin and Go integration library for production Doors deployments. It solves three stack-level problems:

- **Rollouts without user interruption.** For stateful server-driven apps, rollouts are usually painful because live sessions must stay connected to the process that owns them. Doors no longer has that pain: Kubernetes + Caddy plugin + Argo Rollouts can provide seamless rollouts. The user keeps a complete, coherent app version throughout the live session, while normal navigation moves them to the fresh deployment.
- **Sticky load balancing.** A Doors instance is live on one server. The balancer is responsible for initial assignment; after that, the user sticks to that server until the session ends. 
- **Geo-based redirects.** UX responsiveness depends on server location. The plugin can redirect users to the closest regional domain by country, while leaving Doors system paths and non-GET requests untouched.

---

# Doors `0.13` Release Notes — "Harmony"

## Highlights

### Performance control

`SolitaireFrameTime` now controls the entire sync cycle — both server-to-client flushes and client-to-server reports. That enables precise performance tuning.

The default is ~33ms (30 FPS). Lower values increase UI responsiveness; higher values reduce syscall frequency and Go scheduler load.

### Streaming reports

Chromium-based browsers can send client reports over persistent HTTP streams instead of individual POST requests, reducing connection overhead.

This is enabled by default when the browser and connection support streaming request bodies. Unsupported browsers fall back to the previous behavior automatically. Some deployment infrastructure, including some reverse-proxy setups, does not handle streaming request bodies correctly; set `SolitaireDisableReportStreaming` after checking the full production path.

### Solitaire engine rewrite

The sync engine (client and server) has been restructured: the connection handler is split into dedicated sender and receiver components, with a new frame-based write controller and adaptive RTT estimation.

## Details

**Separated push and pull.** Server-to-client sync and client-to-server reporting now run over independent connections, each with its own lifecycle. This avoids unnecessary connection churn and keeps the coupling between directions intentional rather than accidental.

**Explicit framing.** Server-to-client data is now organized into deliberate frames. The server controls when a frame goes out and the client responds to complete frames, so behavior no longer depends on incidental network fragmentation or system buffer behavior — making the flow more controllable.

**Report loss detection.** In the previous design, the server's response to a client report served as implicit delivery confirmation. With separated connections, that guarantee is gone. The protocol now carries explicit acknowledgments so the client can detect and retransmit dropped reports.

**Adaptive timing.** The server continuously estimates round-trip time from live traffic and uses it to pace recovery probes.

**WebTransport-ready.** The new implementation is transport-agnostic — ready for WebTransport support when the standard becomes more common, with no structural changes needed.

---

# Doors `0.12` Release Notes — "Romance"

Doors `0.12` is a broad release focused on making the public API more direct: `App` replaced `Router`, page routing is built entirely on reactive state, writable derived views expand the state toolkit, and several verbose APIs were tightened into a cleaner shape.

This release has migration-impacting changes for applications written against `0.8.x`-`0.10.x`. Start with the [migration guide](./MIGRATION.md) when updating an existing codebase.

## Highlights

### App entry point

`doors.NewApp(...)` replaces the old router setup. The page function receives a Doors runtime context plus `doors.Request`, then returns the root `gox.Comp` directly:

```go
app := doors.NewApp(func(ctx context.Context, r doors.Request) gox.Comp {
	return App{}
})

http.ListenAndServe(":8080", app)
```

The returned app is a regular `http.Handler`, so it can be passed to `net/http`, mounted in another mux, or wrapped with middleware.

See [App](./docs/04-app.md).

### Middleware and static files

Static files and page request pre-processing now use app middleware:

```go
app.Use(
	doors.UseFS("/assets/", assetsFS, doors.CacheControlImmutable),
	doors.UseDir("/public/", "./public", doors.CacheControlStatic),
)
```

`UseFS`, `UseDir`, `UseFile`, and `UseResource` replace the old `RouteFS`, `RouteDir`, `RouteFile`, and `RouteResource` route types. Cache-control presets are exported for common static, HTML, API, private, and immutable responses.

See [App middleware](./docs/04-app.md#middleware).

### All page routing is reactive state

The current URL is now exposed as `doors.Source[doors.Location]`, and path-model routes are declared inside the page component with `doors.Route(...)`:

```gox
~(doors.Route(
	doors.RouteModel(elem(p doors.Source[Path]) {
		~Page{path: p}
	}),
	doors.RouteLocationDefaultComp(NotFound{}),
))
```

The matched route receives a live source or beam. Updating the source updates the browser URL and reroutes the page instance without a full reload.

Path models still support the existing bool-field variant style. `0.12` also adds compact typed `int` variants with `|`-separated path patterns.

See [Routing](./docs/05-routing.md) and [Navigation](./docs/09-navigation.md).

### State routing and derived state

`Source[T]` and `Beam[T]` now share a richer state model:

- `DeriveBeam` / `DeriveBeamEqual` create read-only derived views.
- `DeriveSource` / `DeriveSourceEqual` create writable derived views over a parent source.
- `Source.Route` and `Beam.RouteBeam` branch UI on any reactive value, not only URLs.

This makes route switching, tab panels, feature gates, and nested state views use the same primitive.

See [State](./docs/07-state.md).

### Joinable indicators, scopes, actions, and query matchers

Hook options that used to accept slices now accept a single joinable interface value:

- `doors.Indicators`
- `doors.Scopes`
- `doors.Actions`
- `doors.QueryMatcher`

Single helpers can be passed directly, and multiple values compose with `.And(...)` or the `Join*` helpers:

```go
Indicator: doors.IndicateClass("loading").And(doors.IndicateAttrQuery("#spinner", "aria-busy", "true"))
```

This removes the old `Only` helper families and makes single-value cases less noisy.

See [Indication](./docs/11-indication.md), [Scopes](./docs/10-scopes.md), [Actions](./docs/12-actions.md), and [Navigation active links](./docs/09-navigation.md#active).

### App configuration

Configuration now lives on `NewApp` options:

```go
app := doors.NewApp(page,
	doors.WithConf(doors.Conf{RequestTimeout: 20 * time.Second}),
	doors.WithCSP(doors.CSP{ConnectSources: []string{"https://api.example.com"}}),
	doors.ESProfile{Minify: true, JSX: doors.JSXReact()},
)
```

Use `doors.ESProfile{...}` for simple esbuild settings and `doors.WithESProfiles(...)` when named profiles or full esbuild options are needed.

See [Configuration](./docs/21-configuration.md) and [JavaScript](./docs/15-javascript.md).

### Door method names

The low-level `Door` API was renamed into a more concise and expressive system, making direct Door manipulation cleaner:

| Old | New |
| --- | --- |
| `Update` | `Inner` |
| `Rebase` | `Outer` |
| `Replace` | `Static` |
| `Delete` | `Static(ctx, nil)` |
| `Clear` | `Inner(ctx, nil)` |

The `X*` completion variants follow the same names: `XInner`, `XOuter`, `XStatic`, `XReload`, and `XUnmount`.

See [Door](./docs/06-door.md).

## Breaking Changes

The following old router APIs were removed:

- `doors.NewRouter`
- `doors.UseModel`
- `doors.UseRoute`
- `doors.UseFallback`
- `doors.UseSystemConf`
- `doors.UseCSP`
- `doors.UseESConf`
- `doors.UseServerID`
- `doors.UseSessionCallback`
- `doors.UseErrorPage`

The following old types and helpers were also removed or renamed:

- `doors.RequestModel`
- `doors.Response`, `doors.ResponseComp`, `doors.ResponseRedirect`, `doors.ResponseReroute`
- `doors.RouteFS`, `doors.RouteDir`, `doors.RouteFile`, `doors.RouteResource`
- `doors.SystemConf` -> `doors.Conf`
- `doors.ESOptions` / `doors.ESConf` -> `doors.ESProfile` or `doors.WithESProfiles`
- `doors.NewBeam` / `doors.NewBeamEqual` -> `doors.DeriveBeam` / `doors.DeriveBeamEqual`
- `doors.Sub(...)` -> `beam.Bind(...)`
- `doors.Inject(...)` -> `beam.Effect(ctx)`
- `doors.NewLocation(ctx, model)` -> `doors.NewLocation(model)`
- `doors.IndicatorOnly*`, `doors.ScopeOnly*`, `doors.ActionOnly*`, and `doors.QueryMatcherOnly*`

## Migration

Upgrade the module first:

```sh
go get github.com/doors-dev/doors@latest
```

Then follow the [migration guide](./MIGRATION.md). It includes mechanical rewrite tables, worked examples, and grep checks for finding old API usage after the first pass.

The highest-impact migration areas are:

- move from router registration to `doors.NewApp(...)` plus routes rendered inside the page component
- replace static route declarations with `app.Use(...)` middleware
- change response-returning handlers into components that return `gox.Comp`
- move HTTP redirects to middleware and in-instance reroutes to location-source updates
- update request helper signatures from `doors.Request` to `doors.RequestCommon` outside the page factory
- replace slice fields for indicators, scopes, actions, and query matchers with joinable values
- rename removed older `Door`, beam, and location helpers
