package main

import (
	"bytes"
	"crypto/sha512"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	tk "github.com/tillitis/tkeyclient"
)

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, status io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintln(status, "Usage: tkey-hybrid-signer sign|verify [options] FILE")
		if len(args) == 0 {
			return errors.New("missing command")
		}
		return nil
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(status)
	signaturePath := flags.String("sig", "", "binary RFC 10073 signature file")
	publicKeyPath := flags.String("pubkey", "", "binary RFC 10073 composite public key file")
	context := flags.String("context", "", "RFC 10073 application context")
	var port, appPath, ussPath string
	switch command {
	case "sign":
		flags.StringVar(&port, "device", "", "TKey serial device (auto-detect by default)")
		flags.StringVar(&appPath, "app", "build/app.bin", "TKey hybrid device app image")
		flags.StringVar(&ussPath, "uss-file", "", "append raw USS bytes from FILE at app load")
	case "verify":
	default:
		return fmt.Errorf("unknown command %q; expected sign or verify", command)
	}
	flags.Usage = func() {
		fmt.Fprintf(status, "Usage: tkey-hybrid-signer %s [options] -pubkey FILE -sig FILE FILE\n", command)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 1 || *signaturePath == "" || *publicKeyPath == "" {
		flags.Usage()
		return errors.New("provide an input file, -sig, and -pubkey")
	}
	if *signaturePath == *publicKeyPath {
		return errors.New("-sig and -pubkey must refer to different files")
	}
	if len(*context) > 255 {
		return errors.New("application context must not exceed 255 bytes")
	}

	message, err := hashFile(flags.Arg(0), []byte(*context))
	if err != nil {
		return err
	}
	if command == "verify" {
		if err := verifyFiles(*publicKeyPath, *signaturePath, message); err != nil {
			return err
		}
		fmt.Fprintln(status, "Composite signature verified.")
		return nil
	}
	if _, err := os.Lstat(*signaturePath); err == nil {
		return fmt.Errorf("signature output already exists: %s", *signaturePath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return signFile(port, appPath, ussPath, *publicKeyPath, *signaturePath, message, status)
}

func hashFile(path string, context []byte) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	h := sha512.New()
	if _, err := io.Copy(h, file); err != nil {
		return nil, fmt.Errorf("hash input: %w", err)
	}
	var prehash [sha512.Size]byte
	h.Sum(prehash[:0])
	return representative(prehash, context)
}

func readLimited(path string, maximum int) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(maximum)+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) > maximum {
		return nil, fmt.Errorf("%s exceeds %d bytes", path, maximum)
	}
	return data, nil
}

func verifyFiles(publicKeyPath, signaturePath string, message []byte) error {
	publicKey, err := readLimited(publicKeyPath, publicKeySize)
	if err != nil {
		return err
	}
	key, err := parsePublicKey(publicKey)
	if err != nil {
		return err
	}
	signature, err := readLimited(signaturePath, maxSignatureSize)
	if err != nil {
		return err
	}
	return key.verify(message, signature)
}

const signerUSSPrefix = "tkey-hybrid-signer:v1:mldsa87-p384\x00"

// signerUSS appends optional raw USS bytes to the hybrid signer's domain prefix.
func signerUSS(userUSS []byte) []byte {
	return append([]byte(signerUSSPrefix), userUSS...)
}

func signFile(port, appPath, ussPath, publicKeyPath, signaturePath string, message []byte, status io.Writer) error {
	tk.SilenceLogging()
	if port == "" {
		detected, err := tk.DetectSerialPort(false)
		if err != nil {
			return fmt.Errorf("detect TKey: %w", err)
		}
		port = detected
	}
	key := tk.New()
	if err := key.Connect(port, tk.NoRemoteClose()); err != nil {
		return fmt.Errorf("connect TKey: %w", err)
	}
	defer key.Close()
	const deviceTimeoutSeconds = 120
	if err := key.SetReadTimeout(deviceTimeoutSeconds); err != nil {
		return fmt.Errorf("set TKey read timeout: %w", err)
	}
	loader, err := key.FirmwareActive()
	if err != nil {
		return fmt.Errorf("probe TKey loader: %w", err)
	}
	if loader {
		var userUSS []byte
		if ussPath != "" {
			userUSS, err = os.ReadFile(ussPath)
			if err != nil {
				clear(userUSS)
				return fmt.Errorf("read USS: %w", err)
			}
		}
		uss := signerUSS(userUSS)
		clear(userUSS)
		err = key.LoadAppFromFile(appPath, uss)
		clear(uss)
		if err != nil {
			return fmt.Errorf("load hybrid device app: %w", err)
		}
	} else if ussPath != "" {
		return errors.New("-uss-file requires loader mode; reconnect the TKey")
	}
	d := device{key: key}
	if err := d.checkIdentity(); err != nil {
		return err
	}
	rawKey, err := d.publicKey()
	if err != nil {
		return err
	}
	publicKey, err := parsePublicKey(rawKey)
	if err != nil {
		return err
	}
	exportKey, err := checkPublicKeyOutput(publicKeyPath, rawKey)
	if err != nil {
		return err
	}
	rawSignature, err := d.sign(signingInput(rawKey, message), status)
	if err != nil {
		return err
	}
	signature, err := encodeSignature(rawSignature)
	if err != nil {
		return err
	}
	if err := publicKey.verify(message, signature); err != nil {
		return fmt.Errorf("verify TKey response: %w", err)
	}
	if exportKey {
		if err := writeNewFile(publicKeyPath, rawKey); err != nil {
			return err
		}
	}
	return writeNewFile(signaturePath, signature)
}

func checkPublicKeyOutput(path string, publicKey []byte) (bool, error) {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	existing, err := readLimited(path, publicKeySize)
	if err != nil {
		return false, err
	}
	if !bytes.Equal(existing, publicKey) {
		return false, fmt.Errorf("TKey public key does not match %s; choose a different output path", path)
	}
	return false, nil
}

func writeNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write %s: %w", path, errors.Join(err, os.Remove(path)))
	}
	return nil
}
