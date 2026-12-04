package stacks

import (
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2authorizers"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2integrations"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatchactions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssns"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssqs"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// ApiStackProps configures the public HTTP API and the admin authorizer.
type ApiStackProps struct {
	awscdk.StackProps
	EnvName                    string
	Region                     string
	CatalogTable               awsdynamodb.ITable
	OrdersTable                awsdynamodb.ITable
	SyncTable                  awsdynamodb.ITable
	UserPoolID                 *string
	UserPoolClientID           *string
	MainStoreBaseURL           string
	MainStoreTokenParam        string
	EcshopWebhookSecretParam   string
	EcshopComplaintsURL        string
	EcshopComplaintsTokenParam string
	CulqiBaseURL               string
	CulqiSecretKeyParam        string
	CulqiFake                  bool
	CheckoutDryRun             bool
	PaymentQueue               awssqs.IQueue
	AlertsTopic                awssns.ITopic
	AllowedOrigins             []string
}

// ApiStack exposes the API URL for other stacks.
type ApiStack struct {
	awscdk.Stack
	ApiURL *string
}

// NewApiStack deploys the Go API Lambda behind an HTTP API Gateway.
func NewApiStack(scope constructs.Construct, id string, props *ApiStackProps) *ApiStack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	allowedOrigins := props.AllowedOrigins
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"*"}
	}

	fn := awslambda.NewFunction(stack, jsii.String("ApiFunction"), &awslambda.FunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-api"),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String("dist/api"), nil),
		MemorySize:   jsii.Number(256),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(30)),
		LogRetention: awslogs.RetentionDays_TWO_WEEKS,
		Environment: &map[string]*string{
			"APP_ENV":                       jsii.String(props.EnvName),
			"CATALOG_TABLE":                 props.CatalogTable.TableName(),
			"ORDERS_TABLE":                  props.OrdersTable.TableName(),
			"SYNC_TABLE":                    props.SyncTable.TableName(),
			"MAINSTORE_BASE_URL":            jsii.String(props.MainStoreBaseURL),
			"MAINSTORE_TOKEN_PARAM":         jsii.String(props.MainStoreTokenParam),
			"ECSHOP_WEBHOOK_SECRET_PARAM":   jsii.String(props.EcshopWebhookSecretParam),
			"ECSHOP_COMPLAINTS_URL":         jsii.String(props.EcshopComplaintsURL),
			"ECSHOP_COMPLAINTS_TOKEN_PARAM": jsii.String(props.EcshopComplaintsTokenParam),
			"CULQI_BASE_URL":                jsii.String(props.CulqiBaseURL),
			"CULQI_SECRET_KEY_PARAM":        jsii.String(props.CulqiSecretKeyParam),
			"CULQI_FAKE":                    jsii.String(boolString(props.CulqiFake)),
			"CHECKOUT_DRY_RUN":              jsii.String(boolString(props.CheckoutDryRun)),
			"PAYMENT_QUEUE_URL":             props.PaymentQueue.QueueUrl(),
			"ALLOWED_ORIGINS":               jsii.String(strings.Join(allowedOrigins, ",")),
		},
	})

	props.CatalogTable.GrantReadData(fn)
	props.OrdersTable.GrantReadWriteData(fn)
	props.SyncTable.GrantReadData(fn)
	props.PaymentQueue.GrantSendMessages(fn)

	parameterARN := func(name string) *string {
		return awscdk.Stack_Of(fn).FormatArn(&awscdk.ArnComponents{
			Service:      jsii.String("ssm"),
			Resource:     jsii.String("parameter"),
			ResourceName: jsii.String(strings.TrimPrefix(name, "/")),
		})
	}

	fn.AddToRolePolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions: &[]*string{jsii.String("ssm:GetParameter")},
		Resources: &[]*string{
			parameterARN(props.MainStoreTokenParam),
			parameterARN(props.CulqiSecretKeyParam),
			parameterARN(props.EcshopWebhookSecretParam),
			parameterARN(props.EcshopComplaintsTokenParam),
		},
	}))

	corsOrigins := make([]*string, 0, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		corsOrigins = append(corsOrigins, jsii.String(origin))
	}

	api := awsapigatewayv2.NewHttpApi(stack, jsii.String("HttpApi"), &awsapigatewayv2.HttpApiProps{
		ApiName:            jsii.String("afrodita-" + props.EnvName + "-api"),
		CreateDefaultStage: jsii.Bool(false),
		CorsPreflight: &awsapigatewayv2.CorsPreflightOptions{
			AllowOrigins: &corsOrigins,
			AllowMethods: &[]awsapigatewayv2.CorsHttpMethod{
				awsapigatewayv2.CorsHttpMethod_GET,
				awsapigatewayv2.CorsHttpMethod_POST,
				awsapigatewayv2.CorsHttpMethod_OPTIONS,
			},
			AllowHeaders: &[]*string{
				jsii.String("Accept"),
				jsii.String("Content-Type"),
				jsii.String("Authorization"),
			},
			MaxAge: awscdk.Duration_Hours(jsii.Number(1)),
		},
	})

	integration := awsapigatewayv2integrations.NewHttpLambdaIntegration(jsii.String("ApiIntegration"), fn, nil)

	authorizer := awsapigatewayv2authorizers.NewHttpJwtAuthorizer(
		jsii.String("AdminAuthorizer"),
		jsii.String("https://cognito-idp."+props.Region+".amazonaws.com/"+*props.UserPoolID),
		&awsapigatewayv2authorizers.HttpJwtAuthorizerProps{
			AuthorizerName: jsii.String("afrodita-admin"),
			IdentitySource: &[]*string{jsii.String("$request.header.Authorization")},
			JwtAudience:    &[]*string{props.UserPoolClientID},
		},
	)

	addRoute := func(path *string, methods *[]awsapigatewayv2.HttpMethod, auth awsapigatewayv2.IHttpRouteAuthorizer) {
		options := &awsapigatewayv2.AddRoutesOptions{
			Path:        path,
			Methods:     methods,
			Integration: integration,
		}
		if auth != nil {
			options.Authorizer = auth
		}
		api.AddRoutes(options)
	}

	get := &[]awsapigatewayv2.HttpMethod{awsapigatewayv2.HttpMethod_GET}
	post := &[]awsapigatewayv2.HttpMethod{awsapigatewayv2.HttpMethod_POST}
	admin := &[]awsapigatewayv2.HttpMethod{awsapigatewayv2.HttpMethod_ANY}

	addRoute(jsii.String("/health"), get, nil)
	addRoute(jsii.String("/v1/products"), get, nil)
	addRoute(jsii.String("/v1/products/{slug}"), get, nil)
	addRoute(jsii.String("/v1/sitemap/products"), get, nil)
	addRoute(jsii.String("/v1/categories"), get, nil)
	addRoute(jsii.String("/v1/brands"), get, nil)
	addRoute(jsii.String("/v1/shipping/addresses"), get, nil)
	addRoute(jsii.String("/v1/reviews"), get, nil)
	addRoute(jsii.String("/v1/checkout/prepare"), post, nil)
	addRoute(jsii.String("/v1/checkout/confirm"), post, nil)
	addRoute(jsii.String("/v1/checkout/cancel"), post, nil)
	addRoute(jsii.String("/v1/orders/{token}"), get, nil)
	addRoute(jsii.String("/v1/webhooks/ecshop"), post, nil)
	addRoute(jsii.String("/v1/complaints"), post, nil)
	addRoute(jsii.String("/v1/admin/{proxy+}"), admin, authorizer)

	api.AddStage(jsii.String("DefaultStage"), &awsapigatewayv2.HttpStageOptions{
		AutoDeploy: jsii.Bool(true),
		Throttle: &awsapigatewayv2.ThrottleSettings{
			RateLimit:  jsii.Number(50),
			BurstLimit: jsii.Number(100),
		},
	})

	if props.AlertsTopic != nil {
		awscloudwatch.NewAlarm(stack, jsii.String("Api5xxAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-api-5xx"),
			AlarmDescription:   jsii.String("API Gateway is returning 5xx responses"),
			Metric:             api.MetricServerError(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(1),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))

		awscloudwatch.NewAlarm(stack, jsii.String("ApiFunctionErrorsAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-api-errors"),
			AlarmDescription:   jsii.String("API Lambda is failing"),
			Metric:             fn.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(1),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))
	}

	awscdk.NewCfnOutput(stack, jsii.String("ApiUrl"), &awscdk.CfnOutputProps{
		Value:       api.ApiEndpoint(),
		Description: jsii.String("Public base URL of the HTTP API"),
	})

	return &ApiStack{Stack: stack, ApiURL: api.ApiEndpoint()}
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
