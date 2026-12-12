package oss

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var Client *s3.Client

type Config struct {
	AccessKeyID     string
	SecretAccessKey string
	EndpointURL     string
}

func InitS3(cfg Config) {
	if cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		panic("[init S3] AccessKeyID or SecretAccessKey is empty")
	}

	Client = s3.New(s3.Options{

		Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),

		Region: "default",

		BaseEndpoint: aws.String(cfg.EndpointURL),

		UsePathStyle: false,
	})
}

func DeleteObject(ctx context.Context, bucket, key string) error {
	_, err := Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

func CopyObject(ctx context.Context, bucket, srcKey, dstKey string) error {
	_, err := Client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(bucket),
		CopySource: aws.String(bucket + "/" + srcKey),
		Key:        aws.String(dstKey),
		ACL:        s3types.ObjectCannedACLPublicRead,
	})
	return err
}
