package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/H2OKing89/media-key-relay/internal/provider"
)

// Every sentence sent to audible-rs must be written out in problems.go, so no
// path, setting, system error or provider text can reach a user's terminal.
func TestProblemSentencesAreLiterals(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "problems.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	literal := func(e ast.Expr) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			t.Errorf("sentence is not a string literal: %#v", e)
			return
		}
		text, err := strconv.Unquote(lit.Value)
		if err != nil || text == "" || strings.ContainsAny(text, "%\n\r") || len(text) > 160 {
			t.Errorf("unsuitable sentence %q", text)
		}
		found++
	}
	inspect := func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CallExpr:
			if f, ok := v.Fun.(*ast.Ident); ok && f.Name == "configurationProblem" {
				literal(v.Args[0])
			}
		case *ast.CompositeLit:
			// &problem{code, text}
			if typ, ok := v.Type.(*ast.Ident); ok && typ.Name == "problem" && len(v.Elts) == 2 {
				if code, ok := v.Elts[0].(*ast.BasicLit); ok {
					if c, _ := strconv.Unquote(code.Value); !diagErrors[c] {
						t.Errorf("unknown error code %q", c)
					}
					literal(v.Elts[1])
				}
			}
		}
		return true
	}
	// Only the variable declarations: the constructor's own body passes its argument.
	for _, decl := range file.Decls {
		if vars, ok := decl.(*ast.GenDecl); ok {
			ast.Inspect(vars, inspect)
		}
	}
	if found < 25 {
		t.Fatalf("only %d sentences found; the walk missed some", found)
	}
}

func TestProviderProblem(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		want   *problem
	}{
		{provider.ErrConfiguration, http.StatusUnauthorized, problemKeyRefused},
		{provider.ErrUnavailable, 0, problemNetwork},
		{provider.ErrUnavailable, http.StatusTooManyRequests, problemRateLimited},
		{provider.ErrUnavailable, http.StatusBadGateway, problemServer},
		{provider.ErrRejected, http.StatusForbidden, problemForbidden},
		{provider.ErrRejected, 0, problemRejected},
		{provider.ErrRejected, http.StatusNotFound, problemRejected},
		{provider.ErrResponse, 0, problemResponse},
		{provider.ErrRequest, 0, problemMessage},
	} {
		if got := providerProblem(tc.err, tc.status); got != tc.want {
			t.Errorf("%v, %d: got %q, want %q", tc.err, tc.status, got.message(), tc.want.message())
		}
		if got := providerProblem(tc.err, tc.status); got.code != code(tc.err) {
			t.Errorf("%v, %d: code %q differs from %q", tc.err, tc.status, got.code, code(tc.err))
		}
	}
}

// Each broken configuration names its own cause, in check-config and in a
// session, and neither repeats anything from the file or its path.
func TestConfigurationProblems(t *testing.T) {
	if !configSupported {
		t.Skip("no configuration support on this platform")
	}
	const cert = `"service_certificate_b64":"Y2VydA=="`
	const good = `{"api_key":"SECRETKEY","scheme":"ChromeCDM",` + cert + `}`
	for _, tc := range []struct {
		name, body string
		mode       os.FileMode
		want       *problem
	}{
		{"valid", good, 0600, nil},
		{"readable by others", good, 0644, problemConfigPermissions},
		{"too large", good + strings.Repeat(" ", 65536), 0600, problemConfigTooLarge},
		{"not JSON", `{"api_key":SECRETKEY}`, 0600, problemConfigJSON},
		{"repeated setting", `{"api_key":"SECRETKEY","api_key":"SECRETKEY"}`, 0600, problemConfigJSON},
		{"unknown setting", `{"SECRETNAME":"SECRETKEY"}`, 0600, problemConfigFields},
		{"wrong type", `{"api_key":"SECRETKEY","get_cached_keys":"SECRET"}`, 0600, problemConfigFields},
		{"no certificate", `{"api_key":"SECRETKEY","scheme":"ChromeCDM"}`, 0600, problemConfigCertificate},
		{"unknown scheme", `{"api_key":"SECRETKEY","scheme":"SECRET",` + cert + `}`, 0600, problemConfigScheme},
		{"no key", `{"scheme":"ChromeCDM",` + cert + `}`, 0600, problemAPIKeyMissing},
		{"unsendable key", `{"api_key":"SECRET\nKEY","scheme":"ChromeCDM",` + cert + `}`, 0600, problemAPIKeyInvalid},
		{"long service", `{"api_key":"SECRETKEY","scheme":"ChromeCDM","service":"` + strings.Repeat("s", 4097) + `",` + cert + `}`, 0600, problemService},
		{"L1 without service", `{"api_key":"SECRETKEY","scheme":"L1",` + cert + `}`, 0600, problemServiceRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "SECRETPATH.json")
			if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			setAccess(t, path, tc.mode)
			assertProblem(t, path, tc.want)
		})
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	if err := os.WriteFile(target, []byte(good), 0600); err != nil {
		t.Fatal(err)
	}
	setAccess(t, target, 0600)
	link := filepath.Join(dir, "link.json")
	// Windows lets only some accounts create links.
	linkError := os.Symlink(target, link)
	if linkError != nil && runtime.GOOS != "windows" {
		t.Fatal(linkError)
	}
	for name, tc := range map[string]struct {
		path string
		want *problem
	}{
		"unset":     {"", problemConfigUnset},
		"missing":   {filepath.Join(dir, "SECRETPATH"), problemConfigMissing},
		"symlink":   {link, problemConfigSymlink},
		"directory": {dir, problemConfigNotFile},
	} {
		t.Run(name, func(t *testing.T) {
			if name == "symlink" && linkError != nil {
				t.Skip("this account cannot create links")
			}
			assertProblem(t, tc.path, tc.want)
		})
	}
}

func assertProblem(t *testing.T, path string, want *problem) {
	t.Helper()
	calls := 0
	fake := roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader("SECRET")), Header: make(http.Header)}, nil
	})
	t.Setenv(configEnv, path)
	input := `{"version":1,"message":"check","data":{"api":"widevine"}}` + "\n" + startLine() + "\n"
	var out strings.Builder
	runSession(t.Context(), strings.NewReader(input), &out, options{supported: true, providerTransport: fake})
	// A good file gets as far as the provider, whose 401 blames the key.
	expected, wantCalls := want, 0
	if want == nil {
		expected, wantCalls = problemKeyRefused, 1
	}
	line := `{"version":1,"message":"error","error_code":"` + expected.code + `","error":"` + expected.message() + `"}`
	if !strings.HasSuffix(out.String(), line+"\n") || calls != wantCalls {
		t.Fatalf("calls %d, output %q, want %q", calls, out.String(), line)
	}
	if strings.Contains(out.String(), "SECRET") {
		t.Fatalf("output leaks: %q", out.String())
	}

	if path == "" {
		return
	}
	var stdout, stderr strings.Builder
	status := command([]string{"check-config", path}, &stdout, &stderr)
	if want == nil {
		if status != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "looks valid") {
			t.Fatalf("status %d, %q %q", status, stdout.String(), stderr.String())
		}
	} else if status != 1 || stdout.Len() != 0 || stderr.String() != "Problem: "+want.text+"\n" {
		t.Fatalf("status %d, %q %q", status, stdout.String(), stderr.String())
	}
}
