package main

import (
	"context"
	"flag"

	"github.com/antonybholmes/go-sys/env"

	awsauth "github.com/antonybholmes/go-web/auth/aws"
	awsweb "github.com/antonybholmes/go-web/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// Generate and print random base64-encoded session keys for authentication and encryption
// and store them in the specified S3 bucket and prefix
func main() {
	env.Load()

	// parse input args for --list

	listPtr := flag.Bool("list", false, "list all keys in the SSM store")
	flag.Parse()

	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		env.Fatal().Err(err).Msgf("load AWS configuration: %v", err)
	}

	client := ssm.NewFromConfig(awsCfg)
	ssmStore := awsweb.NewSSMStore(client, "/edb-server")

	ssmKeyStore := awsauth.NewSSMJWTKeyStore(ssmStore)

	if !*listPtr {
		kid := ssmKeyStore.GenerateES384KeyPair(ctx)

		env.Debug().Msgf("Generated key with KID: %s", kid)
	}

	keys := ssmKeyStore.LoadKeys(ctx)

	for _, key := range keys {
		env.Debug().Msgf("Loaded key with KID: %s", key.KID)
	}
}
