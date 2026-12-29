package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"

	"github.com/H2OKing89/media-key-relay/internal/provider"
	"github.com/H2OKing89/media-key-relay/internal/strictjson"
)

type config struct {
	APIKey        string `json:"api_key"`
	Scheme        string `json:"scheme"`
	Service       string `json:"service"`
	Certificate   string `json:"service_certificate_b64"`
	GetCachedKeys bool   `json:"get_cached_keys"`
}

const configEnv = "WIDEVINE_HELPER_CONFIG"

// errNotPrivate is for openers whose permission check is not in the mode bits.
var errNotPrivate = errors.New("configuration is not private to its owner")

// newAdapter loads the configuration at path and builds the provider adapter,
// without contacting the provider. Sessions and check-config share it.
func newAdapter(path string, transport http.RoundTripper) (*provider.Adapter, *problem) {
	cfg, p := loadConfig(path)
	if p != nil {
		return nil, p
	}
	a, e := provider.New(cfg, transport)
	if e != nil {
		return nil, configProblem(e)
	}
	return a, nil
}

func loadConfig(path string) (provider.Config, *problem) {
	bad := func(p *problem) (provider.Config, *problem) { return provider.Config{}, p }
	if path == "" {
		return bad(problemConfigUnset)
	}
	f, e := openConfig(path)
	if e != nil {
		return bad(openProblem(path, e))
	}
	defer func() { _ = f.Close() }() // read-only configuration file
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return bad(problemConfigTooLarge)
	}
	if !safeJSON(b) {
		return bad(problemConfigJSON)
	}
	var c config
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil {
		return bad(problemConfigFields)
	}
	if !validBase64(c.Certificate, 0) {
		return bad(problemConfigCertificate)
	}
	switch c.Scheme {
	case "ChromeCDM", "L3", "Widevine", "L1", "L2":
	default:
		return bad(problemConfigScheme)
	}
	return provider.Config{APIKey: c.APIKey, Scheme: c.Scheme, Service: c.Service, ServiceCertificate: c.Certificate, GetCachedKeys: c.GetCachedKeys}, nil
}

// openProblem explains why openConfig refused path. It only picks a sentence:
// it reads no content, and whether the file is safe was already decided.
func openProblem(path string, openError error) *problem {
	info, e := os.Lstat(path)
	switch {
	case errors.Is(e, fs.ErrNotExist):
		return problemConfigMissing
	case e != nil:
		return problemConfigUnreadable
	case info.Mode()&fs.ModeSymlink != 0:
		return problemConfigSymlink
	case !info.Mode().IsRegular():
		return problemConfigNotFile
	case errors.Is(openError, errNotPrivate), modeBitsArePermissions && info.Mode().Perm()&0077 != 0:
		return problemConfigPermissions
	default:
		return problemConfigUnreadable
	}
}

// recognizedFrameNames are the protocol and config member names whose case
// variants safeJSON rejects. Kept as one list so tests can share it.
var recognizedFrameNames = []string{"version", "message", "data", "api", "asin", "pssh_b64", "license_b64", "api_key", "scheme", "service", "service_certificate_b64", "get_cached_keys"}

// Reject duplicate member names, case variants of protocol/config members,
// invalid Unicode and pathological nesting before using encoding/json.
func safeJSON(b []byte) bool {
	return strictjson.Valid(b, recognizedFrameNames, strictjson.Options{UseNumber: true, AllowContainerAtLimit: true})
}
