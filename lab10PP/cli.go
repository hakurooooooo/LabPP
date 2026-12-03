package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = `go run . COMMAND
hash [md5|sha256|sha512]     check [md5|sha256|sha512]
encrypt                     decrypt
keygen                      rsa-encrypt | rsa-decrypt
sign                        verify
certgen                     tcp-server | tcp-client
api`

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintln(out, usage)
		return nil
	}
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 4096), 1<<20)
	read := func(prompt string) (string, error) {
		fmt.Fprint(out, prompt+": ")
		if scan.Scan() {
			return scan.Text(), nil
		}
		if err := scan.Err(); err != nil {
			return "", err
		}
		return "", errors.New("missing input")
	}
	cmd := args[0]
	if len(args) > 1 && (len(args) > 2 || (cmd != "hash" && cmd != "check")) {
		return errors.New(usage)
	}
	var result string
	var err error
	switch cmd {
	case "hash", "check":
		alg := "sha256"
		if len(args) > 1 {
			alg = args[1]
		}
		text, err := read("Text")
		if err != nil {
			return err
		}
		if cmd == "hash" {
			sum, err := digest(alg, text)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%x\n", sum)
			return nil
		}
		expected, err := read("Expected hex")
		if err != nil {
			return err
		}
		match, err := checkHash(alg, text, expected)
		if err != nil {
			return err
		}
		if !match {
			return errors.New("hash mismatch")
		}
		result = "Hash matches."
	case "encrypt", "decrypt":
		key, e := read("AES key (16/24/32 bytes)")
		if e != nil {
			return e
		}
		text, e := read("Input")
		if e != nil {
			return e
		}
		result, err = aesText(key, text, cmd == "decrypt")
	case "keygen":
		err = signingKeys("keys")
		result = "Keys saved in keys/."
	case "rsa-encrypt", "rsa-decrypt":
		text, e := read("Input")
		if e != nil {
			return e
		}
		if cmd == "rsa-encrypt" {
			result, err = rsaText("keys/encrypt.pem", text, false)
		} else {
			result, err = rsaText("keys/decrypt.pem", text, true)
		}
	case "sign":
		msg, e := read("Message from Alice")
		if e != nil {
			return e
		}
		data, e := sign("keys/private.pem", msg)
		if e != nil {
			return e
		}
		err = os.WriteFile("message.json", data, 0644)
		result = "Signed message saved to message.json."
	case "verify":
		data, e := os.ReadFile("message.json")
		if e != nil {
			return e
		}
		msg, e := verify("keys/public.pem", data)
		if e != nil {
			return e
		}
		result = "Bob verified Alice's signature: " + msg
	case "certgen":
		err = makeCerts("certs")
		result = "Certificates saved in certs/."
	case "tcp-server", "tcp-client":
		addr := os.Getenv("TCP_ADDR")
		if addr == "" {
			addr = "127.0.0.1:8444"
		}
		if cmd == "tcp-server" {
			return tcpServer(addr)
		}
		cfg, e := tcpConfig("certs", "client")
		if e != nil {
			return e
		}
		msg, e := read("Message")
		if e != nil {
			return e
		}
		result, err = exchange(addr, cfg, msg)
		result = strings.TrimSuffix(result, "\n")
	case "api":
		runAPI()
		return nil
	default:
		return errors.New(usage)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(out, result)
	return nil
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
