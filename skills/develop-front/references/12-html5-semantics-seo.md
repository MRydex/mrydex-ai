## 12. HTML5 — Structure, Semantics, Accessibility and SEO

> This file is **framework-agnostic**: it covers the HTML5 fundamentals that the Angular template
> conventions of [03-html-templates.md](./03-html-templates.md) build on. The Angular-specific parts
> (control flow, `@angular/aria`, BEM applied to components, bindings) live there; here goes
> **pure** HTML, whether or not Angular is involved. For CSS3 see
> [13-css3-layouts-animations.md](./13-css3-layouts-animations.md).

### Index

- 12.1 Base concepts
- 12.2 Global structure and `<head>`
- 12.3 Semantic markup vs. "divitis": landmarks and heading order
- 12.4 Tags that go together (semantic recipes)
- 12.5 Replaced elements and multimedia
- 12.6 ARIA: "no ARIA is better than bad ARIA"
- 12.7 Native forms and modern interactive components
- 12.8 SEO and metadata in Angular (`Title` / `Meta`, SSR)
- 12.9 Focus management

### 12.1 Base concepts

- **HTML** (HyperText Markup Language): **declarative** language that describes and structures
  content. It delegates **presentation** to CSS and **interactivity** to JavaScript.
- **Tag vs element**: the *tag* is the opening mark `<tag>` and the closing mark `</tag>`; the
  *element* is the complete set (tags + inner content).
- **Correct nesting**: close in reverse cascade — the last element opened is the first one closed.
- **Omitting tags**: the spec allows omitting certain closings (e.g. `</li>`), but good
  practice is to **always close them** for consistency and readability.
- **Accessibility criterion**: audit against **WCAG 2.2 AA**. WCAG 3.0 is a Working Draft (10/09/2026),
  it does not replace or deprecate WCAG 2: its criteria are not cited as a requirement.

### 12.2 Global structure and `<head>`

```html
<!DOCTYPE html>            <!-- HTML5 standard; avoids "quirks mode" -->
<html lang="es">          <!-- root element; correct lang for accessibility/SEO -->
<head>
  <meta charset="UTF-8">  <!-- accents and emojis without encoding failures -->
  <meta name="viewport" content="width=device-width, initial-scale=1.0"> <!-- responsive -->
  <title>Título de la pestaña</title>           <!-- Google's H1 in results (SEO) -->
  <meta name="description" content="Resumen…">  <!-- search engine snippet -->
  <meta name="theme-color" content="#0099ff">   <!-- native browser bar color -->
  <link rel="icon" type="image/png" href="/favicon.png"> <!-- if omitted, it looks for /favicon.ico -->
  <link rel="canonical" href="https://www.example.com/page"> <!-- main URL; avoids duplicates -->
</head>
```

- `<head>` holds **metadata** and the loading of resources that are not visually rendered.
- `<title>`: aim for **50–60 characters** (Google truncates what exceeds that). `description`: **150–160
  characters**; it is not a direct ranking factor, but it is the snippet text — a bad
  `description` lowers the CTR even if the ranking is good.
- In a **SPA** (Angular included) these two tags are not static per page: they must be updated
  per route. See §12.8.

### 12.3 Semantic markup vs. "divitis": landmarks and heading order

- `<div>` and `<span>` are **neutral** (block / inline). Use them **only** for layout when
  **no** suitable semantic tag exists.
- **Headings `<h1>`–`<h6>`**: they structure importance, not font size (that is CSS).
  - A document has **a single `<h1>`**.
  - **Do not skip levels** (`<h1>` → `<h3>` without an `<h2>` in between): a screen reader navigates the
    document by jumping from heading to heading; a level jump is read as "I missed a
    section" and breaks the mental map of the page. Always go down one level at a time.
  - The order of the headings in the DOM is the order in which the screen reader announces them —
    **it does not depend on the visual order the CSS gives** (flex/grid `order` does not reorder
    heading navigation).
- **Section landmarks** (each one exposes an **implicit ARIA role**; a screen reader can
  jump straight between landmarks with one key, without reading the whole document):

  | Tag | Implicit role | Use |
  |---|---|---|
  | `<main>` | `main` | **Main and unique** content of the page. It does not include elements repeated across pages (global navbars, global footers). There must be **only one** per document. |
  | `<header>` | `banner` (at the root) / no landmark role inside `<section>`/`<article>` | Introductory/navigation group. |
  | `<nav>` | `navigation` | Block of navigation links. If there are several, tell them apart with `aria-label` (`<nav aria-label="Principal">`, `<nav aria-label="Migas de pan">`). |
  | `<section>` | `region` (only if it has an accessible name: `aria-labelledby`/`aria-label`) | Thematic grouping of content. A `<section>` without an accessible name is not a real landmark for the screen reader, it is only visual grouping. |
  | `<article>` | `article` | Self-contained content, fully meaningful if extracted and distributed in isolation. |
  | `<aside>` | `complementary` | Tangential/secondary content (tags, side tools). |
  | `<footer>` | `contentinfo` (at the root) | Footer of a section or document (authorship, legal, copyright). |

- **Text emphasis**:
  - `<strong>` → semantic importance (bold by default).
  - `<em>` → stress emphasis (italic by default).
  - `<small>` → secondary comments, footnotes, legal notices. **Not** for mere aesthetics.
- **`<search>`** wraps search boxes and filters: it is the search landmark, without `role="search"`.

### 12.4 Tags that go together (semantic recipes)

- **`<label>` + `<input>`** — the `label` names the field and connects through `for` (label) = `id`
  (input); when the text is clicked, focus jumps to the field.

  ```html
  <label for="email-user">Correo electrónico:</label>
  <input type="email" id="email-user" name="email" placeholder="name@example.com">
  ```

- **`<picture>` + `<source>` + `<img>`** — responsive images. `<source>` gives options depending on the
  screen; **always** close with a fallback `<img>`.

  ```html
  <picture>
    <source media="(min-width: 50em)" srcset="banner-large.jpg">
    <source media="(min-width: 25em)" srcset="banner-movil.jpg">
    <img src="banner-default.jpg" alt="Banner de bienvenida">
  </picture>
  ```

- **`<dl>` + `<dt>` + `<dd>`** — description lists (glossaries, key-value pairs). `<dt>` term,
  `<dd>` description.
- **`<ul>`/`<ol>` + `<li>`** — lists admit **only** `<li>` as direct children (no loose
  text). `ul` unordered, `ol` numbered.
- **`<figure>` + `<figcaption>`** — figure/illustration with a caption.
- **`<table>` + `<tr>` + `<th>`/`<td>`** — tabular data: row by row, with header cells
  (`<th scope="col">`/`<th scope="row">`) or data cells (`<td>`). The `scope` attribute is what
  lets a screen reader announce "column: Total" when entering each cell — without it,
  a data table is unreadable by voice even if it looks perfect.
- **`<select>` + `<option>`** — dropdown menu of options (for modern styling see
  [13-css3-layouts-animations.md](./13-css3-layouts-animations.md) §13.20).

### 12.5 Replaced elements and multimedia

Their dimensions/content come from an external resource; they carry no plain text content and
do not require a native closing tag.

- **`<img>`**:
  - `src` (path), `alt` (alternative text: accessibility + SEO + network fallback). `alt=""` (empty,
    not absent) for purely decorative images: it tells the screen reader explicitly to
    ignore it, instead of reading the file name.
  - `loading="lazy"` defers loading until the image gets near the viewport. Do **not** use it on
    *above the fold* images (the initially visible top part): it delays the LCP.
- **`<audio>` / `<video>`**:
  - `controls` shows the native UI (its look varies by browser).
  - `autoplay` is **blocked** unless accompanied by `muted`.
  - `loop` (infinite restart), `poster` (cover image of the video).
  - **`<track kind="captions" src="..." srclang="es" label="Español">`** inside `<video>` adds
    subtitles/captions — it is the native way to make a video accessible to deaf users or users with the
    audio off; without `<track>`, the spoken content of the video has no text equivalent at all.
- **`<iframe>`** (embeds an isolated external document):
  - `allow` configures permissions/hardware APIs (gyroscope, accelerometer, clipboard…).
  - `allowfullscreen` allows requesting full screen.
  - **Security**: a site can block being embedded through HTTP headers to prevent
    **clickjacking**.

### 12.6 ARIA: "no ARIA is better than bad ARIA"

This is the first W3C rule about ARIA (*"No ARIA is better than Bad ARIA"*) and the most
violated in practice: adding `role`/`aria-*` to an element that already had the correct semantics,
redundantly or contradictorily, **worsens** the screen reader experience instead of
improving it — it lies about what the element is and what it does.

**The 5 ARIA rules (W3C ARIA Authoring Practices), in priority order:**

1. **If a native HTML element exists with the semantics and behavior you need, use it** instead of
   re-implementing the role and behavior with `role` + ARIA on a generic element.
   A `<button>` brings for free: role, `:focus` state, activation with Enter/Space, inclusion in the
   tab order. A `<div role="button">` brings none of that: the keyboard has to be wired by
   hand and it is easy to forget a case (Space, for example).
2. **Do not change the native semantics** unless it is absolutely necessary (e.g. do not put
   `role="heading"` on a `<div>` if you can use `<h2>`).
3. **Every interactive control built with ARIA must be 100% keyboard operable** (visible focus, and
   the keys expected for that role — arrows in a `listbox`, Enter/Space in a `button`, Escape
   to close a `dialog`).
4. **Do not use `role="presentation"` or `aria-hidden="true"` on an element that can receive
   focus** (it breaks keyboard navigation: the element is still reachable with Tab but the
   screen reader treats it as if it did not exist).
5. **Every interactive element needs an accessible name** (visible text, `aria-label` or
   `aria-labelledby`) — an icon button with no text or `aria-label` is a mute button for a screen
   reader.

```html
<!-- ❌ BAD — reinvents a button, forgets the keyboard and is redundant -->
<div role="button" tabindex="0" onclick="save()" aria-label="Guardar">Guardar</div>

<!-- ✅ GOOD — the native element already solves the 5 rules -->
<button type="button" (click)="save()">Guardar</button>
```

- **`hidden`** → global boolean attribute; the browser skips the visual render (native equivalent of
  a hidden state controllable by JS, without fighting `display: none` via CSS).
- **Generic `role="…"`**: reserve it for cases with no native equivalent (`role="alert"`, composite patterns like `tablist`/`tab`/`tabpanel`). For those complex patterns
  in Angular, use `@angular/aria` (see [03-html-templates.md](./03-html-templates.md) §3.1) instead of
  assembling the `role`/keyboard by hand.
- `target="_blank"` + **`rel="noreferrer"`** → when opening external links in a new tab, it prevents
  vulnerabilities and restricts sending the `Referer`.
- `download` → forces the file to download instead of navigating (limited to the **same domain**).
- **Side effect of `id`s**: an `id` in HTML creates a global reference on `window` (direct access
  from JS). Abusing it is discouraged because of the risk of collisions.

**Cases that are often done wrong:**

- **`disabled` takes the control out of focus**: someone using a screen reader does not find out it exists. In an
  action worth discovering (toolbar button, row action), use `aria-disabled="true"` and block the action
  in the handler:
  `<button type="button" [attr.aria-disabled]="!canSave()" (click)="canSave() && save()">`.
- **Repeated names**: ten "Editar" buttons in a table read the same. Add the row's data with hidden
  text (`Editar <span class="u-sr-only">{{ row.name }}</span>`) or with `aria-label`. The accessible name
  contains the visible text as is (WCAG 2.5.3) and does not repeat the role: `<nav aria-label="Principal">`, not
  "Navegación principal".
- **Status message** (notice, "Copiado", result of an action): `<output>`, not `<p role="status">` (Sonar
  `Web:S6819`); it already carries an implicit `role="status"`. It is inline: `display: block` in its class if it goes on its own
  line. It only admits phrasing content (text, `<span>`, `<strong>`): with `<p>` or `<div>` inside, leave
  `role="status"` on the container.
- **Clickable icon** (close, delete): `<button type="button" [attr.aria-label]>` with the icon inside a
  `<span aria-hidden="true">`, never `<span role="button" tabindex="0">` with a hand-written `keydown` (Sonar `Web:S6819`).
  The icon classes (`mask` + `background-color`) go on the `<span>`, not on the `<button>`; the button carries the reset
  `display: inline-flex; padding: 0; border: 0; background: none;`.
- **Accessible name of a `<select>`** (Sonar `Web:S7927`): the visible text is the chosen option, so the
  `aria-label` uses a word that is in the options (`aria-label="Página"` with options "Página 3"), not a
  different phrase ("Página de la firma").
- **`role="application"` on purpose** (canvas or box moved with arrows): Sonar `Web:S6845` flags its
  `tabindex`. It is a false positive: without that role, the screen reader keeps the arrows. Mark it on the same
  line that opens the tag: `<!-- NOSONAR: reason --><div`.
- **`<ul>` without bullets in Safari**: with `list-style: none` or `display: flex` Safari stops announcing it as a
  list. If the list matters (menu, tags, cards), put `role="list"` on that `<ul>`; elsewhere it is redundant.

### 12.7 Native forms and modern interactive components

- `<form method="post" action="…">` → native capture and submission of data.
- `<fieldset>` + `<legend>` → visual/semantic grouping of fields with a title (e.g. a group of
  radios "Método de pago" needs a `<legend>`, a loose `<label>` above is not enough).
- **`<label>` association**: link it unambiguously to enlarge the click area and give
  accessibility. Two ways: **wrap** the input with the `<label>`, **or** use `for` = `id` of the
  input.
- **Semantic `<input>` types** (`email`, `tel`, `number`, `date`, `color`, `search`…) →
  native validation and adapted keyboard on mobile (`type="tel"` shows a numeric keyboard, `type="number"` does not
  — and it also admits unwanted increment arrows on a phone).
- **`inputmode`** (`numeric`, `decimal`, `tel`, `email`, `url`, `search`, `none`) → controls the
  virtual keyboard **without** changing the data type or the validation; useful when the value is text but
  is entered with digits (e.g. a postal code: `type="text" inputmode="numeric"`).
- **`autocomplete`** with a specific token (`"email"`, `"given-name"`, `"family-name"`,
  `"tel"`, `"street-address"`, `"cc-number"`…) besides speeding up filling, is an accessibility
  signal: it helps autofillers and password managers identify the field
  correctly. `autocomplete="off"` only when the data is genuinely sensitive/unique (e.g. a
  single-use verification code).
- **Native validation**: `required`, `pattern="…"` (regex), `min`/`max`/`step` (numbers and dates),
  `minlength`/`maxlength` — all validate before `submit`, without JS. The form exposes
  `:valid`/`:invalid`/`:user-invalid` to style without logic (see
  [13-css3-layouts-animations.md](./13-css3-layouts-animations.md)). `novalidate` on the `<form>`
  turns off the browser's native validation when JS handles it entirely (e.g. Signal Forms) to
  prevent the browser from showing its own duplicated error bubble.
- **`showPicker()`** opens the native picker of an `<input>` (`date`, `time`,
  `color`, `file`) from your own button. Only with native controls: with a UI library, the date-picker is the library's.
  - The input carries no `hidden` or `display: none`: it leaves the accessibility tree, ends up without a label and the
    chosen value is not read. It stays visible, with its `<label>`, and the button is an extra shortcut with its own
    name.
  - For `type="file"` no JS is needed: a `<label for>` on the input already opens the picker.
  - Only inside a user gesture (`(click)`); outside one it throws `NotAllowedError`, and in a cross-origin
    iframe, `SecurityError`.
  - It is not Baseline (Chrome 99, Firefox 101, Safari 17.4; on `<select>`, no Safari): check
    `'showPicker' in HTMLInputElement.prototype` and, without support, leave the native control in view.

  ```html
  <!-- ❌ hidden input: no label, outside the accessibility tree -->
  <input #expiry type="date" hidden />
  <button type="button" (click)="expiry.showPicker()">Elegir fecha</button>

  <!-- ✅ visible input with label; the button only adds a shortcut -->
  <label for="expiry">Vencimiento</label>
  <input #expiry id="expiry" type="date" />
  <button type="button" (click)="expiry.showPicker()">Abrir calendario</button>
  ```

- `<datalist>` (`<input list="id">`) → text input with preloaded autocomplete options.
- `<details>` + `<summary>` → native accordion (typical in FAQs); boolean attribute `open` to
  start expanded. It is accessible by keyboard and by screen reader without a single line of JS.
- `<dialog>` → native modal; controlled by JS with `.showModal()` and `.close()` (enter/exit
  animation in [13-css3-layouts-animations.md](./13-css3-layouts-animations.md) §13.19). It handles
  focus and `Escape` natively: when opened with `showModal()`, the browser traps focus inside by itself;
  a `cdkTrapFocus` is not needed for a native `<dialog>`.
- **Own `<dialog>`, what is done wrong** (with a UI library, the modal is the library's):
  - Do not add `role="dialog"`, `aria-modal`, focus trap, `inert` or an Escape handler: `showModal()` already
    does it and returns focus to the button that opened it. Name it with `aria-labelledby`.
  - Open from the template with `(click)="dialog.showModal()"` on a template ref. `command` /
    `commandfor` are Baseline only since Dec 2025: in an older browser the button does nothing.
  - Close with `<form method="dialog">`. In a destructive confirmation, `autofocus` on the safe action
    (Cancel). Do not set `display` on `dialog` without `[open]`: it overrides the closed state.
  - **Close on click outside**: `closedby="any"` does not work in Safari. If the request demands it, use a handler,
    which works in all browsers. It compares the pointer position with the box: `event.target` alone is not
    enough, because a click on the dialog's padding also has it as the target.

    ```html
    <dialog #help aria-labelledby="help-title" (click)="onClickOutside($event, help)">
    ```

    ```ts
    protected onClickOutside(event: MouseEvent, dialog: HTMLDialogElement): void {
      if (event.target !== dialog) return; // click on the content, or Enter on an inner button
      const box = dialog.getBoundingClientRect();
      const inside =
        event.clientX >= box.left && event.clientX <= box.right &&
        event.clientY >= box.top && event.clientY <= box.bottom;
      if (!inside) dialog.close();
    }
    ```

  - **Unsaved changes**: the guard goes on the `cancel` event (`event.preventDefault()` and ask for confirmation);
    that way it covers Escape as well as the button.
  - **Background scroll**: `showModal()` does not lock it. Do not touch `overflow` of `body` (it shifts the layout and breaks
    `sticky`). Progressive enhancement, no support in Safari:
    `dialog::backdrop { overflow: hidden; overscroll-behavior: contain; }`.
- **Which own overlay**: it interrupts and blocks (confirm, form) → modal `<dialog>`. The user keeps
  working (menu, contextual help) → `popover` (Baseline Jan 2025) on a semantic element, not `<dialog>`.
- **`<details>`**: no headings, links or buttons inside `<summary>` (several readers expose it as a button
  and the heading is lost). A shared `name` across several makes them mutually exclusive without JS (Baseline Sep 2024).
- **Copy button**: `navigator.clipboard.writeText()` inside `try` / `catch` (it only works on HTTPS). The
  result, failure included, is announced in an `<output>` that is already in the DOM, empty, not created
  with `@if`. Do not disable the button on copy: it loses focus. Copying a **table**:
  `navigator.clipboard.write([new ClipboardItem({ 'text/plain': ..., 'text/html': ... })])` with both
  versions as `Blob` (tab-separated text and `<table>`): Excel and Sheets paste cells, a text
  editor pastes the plain one. The `<table>` cells are escaped (§15): they are data, not HTML.
- **Identifier fields** (national ID, tax ID, case file, user): `spellcheck="false"`, `autocapitalize="none"`
  and `autocorrect="off"`, so the browser does not underline or correct the value.
- **`autocomplete` describes data of the person typing.** A field with data of a third party (a defendant, a
  witness) carries no personal-data token such as `name` or `email`.
### 12.8 SEO and metadata in Angular (`Title` / `Meta`, SSR)

In a SPA there is no static `<title>`/`<meta>` per page as in plain HTML: each navigation
switches component without reloading the document, so they **must be updated in code** on every
route.

- **`Title`** (`@angular/platform-browser`) — changes the tab's `<title>`:

  ```ts
  import { inject } from '@angular/core';
  import { Title } from '@angular/platform-browser';

  const title = inject(Title);
  title.setTitle('Item #1234 — Gestión');
  ```

- **Prefer `title` on the route over `Title.setTitle()` by hand in each component** — it is
  declarative and does not depend on the component remembering to call it at the right moment:

  ```ts
  // app.routes.ts
  export const routes: Routes = [
    {
      path: 'items/:id',
      title: 'Detalle de item',
      loadComponent: () => import('./item-detail/item-detail').then((m) => m.ItemDetail),
    },
  ];
  ```

  For a **dynamic** title (depending on the URL, e.g. the item number), `title` accepts a
  `ResolveFn<string>`:
  `` export const itemTitleResolver: ResolveFn<string> = (route) => `Item ${route.paramMap.get('id')}`; ``
  If it depends on data from the back end, the same `ResolveFn` returns an `Observable` or `Promise<string>`
  (`inject(ItemsHttp).get(id).pipe(map((i) => i.name))`), without `setTitle()` or `effect()`. For a consistent
  prefix/suffix across the whole app (e.g. always append `" | Gestión"`), extend `TitleStrategy` just
  once in `app.config.ts` instead of repeating the suffix route by route.
- **Breadcrumbs from the same `title`**: the resolved `title` of each active route is kept in
  `ActivatedRouteSnapshot.title`, so the breadcrumbs are derived from the route tree without `data: { breadcrumb }`
  or a separate service: a single source for the tab and the breadcrumbs (the `TitleStrategy` suffix does not reach the
  snapshot, only the `<title>`). A `computed()` that reads `lastSuccessfulNavigation()` and walks the snapshot;
  never `router.events` or `effect()`. Routes without `title` (layouts, `path: ''`) generate no breadcrumb.

  ```ts
  // layout/breadcrumbs/breadcrumbs.ts
  @Component({
    selector: 'app-breadcrumbs',
    imports: [RouterLink],
    template: `
      <nav aria-label="Migas de pan">
        <ol class="breadcrumbs">
          @for (breadcrumb of breadcrumbs(); track breadcrumb.url; let last = $last) {
            <li class="breadcrumbs__item">
              @if (last) {
                <span aria-current="page">{{ breadcrumb.title }}</span>
              } @else {
                <a [routerLink]="breadcrumb.url">{{ breadcrumb.title }}</a>
              }
            </li>
          }
        </ol>
      </nav>
    `,
  })
  export class Breadcrumbs {
    private readonly _router = inject(Router);

    readonly breadcrumbs = computed(() => {
      this._router.lastSuccessfulNavigation(); // recomputed at the end of each navigation, with the new snapshot
      const breadcrumbs: { title: string; url: string }[] = [];
      let url = '';
      let route = this._router.routerState.snapshot.root.firstChild;
      while (route) {
        const segment = route.url.map((s) => s.path).join('/');
        if (segment) url += `/${segment}`;
        if (route.title) breadcrumbs.push({ title: route.title, url });
        route = route.firstChild;
      }
      return breadcrumbs;
    });
  }
  ```

  `lastSuccessfulNavigation()` and not `currentNavigation()`: the latter changes when the navigation starts and when it ends
  (two recomputations, the first with the old snapshot). The last breadcrumb carries `aria-current="page"`
  and no link; the separator is CSS (`.breadcrumbs__item + .breadcrumbs__item::before`), not text in the template (§12.4).
- **`Meta`** (`@angular/platform-browser`) — reads/writes `<meta>` tags, including Open Graph for
  sharing on social networks:

  ```ts
  import { inject } from '@angular/core';
  import { Meta } from '@angular/platform-browser';

  const meta = inject(Meta);
  meta.updateTag({ name: 'description', content: 'Detalle del item #1234.' });
  meta.updateTag({ property: 'og:title', content: 'Item #1234' });
  ```

  `updateTag` updates the tag if it already exists (by its `name`/`property`) or creates it if not — it is the method
  to use almost always instead of `addTag` (which duplicates the tag if it was already there).
- **Why this is not enough without SSR**: social network bots (Facebook/LinkedIn/Slack/X) and most
  *link unfurlers* **do not run JavaScript** — they read the HTML as it arrives from the
  server. If the app is pure CSR, those bots see the **default** `<title>`/`<meta>` of
  `index.html`, not the one Angular sets at runtime after hydrating. With **SSR** (`@angular/ssr`),
  the HTML that reaches the bot already has the correct `<title>`/`<meta>` because `Title`/`Meta` ran on
  the server during the render of that request. Googlebot does run JS and may tolerate CSR, but the
  rest of the crawlers do not — do not assume that "it works on Google" means "it works for SEO/sharing
  in general".
- **`<link rel="canonical">` in a SPA**: `Meta`/`Title` do not handle `rel="canonical"`. If it has to be
  set per route (to avoid duplicate content from filter/pagination query params), inject
  `DOCUMENT` and manipulate the `<link>` by hand, once in a shared service, not per
  component.

### 12.9 Focus management

- The default **tab order** is the **DOM order** — do not fight it with a positive `tabindex`
  (same criterion as in Angular, see
  [03-html-templates.md](./03-html-templates.md) §3.1): if focus "jumps strangely", the real problem
  almost always is that the DOM does not follow the visual order, not that a `tabindex` is missing. Fix the DOM, do not
  patch with `tabindex`.
- **`autofocus`** focuses a field as soon as the page loads. Use it with caution: for a screen reader
  user who has just entered the page, jumping straight to an input without hearing the title or
  the page context is disorienting. Avoid it on the initial load of a full page;
  acceptable in a `<dialog>` that the user **has just opened** with an explicit action (they already have
  context).
- **`inert`** on what must not receive focus or be read: the background of an own overlay (the overlay cannot be
  a descendant of the `inert` node) and the inactive steps of a wizard that remain in the DOM:
  `[attr.inert]="active() ? null : ''"`. A `<dialog>` opened with `showModal()` already makes the background inert.
- **Skip link**: a link visually hidden but focusable, first in the `<body>`, that skips the repetitive
  navigation and goes straight to the main content — indispensable for keyboard users on a page with a long
  header/nav:

  ```html
  <body>
    <a href="#main-content" class="skip-link">Saltar al contenido principal</a>
    <header>...</header>
    <nav>...</nav>
    <main id="main-content">...</main>
  </body>
  ```

  The typical CSS positions it off screen and brings it into view only on `:focus`.
- **Focus in SPA navigation**: when changing "page" (route) in a SPA, the browser does **not** move
  focus as in a full document load — it stays where it was (sometimes on an element that
  no longer exists). Move focus explicitly to a stable point of the new view (typically its
  `<h1>`, with `tabindex="-1"` so it is programmatically focusable without entering the tab
  order) on every route change; if the navigation is not announced in some way, a screen reader
  user does not find out that they "changed page".
