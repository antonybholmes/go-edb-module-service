package main

import (
	"encoding/base64"
	"fmt"

	"github.com/gorilla/securecookie"
)

// Generate and print random base64-encoded session keys for authentication and encryption
func main() {
	authKey := securecookie.GenerateRandomKey(64)
	encKey := securecookie.GenerateRandomKey(32)

	fmt.Printf("SESSION_AUTH_KEY=%s\n", base64.StdEncoding.EncodeToString(authKey))
	fmt.Printf("SESSION_ENCRYPTION_KEY=%s\n", base64.StdEncoding.EncodeToString(encKey))
}
