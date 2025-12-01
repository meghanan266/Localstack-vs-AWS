package database

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

type WeatherData struct {
	City        string    `dynamodbav:"city"`
	Temperature float64   `dynamodbav:"temperature"`
	Condition   string    `dynamodbav:"condition"`
	Humidity    int       `dynamodbav:"humidity"`
	Timestamp   time.Time `dynamodbav:"timestamp"`
}

type DynamoDBClient struct {
	client    *dynamodb.Client
	tableName string
}

func NewDynamoDBClient(endpoint, region, tableName string) (*DynamoDBClient, error) {
	var cfg aws.Config
	var err error

	if endpoint != "" {
		// LocalStack configuration
		cfg, err = config.LoadDefaultConfig(context.TODO(),
			config.WithRegion(region),
			config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{URL: endpoint}, nil
				})),
			config.WithCredentialsProvider(credentials.StaticCredentialsProvider{
				Value: aws.Credentials{
					AccessKeyID:     "test",
					SecretAccessKey: "test",
					SessionToken:    "",
				},
			}),
		)
	} else {
		// Real AWS configuration
		cfg, err = config.LoadDefaultConfig(context.TODO(),
			config.WithRegion(region),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	client := dynamodb.NewFromConfig(cfg)

	return &DynamoDBClient{
		client:    client,
		tableName: tableName,
	}, nil
}

func (db *DynamoDBClient) GetWeather(ctx context.Context, city string) (*WeatherData, error) {
	result, err := db.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(db.tableName),
		Key: map[string]types.AttributeValue{
			"city": &types.AttributeValueMemberS{Value: city},
		},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get item: %v", err)
	}

	if result.Item == nil {
		return nil, nil // Not found
	}

	var weather WeatherData
	err = attributevalue.UnmarshalMap(result.Item, &weather)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal: %v", err)
	}

	return &weather, nil
}

func (db *DynamoDBClient) PutWeather(ctx context.Context, weather *WeatherData) error {
	weather.Timestamp = time.Now()
	
	item, err := attributevalue.MarshalMap(weather)
	if err != nil {
		return fmt.Errorf("failed to marshal: %v", err)
	}

	_, err = db.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(db.tableName),
		Item:      item,
	})

	if err != nil {
		return fmt.Errorf("failed to put item: %v", err)
	}

	return nil
}