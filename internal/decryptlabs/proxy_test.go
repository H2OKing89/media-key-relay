package decryptlabs

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const proxyTestAddr = "PROXY_TEST_ADDR"

// The child exists because net/http reads the proxy environment once per
// process. It can dial only the synthetic proxy, so it never reaches the
// provider even if the proxy setting is ignored.
func TestProxyChild(t *testing.T) {
	addr := os.Getenv(proxyTestAddr)
	if addr == "" {
		return
	}
	a, err := New(Config{APIKey: "synthetic-credential", Scheme: "ChromeCDM"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr := a.client.Transport.(*http.Transport)
	dial := tr.DialContext
	tr.DialContext = func(ctx context.Context, network, target string) (net.Conn, error) {
		if target != addr {
			return nil, errors.New("synthetic test: dial blocked")
		}
		return dial(ctx, network, target)
	}
	box := make([]byte, 32)
	binary.BigEndian.PutUint32(box, uint32(len(box)))
	copy(box[4:], "pssh")
	copy(box[12:], []byte{0xed, 0xef, 0x8b, 0xa9, 0x79, 0xd6, 0x4a, 0xce, 0xa3, 0xc8, 0x27, 0xdc, 0xd5, 0x1d, 0x21, 0xed})
	if _, err := a.Start(context.Background(), base64.StdEncoding.EncodeToString(box)); err != ErrUnavailable {
		t.Fatalf("start through a refusing proxy: %v", err)
	}
}

func TestProviderRequestsTunnelThroughProxy(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("loopback unavailable: %v", err)
	}
	defer func() { _ = listener.Close() }()
	heads := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		var head strings.Builder
		for r := bufio.NewReader(conn); ; {
			line, err := r.ReadString('\n')
			head.WriteString(line)
			if err != nil || line == "\r\n" {
				break
			}
		}
		heads <- head.String()
		_, _ = io.WriteString(conn, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n")
	}()

	addr := listener.Addr().String()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProxyChild$")
	cmd.Env = append(os.Environ(), proxyTestAddr+"="+addr, "HTTPS_PROXY=http://"+addr, "https_proxy=http://"+addr, "NO_PROXY=", "no_proxy=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v %s", err, out)
	}
	select {
	case head := <-heads:
		if !strings.HasPrefix(head, "CONNECT keyxtractor.decryptlabs.com:443 ") {
			t.Fatalf("unexpected proxy request: %q", head)
		}
		if strings.Contains(strings.ToLower(head), "decrypt-labs-api-key") || strings.Contains(head, "synthetic-credential") {
			t.Fatal("the proxy saw the API key")
		}
	default:
		t.Fatal("the request did not reach the proxy")
	}
}
