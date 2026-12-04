package stacks

import (
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatchactions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/awseventstargets"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssns"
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
	AlertsTopic      awssns.ITopic
}

// NewSyncStack deploys the sync Lambda and its 15-minute EventBridge rule.
func NewSyncStack(scope constructs.Construct, id string, props *SyncStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	fn := awslambda.NewFunction(stack, jsii.String("SyncFunction"), &awslambda.FunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-sync"),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String("dist/sync"), nil),
		MemorySize:   jsii.Number(512),
		Timeout:      awscdk.Duration_Minutes(jsii.Number(5)),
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

	logGroup := awslogs.NewLogGroup(stack, jsii.String("SyncLogGroup"), &awslogs.LogGroupProps{
		LogGroupName:  jsii.String("/aws/lambda/afrodita-" + props.EnvName + "-sync"),
		Retention:     awslogs.RetentionDays_TWO_WEEKS,
		RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
	})

	syncSuccess := awscloudwatch.NewMetric(&awscloudwatch.MetricProps{
		Namespace:  jsii.String("Afrodita/Sync"),
		MetricName: jsii.String("SyncSuccess"),
		Statistic:  jsii.String("Sum"),
		Period:     awscdk.Duration_Minutes(jsii.Number(15)),
	})

	awslogs.NewMetricFilter(stack, jsii.String("SyncSuccessFilter"), &awslogs.MetricFilterProps{
		LogGroup:        logGroup,
		FilterPattern:   awslogs.FilterPattern_Literal(jsii.String(`{ $.msg = "sync.run.completed" }`)),
		MetricNamespace: jsii.String("Afrodita/Sync"),
		MetricName:      jsii.String("SyncSuccess"),
		MetricValue:     jsii.String("1"),
		DefaultValue:    jsii.Number(0),
	})

	if props.AlertsTopic != nil {
		awscloudwatch.NewAlarm(stack, jsii.String("SyncStaleAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-sync-stale"),
			AlarmDescription:   jsii.String("No successful catalog sync in the last 30 minutes"),
			Metric:             syncSuccess,
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(2),
			DatapointsToAlarm:  jsii.Number(2),
			ComparisonOperator: awscloudwatch.ComparisonOperator_LESS_THAN_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))

		awscloudwatch.NewAlarm(stack, jsii.String("SyncErrorsAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-sync-errors"),
			AlarmDescription:   jsii.String("Catalog sync Lambda is failing"),
			Metric:             fn.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(1),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))
	}

	return stack
}
