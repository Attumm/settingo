// Command settingo generates, encrypts, and decrypts split-secret AES-256-GCM
// credentials for applications configured with github.com/Attumm/settingo/settingo.
//
// Usage:
//
//	settingo --settingo-mode generate [-settingo-key <32B>] [-settingo-nonce <24-hex>]
//	settingo --settingo-mode encrypt  -settingo-key <32B> -settingo-input <plaintext> [-settingo-nonce <24-hex>]
//	settingo --settingo-mode decrypt  -settingo-key <32B> -settingo-input <hex-payload> [-settingo-nonce <24-hex>]
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/Attumm/settingo/settingo"
)

var (
	osExit      = os.Exit
	generateKey = settingo.GenerateKey
	isStdinTTY  = func(in io.Reader) bool {
		f, ok := in.(*os.File)
		return ok && f == os.Stdin
	}
	runStty = func(enableEcho bool) error {
		var cmd *exec.Cmd
		if enableEcho {
			cmd = exec.Command("stty", "echo")
		} else {
			cmd = exec.Command("stty", "-echo")
		}
		cmd.Stdin = os.Stdin
		return cmd.Run()
	}
)

type cliParams struct {
	prog     string
	mode     string
	keyStr   string
	input    string
	nonceHex string
}

func runCLI(args []string, in io.Reader, out, errOut io.Writer) int {
	params, exitCode, done := parseCLIArgs(args, out, errOut)
	if done {
		return exitCode
	}
	switch params.mode {
	case "generate":
		return handleGenerate(params, in, out, errOut)
	case "encrypt":
		return handleEncrypt(params, out, errOut)
	case "decrypt":
		return handleDecrypt(params, out, errOut)
	default:
		_, _ = fmt.Fprintln(out, "run with mode generate, encrypt or decrypt\n  --settingo-mode generate")
		return 0
	}
}

func parseCLIArgs(args []string, out, errOut io.Writer) (cliParams, int, bool) {
	s := settingo.NewSettings()
	s.Args = args
	s.Output = out
	s.ErrOutput = errOut
	exitCode := 0
	exited := false
	s.ExitFunc = func(code int) {
		exitCode = code
		exited = true
	}

	s.Set("settingo-mode", "", "Mode to run ('generate', 'encrypt', 'decrypt')",
		settingo.Options("", "generate", "encrypt", "decrypt"))
	s.Set("settingo-key", "", "32-byte ASCII key for encrypt/decrypt", settingo.Password())
	s.Set("settingo-input", "", "Plaintext (for encrypt) or hex payload (for decrypt)", settingo.Password())
	s.Set("settingo-nonce", "", "Optional 24-char hex nonce override (leave empty for embedded random nonce)")

	if err := s.ParseE(); err != nil {
		if exited {
			return cliParams{}, exitCode, true
		}
		_, _ = fmt.Fprintln(errOut, err)
		return cliParams{}, 1, true
	}

	prog := "settingo"
	if len(args) > 0 {
		prog = args[0]
	}
	return cliParams{
		prog:     prog,
		mode:     s.Get("settingo-mode"),
		keyStr:   s.Get("settingo-key"),
		input:    s.Get("settingo-input"),
		nonceHex: s.Get("settingo-nonce"),
	}, 0, false
}

func encryptWithOptionalNonce(keyStr, secret, nonceHex string) (string, error) {
	if nonceHex == "" {
		return settingo.Encrypt([]byte(keyStr), secret)
	}
	nonce, err := hex.DecodeString(nonceHex)
	if err != nil {
		return "", fmt.Errorf("invalid hex nonce: %w", err)
	}
	return settingo.EncryptWithNonce([]byte(keyStr), secret, nonce)
}

func decryptWithOptionalNonce(keyStr, payload, nonceHex string) (string, error) {
	if nonceHex == "" {
		return settingo.Decrypt([]byte(keyStr), payload)
	}
	nonce, err := hex.DecodeString(nonceHex)
	if err != nil {
		return "", fmt.Errorf("invalid hex nonce: %w", err)
	}
	return settingo.DecryptWithNonce([]byte(keyStr), payload, nonce)
}

func handleGenerate(p cliParams, in io.Reader, out, errOut io.Writer) int {
	secret, err := readPasswordPrompt(in, errOut)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error reading password:", err)
		return 1
	}
	genKey, err := resolveOrGenerateKey(p.keyStr, errOut)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error generating key:", err)
		return 1
	}
	payload, err := encryptWithOptionalNonce(genKey, secret, p.nonceHex)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "encryption error:", err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "\ncli: %s\nenv: %s\n\n%s -settingo-mode decrypt -settingo-key %s -settingo-input %s\n",
		genKey, payload, p.prog, genKey, payload)
	return 0
}

func resolveOrGenerateKey(keyStr string, errOut io.Writer) (string, error) {
	if keyStr != "" {
		_, _ = fmt.Fprintln(errOut, "key is set using key from input, best practice is to leave field empty")
		return keyStr, nil
	}
	return generateKey(32)
}

func handleEncrypt(p cliParams, out, errOut io.Writer) int {
	if p.keyStr == "" {
		_, _ = fmt.Fprintln(errOut, "flag: settingo-key must be set in encrypt mode")
		return 1
	}
	res, err := encryptWithOptionalNonce(p.keyStr, p.input, p.nonceHex)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	_, _ = fmt.Fprintln(out, res)
	return 0
}

func handleDecrypt(p cliParams, out, errOut io.Writer) int {
	if p.keyStr == "" || p.input == "" {
		_, _ = fmt.Fprintln(errOut, "flags settingo-key and settingo-input must be set in decrypt mode")
		return 1
	}
	res, err := decryptWithOptionalNonce(p.keyStr, p.input, p.nonceHex)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	_, _ = fmt.Fprintln(out, res)
	return 0
}

func readPasswordPrompt(in io.Reader, promptOut io.Writer) (string, error) {
	_, _ = fmt.Fprint(promptOut, "Password: ")
	restore := disableTTYEchoIfStdin(in, promptOut)
	defer restore()

	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func disableTTYEchoIfStdin(in io.Reader, promptOut io.Writer) func() {
	if !isStdinTTY(in) {
		return func() {}
	}
	if err := runStty(false); err != nil {
		return func() {}
	}
	return func() {
		_ = runStty(true)
		_, _ = fmt.Fprintln(promptOut)
	}
}

func main() {
	osExit(runCLI(os.Args, os.Stdin, os.Stdout, os.Stderr))
}
