package main

import (
	"flag"
	"fmt"
	"log"
	"os/exec"
)

func main() {
	environment := flag.String("env", "local", "Environment to setup (local or aws)")
	flag.Parse()

	log.Printf("Setting up %s environment...\n", *environment)

	switch *environment {
	case "local":
		setupLocalStack()
	case "aws":
		setupAWS()
	default:
		log.Fatalf("Unknown environment: %s", *environment)
	}
}

func setupLocalStack() {
	log.Println("Creating DynamoDB table in LocalStack...")

	args := []string{
		"dynamodb", "create-table",
		"--table-name", "weather-data",
		"--attribute-definitions", "AttributeName=city,AttributeType=S",
		"--key-schema", "AttributeName=city,KeyType=HASH",
		"--billing-mode", "PAY_PER_REQUEST",
		"--endpoint-url", "http://localhost:4566",
		"--region", "us-east-1",
	}

	cmd := exec.Command("aws", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Error creating table: %v\n%s", err, output)
		return
	}

	log.Println("✓ DynamoDB table created successfully!")

	// Verify
	log.Println("\nVerifying table...")
	verifyArgs := []string{
		"dynamodb", "list-tables",
		"--endpoint-url", "http://localhost:4566",
		"--region", "us-east-1",
	}

	verifyCmd := exec.Command("aws", verifyArgs...)
	verifyOutput, _ := verifyCmd.CombinedOutput()
	fmt.Println(string(verifyOutput))
}

func setupAWS() {
	log.Println("Creating DynamoDB table in AWS...")

	args := []string{
		"dynamodb", "create-table",
		"--table-name", "weather-data",
		"--attribute-definitions", "AttributeName=city,AttributeType=S",
		"--key-schema", "AttributeName=city,KeyType=HASH",
		"--billing-mode", "PAY_PER_REQUEST",
		"--region", "us-east-1",
	}

	cmd := exec.Command("aws", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Note: %v\n%s", err, output)
	} else {
		log.Println("✓ DynamoDB table created successfully!")
	}

	// Verify
	log.Println("\nVerifying table...")
	verifyArgs := []string{
		"dynamodb", "list-tables",
		"--region", "us-east-1",
	}

	verifyCmd := exec.Command("aws", verifyArgs...)
	verifyOutput, _ := verifyCmd.CombinedOutput()
	fmt.Println(string(verifyOutput))

	log.Println("\n=== Important Notes ===")
	log.Println("For Redis, AWS Learner Lab has restrictions on ElastiCache.")
	log.Println("Recommendation: Use local Redis with AWS DynamoDB for comparison")
}