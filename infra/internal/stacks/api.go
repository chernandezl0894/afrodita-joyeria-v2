package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2integrations"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// ApiStackProps configures the public HTTP API.
type ApiStackProps struct {
	awscdk.StackProps
	EnvName      string
	CatalogTable awsdynamodb.ITable
}

// ApiStack exposes the API URL for other stacks.
type ApiStack struct {
	awscdk.Stack
	ApiURL *string
}

// NewApiStack deploys the Go API Lambda behind an HTTP API Gateway.
func NewApiStack(scope constructs.Construct, id string, props *ApiStackProps) *ApiStack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	fn := awslambda.NewFunction(stack, jsii.String("ApiFunction"), &awslambda.FunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-api"),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String("dist/api"), nil),
		MemorySize:   jsii.Number(256),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(30)),
		Environment: &map[string]*string{
			"APP_ENV":       jsii.String(props.EnvName),
			"CATALOG_TABLE": props.CatalogTable.TableName(),
		},
	})

	props.CatalogTable.GrantReadData(fn)

	api := awsapigatewayv2.NewHttpApi(stack, jsii.String("HttpApi"), &awsapigatewayv2.HttpApiProps{
		ApiName: jsii.String("afrodita-" + props.EnvName + "-api"),
	})

	integration := awsapigatewayv2integrations.NewHttpLambdaIntegration(jsii.String("ApiIntegration"), fn, nil)
	api.AddRoutes(&awsapigatewayv2.AddRoutesOptions{
		Path:        jsii.String("/{proxy+}"),
		Methods:     &[]awsapigatewayv2.HttpMethod{awsapigatewayv2.HttpMethod_ANY},
		Integration: integration,
	})

	awscdk.NewCfnOutput(stack, jsii.String("ApiUrl"), &awscdk.CfnOutputProps{
		Value:       api.ApiEndpoint(),
		Description: jsii.String("Public base URL of the HTTP API"),
	})

	return &ApiStack{Stack: stack, ApiURL: api.ApiEndpoint()}
}
