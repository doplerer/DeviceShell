package coredevice

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

// Apple's TSS (gs.apple.com), which signs the developer disk image, serves a chain that
// ends in "Apple Root CA". That root is not in every Windows certificate store (Windows
// does not always download it on demand), and then signing fails with
// "x509: certificate signed by unknown authority". DeviceShell carries the public root
// (https://www.apple.com/appleca/AppleIncRootCertificate.cer) and adds it to the system
// roots, so TLS verification stays on and does not depend on the PC.
//
//go:embed apple-root-ca.pem
var appleRootPEM []byte

// appleRootSHA256 is the published SHA-256 fingerprint of Apple Root CA.
const appleRootSHA256 = "b0b1730ecbc7ff4505142c49f1295e6eda6bcaed7e2c68c5be91b5a11001f024"

// appleRoot parses the embedded root and checks it is the expected certificate.
func appleRoot() (*x509.Certificate, error) {
	block, rest := pem.Decode(appleRootPEM)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("apple root: invalid embedded PEM")
	}
	sum := sha256.Sum256(block.Bytes)
	if hex.EncodeToString(sum[:]) != appleRootSHA256 {
		return nil, errors.New("apple root: unexpected fingerprint")
	}
	return x509.ParseCertificate(block.Bytes)
}

var (
	trustOnce sync.Once
	trustErr  error
)

// trustAppleRoot makes http.DefaultTransport accept Apple Root CA in addition to the
// system roots. go-ios builds its TSS client from http.DefaultTransport, so this must
// run before imagemounter.MountImage. With a system pool that has extra certificates,
// Go on Windows still verifies with the system first and only then with the additions.
func trustAppleRoot() error {
	trustOnce.Do(func() {
		root, e := appleRoot()
		if e != nil {
			trustErr = e
			return
		}
		pool, e := x509.SystemCertPool()
		if e != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		pool.AddCert(root)
		base, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			trustErr = fmt.Errorf("apple root: unexpected default transport %T", http.DefaultTransport)
			return
		}
		t := base.Clone()
		if t.TLSClientConfig == nil {
			t.TLSClientConfig = &tls.Config{}
		}
		t.TLSClientConfig.RootCAs = pool
		http.DefaultTransport = t
	})
	return trustErr
}
