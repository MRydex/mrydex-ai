package review

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MRydex/mrydex-ai/internal/jsonx"
)

// Las salidas de referencia de testdata salieron de la versión en JavaScript, con entradas armadas por un
// generador determinista. Acá se rearman las mismas entradas (el hash lo comprueba) y se compara cada salida
// por los primeros 12 dígitos de su sha256.

// mulberry32, el mismo generador que usó el script que armó las referencias.
func rng(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6D2B79F5
		t := (a ^ (a >> 15)) * (1 | a)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296
	}
}

func pick[T any](rand func() float64, list []T) T { return list[int(rand()*float64(len(list)))] }

func shortHash(text string) string { return sha(text)[:12] }

func hashOf(parts []string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

func readTestdata(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

// Fragmentos de comandos. Los que tienen forma de secreto se arman acá: son valores de prueba.
func redactFrags() []string {
	rep := strings.Repeat
	upper, word, short, apiKey := "Pass"+"word", "pass"+"word", "p"+"wd", "Api_"+"Key"
	github := "ghp_" + rep("b", 36)
	jwt := "eyJ" + rep("a", 12) + "." + "eyJ" + rep("b", 12) + "." + rep("c", 12)
	aws := "AK" + "IA" + "ABCDEFGHIJKLMNOP"
	return []string{
		"sqlcmd", "osql", "bcp", "mysql", "mysqldump", "mysqladmin", "docker", "az", "dotnet", "DOCKER", "Dotnet.EXE",
		`"C:\Program Files\x\docker.exe"`, "mi-sqlcmd", "mysql.old", "npm", "curl", "echo", "sqlcmd.exe", "'sqlcmd'", "AZ.CMD", "az.bat",
		"login", "LOGIN", `"login"`, "'login'", "user-secrets", "USER-SECRETS", `"user-secrets"`, "x.user-secrets", "user-secretsx", "set", "'set'", `"set"`, "SET", "list", "run", "exec",
		"--project", "-p", "-P", "-pvalor", "-Pvalor", "'-p'", `"-p"`, `"-pvalor con`, "'-pvalor con", "-u", "-S", "-Q", "--password-stdin",
		"--api-key", "--token", "--secret", "/p:" + upper + "=clave", word + "=x", "PWD=y", "Token: z", short + ":w", word + " : q",
		`"Authorization: Bearer abc"`, "Authorization=Basic xyz", "Bearer", "Basic", "Bearer tok.en~+/=", "--secret-file", apiKey + "=k1", "api-key k2", "secret",
		`{"token":"v"}`, "{'" + word + "': 'v'}", `\"` + word + `\": \"v w\"`, "https://user:pass@host/x", "-u user:pass", github, jwt, aws, "sk-" + "ant-" + rep("a", 22),
		"--id", "-c", "--configuration", "--verbose", "-v", "-h", "-?", "--help", "--", "--id=x", "-p:Y=1", "--project:z", "Clave", "Db:Pwd", "valor-1", "valor-2", "-valor-3",
		`"a b"`, "'c d'", `"unclosed`, "'unclosed", `\"`, `\'`, `\\`, "`", "^", "^&", "&", "&&", "|", "||", ";", ";;", "x;", "x;y", ">", ">>", "2>&1", "&>", "&>>", "1>", "<", "<<EOF", "<<-EOF", "<<'EOF'", "<<<", "<<< ",
		"\n", "\r\n", "\\\n", "`\r\n", "^\r\n", "\\\r\n", "EOF", "\tEOF", "EOF  ", "=", "==", ":", " ", "  ", "\t", "$(", ")", "{", "}", "(", "=a", "= b",
		`"Server=a;` + upper + `=v 1;Uid=u"`, upper + " = v 2;", "é", "ñ", "你", "\u00a0", "token==x", "my_token=abc", `TOKEN = "q r"`, "secret='s t'", short + `="a\"b"`,
		"x-api-key: abc", `"X-Api-Key": "abc"`, "apikey:abc", "Authorization: abc", `Authorization: "Bearer x"`, "out.txt", "/dev/null", "file.sql",
	}
}

func TestRedactGolden(t *testing.T) {
	var golden struct {
		Inputs  string
		Outputs []string
	}
	readTestdata(t, "redact.json", &golden)
	rand := rng(12345)
	frags := redactFrags()
	inputs := make([]string, 6000)
	for i := range inputs {
		var text strings.Builder
		for n := 1 + int(rand()*14); n > 0; n-- {
			text.WriteString(pick(rand, frags))
			if rand() < 0.75 {
				text.WriteByte(' ')
			}
		}
		inputs[i] = text.String()
	}
	if hashOf(inputs) != golden.Inputs || len(golden.Outputs) != len(inputs) {
		t.Fatal("las entradas rearmadas no son las de la referencia")
	}
	failed := 0
	for i, input := range inputs {
		if out := redact(input); shortHash(out) != golden.Outputs[i] {
			if failed++; failed <= 5 {
				t.Errorf("caso %d: redact(%q) = %q", i, input, out)
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d de %d casos difieren de la referencia", failed, len(inputs))
	}
}

func TestRedactCases(t *testing.T) {
	for _, each := range redactCases {
		command, hidden, kept, expected := each[0], each[1], each[2], each[3]
		out := redact(command)
		if out != expected {
			t.Errorf("redact(%q) = %q, se esperaba %q", command, out, expected)
		}
		// Tampoco queda el final del valor (un valor tapado a medias)
		if strings.Contains(out, hidden) || strings.Contains(out, hidden[len(hidden)-3:]) || !strings.Contains(out, kept) {
			t.Errorf("redact: %q", out)
		}
	}
	// Un heredoc sin cierre ni salto final se tapa hasta el último carácter
	if out := redact("dotnet user-secrets set Clave <<EOF\nvalor-136"); out != "dotnet user-secrets set *** <<EOF\n***" {
		t.Errorf("heredoc sin cierre: %q", out)
	}
}

func TestRedactLongCommand(t *testing.T) {
	start := time.Now()
	redact(strings.Repeat("a-", 25000))
	redact(strings.Repeat("p"+`wd=1;"`, 50000))
	redact(strings.Repeat("mysql -u r ", 20000))
	redact(strings.Repeat(`dotnet user-secrets set "a `, 8000))
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("redact se degrada con un comando largo: %v", elapsed)
	}
}

var assessPaths = []string{"src/AuthService.cs", "src/app/tokenList.ts", "a/b/design-tokens.scss", "src/design_tokens/x.ts", "x.guard.ts", "Migrations/001.cs", "a.sql", "A.SQL", "UsersController.cs",
	"dto/user.ts", "openapi.json", "x.proto", "public-api.ts", ".env", ".env.production", "Dockerfile.dev", "docker-compose.yml", "azure-pipelines.yaml", "appsettings.Development.json",
	"environment.prod.ts", "Api.csproj", "src/Api/Api.csproj", "Directory.Build.props", "directory.packages.props", "package.json", "web/package.json", "nuget.config", "angular.json", ".github/workflows/x.yml",
	"docs/a.md", "LICENSE", "CHANGELOG.md", "img/a.PNG", "src/passwordHelper.js", "IdentityServer.cs", "corsPolicy.ts", "README.MD", "token_shop.gd", "HTTPRequest.cs", "requestHandler.ts",
	"a/LICENSE.txt", "styles/auth.css", "styles/auth.scss", "src/app/user-list.ts", "src/app/loading.interceptor.ts", "src/Shared/Guard.cs", "secrets.json", "db/001_init.sql", "x/y.rst", "a.svg", "src/Login.razor",
	"src/JWTHelper.cs", "src/OAuth2Client.ts", "src/app/permissions.ts", "lib/crypto.js", "README", "src/x.mdx", "packagexjson", "nuget.config.bak", "tools/Dockerfile", "src/ldap/Bind.cs", "a/contracts/IUser.cs", "swagger.yaml"}

func TestAssessGolden(t *testing.T) {
	var golden struct {
		Inputs  string
		Results []string
	}
	readTestdata(t, "assess.json", &golden)
	home := t.TempDir()
	t.Setenv("MRYDEX_AI_HOME", home)
	addedLines := []string{"+ lock (x)", "+block(", "+ SemaphoreSlim s", "+Interlocked.Increment(ref x)", "+ new Worker(", "+[AllowAnonymous]", `+ [Authorize(Roles="x")]`, "+ el.innerHTML = x", "+ innerHTMLx", "+ Task.Run(() => 1)",
		"+ Mutex m", "+nothing", "+ await Promise.all(items)", "+ Task.WhenAll(a)", "+ bypassSecurityTrustHtml(x)", "+ ConcurrentDictionary<int,int>", "+ Parallel.ForEach", "+ XParallel.", "+ DisableCors", ""}
	stackSets := [][]string{{}, {"back"}, {"front"}, {"game"}, {"back", "front"}, {"back", "game"}, {"front", "game"}, {"back", "front", "game"}}
	lineCounts := []int{0, 1, 10, 150, 300, 401}
	rand := rng(777)
	var inputs []string
	failed := 0
	for i := 0; i < 1500; i++ {
		stacks := pick(rand, stackSets)
		change := candidate{}
		var files []any
		for n := 1 + int(rand()*4); n > 0; n-- {
			file := fileChange{path: pick(rand, assessPaths)}
			file.lines = pick(rand, lineCounts)
			change.files = append(change.files, file)
			files = append(files, jsonx.Obj("path", file.path, "lines", file.lines))
		}
		first := pick(rand, addedLines)
		change.added = first + "\n" + pick(rand, addedLines)
		var escalated *escalation
		if rand() < 0.1 {
			escalated = &escalation{item: 1 + int(rand()*6), reason: "porque sí"}
		}
		if rand() >= 0.05 {
			change.id = "x"
		}
		inputs = append(inputs, jsonx.Compact(jsonx.Obj("stacks", jsonx.List(stacks), "files", files, "added", change.added, "escalation", escalated.json(), "id", orNull(change.id))))
		if i >= len(golden.Results) {
			continue
		}
		if err := os.WriteFile(filepath.Join(home, "state.json"), []byte(jsonx.Compact(jsonx.Obj("stacks", jsonx.List(stacks)))), 0o600); err != nil {
			t.Fatal(err)
		}
		result := jsonx.Compact(assess(filepath.Join(home, "repo"), change, escalated).json())
		if shortHash(result) != golden.Results[i] {
			if failed++; failed <= 5 {
				t.Errorf("caso %d: %s -> %s", i, inputs[i], result)
			}
		}
	}
	if hashOf(inputs) != golden.Inputs || len(golden.Results) != len(inputs) {
		t.Fatal("las entradas rearmadas no son las de la referencia")
	}
	if failed > 0 {
		t.Errorf("%d casos difieren de la referencia", failed)
	}
}

func TestWordsOf(t *testing.T) {
	var golden [][2]json.RawMessage
	readTestdata(t, "wordsof.json", &golden)
	if len(golden) != len(assessPaths) {
		t.Fatalf("%d rutas en la referencia", len(golden))
	}
	for _, each := range golden {
		var file string
		var words []string
		json.Unmarshal(each[0], &file)
		json.Unmarshal(each[1], &words)
		if got := wordsOf(file); !reflect.DeepEqual(got, words) {
			t.Errorf("wordsOf(%q) = %q, se esperaba %q", file, got, words)
		}
	}
}

// Reglas de riesgo, caso por caso: archivos, líneas agregadas, líneas por archivo, riesgo y motivos
func TestRiskRules(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MRYDEX_AI_HOME", home)
	for _, each := range []struct {
		paths    []string
		added    string
		lines    int
		expected string
	}{
		{[]string{"README.md"}, "", 900, "passive "},
		{[]string{"src/app/user-list.ts"}, "", 10, "medium "},
		{[]string{"src/app/user-list.ts"}, "", 401, "high tamano"},
		{[]string{"src/app/user-list.ts", "docs/guia.md"}, "", 300, "medium "},
		{[]string{"src/app/loading.interceptor.ts"}, "", 10, "medium "},
		{[]string{"src/app/auth.interceptor.ts"}, "", 10, "high seguridad"},
		{[]string{"src/app/role.guard.ts"}, "", 10, "high seguridad"},
		{[]string{"src/Shared/Guard.cs"}, "", 10, "medium "},
		{[]string{"src/styles/design-tokens.scss"}, "", 10, "medium "},
		{[]string{"src/design-tokens/btn.component.html"}, "", 10, "medium "},
		{[]string{"src/Api/JwtTokenService.cs"}, "", 10, "high seguridad"},
		{[]string{"src/app/credentials.ts"}, "", 10, "high seguridad"},
		{[]string{"secrets.json"}, "", 10, "high seguridad"},
		{[]string{".env.production"}, "", 10, "high entrega"},
		{[]string{"db/001_init.sql"}, "", 10, "high datos"},
		{[]string{"src/Api/Controllers/OrdersController.cs"}, "", 10, "high contrato"},
		{[]string{"src/Api/Orders/Order.cs"}, "+    [AllowAnonymous]", 10, "high seguridad"},
		{[]string{"src/Api/Orders/Order.cs"}, "+    await Task.WhenAll(a, b);", 10, "high concurrencia"},
		{[]string{"src/app/list.ts"}, "+ await Promise.all(items)", 10, "medium "},
		{[]string{"azure-pipelines.yml", "src/Api/Api.csproj"}, "", 10, "high entrega"},
	} {
		change := candidate{id: "x", added: each.added}
		for _, file := range each.paths {
			change.files = append(change.files, fileChange{file, each.lines})
		}
		result := assess(home, change, nil)
		var codes []string
		for _, why := range result.reasons {
			codes = append(codes, why.code)
		}
		if got := result.risk + " " + strings.Join(codes, ","); got != each.expected {
			t.Errorf("riesgo de %s: %q, se esperaba %q", strings.Join(each.paths, " + "), got, each.expected)
		}
	}
}

func TestDecodeUTF8(t *testing.T) {
	for input, expected := range map[string]string{
		"hola ñ 你":           "hola ñ 你",
		"a\xffb":             "a\ufffdb",
		"a\xe2\x80":          "a\ufffd",
		"a\xe2\x80z":         "a\ufffdz",
		"\xc0\xaf":           "\ufffd\ufffd",
		"\xed\xa0\x80":       "\ufffd\ufffd\ufffd",
		"\xf0\x9f\x98\x80ok": "\U0001F600ok",
		"\xf0\x9f\x98":       "\ufffd",
	} {
		if got := decodeUTF8([]byte(input)); got != expected {
			t.Errorf("decodeUTF8(%q) = %q, se esperaba %q", input, got, expected)
		}
	}
}

func TestLower(t *testing.T) {
	for input, expected := range map[string]string{
		"C:/Repos/Mi Proyecto": "c:/repos/mi proyecto",
		"ÁÑ":                   "áñ",
		"İstanbul":             "i\u0307stanbul",
		"ΟΔΟΣ ΟΔΟΣ":            "οδος οδος",
		"Σ":                    "σ",
	} {
		if got := lower(input); got != expected {
			t.Errorf("lower(%q) = %q, se esperaba %q", input, got, expected)
		}
	}
}
