package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"time"
)

func certTemplate(name string) (*x509.Certificate, error) {
	id, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &x509.Certificate{SerialNumber: id, Subject: pkix.Name{CommonName: name}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0), BasicConstraintsValid: true}, nil
}
func makeCerts(path string) error {
	return newKeyDir(path, func(dir string) error {
		caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		ca, err := certTemplate("Lab 10 local CA")
		if err != nil {
			return err
		}
		ca.IsCA = true
		ca.KeyUsage = x509.KeyUsageCertSign
		root, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
		if err != nil {
			return err
		}
		if err = writePEM(filepath.Join(dir, "ca.pem"), "CERTIFICATE", root, 0644); err != nil {
			return err
		}
		for _, name := range []string{"server", "client"} {
			key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if err != nil {
				return err
			}
			cert, err := certTemplate(name)
			if err != nil {
				return err
			}
			cert.KeyUsage = x509.KeyUsageDigitalSignature
			if name == "server" {
				cert.DNSNames = []string{"localhost"}
				cert.IPAddresses = []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
				cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
			} else {
				cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
			}
			der, err := x509.CreateCertificate(rand.Reader, cert, ca, &key.PublicKey, caKey)
			if err != nil {
				return err
			}
			if err = writePEM(filepath.Join(dir, name+".pem"), "CERTIFICATE", der, 0644); err != nil {
				return err
			}
			if err = writePrivate(filepath.Join(dir, name+"-key.pem"), key); err != nil {
				return err
			}
		}
		return nil
	})
}
func tcpConfig(dir, name string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, name+".pem"), filepath.Join(dir, name+"-key.pem"))
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("invalid CA certificate")
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, RootCAs: roots}
	if name == "server" {
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
		cfg.ClientCAs = roots
	}
	return cfg, nil
}
func echo(conn net.Conn) {
	defer conn.Close()
	scan := bufio.NewScanner(conn)
	for {
		conn.SetDeadline(time.Now().Add(30 * time.Second))
		if !scan.Scan() {
			break
		}
		if _, err := fmt.Fprintf(conn, "Received: %s\n", scan.Text()); err != nil {
			return
		}
	}
	if err := scan.Err(); err != nil {
		log.Printf("TCP: %v", err)
	}
}
func tcpServer(addr string) error {
	cfg, err := tcpConfig("certs", "server")
	if err != nil {
		return err
	}
	listener, err := tls.Listen("tcp", addr, cfg)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() { <-ctx.Done(); listener.Close() }()
	log.Printf("mTLS TCP listening on %s", listener.Addr())
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		c, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		wg.Add(1)
		go func() { defer wg.Done(); echo(c) }()
	}
}
func exchange(addr string, cfg *tls.Config, msg string) (string, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", addr, cfg)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = io.WriteString(conn, msg+"\n"); err != nil {
		return "", err
	}
	return bufio.NewReader(conn).ReadString('\n')
}
