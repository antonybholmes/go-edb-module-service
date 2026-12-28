package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"path"

	"github.com/antonybholmes/go-sys/env"

	"github.com/antonybholmes/go-web/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/gorilla/securecookie"
)

// Generate and print random base64-encoded session keys for authentication and encryption
// and store them in the specified S3 bucket and prefix
func main() {
	env.Load()

	// parse input args for --list

	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		env.Fatal().Err(err).Msgf("load AWS configuration: %v", err)
	}

	client := ssm.NewFromConfig(awsCfg)
	ssmStore := aws.NewSSMStore(client, "/edb-server")

	authKey := base64.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(64))
	encKey := base64.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(32))
	ssmStore.AddSecureParam(ctx, path.Join("session", "auth"), authKey)
	ssmStore.AddSecureParam(ctx, path.Join("session", "encryption"), encKey)

	fmt.Printf("SESSION_AUTH_KEY=%s\n", authKey)
	fmt.Printf("SESSION_ENCRYPTION_KEY=%s\n", encKey)
}
