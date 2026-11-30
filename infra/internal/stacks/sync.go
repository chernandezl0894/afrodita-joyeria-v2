package stacks

import (
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/awseventstargets"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// SyncStackProps configures the scheduled catalog sync Lambda.
type SyncStackProps struct {
	awscdk.StackProps
	EnvName          string
	CatalogTable     awsdynamodb.ITable
	SyncTable        awsdynamodb.ITable
	MainStoreBaseURL string
	TokenParam       string
	BrandIDParam     string
}

// NewSyncStack deploys the sync Lambda and its 15-minute EventBridge rule.
func NewSyncStack(scope constructs.Construct, id string, props *SyncStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	fn := awslambda.NewFunction(stack, jsii.String("SyncFunction"), &awslambda.FunctionProps{
		FunctionName:                 jsii.String("afrodita-" + props.EnvName + "-sync"),
		Runtime:                      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture:                 awslambda.Architecture_ARM_64(),
		Handler:                      jsii.String("bootstrap"),
		Code:                         awslambda.Code_FromAsset(jsii.String("dist/sync"), nil),
		MemorySize:                   jsii.Number(512),
		Timeout:                      awscdk.Duration_Minutes(jsii.Number(5)),
		ReservedConcurrentExecutions: jsii.Number(1),
		Environment: &map[string]*string{
			"APP_ENV":                  jsii.String(props.EnvName),
			"CATALOG_TABLE":            props.CatalogTable.TableName(),
			"SYNC_TABLE":               props.SyncTable.TableName(),
			"MAINSTORE_BASE_URL":       jsii.String(props.MainStoreBaseURL),
			"MAINSTORE_TOKEN_PARAM":    jsii.String(props.TokenParam),
			"MAINSTORE_BRAND_ID_PARAM": jsii.String(props.BrandIDParam),
		},
	})

	props.CatalogTable.GrantReadWriteData(fn)
	props.SyncTable.GrantReadWriteData(fn)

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
			parameterARN(props.TokenParam),
			parameterARN(props.BrandIDParam),
		},
	}))

	rule := awsevents.NewRule(stack, jsii.String("SyncSchedule"), &awsevents.RuleProps{
		RuleName:    jsii.String("afrodita-" + props.EnvName + "-sync-schedule"),
		Description: jsii.String("Incremental catalog sync every 15 minutes"),
		Schedule:    awsevents.Schedule_Rate(awscdk.Duration_Minutes(jsii.Number(15))),
	})
	rule.AddTarget(awseventstargets.NewLambdaFunction(fn, nil))

	return stack
}
