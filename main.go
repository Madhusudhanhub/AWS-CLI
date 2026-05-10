package AWS

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
)

func main() {
	// Load AWS configuration (from environment, shared config, etc.)
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	if len(os.Args) < 2 {
		fmt.Println("usage: go run . [ec2|s3|eks|ecs|ecr]")
		return
	}

	// converting input into lower case

	service := strings.ToLower(os.Args[1])

	switch service {
	case "ec2":
		EC2(cfg)
	case "S3":
		fetchS3(cfg)
	case "eks":
		fetchEKS(cfg)
	case "ecr":
		fetchECR(cfg)
	case "ecs":
		myECS(cfg)
	default:
		fmt.Println("Invalid service")
		fmt.Println("Available services:")
		fmt.Println("ec2")
		fmt.Println("s3")
		fmt.Println("eks")
		fmt.Println("ecs")
		fmt.Println("ecr")
	}

}
