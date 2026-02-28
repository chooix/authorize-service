package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

type AuthResponse struct {
	IsAuthorized bool                   `json:"isAuthorized"`
	Context      map[string]interface{} `json:"context,omitempty"`
}

// handleRequest handles the incoming authorization request
// For now, it simply returns a 200 OK equivalent (Allow policy) without modifying the request
func handleRequest(ctx context.Context, request events.APIGatewayV2CustomAuthorizerV2Request) (events.APIGatewayV2CustomAuthorizerSimpleResponse, error) {
	// Log the incoming request for debugging purposes
	payload, _ := json.Marshal(request)
	fmt.Printf("Evento completo: %s\n", string(payload))

	// Since the requirement is to "always return 200", we generate an "Allow" policy
	// for the requested resource.
	return generatePolicy("user", "Allow", "NoARN"), nil
}

// generatePolicy generates an IAM policy for the API Gateway
func generatePolicy(principalID, effect, resource string) events.APIGatewayV2CustomAuthorizerSimpleResponse {
	authResponse := events.APIGatewayV2CustomAuthorizerSimpleResponse{
		IsAuthorized: true,
		Context: map[string]interface{}{
			"User":  principalID,
			"scope": "user",
		},
	}
	fmt.Printf("Request received with effect: [%s] | resource: [%s]", effect, resource)

	// Optional: Context can be used to pass data to the backend
	// authResponse.Context = map[string]interface{}{"stringKey": "stringVal"}

	return authResponse
}

func main() {
	lambda.Start(handleRequest)
}
