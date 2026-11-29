package coredevice

import (
	"net/http"
	"testing"
)

func TestAppleRootEmbedded(t *testing.T) {
	root, e := appleRoot()
	if e != nil {
		t.Fatal(e)
	}
	if !root.IsCA || root.Subject.CommonName != "Apple Root CA" {
		t.Fatalf("unexpected certificate: CA=%v subject=%q", root.IsCA, root.Subject)
	}
	// The 2006 root signs itself with SHA-1, which Go refuses to check; trust anchors
	// are not verified by their own signature, so only check it is self-issued.
	if root.Subject.String() != root.Issuer.String() {
		t.Fatalf("root is not self-issued: issuer %q", root.Issuer)
	}
}

func TestTrustAppleRootKeepsVerification(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	if e := trustAppleRoot(); e != nil {
		t.Fatal(e)
	}
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok || tr.TLSClientConfig == nil || tr.TLSClientConfig.RootCAs == nil {
		t.Fatal("default transport has no root pool")
	}
	if tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS verification was disabled")
	}
}
