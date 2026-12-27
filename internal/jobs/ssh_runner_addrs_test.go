package jobs

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// sshServer is a minimal SSH endpoint: it completes the handshake with any
// client key and does nothing else, which is all dialling needs.
func sshServer(t *testing.T) (addr string, stop func()) {
	t.Helper()
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PublicKeyCallback: func(ssh.ConnMetadata, ssh.PublicKey) (*ssh.Permissions, error) {
		return nil, nil
	}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				_, chans, reqs, err := ssh.NewServerConn(c, cfg)
				if err != nil {
					_ = c.Close()
					return
				}
				go ssh.DiscardRequests(reqs)
				for ch := range chans {
					_ = ch.Reject(ssh.Prohibited, "test server")
				}
			}(c)
		}
	}()
	return ln.Addr().String(), func() { _ = ln.Close() }
}

func clientKeyPEM(t *testing.T) []byte {
	t.Helper()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(block)
}

// An address that refuses: listen, note the port, close.
func deadAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := ln.Addr().String()
	_ = ln.Close()
	return a
}

// The production failure: the first address (an IPv6 the control plane cannot
// reach) does not answer; the next one does, and is used — and remembered, so
// a reconnect goes straight to it.
func TestSSHRunnerFallsThroughToAnAddressThatAnswers(t *testing.T) {
	good, stop := sshServer(t)
	defer stop()
	dead := deadAddr(t)
	r, err := NewSSHRunner(dead+","+good, "root", clientKeyPEM(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := r.Connect(ctx); err != nil {
		t.Fatalf("connect through the second address: %v", err)
	}
	if r.addr != good {
		t.Fatalf("remembered %s, want the address that answered (%s)", r.addr, good)
	}
	if err := r.Reconnect(ctx); err != nil {
		t.Fatalf("reconnect: %v", err)
	}
}

// Every address down: the error names each one and why.
func TestSSHRunnerReportsEveryAddressItTried(t *testing.T) {
	a, b := deadAddr(t), deadAddr(t)
	r, err := NewSSHRunner(a+","+b, "root", clientKeyPEM(t))
	if err != nil {
		t.Fatal(err)
	}
	err = r.Connect(context.Background())
	if err == nil || !strings.Contains(err.Error(), a) || !strings.Contains(err.Error(), b) {
		t.Fatalf("error does not name every address tried: %v", err)
	}
}

// The host key is pinned across addresses. An address that answers with a
// DIFFERENT key is another machine (or someone in the middle), and the runner
// stops there instead of carrying on to look for an address that agrees.
func TestSSHRunnerStopsAtAHostKeyChangeOnAnotherAddress(t *testing.T) {
	first, stopFirst := sshServer(t)
	other, stopOther := sshServer(t) // a different host key
	defer stopOther()
	r, err := NewSSHRunner(first+","+other, "root", clientKeyPEM(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := r.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	stopFirst() // the pinned host goes away; the other address answers with another key
	err = r.Reconnect(ctx)
	if !errors.Is(err, errHostKeyChanged) {
		t.Fatalf("err = %v, want the host key change, not a fall-through", err)
	}
}
