package AWS

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

func EC2(cfg aws.Config) {
	client := ec2.NewFromConfig(cfg)

	// Call DescribeSecurityGroups
	result, err := client.DescribeInstances(context.TODO(), &ec2.DescribeInstancesInput{})
	if err != nil {
		log.Fatalf("failed to describe security groups, %v", err)
	}

	if len(result.Reservations) == 0 {
		fmt.Println("No EC2 instances found in this region.")
		return
	}

	// Print details

	for _, instance := range result.Reservations {
		for _, reservations := range instance.Instances {
			fmt.Println("instances id", reservations.InstanceId)
			fmt.Println("instances type", reservations.InstanceType)
		}
	}

}
