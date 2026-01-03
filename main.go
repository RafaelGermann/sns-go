package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/joho/godotenv"
)

const TopicoArn = "AWS_TOPICO_ARN"
const BaseEndpoint = "AWS_BASE_ENDPOINT"
const Region = "AWS_REGION"

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Print(err)
		os.Exit(1)
		return
	}

	awsRegion := os.Getenv(Region)
	awsEndpoint := os.Getenv(BaseEndpoint)
	awsTopicoArn := os.Getenv(TopicoArn)

	svc := sns.New(sns.Options{
		Region:       awsRegion,
		BaseEndpoint: aws.String(awsEndpoint),
	})

	publishParams := &sns.PublishInput{
		TopicArn: aws.String(awsTopicoArn),
		Message:  aws.String("Mensagem de teste"),
	}

	_, err = svc.Publish(context.Background(), publishParams)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Mensagem enviada com sucesso")
}
