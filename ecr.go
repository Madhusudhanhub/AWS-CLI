package AWS

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
)

func fetchECR(cfg aws.Config) {
	client := ecr.NewFromConfig(cfg)

	result, err := client.DescribeRepositories(context.TODO(), &ecr.DescribeRepositoriesInput{})

	if err != nil {
		log.Fatalf("failed to fetch buckets: %v", err)
	}

	if len(result.Repositories) == 0 {
		fmt.Println("No ECR registry found")
		return
	}

	fmt.Println("printing the ECR details: ")

	for _, ecr := range result.Repositories {
		fmt.Println("repository Name: ", *ecr.RepositoryName)
		fmt.Println("repository URI :", *ecr.RepositoryUri)
		fmt.Println("=============================")

	}
}
