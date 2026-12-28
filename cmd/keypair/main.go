package main

import (
	"github.com/antonybholmes/go-web/auth"
)

// Generate and print random base64-encoded session keys for authentication and encryption
func main() {
	auth.GenerateES384KeyPair("keys/")
}
