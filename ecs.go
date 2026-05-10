package AWS

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
)

func myECS(cfg aws.Config) {
	client := ecs.NewFromConfig(cfg)

	// listing the cluster ARNs

	result, err := client.ListClusters(context.TODO(), &ecs.ListClustersInput{})
	if err != nil {
		log.Fatalf("failed to fetch ecs: %v", err)
	}

	if len(result.ClusterArns) == 0 {
		fmt.Println("No ECS found in this region.")
		return
	}
	for _, clusterArn := range result.ClusterArns {
		fmt.Println(clusterArn)
	}

	// describing clusters

	describeResult, err := client.DescribeClusters(context.TODO(), &ecs.DescribeClustersInput{Clusters: result.ClusterArns})

	if err != nil {
		log.Fatalf("failed to describe ecs cluster: %v", err)
	}

	if len(describeResult.Clusters) == 0 {
		fmt.Println("No ECS found in this region.")
		return
	}

	for _, cluster := range describeResult.Clusters {
		fmt.Println("Cluster Name:", *cluster.ClusterName)
		fmt.Println("Status:", cluster.Status)
		fmt.Println("Running Tasks:", cluster.RunningTasksCount)
		fmt.Println("==============================")
	}
}
