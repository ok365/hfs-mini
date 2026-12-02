package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"hfs-mini/internal/config"
	"hfs-mini/internal/pathutil"
)

// buildTLSConfig 根据配置模式生成对应的 tls.Config（及 ACME 所需的 80 验证服务）
func buildTLSConfig(s config.Settings, dataDir string) (tlsCfg *tls.Config, acmeHTTP *http.Server, selfCertPath string, err error) {
	switch s.HTTPSMode {
	case config.HTTPSModeSelf:
		certPath := filepath.Join(dataDir, "hfs-mini-self.crt")
		keyPath := filepath.Join(dataDir, "hfs-mini-self.key")
		cert, genErr := ensureSelfSignedCert(certPath, keyPath, s.ACMEDomain)
		if genErr != nil {
			return nil, nil, "", genErr
		}
		return &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}, nil, certPath, nil

	case config.HTTPSModeCustom:
		cf := pathutil.CleanPath(s.TLSCertFile)
		kf := pathutil.CleanPath(s.TLSKeyFile)
		if cf == "" || kf == "" {
			return nil, nil, "", fmt.Errorf("certificate and key paths are required")
		}
		cert, loadErr := tls.LoadX509KeyPair(cf, kf)
		if loadErr != nil {
			return nil, nil, "", fmt.Errorf("load TLS certificate failed: %w", loadErr)
		}
		return &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}, nil, "", nil

	case config.HTTPSModeACME:
		rawDomains := strings.Split(s.ACMEDomain, ",")
		var domains []string
		for _, d := range rawDomains {
			d = strings.TrimSpace(d)
			if d != "" {
				domains = append(domains, d)
			}
		}
		if len(domains) == 0 {
			return nil, nil, "", fmt.Errorf("domain is required for ACME / Let's Encrypt")
		}
		cacheDir := filepath.Join(dataDir, "acme-cache")
		_ = os.MkdirAll(cacheDir, 0o755)
		m := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			Cache:      autocert.DirCache(cacheDir),
			HostPolicy: autocert.HostWhitelist(domains...),
			Email:      strings.TrimSpace(s.ACMEEmail),
		}
		ln80, lnErr := net.Listen("tcp", ":80")
		if lnErr != nil {
			return nil, nil, "", fmt.Errorf("port 80 is required for ACME HTTP-01 challenge: %w", lnErr)
		}
		httpSrv := &http.Server{
			Addr:    ":80",
			Handler: m.HTTPHandler(nil),
		}
		go func() {
			_ = httpSrv.Serve(ln80)
		}()
		tcfg := m.TLSConfig()
		tcfg.MinVersion = tls.VersionTLS12
		return tcfg, httpSrv, "", nil

	default:
		return nil, nil, "", nil
	}
}

func ensureSelfSignedCert(certPath, keyPath, extraDomain string) (tls.Certificate, error) {
	ips := collectSANIPs()
	dnsNames := []string{"localhost"}
	for _, d := range strings.Split(extraDomain, ",") {
		d = strings.TrimSpace(d)
		if d != "" && d != "localhost" {
			dnsNames = append(dnsNames, d)
		}
	}

	if existing, ok := loadValidSelfCert(certPath, keyPath, ips); ok {
		return existing, nil
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}

	now := time.Now()
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "HFS Mini Local",
			Organization: []string{"HFS Mini"},
		},
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(3650 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              dnsNames,
		IPAddresses:           ips,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyBytes, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return tls.Certificate{}, err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})

	_ = os.WriteFile(certPath, certPEM, 0o644)
	_ = os.WriteFile(keyPath, keyPEM, 0o600)

	return tls.X509KeyPair(certPEM, keyPEM)
}

func collectSANIPs() []net.IP {
	ips := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	seen := map[string]bool{"127.0.0.1": true, "::1": true}
	for _, s := range pathutil.GetLocalIPs() {
		if !seen[s] {
			if ip := net.ParseIP(s); ip != nil {
				seen[s] = true
				ips = append(ips, ip)
			}
		}
	}
	return ips
}

func loadValidSelfCert(certPath, keyPath string, wantIPs []net.IP) (tls.Certificate, bool) {
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil || len(cert.Certificate) == 0 {
		return tls.Certificate{}, false
	}
	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return tls.Certificate{}, false
	}
	if time.Now().Add(7 * 24 * time.Hour).After(parsed.NotAfter) {
		return tls.Certificate{}, false
	}
	have := make(map[string]bool, len(parsed.IPAddresses))
	for _, ip := range parsed.IPAddresses {
		have[ip.String()] = true
	}
	for _, w := range wantIPs {
		if !have[w.String()] {
			return tls.Certificate{}, false
		}
	}
	return cert, true
}
