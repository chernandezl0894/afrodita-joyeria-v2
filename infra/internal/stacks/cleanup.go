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

// CleanupStackProps configures the abandoned order cleanup Lambda.
type CleanupStackProps struct {
	awscdk.StackProps
	EnvName             string
	OrdersTable         awsdynamodb.ITable
	MainStoreBaseURL    string
	MainStoreTokenParam string
	AlertsTopic         awssns.ITopic
	PendingAfterHours   string
	ReservedAfterHours  string
}

// NewCleanupStack deploys the scheduled cleanup of abandoned orders.
func NewCleanupStack(scope constructs.Construct, id string, props *CleanupStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	fn := awslambda.NewFunction(stack, jsii.String("CleanupFunction"), &awslambda.FunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-cleanup"),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String("dist/cleanup"), nil),
		MemorySize:   jsii.Number(256),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(60)),
		LogRetention: awslogs.RetentionDays_TWO_WEEKS,
		Environment: &map[string]*string{
			"APP_ENV":                      jsii.String(props.EnvName),
			"ORDERS_TABLE":                 props.OrdersTable.TableName(),
			"MAINSTORE_BASE_URL":           jsii.String(props.MainStoreBaseURL),
			"MAINSTORE_TOKEN_PARAM":        jsii.String(props.MainStoreTokenParam),
			"CLEANUP_PENDING_AFTER_HOURS":  jsii.String(props.PendingAfterHours),
			"CLEANUP_RESERVED_AFTER_HOURS": jsii.String(props.ReservedAfterHours),
		},
	})

	props.OrdersTable.GrantReadWriteData(fn)

	parameterARN := awscdk.Stack_Of(fn).FormatArn(&awscdk.ArnComponents{
		Service:      jsii.String("ssm"),
		Resource:     jsii.String("parameter"),
		ResourceName: jsii.String(strings.TrimPrefix(props.MainStoreTokenParam, "/")),
	})
	fn.AddToRolePolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions:   &[]*string{jsii.String("ssm:GetParameter")},
		Resources: &[]*string{parameterARN},
	}))

	rule := awsevents.NewRule(stack, jsii.String("CleanupSchedule"), &awsevents.RuleProps{
		RuleName:    jsii.String("afrodita-" + props.EnvName + "-cleanup-schedule"),
		Description: jsii.String("Cleanup abandoned pending and reserved orders every hour"),
		Schedule:    awsevents.Schedule_Rate(awscdk.Duration_Hours(jsii.Number(1))),
	})
	rule.AddTarget(awseventstargets.NewLambdaFunction(fn, nil))

	if props.AlertsTopic != nil {
		awscloudwatch.NewAlarm(stack, jsii.String("CleanupErrorsAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-cleanup-errors"),
			AlarmDescription:   jsii.String("Abandoned order cleanup Lambda is failing"),
			Metric:             fn.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(15)), Statistic: jsii.String("Sum")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(1),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))
	}

	return stack
}
