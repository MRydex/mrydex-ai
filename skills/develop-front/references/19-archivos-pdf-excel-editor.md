## 19. Files, PDF, Excel/CSV and rich text editor

### Index

- 19.1 When it applies
- 19.2 Downloads with `HttpClient`
- 19.3 Uploads: `<input type="file">`, `FormData` and progress
- 19.4 CSV and Excel
- 19.5 CSV / formula injection
- 19.6 PDF viewer
- 19.7 Rich text editor (TipTap v3)

Generic examples: `https://api.example.com`, `mi-app`.

---

### 19.1 When it applies

**It applies only when** the screen needs to download, upload, export or display files, or the project
**already has** the dependency (`exceljs`, `pdfjs-dist`, `@tiptap/*`) or the user asks for it.

**Prefer the platform over a library**: `Blob`, `URL.createObjectURL`, `FormData`, hand-written CSV,
`<iframe>` for PDF. **If the project does not use the library, do not add it** unless the user
asks for it; evaluate the dependency like any other (§15.10) and weigh the bundle cost ([09](./09-performance-zoneless.md)).

### 19.2 Downloads with `HttpClient`

`file-saver` is not needed: a `Blob` plus a temporary `<a download>` is enough.

```ts
// shared/services/file-download.ts
@Service()
export class FileDownload {
  private readonly _http = inject(HttpClient);

  private readonly _subscriptions = new Map<string, Subscription>();
  private readonly _inProgress = signal<ReadonlySet<string>>(new Set()); // to disable the button
  readonly downloading = this._inProgress.asReadonly();

  download(url: string, fallbackName: string): void {
    if (this._subscriptions.has(url)) return; // double click: two downloads of the same file
    this._mark(url, true);
    const sub = this._http
      .get(url, { responseType: 'blob', observe: 'response' })
      .pipe(finalize(() => this._mark(url, false))) // success, error and cancellation
      .subscribe((res) => {
        const blob = res.body;
        if (!blob) return;
        const name = this._fileName(res.headers.get('Content-Disposition')) ?? fallbackName;
        const href = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = href;
        a.download = name;
        a.click();
        setTimeout(() => URL.revokeObjectURL(href));   // release the Blob; deferred so as not to cut the download
      });
    this._subscriptions.set(url, sub);
  }

  /** Cuts an ongoing download (the browser aborts the request). */
  cancel(url: string): void {
    this._subscriptions.get(url)?.unsubscribe();
  }

  private _mark(url: string, active: boolean): void {
    if (!active) this._subscriptions.delete(url);
    this._inProgress.update((urls) => {
      const next = new Set(urls);
      if (active) next.add(url);
      else next.delete(url);
      return next;
    });
  }

  private _fileName(header: string | null): string | null {
    if (!header) return null;
    const utf8 = /filename\*=UTF-8''([^;]+)/i.exec(header);
    if (utf8) return decodeURIComponent(utf8[1]);
    return /filename="?([^";]+)"?/i.exec(header)?.[1] ?? null;
  }
}
```

- The manual `.subscribe()` is a **bounded exception**: a download triggered by a click is a one-off
  action, like a mutation (§2.9, §4.1). The `Subscription` is stored only to **cancel** and
  to ignore the second click; the button carries `[disabled]="download.downloading().has(url)"` and, if the
  download is slow, a "Cancelar" that calls `cancel(url)`. If it fails, the error reaches the
  `errorInterceptor` and the `finalize` releases the button.
- `observe: 'response'` is what lets you read `Content-Disposition`. For the browser to allow reading it
  on a cross-origin request, **the backend must expose it**: `Access-Control-Expose-Headers:
  Content-Disposition` (in .NET, `WithExposedHeaders("Content-Disposition")` in the CORS policy). Without
  that, `headers.get(...)` returns `null` and `fallbackName` is used.
- The name that comes from the server is external data: use it only in `a.download` (the browser
  sanitizes it); never in `innerHTML` nor concatenated into a URL (§15.3).
- Errors: with `responseType: 'blob'`, the body of an error arrives as a `Blob`, not JSON. If the
  `errorInterceptor` ([05](./05-http-interceptors.md) §5.3) shows the backend message, read it with
  `await error.error.text()` before parsing.
- Download **opened in a new tab** (viewing a PDF): `window.open(href, '_blank', 'noopener')` with the
  same `createObjectURL` URL, and revoke it only when the view is closed, not immediately.

### 19.3 Uploads: `<input type="file">`, `FormData` and progress

```html
<label for="attachment">Adjunto (PDF, máx. 5 MB)</label>
<input id="attachment" type="file" accept="application/pdf" (change)="onFileSelected($event)" />
@if (fileError()) {
  <p class="upload__error" role="alert">{{ fileError() }}</p>
}
```

```ts
protected readonly fileError = signal<string | null>(null);
private readonly _maxBytes = 5 * 1024 * 1024;
protected readonly uploads = inject(Uploads);

protected onFileSelected(event: Event): void {
  const file = (event.target as HTMLInputElement).files?.item(0);
  if (!file) return;
  if (file.type !== 'application/pdf' || file.size > this._maxBytes) {
    this.fileError.set('El archivo debe ser un PDF de hasta 5 MB.');
    return;
  }
  this.fileError.set(null);
  this.uploads.enqueue(file);
}
```

- A **native** `<input type="file">` with `<label for>`: it is keyboard and screen reader accessible
  ([12](./12-html5-semantics-seo.md)). If it is hidden to use a custom button, the button triggers
  `input.click()` and keeps the accessible name. Drag & drop zone: always with a keyboard
  alternative (the same input).
- Client-side type and size validation is **UX only** (`file.type` is declared by the browser, it does not
  guarantee the content). **The backend validates** extension, real type, size and content, and renames the
  file (§15.1). Never assume that what arrived is safe.
- With `FormData`, do **not** set `Content-Type`: the browser adds the `boundary`. Interceptors that
  touch the body must skip `FormData` ([05](./05-http-interceptors.md) §5.10).
- **Upload progress**: `reportProgress: true` + `observe: 'events'`. It requires `withXhr()` because
  `fetch` does not emit upload progress (§5.9; if the project does not have it, do not add it just for this
  without warning):

```ts
// shared/services/uploads.ts — a queue with a cap; each file has its own progress
type UploadStatus = 'queued' | 'uploading' | 'done' | 'error' | 'canceled';
interface Upload { id: number; name: string; progress: number; status: UploadStatus }

const PARALLEL_UPLOADS = 3; // HTTP/1.1 limits ~6 connections per origin: do not use them all
// No global overlay (covers the progress bar) and the error is shown per file, not in a modal for each one (§5.4)
const CONTEXT = new HttpContext().set(SKIP_SPINNER, true).set(SKIP_ERROR_HANDLER, true);

@Service()
export class Uploads {
  private readonly _http = inject(HttpClient);
  private readonly _uploads = signal<Upload[]>([]);
  readonly uploads = this._uploads.asReadonly();
  private readonly _active = new Map<number, Subscription>();
  private _pending: { id: number; file: File }[] = [];
  private _nextId = 0;

  enqueue(file: File): void {
    const id = ++this._nextId;
    this._uploads.update((list) => [...list, { id, name: file.name, progress: 0, status: 'queued' }]);
    this._pending.push({ id, file });
    this._advance();
  }

  /** Queued: leaves the queue. In progress: the browser aborts the request (the backend discards the incomplete). */
  cancel(id: number): void {
    this._pending = this._pending.filter((p) => p.id !== id);
    this._change(id, { status: 'canceled' });
    this._active.get(id)?.unsubscribe();
  }

  private _advance(): void {
    while (this._active.size < PARALLEL_UPLOADS && this._pending.length > 0) {
      const { id, file } = this._pending.shift()!;
      const body = new FormData();
      body.append('file', file, file.name);
      this._change(id, { status: 'uploading' });
      const sub = this._http
        .post(`${environment.API_URL}attachments`, body, { reportProgress: true, observe: 'events', context: CONTEXT })
        .pipe(finalize(() => { this._active.delete(id); this._advance(); })) // always frees the slot
        .subscribe({
          next: (event) => {
            if (event.type === HttpEventType.UploadProgress && event.total) {
              this._change(id, { progress: Math.round((100 * event.loaded) / event.total) });
            } else if (event.type === HttpEventType.Response) {
              this._change(id, { progress: 100, status: 'done' });
            }
          },
          error: () => this._change(id, { status: 'error' }),
        });
      this._active.set(id, sub);
    }
  }

  private _change(id: number, changes: Partial<Upload>): void {
    this._uploads.update((list) => list.map((s) => (s.id === id ? { ...s, ...changes } : s)));
  }
}
```

```html
@for (upload of uploads.uploads(); track upload.id) {
  <li>
    {{ upload.name }}
    <progress [value]="upload.progress" max="100" [attr.aria-label]="'Progreso de ' + upload.name"></progress>
    @if (upload.status === 'error') {
      <span role="alert">No se pudo subir {{ upload.name }}.</span>
    }
    @if (upload.status === 'queued' || upload.status === 'uploading') {
      <button type="button" (click)="uploads.cancel(upload.id)">Cancelar</button>
    }
  </li>
}
```

- One `progress` **per file**: a shared one gets overwritten with two uploads at once. With `multiple` on the
  input, one `enqueue` per file.
- The queue limits parallel uploads; the rest wait as `queued`. `cancel` works on queued and in-progress uploads,
  and the `finalize` frees the slot also on failure or cancellation. A canceled or failed upload is not retried
  on its own: the user picks it again.

### 19.4 CSV and Excel

| Need | Solution |
| :--- | :--- |
| Simple table, no formatting | Hand-written **CSV** + download with `Blob` (`text/csv;charset=utf-8`, with BOM `﻿` if it opens in Excel; `;` separator if the app is in Spanish, because Excel with that locale does not split on `,`; cells that start with `=`, `+`, `-` or `@` get a `'` in front). They asked for "Excel" and the project does not have `exceljs`: CSV, flagging it as an assumption |
| Formatting, several sheets, styles | `exceljs`, **only** if the project already uses it or the user asks for it |
| Lots of data (tens of thousands of rows) | **Generate it in the backend** and download it (§19.2) |

`exceljs` weighs hundreds of KB: **never** a static import. Load it with a dynamic import inside the
click handler, so it stays out of the initial bundle and is downloaded only when exporting:

```ts
protected async onExport(): Promise<void> {
  const { Workbook } = await import('exceljs');
  const wb = new Workbook();
  const ws = wb.addWorksheet('Pedidos');
  ws.columns = [{ header: 'Número', key: 'id' }, { header: 'Cliente', key: 'customer' }];
  this.rows().forEach((r) => ws.addRow({ id: r.id, customer: r.customer }));

  const buffer = await wb.xlsx.writeBuffer();
  const blob = new Blob([buffer], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  });
  // download as in §19.2 (createObjectURL + <a download> + revoke)
}
```

- Export what the user **already sees** (filters applied) and a size the browser can handle; if the
  dataset is large, use the backend. An export of 100 000 rows on the main thread freezes the tab.
- Reading an Excel file uploaded by the user means parsing an untrusted file: prefer having the
  backend process it; on the client, only to preview and with a size limit (§19.3).
- `npm audit` flags `unzipper` (CVE-2026-59972) as `high` in every repo with `exceljs` 4.4.0: it is the row of §15.10. It is
  reported with its scope (`exceljs` does not use the vulnerable function), without `npm audit fix --force`.

### 19.5 CSV / formula injection

A cell that starts with `=`, `+`, `-` or `@` (or with TAB / CR) is interpreted by Excel as a **formula**: user
data such as `=HYPERLINK(...)` runs when the export is opened. Every text value that goes into a
CSV is sanitized (in Excel with `exceljs`, a string is written as text, not as a formula: it is **not
sanitized**, the apostrophe would corrupt the data; sanitize in XLSX only if `{ formula }` is written with user data):

```ts
// shared/utils/sanitize-cell.ts
const FORMULA_START = /^[=+\-@\t\r]/;

export function sanitizeCell(value: string): string {
  return FORMULA_START.test(value) ? `'${value}` : value;   // apostrophe forces text
}
```

- In CSV, also escape quotes (`"` → `""`) and wrap the field in quotes if it has a comma,
  line break or quote.
- Real numbers (`typeof === 'number'`) are not prefixed: the `-` of a negative is valid.
- Same criterion if the backend generates the export: ask it for the same (skill `develop-back`).

### 19.6 PDF viewer

**If the PDF only needs to be shown**, try the platform first: an `<iframe>` (or `<object>`) with a
Blob URL is enough, no dependencies. To sanitize it, use `DomSanitizer` only for `blob:` URLs created by
the app itself (never an external URL):

```html
<iframe [src]="pdfUrl()" title="Vista previa del documento" class="viewer__frame"></iframe>
```

With the CSP of §15.4, an `<iframe>` with a `blob:` URL needs `frame-src 'self' blob:` (only if this viewer is used).

`pdfjs-dist` only if control is needed (own pagination, zoom, search, highlighting) or the project already
uses it. Rules:

- **Version**: `pdfjs-dist` **>= 4.2.67** (CVE-2024-4367, JS execution via fonts) and, from 5.6.83,
  **>= 6.2.108** (GHSA-hq66-cqwq-w95j, JS execution when opening a malicious PDF). Up to 5.6.x, always
  `getDocument({ data, isEvalSupported: false })`; from 5.7 the option is no longer in the build and is removed.
  If the project has a lower version, report it (§15.10).
- **Worker**: PDF.js runs in a Web Worker. Copy the file with an `assets` glob in `angular.json`
  and point `workerSrc` to that path (no third-party CDN: it violates the CSP, §15.4):

```json
// angular.json → architect.build.options.assets
{ "glob": "pdf.worker.min.mjs", "input": "node_modules/pdfjs-dist/build", "output": "/assets/pdfjs" }
```

```ts
const pdfjs = await import('pdfjs-dist');
pdfjs.GlobalWorkerOptions.workerSrc = 'assets/pdfjs/pdf.worker.min.mjs';   // relative: works under IIS (§10.2)
```

- Check the real name of the worker file in `node_modules/pdfjs-dist/build/` of the installed
  version; it changes between majors.
- **Lazy**: the import is dynamic and the viewer component goes in `@defer` ([03](./03-html-templates.md))
  or in a lazy route: PDF.js does not enter the initial bundle.
- **Release resources**: destroy the document on exit, with `DestroyRef`:

```ts
private readonly _destroyRef = inject(DestroyRef);

private async _open(data: ArrayBuffer): Promise<void> {
  const pdfjs = await import('pdfjs-dist');
  const task = pdfjs.getDocument({ data, isEvalSupported: false });
  this._destroyRef.onDestroy(() => task.destroy());   // cancels loading and frees the worker
  const doc = await task.promise;
  // render pages in <canvas> ...
}
```

- A PDF from a third party or uploaded by a user is untrusted content: do not enable PDF scripting
  nor open it with the user's session on another origin without need.

### 19.7 Rich text editor (TipTap v3)

**It applies only** if the project already uses TipTap (`@tiptap/*`) or the user asks for it. Otherwise, a `<textarea>`
is enough; do not add an editor for a remarks field.

**Version**: `@tiptap/*` **>= 3.30.5**, all packages on the same number (GHSA-cp6q-959q-f8rh,
`mergeAttributes()` with `__proto__`; GHSA-j95f-988m-3j2f, ReDoS when parsing Markdown attributes).

- Create the editor in **`afterNextRender`** (it needs the DOM) and destroy it with **`DestroyRef`**. Never
  in the constructor nor in `ngOnInit`.
- Integrate it into Signal Forms as a **custom control** `FormValueControl<string>` ([06](./06-signal-forms.md)
  §6.9): the value is the document's HTML (or JSON).

```ts
@Component({
  selector: 'app-rich-text',
  template: `<div #host class="rich-text"></div>`,
})
export class RichText implements FormValueControl<string> {
  readonly value = model<string>('');
  private readonly _host = viewChild.required<ElementRef<HTMLElement>>('host');
  private readonly _destroyRef = inject(DestroyRef);
  private _editor?: Editor;

  constructor() {
    this._createEditor();
    this._syncModelToEditor();
  }

  private _createEditor(): void {
    afterNextRender(() => {
      this._editor = new Editor({
        element: this._host().nativeElement,
        extensions: [StarterKit],
        content: this.value(),
        onUpdate: ({ editor }) => this.value.set(editor.getHTML()),
      });
      this._destroyRef.onDestroy(() => this._editor?.destroy());
    });
  }

  // model → editor (form reset): synchronization with the DOM, not with effect() (§2.7)
  private _syncModelToEditor(): void {
    afterRenderEffect(() => {
      const next = this.value();
      if (this._editor && next !== this._editor.getHTML()) {
        this._editor.commands.setContent(next, { emitUpdate: false });
      }
    });
  }
}
```

- Check the exact options of `setContent` / `Editor` in the installed version
  (`node_modules/@tiptap/core` or the package docs): they changed between v2 and v3.
- **The editor's HTML is untrusted**: the user (or a malicious script) can put in whatever they want.
  **Never `bypassSecurityTrustHtml`** to display it. Render with `[innerHTML]` (Angular sanitizes it) and,
  above all, **the backend sanitizes** the HTML before saving it (allowlist of tags and attributes).
  See [15](./15-security.md) §15.3.
- Offer only the extensions the business needs (no pasting images or arbitrary HTML if it is not
  needed) and toolbar buttons with `aria-label` and `aria-pressed`.
