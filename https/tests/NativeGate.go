package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"time"
)

func frame(t, f byte, s uint32, p []byte) []byte {
	h := make([]byte, 9)
	h[0] = byte(len(p) >> 16)
	h[1] = byte(len(p) >> 8)
	h[2] = byte(len(p))
	h[3] = t
	h[4] = f
	binary.BigEndian.PutUint32(h[5:], s)
	return append(h, p...)
}
func readFrame(c io.Reader) (byte, byte, uint32, []byte, error) {
	h := make([]byte, 9)
	if _, e := io.ReadFull(c, h); e != nil {
		return 0, 0, 0, nil, e
	}
	n := int(h[0])<<16 | int(h[1])<<8 | int(h[2])
	if n > 16384 {
		return 0, 0, 0, nil, fmt.Errorf("frame limit")
	}
	p := make([]byte, n)
	_, e := io.ReadFull(c, p)
	return h[3], h[4], binary.BigEndian.Uint32(h[5:]) & 0x7fffffff, p, e
}
func literal(k, v string) []byte {
	p := []byte{0, byte(len(k))}
	p = append(p, []byte(k)...)
	p = append(p, byte(len(v)))
	return append(p, []byte(v)...)
}
func headers(media string) []byte { return append([]byte{0x88}, literal("content-type", media)...) }
func trailers(status string) []byte {
	p := literal("grpc-status", status)
	if status == "7" {
		p = append(p, literal("grpc-message", "failure")...)
	}
	return p
}
func envelope(data []byte) []byte {
	p := make([]byte, 5)
	binary.BigEndian.PutUint32(p[1:], uint32(len(data)))
	return append(p, data...)
}
func response(mode string) []byte {
	start := frame(1, 4, 1, headers("application/grpc+proto"))
	end := frame(1, 5, 1, trailers("0"))
	switch mode {
	case "unary":
		return append(append(start, frame(0, 0, 1, envelope([]byte{0xaa, 0xbb}))...), end...)
	case "empty":
		return append(start, end...)
	case "error":
		return append(append(start, frame(0, 0, 1, envelope([]byte{1}))...), frame(1, 5, 1, trailers("7"))...)
	case "missing_status":
		return append(start, frame(0, 1, 1, envelope([]byte{1}))...)
	case "duplicate_status":
		return append(start, frame(1, 5, 1, append(trailers("0"), trailers("0")...))...)
	case "bad_media":
		return frame(1, 4, 1, headers("text/plain"))
	case "reset":
		return frame(3, 0, 1, []byte{0, 0, 0, 8})
	case "goaway":
		return frame(7, 0, 0, []byte{0, 0, 0, 1, 0, 0, 0, 0})
	case "wrong_stream":
		return append(start, frame(0, 0, 3, envelope([]byte{1}))...)
	case "timeout":
		return append(start, frame(0, 0, 1, []byte{0})...)
	case "truncated_transport":
		return append(start, []byte{0, 0, 8, 0, 0, 0, 0, 0, 1, 0, 0}...)
	case "message_limit":
		p := []byte{}
		for i := 0; i < 4; i++ {
			p = append(p, envelope(nil)...)
		}
		return append(append(start, frame(0, 0, 1, p)...), end...)
	}
	p := append(envelope([]byte{0, 255}), envelope([]byte("茶"))...)
	p = append(p, envelope(nil)...)
	for _, q := range [][]byte{p[:2], p[2:6], p[6:11], p[11:]} {
		start = append(start, frame(0, 0, 1, q)...)
	}
	return append(start, end...)
}
func checkPeer(c *tls.Conn, mode, authority string) error {
	p := make([]byte, 24)
	if _, e := io.ReadFull(c, p); e != nil || string(p) != "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n" {
		return fmt.Errorf("preface:%v", e)
	}
	t, f, s, d, e := readFrame(c)
	if e != nil || t != 4 || f != 0 || s != 0 || len(d) != 0 {
		return fmt.Errorf("settings:%v", e)
	}
	if mode == "bad_settings" {
		_, e = c.Write(frame(6, 0, 0, make([]byte, 8)))
		return e
	}
	if _, e = c.Write(frame(4, 0, 0, nil)); e != nil {
		return e
	}
	sawAck, sawHeaders, sawData := false, false, false
	path := "/fixture.Game/Subscribe"
	if mode == "unary" {
		path = "/fixture.Game/Get"
	}
	for i := 0; i < 8; i++ {
		t, f, s, d, e = readFrame(c)
		if e != nil {
			return e
		}
		switch t {
		case 4:
			if f != 1 || s != 0 || len(d) != 0 || sawAck {
				return fmt.Errorf("bad ACK")
			}
			sawAck = true
		case 1:
			if !sawAck || sawHeaders || f != 4 || s != 1 || len(d) < 2 || d[0] != 0x83 || d[1] != 0x87 || !bytes.Contains(d, []byte(path)) || !bytes.Contains(d, []byte(authority)) {
				return fmt.Errorf("HTTPS scheme/path/authority mismatch: %x", d)
			}
			sawHeaders = true
		case 0:
			if !sawHeaders || sawData || f != 1 || s != 1 || !bytes.Equal(d, envelope([]byte{0, 255})) {
				return fmt.Errorf("request envelope")
			}
			sawData = true
		default:
			return fmt.Errorf("unexpected request frame %d", t)
		}
		if sawData {
			break
		}
	}
	if !sawData {
		return fmt.Errorf("missing request")
	}
	out := response(mode)
	if _, e = c.Write(out[:7]); e != nil {
		return e
	}
	if _, e = c.Write(out[7:]); e != nil {
		return e
	}
	if mode == "truncated_transport" {
		return nil
	}
	if mode == "timeout" {
		time.Sleep(300 * time.Millisecond)
	}
	// Only bounded control frames may follow; any HEADERS/DATA is replay.
	for i := 0; i < 32; i++ {
		t, _, _, _, e = readFrame(c)
		if e != nil {
			if e == io.EOF || e == io.ErrUnexpectedEOF {
				return nil
			}
			if n, ok := e.(net.Error); ok && !n.Timeout() {
				return nil
			}
			return e
		}
		if t != 4 && t != 6 && t != 8 {
			return fmt.Errorf("unexpected outbound frame %d", t)
		}
	}
	return fmt.Errorf("control cap")
}
func run(bin, mode string, base *tls.Config) error {
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if e != nil {
		return e
	}
	defer l.Close()
	invalid := mode == "invalid_endpoint" || mode == "invalid_timeout"
	if invalid {
		l.SetDeadline(time.Now().Add(350 * time.Millisecond))
	} else {
		l.SetDeadline(time.Now().Add(3 * time.Second))
	}
	done := make(chan error, 1)
	go func() {
		raw, e := l.AcceptTCP()
		if invalid {
			if e == nil {
				raw.Close()
				done <- fmt.Errorf("invalid dial")
				return
			}
			if n, ok := e.(net.Error); !ok || !n.Timeout() {
				done <- e
				return
			}
			done <- nil
			return
		}
		if e != nil {
			done <- e
			return
		}
		defer raw.Close()
		raw.SetDeadline(time.Now().Add(2 * time.Second))
		cfg := base.Clone()
		if mode == "wrong_alpn" {
			cfg.NextProtos = []string{"http/1.1"}
		}
		if mode == "no_alpn" {
			cfg.NextProtos = nil
		}
		c := tls.Server(raw, cfg)
		e = c.Handshake()
		untrusted := mode == "wrong_ca" || mode == "wrong_name" || mode == "wrong_alpn" || mode == "no_alpn"
		if untrusted {
			if e == nil {
				b := make([]byte, 1)
				n, _ := c.Read(b)
				if n != 0 {
					done <- fmt.Errorf("untrusted app byte")
					return
				}
			}
			done <- nil
			return
		}
		if e != nil {
			done <- e
			return
		}
		if c.ConnectionState().NegotiatedProtocol != "h2" {
			done <- fmt.Errorf("wrong ALPN")
			return
		}
		authority := fmt.Sprintf("localhost:%d", l.Addr().(*net.TCPAddr).Port)
		done <- checkPeer(c, mode, authority)
	}()
	ca := "ca.der"
	if mode == "wrong_ca" {
		ca = "wrong.der"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, mode, l.Addr().String(), ca)
	cmd.Env = []string{"CWANG=0", "PATH="}
	out, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s child: %w\n%s", mode, e, out)
	}
	if e = <-done; e != nil {
		return fmt.Errorf("%s peer: %w", mode, e)
	}
	l.SetDeadline(time.Now().Add(75 * time.Millisecond))
	if c, e := l.AcceptTCP(); e == nil {
		c.Close()
		return fmt.Errorf("%s reconnect/replay", mode)
	}
	fmt.Print(string(out))
	return nil
}
func main() {
	if len(os.Args) != 2 {
		panic("exact client required")
	}
	cert, e := tls.LoadX509KeyPair("server.pem", "server.key")
	if e != nil {
		panic(e)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"h2"}}
	for _, mode := range []string{"unary", "fragmented", "empty", "error", "missing_status", "duplicate_status", "bad_media", "reset", "goaway", "wrong_stream", "timeout", "truncated_transport", "message_limit", "wrong_ca", "wrong_name", "wrong_alpn", "no_alpn", "bad_settings", "invalid_endpoint", "invalid_timeout"} {
		if e = run(os.Args[1], mode, cfg); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}
	fmt.Println("gRPC verified H2 TLS synthetic 20 modes; no replay")
}
