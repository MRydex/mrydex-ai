## 13. CSS3 — Fundamentals, layouts and animations

### Index

- 13.1 Syntax, selectors and combinators
- 13.2 Modern color models
- 13.3 CSS engine: inheritance, specificity and cascade
- 13.4 Box model
- 13.5 Overflow and flow
- 13.6 Positioning (`position`)
- 13.7 Depth and stacking (`z-index`)
- 13.8 Cascade layers (`@layer`)
- 13.9 Relational selectors (`:has()`)
- 13.10 Style encapsulation (`@scope`)
- 13.11 The team's responsive container pattern
- 13.12 Flexbox (one-dimensional)
- 13.13 Grid (two-dimensional)
- 13.14 Container queries (`@container`)
- 13.15 Anchor positioning
- 13.16 Transitions (state change)
- 13.17 Keyframe animations
- 13.18 Scroll-driven animations (no JavaScript)
- 13.19 Animating the appearance/disappearance of discrete elements (`@starting-style`)
- 13.20 Customizable `<select>`/`<option>` (`appearance: base-select`)
- 13.21 Auto-resize of `<textarea>` with `field-sizing`
- 13.22 Carousels without JavaScript (`::scroll-marker`/`::scroll-button`)
- 13.23 Accessibility and performance
- 13.24 Background images by screen density (`image-set()`)
- 13.25 Enter/leave in Angular (`animate.enter` / `animate.leave`) with a single `@keyframes`
- 13.26 Media without layout shift (`aspect-ratio` + `object-fit`)
- 13.27 Dynamic viewport units (`dvh`, `svh`, `lvh`)
- 13.28 Simple charts with `conic-gradient()`
- 13.29 Animated counters without JavaScript (`@property` + `counter()`)
- 13.30 Route transitions (`withViewTransitions`)
- 13.31 UI motion rules

> This file covers generic CSS (applies to any stack). For the team's SCSS conventions in
> Angular (`@use`/`@forward`, BEM, `:host`, encapsulation, NG-ZORRO theming) see
> [07-styles-scss.md](./07-styles-scss.md).

### 13.1 Syntax, selectors and combinators

- **Anatomy**: `Selector { property: value; }`. Each property-value pair is a **declaration**.
- **Comments**: only `/* block */`. The `//` syntax is **not** valid in plain CSS (it is in SCSS).
- **Basic selectors**: tag (`h1`), class (`.class`), id (`#id`). Restrict IDs in CSS to favor class
  reuse.
- **Combinators**:
  - `A > B` → direct child (first level below).
  - `A + B` → immediately following adjacent sibling.
  - `A ~ B` → all following siblings that share the parent.

### 13.2 Modern color models

- **Short hex**: `#09f` ≡ `#0099ff`; supports transparency with extra channels (8 digits).
- **Modern RGB**: `rgb(r g b / opacity)` (no commas) replaces `rgba()`.
- **HSL / OKLCH**: based on visual perception (Hue, Chroma, Lightness). `oklch()` reaches the
  extended **Wide Gamut P3** gamut.
- **`currentcolor`**: keyword that dynamically inherits the `color` value of the current
  context.
- **Shade derived from a token** (hover, border): `color-mix(in oklab, var(--color-primary), white 30%)`.
  Changing only the lightness with relative color (`oklch(from var(--color-primary) 0.9 c h)`) can go out of
  gamut and give an unpredictable color.
- **Text over a changing background** (user-chosen color, per-state label):
  `color: contrast-color(var(--background))` is Baseline only since April 2026; it goes after a fixed `color` that
  serves as fallback. Only for `color`, never for the background.

### 13.3 CSS engine: inheritance, specificity and cascade

- **Inheritance**: properties that propagate from parent to child (`font-family`, `color`, `font-size`…).
  Physical/structural ones (`border`, `background`) do **not** inherit.
- **Resets**: `inherit` (forces inheritance), `initial` (the spec's default value), `revert`
  (browser default styles).
- **Cascade**: with equal selectors, **the rule declared lower wins** in the file (basis
  for fallbacks and progressive enhancement).
- **Specificity**: weight calculated on three levels → **(IDs, Classes/Pseudo-classes/Attributes,
  Elements)**.
  - **Inline styles** beat any selector in the file.
  - **`!important`** breaks the specificity calculation; it is a **code smell** to avoid except for a
    justified exception.
  - `@layer` (§13.8) is resolved **before** specificity: a layer declared lower wins
    over one declared higher, no matter how specific the selector is, but any
    **unlayered** rule always beats any layered rule.

### 13.4 Box model

- **Behavior**:
  - `display: inline` → follows the reading flow; **ignores** `width`/`height`.
  - `display: block` → stacks from top to bottom; **respects** physical size.
- **Components**: `content box` (content) → `padding` (inner spacing) → `border` (border) →
  `margin` (outer spacing, not rendered, pushes neighboring boxes).
- **`box-sizing`**:
  - `content-box` (default) → final size = **declared width + padding + border** (causes
    frequent mismatches against the design).
  - **`border-box`** (industry standard) → padding and border **inside** the declared
    width/height. Browsers keep `content-box` for historical backward compatibility.

```css
/* recommended reset */
*, *::before, *::after { box-sizing: border-box; }
```

### 13.5 Overflow and flow

- `overflow`:
  - `visible` (default) → the content sticks out of the box.
  - `hidden` → clips the excess (it becomes inaccessible).
  - `scroll` → **permanent** bars, whether or not there is overflow.
  - `auto` → bars **only** if needed.
- `text-overflow: ellipsis;` → cuts single-line text (with `overflow: hidden`) and adds `…`.
- **Text that does not fit must not break the UI.** A long email, URL, CUIT, code or name with no spaces
  stretches the column, overflows the card or creates horizontal scroll. All text that comes from the back or
  from the user (table cells, cards, titles, chips, messages) is cut inside its box:

  ```scss
  .item-card {
    min-width: 0;                // flex/grid child: without this it does not shrink below the text

    &__title {
      overflow-wrap: anywhere;   // breaks long words only if they do not fit
    }
  }
  ```

  - `overflow-wrap: anywhere` replaces `word-break: break-word`: it does the same and also lets the box
    shrink in flex, grid and tables. Change the **property**, not just the value:

    ```scss
    // ❌
    word-break: break-word;   // deprecated (Sonar css:S1874)
    word-break: break-all;    // breaks all words even if they fit
    word-break: word-break;   // invalid: not a word-break value

    // ✅
    overflow-wrap: anywhere;
    ```

    Fallback for old browsers: `overflow-wrap: break-word` (it still breaks, but does not let the box
    shrink in flex or tables).
  - On flex or grid children, add `min-width: 0` (or `minmax(0, 1fr)` on the column). By default
    they do not shrink below their content and the break never gets applied.
  - If the design asks for a single line, use `text-overflow: ellipsis` and the tooltip of §3.8 instead of
    breaking.
- `content-visibility: auto;` → *DOM lazy load*-style optimization: the browser skips rendering and
  painting of complex nodes outside the viewport.
- **Clip only**: `overflow: clip` (Baseline 2022). `hidden` creates a scroll container that a script can
  scroll; `clip` does not. Do not use `clip` if scrolling by code is needed or if the element is the context of a
  `position: sticky`. A layout overflow is not covered up with `hidden`: fix the cause.
- **List or panel with scroll**: `scrollbar-gutter: stable` (Baseline Dec 2024) avoids the layout shift when
  the bar appears; `overscroll-behavior: contain` stops scroll chaining to the page in sidebars and nested
  lists. Full width with `100%` or `100dvw`, never `100vw`: it ignores the bar and overflows horizontally.
- **Scroll container with no controls inside** (wide native table, code block): `tabindex="0"`,
  `role="region"` and a name (`aria-labelledby` to the `<caption>`, or `aria-label`); without that it cannot be scrolled
  with the keyboard. With a sticky `thead`, opaque `background` on the `th`.
- **Truncating in a native table**: `table-layout: fixed` and a width on the table; with automatic layout the cell
  grows and never truncates. To keep the end visible (a file's extension), the name goes in a `<span>` that
  truncates and the extension as separate text, with the parent in `display: flex`; never cut the string in TypeScript.
- **Scrollbar color**: `scrollbar-width` and `scrollbar-color` on the container that scrolls, with one
  custom property for the thumb and another for the background, and 3:1 contrast between them (WCAG 1.4.11).
  `scrollbar-width` is Baseline since Dec 2024 and `scrollbar-color` since Dec 2025 (Safari 26.2): in an earlier
  browser the native bar stays, which is acceptable. If the design demands the color there too,
  `::-webkit-scrollbar` goes as a fallback inside `@supports not`, never loose or in place of the standard ones:

  ```css
  .panel {
    --bar-thumb: #595959;
    --bar-background: #f0f0f0;
    scrollbar-width: thin;
    scrollbar-color: var(--bar-thumb) var(--bar-background);
  }

  @supports not (scrollbar-color: auto) {
    .panel { scrollbar-width: auto; } /* otherwise, thin disables ::-webkit-scrollbar */
    .panel::-webkit-scrollbar { width: 8px; height: 8px; }
    .panel::-webkit-scrollbar-thumb { background: var(--bar-thumb); }
    .panel::-webkit-scrollbar-track { background: var(--bar-background); }
  }
  ```

- **Indicating that there is more content to scroll**: gradient mask on the container
  (`mask-image: linear-gradient(to bottom, black 80%, transparent)`, Baseline 2023), not an overlay on top, which
  blocks clicks and selection. The mask also clips the `outline`: if the container receives focus, the focus is
  drawn on a parent without a mask.

### 13.6 Positioning (`position`)

- `static` (default) → natural flow according to the HTML order.
- `relative` → keeps its place in the flow, but enables coordinates (`top/left/right/bottom`) and
  creates an **anchor point** for `absolute` children.
- `absolute` → **leaves** the flow (takes no space); positioned relative to the first ancestor with a
  `position` other than `static` (or to the document if there is none).
- `fixed` → anchored to the **viewport**; immobile on scroll.
- `sticky` → hybrid: static until reaching a coordinate (`top: 0`), then it sticks,
  moving **within the bounds of its parent box**.
- To position an element relative to **another arbitrary DOM element** (not an ancestor), see
  *anchor positioning* (§13.15) instead of resorting to JS.
- **Sticky header**: `scroll-padding-top` on the scroll container, equal to or greater than the header height, so
  the control that receives focus is not covered (WCAG 2.4.11).

### 13.7 Depth and stacking (`z-index`)

- **Z axis**: interfaces operate in fictitious depth layers where elements
  overlap.
- **Stacking context**: isolation layers created automatically under certain conditions
  (`position: fixed`, `opacity < 1`, `transform`, blur filters, modern flex/grid
  containers…).
- `z-index` (integer, accepts negatives) orders the overlap. It **only** works on elements with
  an active stacking context (e.g. by first injecting a `position: relative`).

### 13.8 Cascade layers (`@layer`)

**Baseline, wide support** (all engines since March 2022). `@layer` gives explicit
control over the cascade order, **independent of specificity and of the order in the
file**: the layer order is declared once, and then each rule is assigned to its layer.

```css
@layer reset, base, components, overrides; /* order declared once, at the very top */

@layer reset {
  * { margin: 0; padding: 0; }
}

@layer components {
  .button { padding: 0.5rem 1rem; }
}

@layer overrides {
  .button { padding: 0.75rem 1.25rem; } /* wins by being in a later layer, not by specificity */
}
```

- A later layer in the declared order **always** beats an earlier one, no matter how many
  classes or IDs the earlier layer's selector has.
- **Any rule without `@layer` (unlayered) beats all layered rules**, regardless of
  order. That is why it pays to put *all* of the app's CSS in explicit layers if `@layer` is going to be
  used: mixing layered and unlayered rules reintroduces the specificity problem that
  `@layer` aims to avoid.
- Team use case: deterministically order the global NG-ZORRO styles against
  our own overrides (see [07-styles-scss.md](./07-styles-scss.md) §7.5), without fighting the
  specificity of the library's internal classes.

### 13.9 Relational selectors (`:has()`)

**Baseline, wide support** (all engines since December 2023). `:has()` is a relational
pseudo-selector: it selects an element **according to what it contains**, something that before could only
be solved with JavaScript.

```css
/* the card containing an image gets extra padding */
.card:has(img) { padding-block-end: 0; }

/* style a label by the state of its associated input, no JS */
label:has(+ input:invalid) { color: var(--color-error); }

/* "quantifier": container with more than one child */
.list:has(> li:nth-child(2)) { gap: 1.5rem; }
```

- It accepts a relative selector (`:has(> img)`, `:has(+ input)`, `:has(~ .badge)`) as well as the
  implicit descendant (`:has(img)`).
- **Performance**: engines optimize it, but a very broad `:has()` applied to the whole
  document (`body:has(...)`) on large lists can be expensive; narrow the base selector as much
  as possible.

### 13.10 Style encapsulation (`@scope`)

**Baseline since March 2026** (only now supported in all three engines — it is a new feature:
still test in the project's minimum browser). `@scope` limits a block of rules to a
DOM subtree, delimited by a **root** and, optionally, a **limit**:

```css
@scope (.feature) {
  :scope { background: rebeccapurple; } /* :scope = the root, .feature */

  figure { border: 2px solid black; }
}

/* "donut scope": applies inside .feature but NOT inside figure */
@scope (.feature) to (figure) {
  img { border: 5px solid black; }
}
```

- Without a limit (`to (...)`), the scope reaches the end of the root's subtree.
- With a limit, it creates a "donut": the rules do not reach descendants that are inside the
  limit element, but they do reach those outside it yet inside the root.
- It is an alternative to raising the number of nesting levels in SCSS (§7.3) just to bound the
  scope of a block of third-party global styles or of an overrides sheet
  ([07-styles-scss.md](./07-styles-scss.md) §7.5), without fighting specificity.

---

### 13.11 The team's responsive container pattern

Before thinking about media queries, frame the content with this simple, robust recipe:

1. **Define a width and height** for the container (ideally with a ceiling: `max-width`, `min-height`).
2. **Fixed side padding** that is respected at **all** sizes (so the content never touches the
   edge).
3. From there, **arrange the content with `%`, `vw` or `vh`** (relative measures), not with rigid
   pixels.

```css
.container {
  width: 100%;
  max-width: 75rem;         /* ceiling */
  min-height: 60vh;
  margin-inline: auto;      /* centered */
  padding-inline: 1.5rem;   /* fixed side padding, identical at every breakpoint */
  box-sizing: border-box;
}

.container__panel { width: 60%; }    /* the content is distributed with % / vw / vh */
.container__hero  { height: 50vh; }
```

> Which unit goes in each case (text, width, full screen, borders): [07-styles-scss.md](./07-styles-scss.md)
> §7.2. For full width, `100%` and not `100vw`: `100vw` includes the scrollbar.
>
> Combining with fluid `clamp()` tokens ([07-styles-scss.md](./07-styles-scss.md) §7.2) and Grid
> `auto-fit`/`minmax` (§13.13) covers most layouts **without** media queries.

### 13.12 Flexbox (one-dimensional)

Distributes and aligns elements on **a single axis** per container (row or column).

```css
.container {
  display: flex;            /* direct children → flexible */
  flex-direction: row;      /* row | column | row-reverse | column-reverse */
  flex-wrap: wrap;          /* nowrap (shrinks) | wrap (breaks to next line) */
  gap: 1rem;                /* inner spacing, no complex margins */

  justify-content: space-between; /* MAIN axis: center | space-around | space-evenly… */
  align-items: center;            /* CROSS axis */
  align-content: center;          /* aligns LINES when there is wrap */
}
```

- **Child sizing**:
  - `flex-grow` → proportion of expansion over the leftover space.
  - `flex-shrink` → ability to shrink if space is short.
  - `flex-basis` → initial base size before grow/shrink.
  - **`flex: 1;`** ≡ `flex-grow: 1; flex-shrink: 1; flex-basis: 0%;` → equalizes the
    children symmetrically.
- `order` → reorders visually without altering the HTML order (watch out for accessibility/reading).
- `align-self` → a child overrides the parent's `align-items`.
- **Flex pitfalls**: `align-items: safe center` prevents the content from being clipped and unreachable when
  the container is smaller than its children. `justify-self` does nothing in flex: push with
  `margin-inline-start: auto`. With `flex-basis` and `width` on the same item, `flex-basis` wins. `order` and
  `*-reverse` change the visual but not the focus or reading order.

### 13.13 Grid (two-dimensional)

Simultaneous control of **rows and columns**.

```css
.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);  /* 3 equal columns */
  grid-template-rows: 6.25rem auto;
  gap: 1rem;
}
```

- **`fr`** → fraction of the free space after subtracting fixed sizes.
- **`repeat(n, value)`** → abbreviates patterns (`repeat(3, 2rem 4rem)`).
- **`minmax(min, max)`** → bounds a cell between a minimum and an elastic maximum.
- **Responsive without media queries**:

  ```css
  /* as many columns as fit, minimum 12.5rem, distributing the rest */
  grid-template-columns: repeat(auto-fill, minmax(12.5rem, 1fr));
  ```

  - **`auto-fill`** → keeps empty cells even if there is no content.
  - **`auto-fit`** → collapses the empty ones and stretches the active ones to fill the whole width.
- `grid-auto-rows` → default height of dynamically created rows.
- **Positioning by lines**:
  - `grid-column` / `grid-row` with numbered lines (`grid-column: 1 / -1` → full width).
  - `span n` → expands the element `n` cells.
- **Native overlap**: Grid allows overlapping elements on the same coordinates **without**
  `position: absolute`.
- **Declarative areas**: `grid-template-areas` (on the parent) + `grid-area` (on the children) draw
  the layout as a text map; use `.` for an intentional empty cell.
- **Subgrid** (Baseline 2023): to align title, body and actions across sibling cards, the card spans the
  parent's rows and declares `grid-template-rows: subgrid`, with a common declaration before it as fallback:

  ```css
  .card {
    grid-row: span 3;
    display: grid;
    grid-template-rows: auto 1fr auto; /* browser without subgrid */
    grid-template-rows: subgrid;
  }
  ```

- **Grid pitfalls**: `grid-auto-flow: dense` reorders the visual and breaks the tab order: not on
  interactive content. `repeat(auto-fit, minmax())` needs a container with a defined width (not
  `inline-grid` nor a flex item without width). `justify-items` aligns inside the cell and `justify-content` aligns
  the tracks: using the wrong one gives neither an error nor an effect.

### 13.14 Container queries (`@container`)

**Baseline, wide support** (all engines since February 2023). Unlike `@media`,
which measures the **viewport**, `@container` measures the size (or the style) of an explicitly chosen
**ancestor container** — key for reusable components whose layout depends on where they are
inserted, not on the screen size.

```css
.post {
  container-type: inline-size; /* enables size queries on the inline axis (width) */
  container-name: summary;     /* optional: to target this container by name */
}

@container summary (width >= 25rem) {
  .card { font-size: 1.5em; }
}

/* shorthand: container: <name> / <type> */
.post { container: summary / inline-size; }
```

- **`container-type`**: `inline-size` (width only — the most used, avoids layout cycles),
  `size` (width and height, requires the container to have a defined size), `normal` (does not create
  a size context, but does allow *container style queries*).
- **Container units**: `cqw`, `cqh`, `cqi`, `cqb`, `cqmin`, `cqmax` — like `vw`/`vh` but
  relative to the queried container instead of the viewport.
- **Container *style* queries** — query a custom property of the container instead of its
  size; they replace the use of `:host-context()` (deprecated, see
  [07-styles-scss.md](./07-styles-scss.md) §7.4) to propagate a "theme" to several levels of
  descendants:

```css
@container style(--theme: dark) {
  .card { background: black; color: white; }
}
```

- `container-type: size` requires a defined `block-size` on the container, or its children collapse; to query only
  the width, use `inline-size`. `cq*` units without a container ancestor fall back to those of the small viewport
  (`svw` / `svh`).
- **Container *scroll-state* queries** — query the scroll state of a container: whether it can
  scroll to one side (`scrollable`), whether a `position: sticky` got stuck (`stuck`) or which child
  got snapped in a scroll snap (`snapped`). They replace the `scroll` listener and the
  `IntersectionObserver` for sticky-header shadows or a "back to top" button. **Chromium
  133+ only**; Firefox and Safari do not implement it. No `@supports` needed: an engine without support discards
  the query, so the default state (outside the `@container`) has to be the usable one.

```css
html { container-type: scroll-state; }

.back-to-top {
  transition: opacity 0.2s, translate 0.2s, visibility 0.2s;
}

/* `scrollable: top` = can scroll up. With `not`: the page is at the very top */
@container not scroll-state(scrollable: top) {
  .back-to-top {
    opacity: 0;
    visibility: hidden; /* out of the tab order while not visible */
    translate: 0 1rem;
  }
}
```

  Without support, the button stays always visible. The query applies to **descendants** of the container,
  never to the container itself.
### 13.15 Anchor positioning

Module that ties the size/position of an element to **another arbitrary DOM element**
(the "anchor"), without JS positioning libraries (Popper/Floating UI) or manual
`getBoundingClientRect` calculations. Main properties: `anchor-name`, `anchor-scope`, `position-anchor`,
`position-area`, `position-try-fallbacks` / `position-try-order` (shorthand: `position-try`),
`position-visibility`.

```css
.button-trigger {
  anchor-name: --btn; /* the anchor is named with a <dashed-ident> */
}

.tooltip {
  position: fixed;                  /* or absolute */
  position-anchor: --btn;           /* tied to the anchor by name */
  position-area: top;               /* position relative to the anchor */
  position-try-fallbacks: flip-block, flip-inline; /* fallbacks if it does not fit in the viewport */
}
```

- Designed for tooltips, popovers, menus and comboboxes anchored to their trigger.
- **Support is not Baseline yet** at the time of writing: confirm the exact per-browser status on
  caniuse.com/MDN before using it as the only positioning mechanism, and wrap it
  in `@supports (anchor-name: --a)` to degrade to traditional fixed/absolute positioning
  where support is missing.

---

### 13.16 Transitions (state change)

They smoothly interpolate between two states (e.g. base → `:hover` / `:focus`).

```css
.card {
  transition-property: transform, opacity; /* avoid `all`: forces evaluating expensive props */
  transition-duration: 0.3s;               /* s or ms */
  transition-delay: 0s;
  transition-timing-function: ease-in-out;
}
```

- **Timing functions**: `linear` (constant), `ease-in` (slow→fast), `ease-out`
  (fast→slow), `ease-in-out` (smooth at the ends), `steps(n)` (discrete frames, retro look),
  `cubic-bezier(x1,y1,x2,y2)` (custom curve with bounces).
- **Return asymmetry** (ergonomic trick): long duration on `:hover` and short on the base →
  slow entry, fast exit.

```css
.card { transition: transform 0.3s; }
.card:hover { transition: transform 1s; transform: scale(1.05); }
```

#### Animating to `auto` / intrinsic sizes (`interpolate-size`)

By default the browser **cannot interpolate** between a concrete length and an intrinsic keyword
(`auto`, `min-content`, `max-content`, `fit-content`): `height: 0 → height: auto` jumps abruptly.
`interpolate-size: allow-keywords` enables that interpolation. Since the property is **inherited**, it is
enabled for the whole document from `:root`.

```scss
:root {
  interpolate-size: allow-keywords;
}

.panel {
  height: 0;
  overflow: clip;
  transition: height 0.3s ease;

  &.is-open {
    height: auto;   // now it DOES transition, instead of jumping
  }
}
```

- **One end must be a concrete length** (`0`, `px`, `%`). You cannot interpolate between **two**
  intrinsic keywords. If you also need arithmetic on the intrinsic size (`auto + 2rem`),
  use `calc-size()`.
- It applies equally to `width` and to `min-content` / `max-content` / `fit-content`.
- **Support: not Baseline yet** ("limited availability" on MDN): it works in Chromium-based
  browsers; Firefox and Safari do not implement it yet. Wrap in `@supports` for progressive
  *enhancement*: where it is missing, the content shows/hides all the same, just without
  animating.

```scss
@supports (interpolate-size: allow-keywords) {
  :root { interpolate-size: allow-keywords; }
}
```

- **Cross-browser alternative** (without waiting for Firefox/Safari): the grid trick
  `grid-template-rows: 0fr → 1fr` on a wrapper with `overflow: hidden`, which does animate today in all
  browsers.
- **Watch the container**: if the expand animation "is not visible", the most common cause is that
  `overflow: hidden` / `clip` is missing on the element being animated.
- **Collapsing to `0` does not hide the content**: the screen reader still reads it and its links stay in the
  Tab order. The closed state carries `visibility: hidden` (open: `visible`) and `visibility` is added to the
  `transition`, so the content stays visible until it finishes closing.
- **`translate`, `rotate` and `scale` as separate properties** (Baseline 2022): on `:hover` only one is changed,
  without repeating the `transform` chain, and a `@keyframes` that animates `translate` does not override a hover `scale`.
  Declare the neutral value in the base state (`scale: 1`): otherwise the stacking context appears only on
  hover and changes the `z-index`. They accumulate with `transform`: `scale: 2` plus `transform: scale(3)` gives 6.

### 13.17 Keyframe animations

```css
@keyframes pulse {
  from { transform: scale(1); opacity: 1; } /* or 0% */
  to   { transform: scale(1.4); opacity: 0; } /* or 100% */
}

.notification::after {
  animation-name: pulse;
  animation-duration: 1.5s;
  animation-iteration-count: infinite;   /* no. of cycles or `infinite` */
  animation-direction: alternate;        /* normal | reverse | alternate | alternate-reverse */
  animation-play-state: running;         /* running | paused (e.g. pause on :hover) */
  animation-fill-mode: both;             /* see below */
}
```

- **`animation-fill-mode`**:
  - `none` (default) → when it ends it goes back to the ordinary CSS styles.
  - `forwards` → retains the last keyframe (`to`/`100%`).
  - `backwards` → adopts the first keyframe (`from`/`0%`) during the `animation-delay`.
  - `both` → combines both; avoids flicker at the start/end.
- **Pseudo-elements** (`::before`/`::after`) with scale + opacity → radar effects, notification
  pulses or concentric rings at minimal cost.

### 13.18 Scroll-driven animations (no JavaScript)

**Baseline Newly Available since October 2026** (Chrome/Edge 115+, Safari 26+, Firefox 159+).
They replace scroll listeners and the `IntersectionObserver` for animating on scroll: they run on the
compositor, off the main thread, and in zoneless Angular they do not take part (no change detection).

#### Mental model

The keyframes are the usual ones. The only thing that changes is the **clock**: instead of seconds, the progress
comes from a scroll *timeline*.

- `scroll()` → *Scroll Progress Timeline*: 0 % at the top of the scroller, 100 % at the bottom.
- `view()` → *View Progress Timeline*: 0 % when the element starts entering the scrollport, 100 %
  when it has finished leaving.
- `animation-range` → trims which stretch of that timeline the animation covers.

```css
/* Reading progress bar */
.progress {
  transform-origin: 0 50%;
  animation: grow linear both;
  animation-timeline: scroll(root block);
}
@keyframes grow { from { scale: 0 1; } }

/* Scroll reveal: the static state is the final one; the initial one goes in `from` */
.reveal {
  animation: appear linear both;
  animation-timeline: view();
  animation-range: entry 0% cover 30%;
}
@keyframes appear { from { opacity: 0; translate: 0 2rem; } }
```

Rules:

- No `animation-duration` (or `auto`): with `animation-timeline` the duration means nothing.
- The `animation:` shorthand **resets** `animation-timeline` and `animation-range` to their initial value:
  always write them **after** the shorthand.
- `animation-fill-mode: both` and `animation-timing-function: linear`: the initial and final state stay
  applied outside the range, and the easing is set by hand by the user.
- The element's **static state** is the **final** one and the initial one goes only in `from`. That way, without support
  (`animation-timeline` is ignored and the 0 s animation ends at `to`) and with the `prefers-reduced-motion`
  reset (§13.23, `animation: none`) the content shows complete, never hidden.
- Animate only `transform` / `translate` / `scale` / `rotate`, `opacity`, `clip-path`, `filter` and custom
  properties with `@property`. No layout (§13.23).

#### Syntax

```css
animation-timeline: scroll(<scroller> <axis>) | view(<axis> <inset>) | --name | auto | none;
/* scroller: nearest (default) | root | self        axis: block (default) | inline | x | y */
/* inset: auto | <length-percentage>{1,2} → shrinks the area that counts as "visible" */

animation-range: <start> <end>;            /* shorthand of animation-range-start / -end */

scroll-timeline: --name block;             /* on the scroller */
view-timeline: --name block;               /* on the observed element */
timeline-scope: --name;                    /* on a common ancestor, if the animated one is not a descendant */
```

`animation-range` ranges (only with `view()`):

| Range | From | To |
| :--- | :--- | :--- |
| `cover` (default) | starts entering | finished leaving |
| `contain` | is fully inside | starts leaving |
| `entry` | starts entering | is fully inside |
| `exit` | starts leaving | finished leaving |
| `entry-crossing` / `exit-crossing` | the start edge crosses the scrollport edge | the end edge crosses it |

They combine with percentages (`entry 0% contain 50%`, `exit 0% exit 70%`) and also go **inside the
keyframes**, for a single animation with an entry and an exit phase:

```css
@keyframes fade-in-out {
  entry 0%   { opacity: 0; }
  entry 100% { opacity: 1; }
  exit  0%   { opacity: 1; }
  exit  100% { opacity: 0; }
}
```

#### Named timelines (team pattern)

The scroller or the section defines the timeline; the children consume it. It is the way to animate several
elements against the **same** progress.

```css
/* Hero whose title splits on exit */
.hero { view-timeline: --hero; }

.hero-title span {
  animation: split-left linear both;
  animation-timeline: --hero;
  animation-range: exit 0% exit 70%;
}
.hero-title span:last-child { animation-name: split-right; }

@keyframes split-left  { to { translate: -60% 0; opacity: 0; filter: blur(16px); } }
@keyframes split-right { to { translate:  60% 0; opacity: 0; filter: blur(16px); } }
```

If the animated element is not a descendant of the one that declares the timeline, raise `timeline-scope: --hero`
to the common ancestor.

#### Tall section + `sticky`: progress split across N children

Basis of *scrollytelling*: a section with a large `height` (`320vh`, `520vh`) declares the
`view-timeline`; inside, a `position: sticky` child stays fixed while the section crosses the
viewport, and each item takes **its stretch** of the range with `calc()` over custom properties.

```css
/* Text that lights up word by word */
.words { height: 320vh; view-timeline: --words; }
.words-sticky { position: sticky; top: 0; height: 100vh; display: grid; place-items: center; }

/* --i = word index, --n = total (on the parent) */
.words-text span {
  animation: light linear both;
  animation-timeline: --words;
  animation-range:
    contain calc(var(--i) / var(--n) * 85%)
    contain calc(var(--i) / var(--n) * 85% + 15%);
}
@keyframes light { from { opacity: .12; filter: blur(4px); } }
```

In Angular, `--i` and `--n` come from the `@for`, never from `:nth-child` or generated classes:

```html
<section class="words" [style.--n]="words().length">
  <div class="words-sticky">
    <p class="words-text">
      @for (p of words(); track $index) {
        <span [style.--i]="$index">{{ p }} </span>
      }
    </p>
  </div>
</section>
```

The same pattern solves: a vertical stepper or timeline whose connector fills up (`scaleY` with
`scroll(root)` and thresholds by `--i`), stacked cards (`sticky` + `scale`), horizontal scroll inside
vertical (`translateX` of the sticky child with the section's `view()`), carousel with indicator
(`scroll(self inline)`, §13.22).

#### Non-animatable properties: `@property`

With `@property` any typed custom property becomes interpolable (§13.29), and with that you can animate on
scroll things that CSS does not animate on its own: variable-font axes, counters, gradient angles.

```css
/* Variable font that changes with scroll */
@property --elsh { syntax: "<integer>"; inherits: true; initial-value: 0; }

.morph { height: 520vh; view-timeline: --morph; }
.morph-sticky {
  position: sticky; top: 0;
  animation: morph linear both;
  animation-timeline: --morph;
  animation-range: contain;
}
.morph-word { font-variation-settings: "ELSH" var(--elsh); }
@keyframes morph { to { --elsh: 100; } }
```

Same mechanism for the counter of §13.29 tied to `scroll()`, a `conic-gradient` of §13.28 that
completes on scroll, or `hue-rotate` / text `color` by stretches.

#### Catalog, limits and fallback

CSS-only patterns already solved (demos, range visualizers and a DevTools extension at
<https://scroll-driven-animations.style>): reading progress, carousel with indicator and with markers,
columns in reverse direction, cover card → fixed header, image reveal (`clip-path`), fly-in / fly-out of
lists (`entry` + `exit`), cover flow (`view(inline)` + `rotateY`), stacking cards, horizontal section,
3D that rotates with `scroll()`, header that shrinks after N px (`animation-range: 0 100px`), scroll
shadows (`scroll(self)`), timeline / stepper, word-by-word text, typewriter
(`clip-path: inset()`), `steps(N)` sprites by `background-position`, SVG line drawing
(`stroke-dashoffset`), progressive background blur, layered parallax.

Line drawing without measuring the stroke: `pathLength="1"` on the `<path>`, `stroke-dasharray: 1;
stroke-dashoffset: 1` and animate `stroke-dashoffset` to `0`. Inside the block that respects
`prefers-reduced-motion` (§13.23).

What **still needs JS**: an animation that is *triggered* by scroll and runs over time (there is no stable
`animation-trigger`). Alternatives, in order: `animation-range: entry 0% entry 100%` + `both`
(looks triggered), `@starting-style` + `transition` (§13.19) and, as a last resort,
`IntersectionObserver`.

Fallback: with the static state as the final one (rule above) the content already shows complete without
support. `@supports` is left for what does change the layout, such as the tall sections:

```css
@supports not (animation-timeline: scroll()) {
  .words, .morph { height: auto; }         /* without the timeline, the extra height only lengthens the page */
  .words-sticky, .morph-sticky { position: static; height: auto; }
}
```

The `flackr/scroll-timeline` polyfill only if the project requires versions earlier than the
Baseline ones (§11.5: nothing is added unless requested).

References: <https://developer.chrome.com/docs/css-ui/scroll-driven-animations> ·
<https://drafts.csswg.org/scroll-animations-1/>.

### 13.19 Animating the appearance/disappearance of discrete elements (`@starting-style`)

**Baseline since August 2024.** To animate something that enters and leaves the DOM (a `<dialog>`, a
popover), three pieces must be combined: the **initial state** with `@starting-style`, and allowing the
**discrete** properties (`display`, `overlay`) to animate with
`transition-behavior: allow-discrete`.

```css
dialog {
  scale: 0; /* closed state: the exit animates toward here */
  transition-property: scale, display, overlay;
  transition-duration: 0.3s;
  /* allow-discrete: allows animating display/overlay (from none↔block, top-layer↔normal).
     It goes apart from the shorthand: inside `transition`, a browser that does not know it discards the whole declaration */
  transition-behavior: allow-discrete;
}

dialog[open] {
  scale: 1;

  /* state the entry animation starts FROM */
  @starting-style {
    scale: 0;
  }
}
```

- `@starting-style` → defines the starting value the **first** time the element is rendered
  (without it, there is nothing to interpolate from and the browser "jumps" to the final state).
- `transition-behavior: allow-discrete` → enables transitioning properties that are normally not
  animated (`display`, `overlay`), preventing the element from vanishing abruptly on close.
- **Real exit support**: Firefox 129+ accepts `allow-discrete` but does not yet transition `display`, and
  `overlay` exists only in Chrome and Edge. There the entry animates and the exit is instant. It is progressive
  enhancement: no JavaScript is added to match the exit.

### 13.20 Customizable `<select>`/`<option>` (`appearance: base-select`)

With `appearance: base-select` the browser delivers a fully stylable `<select>`, with
pseudo-elements for the icon (`::picker-icon`), the popup (`::picker(select)`) and the option's
check (`::checkmark`), plus the `:open` pseudo-class.

```css
select {
  appearance: base-select;          /* opt-in to the customizable select */
  cursor: pointer;
  border: 1px solid #fff;
  color: #fff;
  border-radius: 0;
  outline: none;
  padding: 0.25rem 0.5rem;

  &:hover { background: none; }

  &::picker-icon { transition: 0.2s; }
  &:open::picker-icon { transform: rotate(180deg); }   /* arrow rotates on open */

  &::picker(select) {
    appearance: base-select;
    opacity: 0;
    transform: translateY(-10px);
    transition: opacity 0.2s, transform 0.2s,
                display 0.2s allow-discrete, overlay 0.2s allow-discrete;
    border: none;
    outline: none;
    border-radius: 4px;
    padding: 0.25rem;
  }

  &:open::picker(select) {
    opacity: 1;
    transform: translateY(0);

    @starting-style {       /* starting point of the open animation */
      opacity: 0;
      transform: translateY(-10px);
    }
  }
}

option {
  padding: 0.25rem 0.5rem;
  cursor: pointer;
  transition: opacity 0.2s ease-in-out, background-color 0.2s ease-in-out;
  border-radius: 4px;

  &::checkmark { display: none; }        /* hide the native check if desired */
  &:checked { font-weight: bold; background-color: #e6f0fa; }
  &:hover { opacity: 0.8; }
}
```

- **Support: not Baseline yet** (Chrome/Edge 135, Safari 27; Firefox is missing). **Progressive enhancement**
  is mandatory: always provide a `<select>` with an acceptable base style for browsers without
  support (`appearance: base-select` simply does not apply there, and the native select keeps
  working).
- Reference: <https://developer.chrome.com/blog/a-customizable-select>

### 13.21 Auto-resize of `<textarea>` with `field-sizing: content`

**Baseline since June 2026** (only now supported in all three engines). To make a `textarea`
(or `input`) grow/shrink according to its content **without JS**:

```css
textarea {
  field-sizing: content;     /* the field fits its content */
  min-height: 3lh;           /* reasonable fallback for old browsers */
  max-height: 12lh;
}
```

- Since it is a very recent Baseline feature, keep testing the project's minimum supported browser
  (versions before mid-2026 do not implement it); the `min-height`/`max-height`
  as fallback breaks nothing where there is support.
- An explicit `width` or `height` overrides `field-sizing`: if a global style sets them, go back to `auto`. On an
  `input`, `min-inline-size` (empty it collapses and cannot be clicked) and `max-inline-size`. On a `textarea`,
  `inline-size: 100%`, so a long placeholder does not shrink it when typing the first character. With NG-ZORRO,
  `nzAutosize` already solves the textarea.

### 13.22 Carousels without JavaScript (`::scroll-marker`/`::scroll-button`)

Modern carousels are built with pure CSS: `scroll-snap` for slide-by-slide scrolling, plus
the **CSS Overflow Level 5** pseudo-elements for the controls — without any JS library.

```css
.carousel {
  display: flex;
  overflow-x: auto;
  scroll-snap-type: x mandatory;
  scroll-marker-group: after;        /* groups the "dots" generated after the container */
}

.carousel > .slide {
  scroll-snap-align: center;

  &::scroll-marker {
    content: "";                     /* required: without content the pseudo-element is not generated */
    width: 0.5rem;
    height: 0.5rem;
    border-radius: 50%;
    background: gray;
  }

  &::scroll-marker:target-current {  /* highlights the "dot" of the visible slide */
    background: black;
  }
}

.carousel::scroll-button(left)  { content: "◀"; } /* navigation button, generated if content != none */
.carousel::scroll-button(right) { content: "▶"; }
```

- `::scroll-marker` → generates a scroll marker ("dot") for each element; it is grouped in the
  `::scroll-marker-group` of the nearest scroll container.
- `::scroll-button(direction)` → navigation button of the scroll container (`left`, `right`,
  `up`, `down`, `block-start`, etc. depending on the axis); generated only if `content` is not `none`.
- `:target-current` → pseudo-class that identifies the marker matching the currently
  visible slide, to highlight it.
- **Support: not Baseline yet** ("limited availability" on MDN, experimental, Chromium
  first). Use `@supports selector(::scroll-marker)` to degrade to custom navigation buttons
  where support is missing.
- To visually prototype the structure before writing the CSS by hand, Chrome's official
  configurator helps: <https://chrome.dev/carousel-configurator/>.
### 13.23 Accessibility and performance

- **`@media (prefers-reduced-motion: reduce)`**: disable or simplify animations/transitions for
  users with visual sensitivity, motion sickness or epilepsy.

```css
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation: none !important;
    transition: none !important;
  }
}
```

- In Angular, centralize this reset once at the global level and, in components, wrap individual
  transitions with the project's mixin if it exists (see
  [07-styles-scss.md](./07-styles-scss.md) §7.7: if it does not exist, create it on the second use).
- **Typography**: `text-wrap: balance;` (balanced headings) and `text-wrap: pretty;` (avoids orphan
  words at the end of the paragraph). `balance` is for headings and short `th`: past 6 lines in
  Chromium or 10 in Firefox it goes back to the normal break, and on an element with a visible background or border it leaves gaps.
  `pretty` has no support in Firefox (it is ignored). Neither goes on `*`: they have a render cost.
- **Performance**: animate `transform` and `opacity` preferably (compositor/GPU); avoid animating
  layout (widths, margins, shadows).
- The global reset also stops `animationend` and `transitionend` from firing: code that waits for those events
  to remove a node or close something must continue when there is no animation
  (`element.getAnimations().length === 0`). With the animation off the element stays in its final state,
  never at `opacity: 0`.
- **Containers with text** (button, badge, tab, card): `min-block-size`, never a fixed `height`. With zoom or with the
  text spacing that WCAG 1.4.12 requires, the content gets cut off.
- **Own clickable control** (icon, chip): at least 24 × 24 px with `min-inline-size` / `min-block-size` or
  padding (WCAG 2.5.8).
- **Text in `content`**: never text with meaning in `::before` / `::after`: it goes in the DOM. A decorative
  icon is silenced with empty alternative text (Baseline Jul 2024), with the plain declaration before it as
  fallback: `content: '→'; content: '→' / '';`.

### 13.24 Background images by screen density (`image-set()`)

`background-image` has no `srcset`. `image-set()` (Baseline) lets the browser choose the image
according to the screen density and the format it supports, and downloads **only one**.

```css
.hero {
  background-image: url("hero.jpg"); /* fallback for old browsers */
  background-image: image-set(
    url("hero.avif") type("image/avif") 1x,
    url("hero.webp") type("image/webp") 1x,
    url("hero@2x.webp") type("image/webp") 2x
  );
}
```

- For **content** images (`<img>`), use `NgOptimizedImage` with `ngSrcset`
  ([09-performance-zoneless.md](./09-performance-zoneless.md) §9.5). `image-set()` is only for
  decorative images in CSS.
- A background image has no `alt`: if it conveys information, it does not go in CSS.
- If the background is the LCP image, the browser discovers it late (only when parsing the CSS): prefer
  `<img priority>` for the hero.

### 13.25 Enter/leave in Angular (`animate.enter` / `animate.leave`) with a single `@keyframes`

To animate elements that enter or leave the DOM through `@if` / `@for`, use native `animate.enter` /
`animate.leave` (v20.2+), never `@angular/animations` (deprecated). Angular adds the class,
waits for the CSS animation to finish and only then removes the element.

```html
@if (visible()) {
  <div class="notice" animate.enter="notice--enter" animate.leave="notice--leave">…</div>
}
```

```scss
.notice {
  &--enter { animation: appear 200ms ease-out; }
  // Same keyframe reversed: the exit is the mirror of the entry, without duplicating keyframes
  &--leave { animation: appear 150ms ease-in reverse; }
}

@keyframes appear {
  from { opacity: 0; transform: translateY(8px); }
}
```

- `@keyframes` with only `from`: the `to` is the element's normal style.
- Exit shorter than entry (150ms vs 200ms) and `ease-in` to leave / `ease-out` to enter:
  it feels snappier.
- Classes with nested BEM (§7.3) and `prefers-reduced-motion` accounted for (§13.23).
- For `<dialog>` / popovers without `@if`, `@starting-style` is enough (§13.19).
- The `animate.leave` of a child component does **not** run when the parent element is removed: it only runs
  inside the same template. If the exit matters, put it on the element that controls the `@if`.
- Since v22.2, `animate.enter` / `animate.leave` also accept a function or signal binding. The CSS
  class is still the first choice.
- With the event binding `(animate.leave)="leave($event)"`, the function receives an `AnimationCallbackEvent` and
  calls `$event.animationComplete()` when it finishes. Otherwise, Angular removes the element only after 4 s
  (`MAX_ANIMATION_TIMEOUT`, configurable).
- When upgrading from 22.1 or lower, visually check the styles with nesting: 22.2 fixed the encapsulation of
  nested CSS (nested rules are now scoped; what is nested under a parent with `::ng-deep` is not).
- To control an animation from code (pause, cancel, reverse), use the native API
  `element.getAnimations()` (`cancel()`, `pause()`, `reverse()`), not `AnimationPlayer`.

### 13.26 Media without layout shift (`aspect-ratio` + `object-fit`)

An image without reserved space pushes the content when it loads (CLS). With `NgOptimizedImage`,
`width`/`height` already reserve it (§9.5). When the height depends on the width (fixed-ratio thumbnails,
`ngSrc` with `fill`, `<video>`, `<iframe>`), reserve it with `aspect-ratio`:

```scss
.thumbnail {
  display: block;               // without the baseline gap of an inline
  inline-size: 100%;
  aspect-ratio: 4 / 3;          // reserves the height before the image arrives
  object-fit: cover;            // crops without distortion if the real ratio differs
  background: light-dark(var.$color-bg-light, var.$color-bg-dark); // placeholder while loading
}
```

- `object-fit: cover` crops; `contain` shows the whole image with bands. `object-position`
  chooses which part is kept.
- With `fill`, the `aspect-ratio` goes on the `position: relative` container, not on the image.
- Text over an image: scrim behind the text (semi-transparent gradient,
  `linear-gradient(rgb(0 0 0 / 0.6), transparent)`, or solid background) and AA contrast measured on the
  lightest area of the image (§3.1). `text-shadow` alone is not enough.
- Baseline since 2021.

### 13.27 Dynamic viewport units (`dvh`, `svh`, `lvh`)

On mobile `100vh` measures the viewport with the browser bar hidden: the content ends up covered.
`100dvh` follows the real visible height; `svh` is the minimum (bars visible) and `lvh` the maximum.

```scss
.layout {
  display: grid;
  grid-template-rows: auto 1fr;  // header at its height, main the rest
  min-block-size: 100dvh;
}
```

- Prefer Grid over `calc(100dvh - 80px)`: the magic number breaks when the header changes height.
- `min-block-size`, not a fixed `height`: content longer than the screen does not overflow.
- `dvh` is recalculated on scroll on mobile: for something that must not jump, use `svh`.
- Baseline since 2022.

### 13.28 Simple charts with `conic-gradient()`

A percentage indicator or a pie chart with few slices does not need a charting library:

```scss
.pie {
  inline-size: 8rem;
  aspect-ratio: 1;
  border-radius: 50%;
  background: conic-gradient(
    var.$color-primary calc(var(--pct) * 1%),
    light-dark(var.$color-bg-light, var.$color-bg-dark) 0
  );
}
```

```html
<div class="pie" [style.--pct]="progress()" role="img" [attr.aria-label]="'Avance: ' + progress() + '%'"></div>
```

- `role="img"` + `aria-label` with the value: a screen reader does not read the background.
- Colors with AA contrast between slices (§3.1) and the value also as text if it is important.
- More than 4–5 series, axes, tooltips or interaction: charting library.
- Baseline since 2020.

### 13.29 Animated counters without JavaScript (`@property` + `counter()`)

Registering the custom property with a type lets the browser interpolate it in `@keyframes`;
`counter()` shows it as text.

```scss
@property --num {
  syntax: "<integer>";   // counter-reset needs an integer
  inherits: false;
  initial-value: 0;      // required: without it the whole rule is ignored
}

.counter {
  counter-reset: num var(--num);
  animation: count 1.5s ease-out;

  &::after { content: counter(num); }
}

@keyframes count {
  from { --num: 0; }     // only from: the end is the element's real value
}
```

```html
<span class="counter" [style.--num]="total()" role="img" [attr.aria-label]="total()"></span>
```

- The final value goes on the element and the animation only starts from 0: with the global
  `prefers-reduced-motion` reset (§13.23, `animation: none`) the final number is shown, not 0.
- Without `@property` support the property is not interpolated: it shows 0 until halfway through the animation and
  jumps to the end. Acceptable for a decorative KPI; if it is not, do not animate.
- The `::after` text is not always read by screen readers: the number also goes in
  `aria-label` or in visually hidden text.
- Only decorative integers (KPIs). Formatted amounts (currency, separators): pipe in the
  template.
- Baseline since July 2024.

### 13.30 Route transitions (`withViewTransitions`)

The router animates the page change with the View Transitions API (developer preview until v22.2; stable since v22.3). Without browser
support, it navigates anyway, without animation. Same-document view transitions have been Baseline since
Oct 2025; cross-document ones (`@view-transition`) not yet (Firefox is missing).

```ts
// app.config.ts
provideRouter(routes, withViewTransitions({
  // The router does not honor prefers-reduced-motion on its own: the transition must be skipped
  onViewTransitionCreated: ({ transition }) => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
      transition.skipTransition();
    }
  },
}))
```

```scss
// assets/styles/styles.scss (global): with encapsulation, a component's SCSS does not reach
::view-transition-old(root) { animation-duration: 150ms; }
::view-transition-new(root) { animation-duration: 200ms; }
```

- The `::view-transition-*` always go in **global** styles, never in a
  component's `.scss`.
- `skipTransition()` skips the animation but the navigation completes.
- Elements that must "travel" between pages: a `view-transition-name` unique per page.

### 13.31 UI motion rules

The values in the examples of this file (§13.23, §13.25, §13.30) come from these rules:

- Duration: UI transitions between 150 and 250 ms, exit shorter than entry. Above
  ~400 ms it feels slow, except for large page movements.
- Curve: `ease-out` to enter (starts fast, slows down on arrival), `ease-in` to leave; `linear`
  only for continuous progress (bars, spinners, marquee).
- No bounce or overshoot on repeatedly used controls: menus, dropdowns, tooltips, modals. The
  "spring" is kept for an occasional gesture (onboarding, success confirmation), never for what is
  opened 50 times a day.
- `transform-origin` at the point that triggers the element: a menu grows from the button that opened it
  (`transform-origin: top left`, or the corner given by `anchor()` in §13.15); a dialog, from the center.
- Only `transform` and `opacity` (§13.23). Never `width`, `height`, `top`, `left` or `margin`:
  they recalculate layout on every frame. Jank is not visible on the developer's machine: test with CPU
  throttling ×4 in DevTools.
- `prefers-reduced-motion` (§13.23) removes the motion; if the state change needs feedback,
  leave only an opacity fade, never a displacement.
- Motion that starts on its own, lasts more than 5 s and coexists with other content (carousel, banner): a visible button
  to pause it, operable with the keyboard (WCAG 2.2.2); `prefers-reduced-motion` does not replace it. Nothing flashes more
  than 3 times per second (WCAG 2.3.1), also for those who did not ask for reduced motion.
- Copying an animation from another site or from a video: copy the motion (order, duration, curve,
  distance), not its fonts, images or code. If what was copied breaks a rule above (lasts too long,
  animates layout, bounces on a repeatedly used control), warn and adjust it. To measure the copy against the
  reference there is the `reanimate` skill, which is proposed and not installed without the user's yes (§14.9).

---
