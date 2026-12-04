package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("boom read error")
}

func TestCLI_Generate_Encrypt_Decrypt(t *testing.T) {
	// 1. Default help prompt when no mode is passed (including empty args slice)
	var out, errOut bytes.Buffer
	code := runCLI([]string{}, strings.NewReader(""), &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "--settingo-mode generate") {
		t.Fatalf("default mode failed: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	// 2. Generate mode
	out.Reset()
	errOut.Reset()
	code = runCLI([]string{"settingo", "--settingo-mode", "generate"}, strings.NewReader("my_db_secret\n"), &out, &errOut)
	if code != 0 {
		t.Fatalf("generate failed: code=%d err=%q", code, errOut.String())
	}

	var cliKey, envPayload string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "cli: ") {
			cliKey = strings.TrimPrefix(line, "cli: ")
		}
		if strings.HasPrefix(line, "env: ") {
			envPayload = strings.TrimPrefix(line, "env: ")
		}
	}
	if len(cliKey) != 32 || envPayload == "" {
		t.Fatalf("unexpected generate output: key=%q env=%q full=%q", cliKey, envPayload, out.String())
	}

	// 3. Decrypt generated secret
	out.Reset()
	errOut.Reset()
	code = runCLI([]string{
		"settingo",
		"-settingo-mode", "decrypt",
		"-settingo-key", cliKey,
		"-settingo-input", envPayload,
	}, strings.NewReader(""), &out, &errOut)
	if code != 0 || strings.TrimSpace(out.String()) != "my_db_secret" {
		t.Fatalf("decrypt failed: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	// 4. Encrypt & Decrypt with explicit 12-byte hex nonce
	nonceHex := hex.EncodeToString([]byte("123456789012"))
	out.Reset()
	errOut.Reset()
	code = runCLI([]string{
		"settingo",
		"--settingo-mode=encrypt",
		"--settingo-key=" + cliKey,
		"--settingo-nonce=" + nonceHex,
		"--settingo-input=another_secret",
	}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("encrypt failed: code=%d err=%q", code, errOut.String())
	}
	encryptedHex := strings.TrimSpace(out.String())

	out.Reset()
	errOut.Reset()
	code = runCLI([]string{
		"settingo",
		"--settingo-mode=decrypt",
		"--settingo-key=" + cliKey,
		"--settingo-nonce=" + nonceHex,
		"--settingo-input=" + encryptedHex,
	}, strings.NewReader(""), &out, &errOut)
	if code != 0 || strings.TrimSpace(out.String()) != "another_secret" {
		t.Fatalf("decrypt 2 failed: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestCLI_ErrorBranches_TTY_And_Main(t *testing.T) {
	var out, errOut bytes.Buffer

	// --help exit(0) & invalid option exit(1)
	if code := runCLI([]string{"settingo", "--help"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("expected --help code 0, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=bogus"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected invalid mode code 1, got %d", code)
	}

	// generate error branches: read error, explicit short key encryption error, invalid hex nonce
	if code := runCLI([]string{"settingo", "--settingo-mode=generate"}, errReader{}, &out, &errOut); code != 1 {
		t.Fatalf("expected read error code 1, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=generate", "--settingo-key=short"}, strings.NewReader("pw\n"), &out, &errOut); code != 1 {
		t.Fatalf("expected short key generate error code 1, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=generate", "--settingo-nonce=zz"}, strings.NewReader("pw\n"), &out, &errOut); code != 1 {
		t.Fatalf("expected bad nonce generate error code 1, got %d", code)
	}

	// encrypt error branches: missing key, bad nonce
	if code := runCLI([]string{"settingo", "--settingo-mode=encrypt"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected missing key encrypt code 1, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=encrypt", "--settingo-key=12345678901234567890123456789012", "--settingo-nonce=zz"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected bad nonce encrypt code 1, got %d", code)
	}

	// decrypt error branches: missing key/input, bad nonce, bad ciphertext
	if code := runCLI([]string{"settingo", "--settingo-mode=decrypt"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected missing args decrypt code 1, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=decrypt", "--settingo-key=12345678901234567890123456789012", "--settingo-input=aa", "--settingo-nonce=zz"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected bad nonce decrypt code 1, got %d", code)
	}
	if code := runCLI([]string{"settingo", "--settingo-mode=decrypt", "--settingo-key=12345678901234567890123456789012", "--settingo-input=zz"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("expected bad hex decrypt code 1, got %d", code)
	}

	// TTY echo hooks (stty failure & stty success) + default real hooks check
	_ = isStdinTTY(strings.NewReader(""))
	_ = runStty(false)
	_ = runStty(true)

	origIsTTY := isStdinTTY
	origStty := runStty
	origExit := osExit
	origGenKey := generateKey
	origArgs := os.Args
	t.Cleanup(func() {
		isStdinTTY = origIsTTY
		runStty = origStty
		osExit = origExit
		generateKey = origGenKey
		os.Args = origArgs
	})

	generateKey = func(int) (string, error) { return "", errors.New("keygen fail") }
	if code := runCLI([]string{"settingo", "--settingo-mode=generate"}, strings.NewReader("pw\n"), &out, &errOut); code != 1 {
		t.Fatalf("expected keygen fail code 1, got %d", code)
	}
	generateKey = origGenKey

	isStdinTTY = func(io.Reader) bool { return true }
	runStty = func(bool) error { return errors.New("not a tty") }
	restore := disableTTYEchoIfStdin(strings.NewReader(""), &errOut)
	restore()

	var sttyCalls []bool
	runStty = func(enableEcho bool) error {
		sttyCalls = append(sttyCalls, enableEcho)
		return nil
	}
	restore = disableTTYEchoIfStdin(strings.NewReader(""), &errOut)
	restore()
	if len(sttyCalls) != 2 || sttyCalls[0] != false || sttyCalls[1] != true {
		t.Fatalf("unexpected stty calls: %v", sttyCalls)
	}

	// main() entry point
	exitCode := -1
	osExit = func(c int) { exitCode = c }
	os.Args = []string{"settingo"}
	main()
	if exitCode != 0 {
		t.Fatalf("expected main exit 0, got %d", exitCode)
	}
}
