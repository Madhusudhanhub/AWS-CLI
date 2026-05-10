package AWS

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func fetchS3(cfg aws.Config) {
	client := s3.NewFromConfig(cfg)

	// listing buckets

	result, err := client.ListBuckets(context.TODO(), &s3.ListBucketsInput{})
	if err != nil {
		log.Fatalf("failed to fetch buckets: %v", err)
	}

	fmt.Println("S3 Buckets: ")
	fmt.Println("-----------------")

	for _, bucket := range result.Buckets {
		fmt.Println(*bucket.Name)
	}
}
