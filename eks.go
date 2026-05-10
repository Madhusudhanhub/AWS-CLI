package AWS

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eks"
)

func fetchEKS(cfg aws.Config) {

	client := eks.NewFromConfig(cfg)

	// listing buckets

	result, err := client.ListClusters(context.TODO(), &eks.ListClustersInput{})
	if err != nil {
		log.Fatalf("failed to fetch buckets: %v", err)
	}

	if len(result.Clusters) == 0 {
		fmt.Println("No EKS clusters found")
		return
	}

	fmt.Println("EKS cluster: ")
	fmt.Println("==============")

	for _, cluster := range result.Clusters {
		fmt.Println(cluster)
	}
}
