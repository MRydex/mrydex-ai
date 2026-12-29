## 6. Validation

FluentValidation validators and what is validated where. Read when creating or changing an input request.

Index: [6.1](#61-free-text-without-tags-or-code) Free text without tags or code.

> Clean form. In an MVC repo (§23.1): validation in the SP and in the service, §23.5.

New repo with nullable: `SuppressImplicitRequiredAttributeForNonNullableReferenceTypes = true` in `AddControllers`,
otherwise the implicit `[Required]` of `[ApiController]` answers before FluentValidation and with a different message.
Free-text fields (name, email): the handler stores and filters with `Trim()`, unless the repo does not normalize (the repo rules); the validator measures the length without edge spaces.

```csharp
public class CreateItemValidator : AbstractValidator<CreateItemRequest>
{
    public CreateItemValidator()
    {
        RuleFor(x => x.Code).NotEmpty().WithMessage(ErrorMessage.ItemCodeRequired)
            .Length(3).WithMessage(ErrorMessage.ItemCodeLength);
        RuleFor(x => x.Name).NotEmpty().WithMessage(ErrorMessage.ItemNameRequired)
            .MaximumLength(100);
        // Cascade(Stop): if it is null, the following rules that dereference it do not run (NRE = 500)
        RuleFor(x => x.Services).Cascade(CascadeMode.Stop).NotEmpty().WithMessage(ErrorMessage.ItemServicesRequired);
    }
}
```

- Every request with user input has a validator. No data annotations on requests (in Options they are allowed, §8).
- One single source of validation. `AddValidation()` from .NET 10 (`Microsoft.Extensions.Validation`, DataAnnotations
  by source generator) applies to Minimal APIs, not to MVC: with controllers + FluentValidation it changes nothing.
  Repo with Minimal APIs that already validates with DataAnnotations: `builder.Services.AddValidation()`, called in
  each assembly that defines endpoints (the generator only sees the types of its own). Do not mix it with
  FluentValidation on the same endpoint and do not replace one with the other without a request.
- Unknown fields in the JSON: neither FluentValidation nor `AddValidation()` detects them (`System.Text.Json`
  ignores them). In a new API, `UnmappedMemberHandling = Disallow` so an unexpected field gives 400; in an existing
  API it changes the contract: coordinate with the front first (§17.8).

  ```csharp
  builder.Services.AddControllers().AddJsonOptions(o =>
      o.JsonSerializerOptions.UnmappedMemberHandling = JsonUnmappedMemberHandling.Disallow);
  builder.Services.ConfigureHttpJsonOptions(o =>      // only if the repo has Minimal APIs
      o.SerializerOptions.UnmappedMemberHandling = JsonUnmappedMemberHandling.Disallow);
  ```

- Validate shape (required, length, format, range, valid enum) in the validator; rules that need the database, in the handler with `SystemValidationException`.
- CBU/CVU, CUIT, amounts and dates: reusable validators in `Domain/Validators/`.
- Paging: `PageSize` always with a maximum (e.g. 100). Never unbounded lists.
- Date ranges: `from <= to` and a maximum window.
- Default messages in Spanish: `ValidatorOptions.Global.LanguageManager.Culture = new CultureInfo("es");` once, when registering FluentValidation.
- Check against an external service (captcha, existence in another system): `MustAsync` with the client interface injected in the validator constructor. The handler runs it with `Guard`, like the rest.
- `Regex` always with a timeout (`new Regex(pattern, RegexOptions.None, TimeSpan.FromMilliseconds(200))` or `[GeneratedRegex(..., matchTimeoutMilliseconds: 200)]`): without a timeout, a crafted input hangs the request (ReDoS).
- **No input `string` accepts tags or code** (§6.1). Known format: `Matches` with the allowed characters. Free text: `MaximumLength` + `WithoutCode()`.

### 6.1 Free text without tags or code

The front validator is skipped with a direct call to the API: the rule that counts is this one. It applies to every
`string` that a person writes (body, query, route, hub message), not only to those shown on screen today.

- **Field with a known format** (name, document, phone, code): `Matches` with the list of **allowed**
  characters.
- **Free text** (notes, description, comment, search): `MaximumLength` + `WithoutCode()`. Always both.
- **Reject with 400, never clean.** Silently deleting `<script>` lets someone build `<scr<script>ipt>` and changes the
  data without notice.
- **Do not encode on save** (`&lt;` in the database): the text is stored as is, with parameters. It is encoded on
  display: the front with interpolation; the backend with `HtmlEncoder.Default.Encode(...)` if it puts it in HTML
  (emails, templates, PDF; §11.2).
- The rule is the same as the front's `withoutCode` (same pattern, same test cases): if it changes on one side, it
  changes on the other.
- **User text in `nvarchar` columns and parameters.** In `varchar`, SQL Server replaces what does not fit in the
  code page with the similar ASCII character: `〈script〉` becomes `<script>`, `<ıframe` becomes `<iframe`,
  `onerror≤x` becomes `onerror=x` (verified in SQL Server with `Modern_Spanish_CI_AS`). The validator sees the text
  before that conversion. Existing `varchar` column that receives free text: report it and propose changing it to
  `nvarchar` (do not migrate without a request).
- A field that **needs** markup (rich editor) does not use `WithoutCode()`: it is cleaned with the `HtmlSanitizer`
  package (allowed-tag list), never with a custom regex. Own short list, with the four properties declared: the
  default values allow `<form>`, `<input>` and `style`, and without `UriAttributes` a `href="javascript:..."` gets
  through even if `AllowedSchemes` does not include it.
- **`HtmlSanitizer` floor: 9.0.967** (9.1.968-beta on the beta line; CVE-2026-102529, CPU DoS when stripping CSS,
  §11.8). `style` stays out of `AllowedAttributes`: it is the workaround of the advisory and the list below already
  complies. A text with no cap is not sanitized inside the request: `MaximumLength` in the validator before `Sanitize`.

```csharp
// DON'T: default values (they allow style), no length cap
var clean = new HtmlSanitizer().Sanitize(request.Body);

// DO: cap in the validator; then the own-list Sanitizer
RuleFor(x => x.Body).MaximumLength(20_000);
```

```csharp
// Rich editor: store the result of Sanitize, not what came in
private static readonly HtmlSanitizer Sanitizer = new(new HtmlSanitizerOptions
{
    AllowedTags = new HashSet<string>(StringComparer.OrdinalIgnoreCase)
        { "p", "br", "b", "strong", "i", "em", "u", "ul", "ol", "li", "h2", "h3", "blockquote", "a" },
    AllowedAttributes = new HashSet<string>(StringComparer.OrdinalIgnoreCase) { "href" },
    UriAttributes = new HashSet<string>(StringComparer.OrdinalIgnoreCase) { "href" },
    AllowedSchemes = new HashSet<string>(StringComparer.OrdinalIgnoreCase) { "https", "mailto" },
});
```

```csharp
// Domain/Validators/SafeText.cs
public static class SafeText
{
    private const RegexOptions Options = RegexOptions.IgnoreCase | RegexOptions.CultureInvariant;
    private static readonly TimeSpan MatchTimeout = TimeSpan.FromMilliseconds(200);

    // Attributes that run or load something. `on` + 3 or more letters: the shortest event is `oncut`, and it lets "ONG =" through.
    private const string AttributePattern = "on[a-z]{3,}|style|src|srcset|srcdoc|href|xlink:href|formaction|action|background|poster";

    // Entities that, decoded twice, become `<`, `"`, `:` and so on.
    private const string EntityPattern = "lt|gt|quot|amp|apos|colon|tab|newline|lpar|rpar|equals|sol|bsol|grave|num|semi|nbsp";

    // A character outside the basic plane is two `char` in .NET (surrogate pair).
    private const string Astral = @"[\uD800-\uDBFF][\uDC00-\uDFFF]";

    // 1) tag: `<` or `</` + letter, `<!`, `<?`. `\u3008` (〈): SQL Server stores it as `<` in a `varchar` column.
    // 2) loose attribute that breaks another attribute: `" onerror=`, `' style=`, ` src=`.
    // 3) HTML entity: `&#60;`, `&lt;`, `&colon;`.
    private static readonly Regex Markup = new(
        @"[<\u3008]/?(?:\p{L}|" + Astral + @")|[<\u3008][!?]"
        + @"|(?:^|[ \t\n\r\f""'`/])(?:" + AttributePattern + @")[ \t\n\r\f]*="
        + @"|&(?:#[0-9x]|(?:" + EntityPattern + @");)",
        Options, MatchTimeout);

    // URL that executes, at the start of the text or of a value. Searched without TAB or line breaks: the browser ignores them in `java\nscript:`.
    private static readonly Regex Scheme = new(
        @"(?:^|[""'`=(]) *(?:(?:javascript|vbscript) *:|data *: *(?:text|image|application)/)", Options, MatchTimeout);

    // Control characters (except TAB, LF and CR), those that reverse the text direction and the invalid ones.
    private static readonly Regex Control = new(
        @"[\u0000-\u0008\u000B\u000C\u000E-\u001F\u007F\u202A-\u202E\u2066-\u2069\uFFFE\uFFFF]", RegexOptions.None, MatchTimeout);

    // 30 stacked combining marks: nobody writes that, and normalizing them costs quadratic time (16 s with 200,000).
    // `Normalize` has no timeout: this cut comes first.
    private static readonly Regex Stacked = new(@"(?:\p{M}|" + Astral + @"){30,}", RegexOptions.None, MatchTimeout);

    public static bool HasCode(string? text)
    {
        if (string.IsNullOrEmpty(text)) return false;
        try
        {
            if (Control.IsMatch(text) || Stacked.IsMatch(text)) return true;
            // FormKC: `＜script＞` (full width) becomes `<script>` before comparing
            var flat = text.Normalize(NormalizationForm.FormKC);
            return Markup.IsMatch(flat)
                || Scheme.IsMatch(flat.Replace("\t", "").Replace("\n", "").Replace("\r", ""));
        }
        catch (Exception ex) when (ex is ArgumentException or RegexMatchTimeoutException)
        {
            return true; // invalid Unicode (lone surrogate) or text that exhausts the timeout: rejected
        }
    }

    public static IRuleBuilderOptions<T, string?> WithoutCode<T>(this IRuleBuilder<T, string?> rule) =>
        rule.Must(text => !HasCode(text)).WithMessage(ErrorMessage.TextWithCode);
}
```

```csharp
// `\z`, not `$`: in .NET `$` also accepts a trailing line break. Regex with timeout (rule above).
private static readonly Regex PersonName = new(@"^[\p{L}\p{M}' .-]+\z", RegexOptions.None, TimeSpan.FromMilliseconds(200));

RuleFor(x => x.Name).NotEmpty().MaximumLength(80).Matches(PersonName);
RuleFor(x => x.Notes).NotEmpty().MaximumLength(2000).WithoutCode();
RuleFor(x => x.Reference).MaximumLength(200).WithoutCode(); // optional: null passes
```

What passes and what does not (tested against 100 attacks and 68 normal texts, with the same response as the front on
40,000 generated inputs):

- They pass: `a < b`, `precio <= 100`, `me gusta <3`, `Tom & Jerry`, `ONG = organización`,
  `Curso de JavaScript: avanzado`, URLs with `?a=1&b=2`, emojis, accents and line breaks.
- They are rejected even when they are not an attack: `a <b` and `<sin datos>` (`<` stuck to a letter), `online=si`
  at the start or after a space, `precio&nbsp;final`, and text with direction marks (Hebrew or Arabic stuck to
  U+202A through U+202E).
- Not covered, on purpose: encoded text (`%3Cscript%3E`, `\u003cscript\u003e`), inert unless another layer decodes it
  twice. That is why never `WebUtility.HtmlDecode` / `UrlDecode` on data that is already validated.
- A field where the user writes code on purpose (a snippet, a formula) does not take `WithoutCode()`: it takes
  `MaximumLength` and is returned only as JSON.
- `Normalize` has no timeout and with thousands of consecutive combining marks it takes seconds: the `Stacked` cut
  goes first and is not removed. `MaximumLength` is not enough as a defense: FluentValidation runs all the rules of
  the chain.
- **Do not edit the pattern by hand on one side only.** A change is tested with the same cases in the front and in the
  backend; a "simpler" pattern usually reopens an evasion (`java\nscript:`, `" style=`, `&colon;`).
