package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"aws-deploy-static-site/internal/cli"
	"aws-deploy-static-site/internal/deployment"
)

func main() {
	opts, err := cli.ParseFlags(os.Args[1:])
	if err != nil {
		log.Fatalf("Invalid arguments: %v", err)
	}

	config := opts.Config
	if opts.Interactive {
		fmt.Println("🚀 Welcome to the CloudFront Deployment Tool!")
		// Get configuration from CLI prompts
		config, err = cli.GetUserInput()
		if err != nil {
			log.Fatalf("Error getting user input: %v", err)
		}
	}

	// Display configuration summary
	cli.DisplayConfigSummary(config)

	if opts.DryRun {
		if err := cli.ValidateSite(config.WebsiteFolderPath); err != nil {
			log.Fatalf("Dry run failed: %v", err)
		}
		fmt.Println("✅ Dry run OK: inputs are valid, no AWS calls were made")
		return
	}

	// Create deployment service
	deploymentService, err := deployment.NewService(context.TODO(), config)
	if err != nil {
		log.Fatalf("Error creating deployment service: %v", err)
	}

	if opts.Redeploy {
		if err := cli.ValidateSite(config.WebsiteFolderPath); err != nil {
			log.Fatalf("Redeploy failed: %v", err)
		}
		if err := deploymentService.Redeploy(context.TODO(), opts.DistributionID); err != nil {
			log.Fatalf("Redeploy failed: %v", err)
		}
		return
	}

	// Run deployment
	err = deploymentService.Deploy(context.TODO())
	if err != nil {
		log.Fatalf("Deployment failed: %v", err)
	}

	// Display success message
	deploymentService.DisplaySummary()
	if opts.JSON {
		deploymentService.PrintJSONResult()
	}
}
