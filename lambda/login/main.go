package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/djablonski/wortblume/pkg/benutzer"
)

func Register(userRegistration benutzer.BenutzerRegistrierung) (events.APIGatewayProxyResponse, error) {
	err := benutzer.Registriere(userRegistration)

	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 400}, err
	}

	return events.APIGatewayProxyResponse{StatusCode: 201}, nil
}

func main() {
	lambda.Start(Register)
}
