package main

import (
	"context"

	"github.com/antonybholmes/go-sys/env"

	awsauth "github.com/antonybholmes/go-web/auth/aws"
	awsweb "github.com/antonybholmes/go-web/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Generate and print random base64-encoded session keys for authentication and encryption
// and store them in the specified S3 bucket and prefix
func main() {
	env.Load()

	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		env.Fatal().Err(err).Msgf("load AWS configuration: %v", err)
	}

	bucket := env.EnvMust("AWS_S3_SECRET_STORE_BUCKET")
	prefix := env.EnvMust("AWS_S3_SECRET_STORE_PREFIX")

	s3Client := s3.NewFromConfig(awsCfg)
	s3Store := awsweb.NewS3Store(s3Client, &awsweb.S3Bucket{
		Name:   bucket,
		Region: "us-east-1",
	})

	s3KeyStore := awsauth.NewS3KeyStore(s3Store, prefix)

	s3KeyStore.GenerateES384KeyPair(ctx)

}
