package hooks

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Las salidas de testdata/ las generó la implementación anterior en JavaScript. Las entradas no se guardan
// (tienen forma de secreto): se rearman acá con el mismo generador y los mismos fragmentos, y su hash tiene
// que coincidir con el que quedó guardado junto a las salidas.

// rng es mulberry32, el generador con el que se armaron las entradas.
func rng(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6D2B79F5
		t := (a ^ (a >> 15)) * (1 | a)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296
	}
}

func pick(rand func() float64, list []string) string {
	return list[int(math.Floor(rand()*float64(len(list))))]
}

func rep(part string, times int) string { return strings.Repeat(part, times) }

func inputsHash(inputs []string) string {
	sum := sha256.Sum256([]byte(strings.Join(inputs, "\x00")))
	return hex.EncodeToString(sum[:])
}

func readGolden(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// secretFragments son los fragmentos de las entradas. Los que tienen forma de secreto se arman en ejecución,
// para no dejar uno escrito en el repo (son valores falsos de prueba).
func secretFragments() []string {
	PW := "Pass" + "word"
	pw := "pass" + "word"
	PWD := "P" + "wd"
	AK := "AK" + "IA"
	APIKEY := "Api" + "Key"
	API_KEY := "Api_" + "Key"
	ACC := "Account" + "Key"
	SAK := "SharedAccess" + "Key"
	CS := "client_" + "secret"
	XOX := "xo" + "xb-"
	key := "-----BEGIN " + "PRIVATE" + " KEY-----"
	rsaKey := "-----BEGIN RSA " + "PRIVATE" + " KEY-----"
	jwt := strings.Join([]string{"eyJ" + rep("a", 12), "eyJ" + rep("b", 12), rep("c", 12)}, ".")
	azurite := strings.Join([]string{"Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq", "K1SZFPTOtr", "KBHBeksoGMGw=="}, "/")
	akia := AK + "ABCDEFGHIJKLMNOP"
	ghp := "ghp_" + rep("a", 36)
	return []string{
		key, rsaKey, key + "\n" + rep("A", 40), key + `\n` + rep("A", 40), key + " " + rep("A", 10),
		"_authToken=abc123", "//registry/:_authToken = ${NPM_TOKEN}", ":_" + pw + "=(x)", "_auth=x[1]",
		";" + PW + "=hunter2", "; " + PWD + " = ${PWD}", "Server=a;" + PW + "=<valor>;", `"` + PW + `=abc;Server=x"`, "'" + PWD + "=abc;", PW + "=abc;", "x" + PW + "=abc;",
		`"` + PW + `": "hunter2"`, `"` + PWD + `" : "Contraseña"`, `"` + pw + `":"la clave."`, `"` + PW + `": "#{token}#"`,
		PW + ` = "abcdefgh"`, pw + `: 'abc12345'`, APIKEY + ` = "abcdefgh1"`, API_KEY + `: "x(y)zzzzz"`, PWD + `="__VAR__xx"`, PW + ` = "{{var}}abc"`, pw + `: "{0}abcdef"`, PW + `="%VAR%abcd"`, PW + " = request." + PW + ",",
		ACC + "=" + rep("Ab1+", 8), ACC + "=" + azurite, ACC + " = " + rep("EXAMPLE", 4), SAK + "=" + rep("Zz9/", 8),
		CS + `: "abcdefgh"`, "client" + "Secret" + ` = 'abcd(efgh)'`, "Client" + "Secret" + `": "abcdefghi"`, CS + `="${SECRET}"`,
		akia, AK + "IOSFODNN7EXAMPLE", "x" + akia + "x", ghp, "ghp_" + rep("X", 36), "github_pat_" + rep("a", 50), XOX + "1234567890-abc", "sk-ant-" + rep("a", 22),
		"sk_live_" + rep("a", 22), "rk_live_" + rep("b", 20), "AIza" + rep("a", 35), "?sig=" + rep("a", 30), "&sig=" + rep("%2B", 12), jwt, jwt[:20],
		"API_KEY=valor12345", `export SECRET_TOKEN="abc12345"`, "  MY_PASSWORD = abcdefgh", "TOKEN_URL=https://x.test/abc", "SECRETS_DIR=/run/secrets", `JWT_SECRET_PATH=C:\secrets\k`, "API_KEY_NAME=abcdefgh",
		"DB_PASSWORD=${DB_PASSWORD}", "APIKEY=abcdefgh", "API_KEY=short", "TOKEN=abcdefgh # c", "x API_KEY=abcdefgh", "PASSWORD_TTL=12345678", "SECRET=EXAMPLEEXAMPLE", "SECRET=XXXXXXXX",
		"const a = 1;", "hola mundo", "", PW + "=([^;]+)", pw + ` = signal("")`, "***", PWD + "=***;", ";" + PW + "=EXAMPLE", "título", "ſecret", "paſſword" + `="abcdefgh"`,
	}
}

func TestGuardSecretsGolden(t *testing.T) {
	var golden struct {
		Inputs string
		Labels []*string
	}
	readGolden(t, "guard-secrets.json", &golden)

	rand := rng(4242)
	fragments := secretFragments()
	files := []string{"", "a.cs", "README.md", "docs/x.mdx", "DOC.MD", ".env", ".env.local", ".env.example", "x/.env.sample.local", ".env.EXAMPLE", "config/app.ini", "x.toml", "src/a.spec.ts", "UserTests.cs", "UserTest.cs",
		"tests/a.cs", `x\fixtures\a.json`, "a.ENV", "app.properties", "src/__tests__/a.js", "a.test.jsx", "b.Spec.TS", "x/.env", `x\.env.prod`, ".envrc", "nginx.conf", "a.CFG", "my.env", ".env.", ".env.template"}
	separators := []string{"\n", " ", ";", "\r\n", "\r", "\u2028", `"`, ""}

	inputs := make([]string, 0, len(golden.Labels))
	mismatches := 0
	for i := range golden.Labels {
		parts := 1 + int(math.Floor(rand()*4))
		content := ""
		for j := 0; j < parts; j++ {
			if j > 0 {
				content += pick(rand, separators)
			}
			content += pick(rand, fragments)
		}
		file := pick(rand, files)
		isCommand := rand() < 0.3
		if isCommand {
			file = ""
		}
		inputs = append(inputs, content+"\x01"+file+"\x01"+strconv.FormatBool(isCommand))

		want := ""
		if golden.Labels[i] != nil {
			want = *golden.Labels[i]
		}
		if got := findSecret(content, file, isCommand); got != want {
			if mismatches++; mismatches <= 10 {
				t.Errorf("caso %d: findSecret(%q, %q, %v) = %q, antes %q", i, content, file, isCommand, got, want)
			}
		}
	}
	if got := inputsHash(inputs); got != golden.Inputs {
		t.Fatalf("las entradas no son las del golden: sha256 %s, esperado %s", got, golden.Inputs)
	}
	if mismatches > 0 {
		t.Errorf("%d de %d casos no coinciden", mismatches, len(golden.Labels))
	}
}

func TestGuardRulesGolden(t *testing.T) {
	var golden struct {
		Inputs   string
		Found    [][]int
		Messages []string
	}
	readGolden(t, "guard-rules.json", &golden)

	if len(golden.Messages) != len(lineRules) {
		t.Fatalf("%d reglas, antes %d", len(lineRules), len(golden.Messages))
	}
	for i, message := range golden.Messages {
		if lineRules[i].message != message {
			t.Errorf("regla %d: %q, antes %q", i, lineRules[i].message, message)
		}
	}

	rand := rng(99)
	fragments := []string{"effect(() => {})", "this.effect (", "x.effect(", "sideeffect(", " effect(", "new BehaviorSubject<", "new  BehaviorSubjectX", "FormGroup", "UntypedFormGroup", "FormsModule", `[(ngModel)]="x"`, `[ngModel]="x"`,
		`*ngIf="a"`, "*ngForOf", `[ngClass]="b"`, `[ngStyle]="c"`, "@Input() x", "@Output ()", "@Inputs(", ` style="a"`, "\tstyle=\"b\"", "\u00a0style=\"c\"", `xstyle="d"`, `class="row"`, `class="x col-md-6 y"`, `class="col-12"`,
		`class="colx-1"`, `class="a row"`, `class="rowx"`, `class="col-xs-123"`, `class="col-1`, "::ng-deep", "font-size: 12px", "font-size:1.5px;", "font-size: 12pxx", "margin: 1.5rem", "(2rem", " 2rem;", "x2rem", ",.5rem",
		"line-height: 20px", "line-height:1.5", "standalone: true", "standalone:  true", "ChangeDetectionStrategy.OnPush", `(click)="guardar()"`, `(click)="onGuardar()"`, `(click)=" save($event)"`, `(keyup)="ontest()"`,
		`(blur)="on()"`, `(click)="onX((click)="bar(`, `(submit)="$x("`, `(click)="x`, "private foo = 1;", "private _foo = 1", "  private static readonly bar: string", "private readonly _x;", "private static _y(",
		"private static x<", "private  $a;", "xprivate a=1", "private a b", "{{ _priv }}", "{{_priv}}", "{{ a._b }}", "{{ x + _y }}", `[x]="_a"`, `(y)="this._b"`, `(y)="_b"`, "@if (_c)", "@for (i of _list; track i)", "@let v = a_b",
		"@if (a) { b-_c }", `"_d"`, "'_e'", "$_f", "x._g", "-_h", "{{ 'a_b' }}", "{{ a_b }}", "@ifx _z", "é_x", "{{ é_x }}", "{{{_a", "@switch(_s)", "@let _l", "_m", "{{ _1 }}", "{{ __x }}", `]="x"`, `)="_`, "ControlValueAccessor",
		"NG_VALUE_ACCESSOR", "formControlName", "[formGroup]", "(ngModelChange)", "*ngFor", "*ngSwitch", "*ngSwitchCase", "hola", "", " "}
	extensions := []string{".ts", ".html", ".scss"}
	majors := []string{"0", "14", "17", "18", "19", "21", "22", "23"}
	scopes := []string{"app", "lib"}

	inputs := make([]string, 0, len(golden.Found))
	mismatches := 0
	for i, want := range golden.Found {
		parts := 1 + int(math.Floor(rand()*3))
		line := ""
		for j := 0; j < parts; j++ {
			line += pick(rand, fragments)
			if rand() < 0.6 {
				line += " "
			}
		}
		ext := pick(rand, extensions)
		major := pick(rand, majors)
		scope := pick(rand, scopes)
		inputs = append(inputs, line+"\x01"+ext+"\x01"+major+"\x01"+scope)

		angular, _ := strconv.Atoi(major)
		got := []int{}
		for _, found := range lineFindings("f", []addedLine{{1, line}}, lineContext{ext, angular, scope}) {
			got = append(got, slices.IndexFunc(lineRules, func(rule lineRule) bool { return "f:1: "+rule.message == found }))
		}
		if !slices.Equal(got, want) {
			if mismatches++; mismatches <= 10 {
				t.Errorf("caso %d: %q (%s, v%s, %s) = reglas %v, antes %v", i, line, ext, major, scope, got, want)
			}
		}
	}
	if got := inputsHash(inputs); got != golden.Inputs {
		t.Fatalf("las entradas no son las del golden: sha256 %s, esperado %s", got, golden.Inputs)
	}
	if mismatches > 0 {
		t.Errorf("%d de %d casos no coinciden", mismatches, len(golden.Found))
	}
}

func TestGuardRulesFilesGolden(t *testing.T) {
	var golden [][]json.RawMessage
	readGolden(t, "guard-rules-files.json", &golden)
	if len(golden) == 0 {
		t.Fatal("golden vacío")
	}
	for _, row := range golden {
		var file string
		var suffixes bool
		want := []string{}
		for i, into := range []any{&file, &suffixes, &want} {
			if err := json.Unmarshal(row[i], into); err != nil {
				t.Fatal(err)
			}
		}
		if got := newFileFindings(file, suffixes); !slices.Equal(got, want) {
			t.Errorf("newFileFindings(%q, %v) = %q, antes %q", file, suffixes, got, want)
		}
	}
}

func TestGuardRulesSizeGolden(t *testing.T) {
	var golden [][]json.RawMessage
	readGolden(t, "guard-rules-size.json", &golden)
	if len(golden) == 0 {
		t.Fatal("golden vacío")
	}
	for _, row := range golden {
		var ext, content string
		var want *int
		for i, into := range []any{&ext, &content, &want} {
			if err := json.Unmarshal(row[i], into); err != nil {
				t.Fatal(err)
			}
		}
		limit := 0
		if want != nil {
			limit = *want
		}
		if got := sizeLimit(ext, content); got != limit {
			t.Errorf("sizeLimit(%q, %q) = %d, antes %d", ext, content, got, limit)
		}
	}
}
