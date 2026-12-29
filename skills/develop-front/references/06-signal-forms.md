## 6. Forms — Signal Forms only

Index: [6.1](#61-mental-model) Mental model · [6.2](#62-standard-pattern) Standard pattern ·
[6.3](#63-team-rules-for-signal-forms) Team rules ·
[6.4](#64-nested-forms-and-arrays-apply--applyeach) Nested and arrays (`apply`/`applyEach`) ·
[6.5](#65-cross-field-validation-validatetree) Cross-field validation (`validateTree`) ·
[6.6](#66-async-validation-validateasync--validatehttp) Async validation ·
[6.7](#67-accessible-errors-in-the-template) Accessible errors · [6.8](#68-reset-and-imperative-state) Reset and imperative state ·
[6.9](#69-custom-controls-and-integration-with-ng-zorro) Custom controls / NG-ZORRO ·
[6.10](#610-reusable-form-with-wrapper-fields-team-pattern) Reusable form with wrapper fields

> **Team rule: all forms are built with Signal Forms
> (`@angular/forms/signals`).** No Reactive Forms (`FormGroup` / `FormControl` /
> `FormBuilder`), no template-driven (`ngModel`), no `valueChanges` /
> `statusChanges`. Signal Forms is **stable since Angular 22** (experimental in v21: use it anyway) and
> is the team's official forms stack.
>
> **v20 or lower** (`@angular/forms/signals` does not exist): one `signal` per field + a `computed` for errors +
> native `[value]` / `(input)`, without `FormsModule`, with the accessible errors of §6.7. `touched` = a signal
> set on `(blur)`; `dirty` = a `computed` that compares with the initial value; reset = set the signals again. Data
> that arrives async: `linkedSignal` over the resource, no `effect`, with an error state and retry if the GET fails.
> Few fields: write them in the template, no configuration array + `@for`. Without `FormsModule`, `(submit)` calls `event.preventDefault()`
> or the browser reloads the page.
> The checklist items for forms with `[formField]` / `form().valid()` are judged with these equivalents. If the form
> is already in Reactive Forms, stay in Reactive Forms until you migrate (§20).

Existing forms in Reactive Forms can be left as they are, but **every new or refactored form
goes in Signal Forms**. If you have to live with legacy controls (a `FormGroup` that cannot be
migrated at once), there is a bridge in `@angular/forms/signals/compat`: `compatForm` /
`SignalFormControl` let you define the rules with Signal Forms validators (`required`,
`minLength`, etc.) and keep connecting the control to a classic `FormGroup`/`FormArray`. It is for
incremental migration (control by control); the goal is not to need it in new code.

### 6.1 Mental model

1. The **model** is a `signal` with the shape of the data → it is the only source of truth.
2. `form(model, schema?, options?)` returns a **`FieldTree`**: a structure of signals that
   mirrors the model. `form` does not copy the model: it reads and writes directly on the signal you
   pass it.
3. Each field, invoked as a function (`myForm.email()`), returns its **`FieldState`**: `value`
   (`WritableSignal`), `controlValue` (the raw value of the control, without debounce — see the note below),
   `valid()`, `invalid()`, `pending()`, `touched()`, `dirty()`, `disabled()`, `hidden()`,
   `readonly()`, `required()`, `errors()`, `errorSummary()`, and also `min()`/`max()`/`minLength()`/
   `maxLength()`/`pattern()` (the active constraints: on a native `[formField]` control it already sets the
   attribute itself, §6.3; they are useful to pass them to a custom or NG-ZORRO component — see §6.9).
4. In the template it is bound with **`[formField]`** (and the `<form>` with **`[formRoot]`**).

> **`value` vs. `controlValue`**: `value` is the one that syncs with the model and can arrive
> debounced (`debounce(path.field, ms)` in the schema); `controlValue` reflects the raw value exactly
> as the user typed it, without waiting for the debounce. Use `controlValue` for instant feedback in the
> UI (e.g. a character counter) and `value`/the model for everything else.

### 6.2 Standard pattern

```ts
import { Component, inject, signal } from '@angular/core';
import { form, FormField, FormRoot, FieldTree, email, required, minLength, ValidationError } from '@angular/forms/signals';
import { firstValueFrom } from 'rxjs';

@Component({
  selector: 'app-register',
  templateUrl: './register.html',
  styleUrl: './register.scss',
  imports: [FormRoot, FormField],
})
export class Register {
  private readonly _usersHttp = inject(UsersHttp);

  // The model has its own interface in models/ (never declared in the component)
  protected readonly model = signal<RegisterModel>({ name: '', email: '', age: 18 });

  protected readonly registerForm = form(
    this.model,
    (path) => {
      required(path.name, { message: 'El nombre es obligatorio' });
      minLength(path.name, 3);
      required(path.email, { message: 'El email es obligatorio' });
      email(path.email, { message: 'Ingresá un email válido' });
    },
    {
      submission: {
        action: async (f) => this._save(f),
        onInvalid: (f) => this._reportErrors(f),
        ignoreValidators: 'none',   // 'pending' (default) | 'all' | 'none'
      },
    },
  );

  // Returns server errors as field errors (§6.3 "Errores del servidor");
  // `undefined` = success. `submit()` shows them in the field's `errors()` and blocks double submit.
  private async _save(f: FieldTree<RegisterModel>): Promise<ValidationError.WithFieldTree[] | undefined> {
    const result = await firstValueFrom(this._usersHttp.create(f().value()));
    if (result.error === 'EMAIL_TAKEN') {
      return [{ fieldTree: f.email, kind: 'server', message: 'Ese email ya está registrado' }];
    }
    f().reset({ name: '', email: '', age: 18 });      // clears values + touched/dirty
    return undefined;
  }

  private _reportErrors(f: FieldTree<RegisterModel>): void {
    const errors = f().errorSummary();
    errors[0]?.fieldTree().focusBoundControl();       // focus on the first invalid field
  }
}
```

```html
<section class="register">
  <form class="register__form" [formRoot]="registerForm">
    <label class="register__form-label" for="name">Nombre</label>
    <input id="name" class="register__form-input" [formField]="registerForm.name" />
    @if (registerForm.name().touched() && registerForm.name().invalid()) {
      <p class="register__form-error">{{ registerForm.name().errors()[0].message }}</p>
    }

    <label class="register__form-label" for="email">Email</label>
    <input id="email" type="email" class="register__form-input" [formField]="registerForm.email" />
    @if (registerForm.email().pending()) {
      <p class="register__form-hint">Verificando disponibilidad…</p>
    }
    @if (registerForm.email().touched() && registerForm.email().invalid()) {
      <!-- same block for validators and for server errors (kind: 'server') -->
      <p class="register__form-error">{{ registerForm.email().errors()[0].message }}</p>
    }

    <button class="register__form-submit" [disabled]="!registerForm().valid() || registerForm().submitting()">Registrarse</button>
  </form>
</section>
```

`submission.ignoreValidators` controls what happens if the form is submitted while validation is
running: `'pending'` (default) ignores only the pending async validators; `'all'` ignores
any validator (sync included); `'none'` ignores nothing — the submit does not run if anything is
invalid or pending.

### 6.3 Team rules for Signal Forms

- **`[formRoot]` always** on the `<form>`: it adds `novalidate` (kills the native tooltips), connects the
  `action` of `submission` with the `submit` event and avoids duplicate validation messages. With it,
  a `<button type="submit">` is enough to trigger the submit; no manual `(submit)` is needed.
- **What the field manages is not written in the template** (NG8022, the build fails): on an element with
  `[formField]` do not put `value`, `checked`, `required`, `min`, `max`, `minlength`, `maxlength`, `pattern`,
  `disabled`, `readonly`, `hidden` or `name`, neither as a fixed attribute nor as a binding. The rules go in the
  schema (`min(path.level, 1)`, `required(...)`, `disabled(path.x, { when: ... })`) and the initial value in the
  model. On a native control, `[formField]` sets only `required`, `min`, `max`, `minlength` and `maxlength`
  from the schema; `pattern` it does not, because a field admits several. This way there is a single source of truth.
- **Show errors only after interaction**: `touched() && invalid()`. Never red errors as soon as
  the form is painted.
- **Use `invalid()`, not `!valid()`** when there is async validation: during `pending()`, `valid()`
  and `invalid()` can both be `false`.
- **Enable/disable the submit** with the state **of the form**, not field by field: disabled
  while it is invalid or saving (`!registerForm().valid() || registerForm().submitting()`, §6.2).
  A create form that starts empty follows this rule: the button starts disabled. **Exception**: if the form
  starts with already loaded data that can be invalid without the user having touched anything (preload,
  filters saved in `localStorage`), **do not** disable by `valid()`, only by `submitting()`: the error is not visible
  (`touched()` is missing) and the button stays grey with no explanation. `submit()` marks everything as `touched`
  and `onInvalid` moves the focus to the first error.
- **Field conditionals with `disabled` / `readonly` / `hidden` + `when`**, not with loose logic in
  the template nor with `valueChanges.subscribe` + `setValidators`:

  ```ts
  disabled(path.coupon,  { when: ({ valueOf }) => valueOf(path.total) < 50 });
  readonly(path.user);
  hidden(path.shippingAddress, { when: ({ valueOf }) => !valueOf(path.requiresShipping) });
  required(path.shippingAddress); // only validates while visible
  ```

  Use the `{ when: ... }` form, the one in the documentation (passing the function directly, `hidden(path, fn)`, is deprecated): it leaves room for other options and reads the same in all the rules.
  `hidden` / `disabled` / `readonly` fields **do not take part in validation** and do not affect the
  state of the parent.
  > **`hidden` field ⇒ remove it from the DOM with `@if`.** Angular warns in dev mode if a field marked
  > `hidden` is still rendered. `hidden()` is a state signal, it applies no CSS by
  > itself — you have to wrap the control in `@if (!registerForm.shippingAddress().hidden()) { ... }`.
- **`Infinity` is not a numeric field value**: since 22.3.2 `required` treats it as empty and the
  native `<input type="number">` is cleared. "No limit" is modeled with `null`:

  ```ts
  // DON'T
  readonly model = signal({ cap: Infinity });
  // DO
  readonly model = signal<{ cap: number | null }>({ cap: null });
  ```

- **Nested arrays and objects**: see §6.4.
- **Validation with external schemas** (Zod / Valibot) via `validateStandardSchema`, also dynamic
  (passing a function that reads signals to switch schema, e.g.
  `validateStandardSchema(path, () => z.object({ name: z.string().min(min()) }))`).
- **State CSS classes**: configure them once in `app.config.ts` with `provideSignalFormsConfig`
  (or `NG_STATUS_CLASSES` from `@angular/forms/signals/compat` to replicate `ng-valid` / `ng-invalid` /
  `ng-dirty` on bridged controls), and style them in SCSS. No `[class.error]` repeated on every
  input.
- **Custom controls and NG-ZORRO**: see §6.9.
- **Manual submit** (workflows with several actions): `submit(this.myForm, { action, onInvalid })` —
  returns `Promise<boolean>`. If `submission.action` is already defined in `form(...)`, there is no need to
  pass `action` again: `submit()` uses those defaults unless they are explicitly overridden.
- **Reset after saving**: `f().reset(initialValue)` at form level, or `field().reset(value?)` at
  the level of a single field — both clear the value and the interaction state (§6.8).
- **Server errors as field errors.** The `action` of `submission` (or the one of `submit()`)
  returns `undefined` on success or an array of `{ fieldTree, kind: 'server', message }` for each field
  the backend rejected: the form adds them to that field's `errors()` and the template shows them with the
  **same** `@if (touched() && invalid())` as the validators. Never a separate `signal`
  (`serverError`), nor an `alert`, nor a generic toast for an error that belongs to a field. Map
  in the `action`, not in the HTTP service: the .NET response (`ProblemDetails.errors`, a dictionary
  `field → messages[]`, §10.3) is walked and each key is translated to its `f.<field>`; a key with no field in
  the form goes to `fieldTree: f` (error of the whole form, visible in `f().errors()`). The keys can come
  with other casing (`Email`): compare without distinguishing it. An API that answers validation only with
  `detail` (one message, no `errors`: those of the backend skill) does not say which field failed: that `detail` goes to the
  whole form. The form error is shown above the submit button, in a block with `role="alert"`. While the `action`
  has not resolved, `submitting()` is `true` (see next point). Example in §6.2 (`_save`).
- **Double submit always blocked.** A double click on "Guardar" creates two records. With `submit()`, the
  form exposes `submitting()` while the `action` has not resolved: `submitting()` goes in the button's `[disabled]`
  together with `valid()` (previous point). Without `submit()` (manual submit), a `signal` `submitting` that is set to `true` on entry,
  `return` if it already was, and goes back to `false` on success **and** on error (`finally`): if it is only cleared
  on success, the button stays dead after the first failure.
- **No text field accepts tags or code.** Known format: `pattern()` with the allowed
  characters. Free text (`<input>` or `<textarea>`): `maxLength()` + `withoutCode()`
  ([15](./15-security.md) §15.3.1). It is rejected with a field error, never silently cleaned.
- **Child select of a parent select**: when the parent changes, the child goes back to empty in the same
  handler (`f.cityId().reset()`), and its options come from a `computed` of the parent (§6.10). If it is not
  reset, a value that does not exist in the new list remains and travels like that to the back.

```ts
// app.config.ts — state classes once
provideSignalFormsConfig({
  classes: {
    'ng-invalid':  (formField) => formField.state().invalid(),
    'ng-valid':    (formField) => formField.state().valid(),
    'ng-dirty':    (formField) => formField.state().dirty(),
    'ng-pristine': (formField) => !formField.state().dirty(),
    'ng-pending':  (formField) => formField.state().pending(),
  },
}),
```

### 6.4 Nested forms and arrays (`apply` / `applyEach`)

For a **nested object field** (e.g. an address inside a user form), a schema is reused
with `apply()`:

```ts
const addressSchema = schema<Address>((address) => {
  required(address.street);
  required(address.city);
});

const userForm = form(userModel, (user) => {
  required(user.name);
  apply(user.address, addressSchema);          // applies the schema to the sub-object
});
```

For an **array**, `applyEach()` applies a schema to each item:

```ts
const itemSchema = schema<{ product: string; quantity: number }>((item) => {
  required(item.product);
  min(item.quantity, 1);
});

const orderForm = form(signal({ items: [{ product: '', quantity: 1 }] }), (order) => {
  applyEach(order.items, itemSchema);
});
```

In the template, iterate the array's `FieldTree` and **track by the field's identity** (the
system keeps it stable across reloads, no own `id` is needed):

```html
@for (item of orderForm.items; track item) {
  <input [formField]="item.product" />
  <input type="number" [formField]="item.quantity" />
}
```

To add/remove items, mutate the **model** (the signal's array), not the `FieldTree`:

```ts
addItem(): void {
  this.model.update((m) => ({ ...m, items: [...m.items, { product: '', quantity: 1 }] }));
}
removeItem(i: number): void {
  this.model.update((m) => ({ ...m, items: m.items.filter((_, idx) => idx !== i) }));
}
```

### 6.5 Cross-field validation (`validateTree`)

When the validation depends on **more than one field** (e.g. "confirm password" or "end date >= start
date"), it cannot be solved with `required`/`min` on a single path: use `validateTree`, which is
declared on the **parent field** (or the root) and can report the error on a **child field**:

```ts
const registerForm = form(model, (path) => {
  required(path.password);
  required(path.confirmPassword);

  validateTree(path, ({ value }) => {
    const v = value();
    if (v.password !== v.confirmPassword) {
      return [{
        kind: 'passwordsMismatch',
        message: 'Las contraseñas no coinciden',
        field: path.confirmPassword,     // the error is shown on this field, not on the root
      }];
    }
    return [];
  });
});
```

```html
@if (registerForm.confirmPassword().touched() && registerForm.confirmPassword().invalid()) {
  <p class="error">{{ registerForm.confirmPassword().errors()[0].message }}</p>
}
```

### 6.6 Async validation (`validateAsync` / `validateHttp`)

- **`validateAsync(path, { params, factory, onSuccess, onError, debounce? })`**: for generic
  async logic. `params` builds the reactive input, `factory` receives that params `Signal` and returns a
  `Resource` (typically your own `resource()`, see [04-resource-api.md](./04-resource-api.md) §4.11),
  `onSuccess`/`onError` map the resource's result/error to validation errors. While it
  runs, the field is `pending()`.
- **`validateHttp(path, { request, onSuccess, onError, options?, debounce? })`**: a variant meant
  to hit an HTTP validation endpoint directly (e.g. "does this email already exist?"), without building the
  `resource()` by hand. `request` returns the URL (or an `HttpResourceRequest` with method/body) and
  Angular builds the `httpResource` underneath.

```ts
required(path.email, { message: 'El email es obligatorio' });
email(path.email, { message: 'Ingresá un email válido' });

validateHttp(path.email, {
  request: ({ value }) =>
    `${environment.API_URL}users/exists?email=${encodeURIComponent(value())}`,
  onSuccess: (exists: boolean) =>
    exists ? [{ kind: 'duplicateEmail', message: 'Ese email ya está registrado' }] : [],
  onError: () => [{ kind: 'emailCheckFailed', message: 'No se pudo verificar el email' }],
});
```

```html
@if (registerForm.email().pending()) {
  <p class="hint">Verificando disponibilidad…</p>
} @else if (registerForm.email().touched() && registerForm.email().invalid()) {
  <p class="error">{{ registerForm.email().errors()[0].message }}</p>
}
```

> Async validation is **not** fired on every keystroke: use `debounce(path.email, 300)` in the schema
> before the async validator so as not to hammer the backend.

### 6.7 Accessible errors in the template

- **`aria-invalid`** on the control when it is invalid and touched, and **`aria-describedby`** pointing
  to the `id` of the error message, so the screen reader announces it when the field is focused:

  ```html
  <input
    id="email"
    type="email"
    [formField]="registerForm.email"
    [attr.aria-invalid]="registerForm.email().touched() && registerForm.email().invalid()"
    [attr.aria-describedby]="registerForm.email().invalid() ? 'email-error' : null"
  />
  @if (registerForm.email().touched() && registerForm.email().invalid()) {
    <p id="email-error" class="error">{{ registerForm.email().errors()[0].message }}</p>
  }
  ```

- The field error is associated with `aria-describedby` + `aria-invalid`, without `role="alert"` per field (on submit
  it would fire several alerts together). On submit with errors: a summary with `role="alert"` and focus on the first
  invalid field. An error that appears when leaving the field or while typing is announced with **a single**
  `polite` region for the whole page (`LiveAnnouncer` from the CDK), not with `aria-live` on every message: a region
  that is inserted already with text (an `@if`) is not announced reliably.
- `[attr.aria-invalid]` with a boolean leaves an explicit `aria-invalid="false"`, and that is correct: without the attribute,
  Firefox and Safari announce an empty `required` as invalid from the load. Do not change it to `null`.
- The message is visible text that says how to fix it ("Ingresá un correo con formato usuario@dominio"), never
  only a red border or color. The field's help goes above the input (below it, the browser's autocomplete covers it)
  and first in `aria-describedby`: `'email-help email-error'`.
- Save error: if the global interceptor already shows it (modal or toast), do not repeat it inline;
  to show it only inline, `SKIP_ERROR_HANDLER` on that request (§5.4).
- **Error summary on a failed submit**: `f().errorSummary()` gives the complete list of the form's errors
  with their `fieldTree()`, useful for a "revisá estos campos" block at the top of the form
  besides moving the focus (§6.2).
- **`disabledReasons()`**: if a field is `disabled` by a business rule (not only by the form's
  state), `disabledReasons()` exposes the reason so it can be shown ("Disponible solo con compra
  mínima de $50") instead of leaving the field grey with no explanation.
### 6.8 Reset and imperative state

- **At form level**: `f().reset(initialValue)` — replaces the model's value and clears
  `touched`/`dirty` for the whole tree.
- **At field level**: `field().reset(value?)` — same effect, limited to that field (and its children if it is a
  sub-tree).
- **Mark state without touching the value** (useful in guided flows): `field().markAsDirty()`,
  `field().markAsTouched({ includeChildren?: boolean })`.
- **Force re-validation** (e.g. after changing a business rule at runtime): `field().reloadValidation()`.
- **Read a specific error** reactively: `field().getError('required')` (or the corresponding `kind`)
  returns the error if it exists, or `undefined`.

### 6.9 Custom controls and integration with NG-ZORRO

> Which library to use (NG-ZORRO → Angular Material → custom controls): see §6.10.
>
> `[formField]` with NG-ZORRO controls requires `ng-zorro-antd` **22.1.2 or higher**. Minimum version
> and base setup (date adapter, i18n): [10](./10-environment-tooling.md) §10.10.

- **Custom controls**: implement `FormValueControl<T>` (exposes `value = model<T>()`) or
  `FormCheckboxControl` (exposes `checked = model<boolean>()`) so `[formField]` can bind them.
  It is the **only** way for new controls: **writing your own `ControlValueAccessor` is forbidden**
  (also `NG_VALUE_ACCESSOR`, `writeValue`, `registerOnChange`, `registerOnTouched`). The `guard-rules`
  hook flags it ([10](./10-environment-tooling.md) §10.12).

  ```ts
  @Component({
    selector: 'app-stars',
    template: `
      @for (star of [1, 2, 3, 4, 5]; track star) {
        <button
          type="button"
          class="stars__button"
          [class.stars__button--active]="star <= value()"
          [disabled]="disabled()"
          [attr.aria-label]="star + ' de 5'"
          [attr.aria-pressed]="star <= value()"
          (click)="value.set(star)"
          (blur)="touch.emit()"
        >★</button>
      }
    `,
  })
  export class Stars implements FormValueControl<number> {
    readonly value = model(0);          // only required one
    readonly disabled = input(false);   // optional: filled by [formField]
    readonly touch = output<void>();    // optional: marks the field as touched
  }
  ```

  ```html
  <app-stars [formField]="reviewForm.score" />
  ```

  Only `value` (or `checked`) is required. The rest are **optional inputs** that `[formField]` fills
  only if the control declares them: declare only the ones the template uses.
  - State: `disabled`, `disabledReasons`, `readonly`, `hidden`, `invalid`, `pending`, `touched`,
    `dirty`, `errors`, `name`.
  - Schema constraints: `required`, `min`, `max`, `minLength`, `maxLength`, `pattern`.
  - Output `touch = output<void>()`: emit on `blur`. Optional methods `focus()` and `reset()`.

  If the control contains several native inputs, implement `focus()` so `focusBoundControl()` works;
  if the control is a directive that wraps a host element, `registerAsBinding()` lets you register it
  without implementing a full `FormValueControl`.
- **Third-party CVA**: `[formField]` also binds directly to a component that provides
  `ControlValueAccessor` (compatibility interop with Reactive/Template-driven Forms, documented in
  the `FormField` API itself). It is compatibility support, not the native path of Signal Forms: it is only
  **consumed** when the third-party control already ships a CVA and exposes no other API (see `nz-input-number`
  below).
- **`nz-input-number`** (and any other NG-ZORRO control that already provides `ControlValueAccessor`): **there is
  no need to build a wrapper**. `nz-input-number` registers its own `NG_VALUE_ACCESSOR`
  (`useExisting: NzInputNumberComponent`), so `[formField]` binds it directly, via the CVA
  interop case above:

  ```html
  <nz-input-number [formField]="orderForm.items[0].quantity" [nzMin]="0" [nzMax]="99" />
  ```

  No `[ngModel]` / `(ngModelChange)` (forbidden by the team, see the intro of this file) and no `FormsModule`: the `ControlValueAccessor` that the
  component already ships is what `[formField]` uses underneath to read and write the value.
- **`transformedValue`**: when the control shows a "raw" value different from the model's (e.g. a text
  input the user types as `"20m"` and the model stores `20` in minutes), use
  `transformedValue(this.value, { parse, format })` inside the custom control to separate the UI value
  from the model value, reporting parse errors to the form automatically.
- **`SignalFormControl`** (`@angular/forms/signals/compat`) lets you write the rules with
  Signal Forms validators (`required`, `minLength`, etc.) and keep using the control inside a
  Reactive Forms `FormGroup`/`FormArray` — a bridge for incremental migration, not for new code.

### 6.10 Reusable form with wrapper fields (team pattern)

Pattern for forms that are reused across several screens or inside an NG-ZORRO modal
(example: create/edit a contact). A form used on a single screen does not need it: direct fields in its
template (§1.4). Three pieces:

1. **Wrapper field** (`app-field`): a single generic component that puts a label, a required
   asterisk and an error message around **any** projected control (`<input>`,
   `nz-select`, `nz-date-picker`, `nz-input-number`). There is no wrapper per control type nor
   a list of inputs that replicate attributes of the control (`type`, `placeholder`, `options`,
   `optionLabel`...): the parent sets those attributes directly on the control.
2. **Child form**: owner of the model, the schema and the payload. It exposes only the minimum
   (`contact`, `allowsCompany`, `sent`, `send()`, `clear()`). It stores nothing.
3. **Container** (page or modal): decides when to send and what to do with the payload.

**Which control to project, in this order** (look at `package.json` before choosing):

1. **NG-ZORRO** (`ng-zorro-antd` installed): `nz-input`, `nz-select`, `nz-date-picker`,
   `nz-range-picker`, `nz-input-number`, `nz-checkbox`. They ship `ControlValueAccessor`, so
   `[formField]` binds them directly (§6.9). Date pickers need the date adapter in
   `app.config.ts` (§10.10).
2. **Angular Material** (without NG-ZORRO, with `@angular/material`): `matInput`, `mat-select`,
   `mat-datepicker`, `mat-checkbox`. They also bind directly with `[formField]`. Here the wrapper
   of each field is `mat-form-field` (`mat-label` + `mat-error`) **instead of** `app-field`:
   `matInput` / `mat-select` need it to look right, and it is not layout (it builds no columns).
3. **Custom controls** (neither of the two): native elements (`<input>`, `<select>`,
   `<input type="date">`) with `[formField]`; if a composite control is needed, a component with
   `FormValueControl` / `FormCheckboxControl` (§6.9).

Never mix two component libraries in the same form, nor install one for a single
control.

| Project with… | Wrapper of each field | Column grid |
|---|---|---|
| NG-ZORRO | `app-field` | Own SCSS |
| Angular Material | `mat-form-field` | Own SCSS |
| No library | `app-field` | Own SCSS |

Layout with **own SCSS: BEM + CSS Grid** in the form's SCSS, reusing the `@mixin` or
grid partial the project already has if there is a similar one. No layout components from the
library (`nz-row`, `nz-col`, `nzGutter`, `nz-space`, `nz-form-item`, `nz-form-label`,
`nz-form-control`, `mat-grid-list`), no utility classes like `row` / `col-md-4`, no inline
`style="..."` ([07](./07-styles-scss.md) §7.11).

**Model and payload** (in `models/`, never in the component). UI-only fields stay out of the
payload with `Omit`:

```ts
// models/contact-form.ts
export interface ContactFormModel {
  name: string;
  categoryId: number | null;
  createdAt: Date | null;
  email: string;
  owner: string;
  isCompany: boolean;            // UI only: shows/hides the company name
  companyName: string;
}

/** Values ready to persist (without UI-only fields). */
export type ContactPayload = Omit<ContactFormModel, 'isCompany'>;

export const CONTACT_FORM_EMPTY: ContactFormModel = {
  name: '',
  categoryId: null,
  createdAt: null,
  email: '',
  owner: '',
  isCompany: false,
  companyName: '',
};
```

**Generic wrapper field.** It receives the label and the field's `FieldTree` (to read its state,
not to bind it). The asterisk and the error come from the **field's state**: if the schema says
`required`, the label shows it on its own; there is no duplicated `[required]="true"`. The `<label>` wraps
the projected control, so the label-control association is implicit and no ids need to be passed.

```ts
// shared/components/field/field.ts
@Component({
  selector: 'app-field',
  templateUrl: './field.html',
  styleUrl: './field.scss',
  host: { class: 'field', '[class.field--error]': 'showError()' },
})
export class Field {
  readonly label = input.required<string>();
  readonly control = input.required<FieldTree<unknown>>();

  protected readonly status = computed(() => this.control()());
  protected readonly showError = computed(
    () => this.status().touched() && this.status().invalid(),
  );
  protected readonly errorMessage = computed(() => this.status().errors()[0]?.message ?? '');
}
```

```html
<!-- field.html -->
<label class="field__label">
  <span class="field__text">
    {{ label() }}
    @if (status().required()) {
      <span class="field__required" aria-hidden="true">*</span>
    }
    <ng-content select="[fieldHelp]" />
  </span>
  <ng-content />
</label>
<ng-content select="[fieldNote]" />
@if (showError()) {
  <p class="field__error">{{ errorMessage() }}</p>
}
```

```scss
// field.scss
:host {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.25rem;
}

.field {
  // Grid and not flex: grid items stretch on their own, so nz-select / mat-select / nz-date-picker
  // take the full width without touching them from here (no ::ng-deep, §7.4).
  &__label {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.25rem;
  }

  &__text {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  &__required,
  &__error {
    color: var(--color-error);
  }

  &__error {
    margin: 0;
    font-size: 0.875rem;
  }
}
```

> **Optional slots**: `[fieldHelp]` goes inside the label (e.g. an icon with a tooltip) and
> `[fieldNote]` below the control (e.g. a conditional clarification). Both are elements of the
> parent's template, so the parent's SCSS styles them.
>
> ```html
> <app-field label="Usuario" [control]="filterForm.user">
>   <span fieldHelp class="filter__help" nz-tooltip nzTooltipTitle="..." aria-hidden="true"></span>
>   <nz-select [formField]="filterForm.user">...</nz-select>
>   @if (filterForm.user().value() === EXTERNAL_USER) {
>     <small fieldNote class="filter__note">Solo usuarios externos</small>
>   }
> </app-field>
> ```

**Child form.**

```ts
@Component({
  selector: 'app-contact-form',
  templateUrl: './contact-form.html',
  styleUrl: './contact-form.scss',
  imports: [FormRoot, FormField, NzInputModule, NzSelectModule, NzDatePickerModule, NzCheckboxModule, Field],
})
export class ContactForm {
  private readonly _modalData = inject<ContactModalData | null>(NZ_MODAL_DATA, { optional: true });
  private readonly _categoriesHttp = inject(CategoriesHttp);

  readonly contact = input<Partial<ContactFormModel> | null>(null);
  readonly allowsCompany = input(true);
  readonly sent = output<ContactPayload>();

  protected readonly categories = this._categoriesHttp.listResource();

  // Recomputed if the input changes (edit) and stays editable by the user.
  protected readonly model = linkedSignal<ContactFormModel>(() => ({
    ...CONTACT_FORM_EMPTY,
    ...this._modalData?.contact,
    ...this.contact(),
  }));

  protected readonly contactForm = form(this.model, (path) => {
    required(path.name, { message: '"Nombre" es obligatorio.' });
    required(path.categoryId, { message: '"Categoría" es obligatoria.' });
    required(path.createdAt, { message: '"Fecha de alta" es obligatoria.' });
    required(path.email, { message: '"Email" es obligatorio.' });

    hidden(path.isCompany, { when: () => !this.allowsCompany() });
    hidden(path.companyName, {
      when: ({ valueOf }) => !this.allowsCompany() || !valueOf(path.isCompany),
    });
    required(path.companyName, { message: 'Ingresá la razón social.' });
  }, {
    // Required with [formRoot]: an Enter in an input fires submit(); without action it throws NG01915.
    submission: {
      action: () => Promise.resolve(this.sent.emit(this._payload())),
      onInvalid: (f) => f().errorSummary()[0]?.fieldTree().focusBoundControl(),
    },
  });

  /** Called by the container (e.g. the modal footer's "Save" button). Uses the submission above. */
  send(): Promise<boolean> {
    return submit(this.contactForm);
  }

  clear(): void {
    this.contactForm().reset({ ...CONTACT_FORM_EMPTY });
  }

  private _payload(): ContactPayload {
    const { isCompany: _, ...payload } = this.model();
    return payload;
  }
}
```

```html
<form class="contact-form" [formRoot]="contactForm">
  <app-field class="contact-form__field contact-form__field--full"
    label="Nombre" [control]="contactForm.name">
    <input nz-input [formField]="contactForm.name" />
  </app-field>

  <app-field class="contact-form__field" label="Categoría" [control]="contactForm.categoryId">
    <nz-select [formField]="contactForm.categoryId" [nzLoading]="categories.isLoading()">
      @for (category of categories.value() ?? []; track category.id) {
        <nz-option [nzValue]="category.id" [nzLabel]="category.description" />
      }
    </nz-select>
  </app-field>

  <app-field class="contact-form__field" label="Fecha de alta" [control]="contactForm.createdAt">
    <nz-date-picker [formField]="contactForm.createdAt" nzFormat="dd/MM/yyyy" />
  </app-field>

  <app-field class="contact-form__field" label="Email" [control]="contactForm.email">
    <input nz-input type="email" [formField]="contactForm.email" />
  </app-field>

  @if (!contactForm.isCompany().hidden()) {
    <label class="contact-form__company" nz-checkbox [formField]="contactForm.isCompany">
      Es empresa
    </label>
  }
  @if (!contactForm.companyName().hidden()) {
    <app-field class="contact-form__field contact-form__field--full"
      label="Razón social" [control]="contactForm.companyName">
      <input nz-input [formField]="contactForm.companyName" />
    </app-field>
  }
</form>
```

```scss
// contact-form.scss
.contact-form {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr));
  gap: 1rem 1.5rem;

  &__field {
    &--full {
      grid-column: 1 / -1;
    }
  }

  &__company {
    grid-column: 1 / -1;
  }
}
```

> `contact-form__field` on the host of `app-field` is a **BEM mix**: the parent positions the
> child in its grid (an element of the parent block) and the child manages its interior (`field` block).
> The child never knows which column it is in.

**Pattern rules:**

- **One generic wrapper with `<ng-content>`**, not one per control (`app-input`, `app-select`,
  `app-datepicker`) that re-exposes the control's attributes as inputs. If the control has its own
  logic (mask, parsing), it is a control with `FormValueControl` (§6.9), not a wrapper.
- **Minimal API of the child form**: data inputs, an `output` with the payload and public
  methods `send()` / `clear()`. Model, form and helpers are `protected` or `private`.
- **Layout with own SCSS (BEM + Grid)**, never `nz-row` / `nz-col` / `nz-form-item` nor other
  layout components from the library, nor utility classes (`row`, `col-md-*`), nor
  `[class]="'...'"`, nor inline `style`. If the project already has a similar grid `@mixin`, it is
  reused. Never an input named `class`.
- **Zero `effect()` in forms** ([02](./02-typescript-signals.md) §2.7, team rule). Dependent
  fields (e.g. user ↔ role): each options list is a `computed()` filtered by the other
  field, so the UI does not allow invalid combinations. If they can still appear (saved data,
  options that change), flag it with `validate()` / `validateTree()` in the schema; never an
  `effect` that does `field().value.set(...)` to "clean up".
- **Preload with `linkedSignal`, not with `effect`.** An `effect` that does `model.update(...)` runs
  again every time any signal it reads changes and overwrites what the user already typed.
- **`hidden` conditions with `valueOf(path.x)`**, not with `this.model().x`. In the template read
  `field().hidden()`: never repeat the logic with `@if (model().x)`.
- **A `required` on a conditional field is safe**: while it is `hidden`, it does not validate.
- **A signal in the template is always invoked**: `@if (allowsCompany())`, never
  `@if (allowsCompany)` (the function is always truthy).
- **No `@if (myForm)` wrapping the `<form>`**: the `FieldTree` exists from construction.
- **No mixed decorators**: all `input()` / `output()`. Inputs that accept `null` declare it
  (`input<number | null>(null)`).
- **Initial value in a constant** shared between model and reset. `reset(value)` also clears
  `touched` / `dirty`; `model.set(...)` does not.
- **Typed modal data**: `inject<MyModalData | null>(NZ_MODAL_DATA, { optional: true })`.
- **Select options with the Resource API** in the form (or its service), not with a wrapper
  that receives `method="route/del/endpoint"` and requests the data inside.
- **Autocomplete search** (e.g. owner): `debounce(path.owner, 300)` in the
  schema and an `httpResource` whose request reads the field and returns `undefined` with fewer than 3
  characters (see [04-resource-api.md](./04-resource-api.md)). No separate signal that copies the
  resource's result.

---
