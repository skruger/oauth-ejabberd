package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"oauth-login-ejabberd/oauthclient"
	"os"
	"strings"
	"time"
)

// ReadCommandBytes reads a 2-byte big-endian length prefix from stdin
// and then reads the indicated number of bytes.
func ReadCommandBytes() ([]byte, error) {
	var lenBuf [2]byte
	if _, err := io.ReadFull(os.Stdin, lenBuf[:]); err != nil {
		return nil, fmt.Errorf("read length prefix: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Read length prefix: %v\n", lenBuf)
	n := int(binary.BigEndian.Uint16(lenBuf[:]))
	payload := make([]byte, n)
	if n == 0 {
		return payload, nil
	}
	if _, err := io.ReadFull(os.Stdin, payload); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Read payload with %d bytes: %v\n", n, payload)
	return payload, nil
}

func WriteResult(success bool) error {
	var resBytes []byte
	if success {
		resBytes = []byte{0, 2, 0, 1}
	} else {
		resBytes = []byte{0, 2, 0, 0}
	}
	fmt.Fprintf(os.Stderr, "Writing bytes: %v\n", resBytes)
	_, err := os.Stdout.Write(resBytes)
	if err != nil {
		return fmt.Errorf("write result: %w", err)
	}
	return err
}

func main() {
	oauthCfgFile := os.Getenv("OAUTH_CONFIG_FILE")
	if oauthCfgFile == "" {
		oauthCfgFile = "oauth-login-ejabberd.yaml"
	}
	oauthCfg, err := oauthclient.LoadOauthConfig(oauthCfgFile)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error loading OAuth config: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 && os.Args[1] == "test" {
		// For testing, just print the loaded config and exit.
		_, _ = fmt.Fprintf(os.Stderr, "Loaded OAuth config: %+v\n", oauthCfg)
		return
	}

	for {

		cmdBytes, err := ReadCommandBytes()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error reading command: %v\n", err)
			break
		}
		cmdStr := string(cmdBytes)
		_, _ = fmt.Fprintf(os.Stderr, "Received command: %s\n", cmdStr)
		cmd := strings.Split(cmdStr, ":")
		switch cmd[0] {
		case "auth":
			if len(cmd) != 4 {
				_, _ = fmt.Fprintf(os.Stderr, "Invalid auth command format\n")
				if err := WriteResult(false); err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
				}
				continue
			}

			username := cmd[1]
			domain := cmd[2]
			password := cmd[3]

			fmt.Fprintf(os.Stderr, "Authenticating user %s for domain %s\n", username, domain)

			oauthClient, err := oauthCfg.GetClient(domain)

			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "Domain %s not configured: %v\n", domain, err)
				if err = WriteResult(false); err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
				}
				continue
			}

			tokenResponse, err := oauthClient.ObtainAccessToken(username, password)
			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "ObtainAccessToken error: %v\n", err)
				if err := WriteResult(false); err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
				}
				continue
			}
			fmt.Fprintf(os.Stderr, "Using access token: %v\n", tokenResponse.AccessToken)

			err = oauthClient.CheckIdentity(tokenResponse.AccessToken)
			fmt.Fprintf(os.Stderr, "Check identity result: %v\n", err)
			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "CheckIdentity error: %v\n", err)
				if err := WriteResult(false); err != nil {
					_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
				}
			}
			if err := WriteResult(true); err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
			}

		default:
			_, _ = fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd[0])
			if err := WriteResult(false); err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "WriteResult error: %v\n", err)
			}

		}
		time.Sleep(50 * time.Millisecond)

	}
}
