package instanceid

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
)

// New returns "<hostname>-<random>" for lock ownership and log correlation.
func New() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown"
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s-%d", host, os.Getpid())
	}
	return fmt.Sprintf("%s-%s", host, hex.EncodeToString(b[:]))
}
