package stacks

import (
	"strconv"
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatchactions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambdaeventsources"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssns"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssqs"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// CheckoutStackProps configures the asynchronous checkout confirmation queue.
type CheckoutStackProps struct {
	awscdk.StackProps
	EnvName             string
	OrdersTable         awsdynamodb.ITable
	MainStoreBaseURL    string
	MainStoreTokenParam string
	AlertEmail          string
	MaxReceiveCount     int
}

// CheckoutStack exposes the payment confirmation queue.
type CheckoutStack struct {
	awscdk.Stack
	PaymentQueue awssqs.IQueue
	AlertsTopic  awssns.ITopic
}

// NewCheckoutStack deploys the payment confirmation queue, DLQ and worker.
func NewCheckoutStack(scope constructs.Construct, id string, props *CheckoutStackProps) *CheckoutStack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	maxReceiveCount := props.MaxReceiveCount
	if maxReceiveCount < 1 {
		maxReceiveCount = 5
	}

	dlq := awssqs.NewQueue(stack, jsii.String("PaymentDLQ"), &awssqs.QueueProps{
		QueueName:         jsii.String("afrodita-" + props.EnvName + "-checkout-payment-dlq"),
		RetentionPeriod:   awscdk.Duration_Days(jsii.Number(14)),
		VisibilityTimeout: awscdk.Duration_Seconds(jsii.Number(60)),
	})

	queue := awssqs.NewQueue(stack, jsii.String("PaymentQueue"), &awssqs.QueueProps{
		QueueName:         jsii.String("afrodita-" + props.EnvName + "-checkout-payment"),
		VisibilityTimeout: awscdk.Duration_Seconds(jsii.Number(60)),
		RetentionPeriod:   awscdk.Duration_Days(jsii.Number(4)),
		DeadLetterQueue: &awssqs.DeadLetterQueue{
			Queue:           dlq,
			MaxReceiveCount: jsii.Number(float64(maxReceiveCount)),
		},
	})

	worker := awslambda.NewFunction(stack, jsii.String("PaymentWorker"), &awslambda.FunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-checkout-worker"),
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		Handler:      jsii.String("bootstrap"),
		Code:         awslambda.Code_FromAsset(jsii.String("dist/worker"), nil),
		MemorySize:   jsii.Number(256),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(30)),
		LogRetention: awslogs.RetentionDays_TWO_WEEKS,
		Environment: &map[string]*string{
			"APP_ENV":               jsii.String(props.EnvName),
			"ORDERS_TABLE":          props.OrdersTable.TableName(),
			"MAINSTORE_BASE_URL":    jsii.String(props.MainStoreBaseURL),
			"MAINSTORE_TOKEN_PARAM": jsii.String(props.MainStoreTokenParam),
			"PAYMENT_MAX_ATTEMPTS":  jsii.String(strconv.Itoa(maxReceiveCount)),
		},
	})

	props.OrdersTable.GrantReadWriteData(worker)

	parameterARN := func(name string) *string {
		return awscdk.Stack_Of(worker).FormatArn(&awscdk.ArnComponents{
			Service:      jsii.String("ssm"),
			Resource:     jsii.String("parameter"),
			ResourceName: jsii.String(strings.TrimPrefix(name, "/")),
		})
	}

	worker.AddToRolePolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions:   &[]*string{jsii.String("ssm:GetParameter")},
		Resources: &[]*string{parameterARN(props.MainStoreTokenParam)},
	}))

	queue.GrantConsumeMessages(worker)
	worker.AddEventSource(awslambdaeventsources.NewSqsEventSource(queue, &awslambdaeventsources.SqsEventSourceProps{
		BatchSize:      jsii.Number(1),
		MaxConcurrency: jsii.Number(2),
	}))

	alerts := awssns.NewTopic(stack, jsii.String("CheckoutAlerts"), &awssns.TopicProps{
		DisplayName: jsii.String("Afrodita " + props.EnvName + " checkout alerts"),
	})
	if props.AlertEmail != "" {
		awssns.NewSubscription(stack, jsii.String("CheckoutAlertEmail"), &awssns.SubscriptionProps{
			Topic:    alerts,
			Protocol: awssns.SubscriptionProtocol_EMAIL,
			Endpoint: jsii.String(props.AlertEmail),
		})
	}

	awscloudwatch.NewAlarm(stack, jsii.String("PaymentDLQAlarm"), &awscloudwatch.AlarmProps{
		AlarmName:          jsii.String("afrodita-" + props.EnvName + "-checkout-dlq"),
		AlarmDescription:   jsii.String("Payment confirmation messages reached the DLQ"),
		Metric:             dlq.MetricApproximateNumberOfMessagesVisible(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Maximum")}),
		Threshold:          jsii.Number(1),
		EvaluationPeriods:  jsii.Number(1),
		ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
		TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
	}).AddAlarmAction(awscloudwatchactions.NewSnsAction(alerts))

	awscloudwatch.NewAlarm(stack, jsii.String("PaymentQueueAgeAlarm"), &awscloudwatch.AlarmProps{
		AlarmName:          jsii.String("afrodita-" + props.EnvName + "-checkout-queue-age"),
		AlarmDescription:   jsii.String("Payment confirmation messages are older than 5 minutes"),
		Metric:             queue.MetricApproximateAgeOfOldestMessage(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Maximum")}),
		Threshold:          jsii.Number(300),
		EvaluationPeriods:  jsii.Number(1),
		ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
		TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
	}).AddAlarmAction(awscloudwatchactions.NewSnsAction(alerts))

	awscloudwatch.NewAlarm(stack, jsii.String("PaymentWorkerErrorsAlarm"), &awscloudwatch.AlarmProps{
		AlarmName:          jsii.String("afrodita-" + props.EnvName + "-checkout-worker-errors"),
		AlarmDescription:   jsii.String("Payment confirmation worker is failing"),
		Metric:             worker.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
		Threshold:          jsii.Number(1),
		EvaluationPeriods:  jsii.Number(1),
		ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
		TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
	}).AddAlarmAction(awscloudwatchactions.NewSnsAction(alerts))

	dashboard := awscloudwatch.NewDashboard(stack, jsii.String("CheckoutDashboard"), &awscloudwatch.DashboardProps{
		DashboardName: jsii.String("afrodita-" + props.EnvName + "-checkout"),
	})
	dashboard.AddWidgets(
		awscloudwatch.NewGraphWidget(&awscloudwatch.GraphWidgetProps{
			Title: jsii.String("Payment queue / DLQ depth"),
			Left: &[]awscloudwatch.IMetric{
				queue.MetricApproximateNumberOfMessagesVisible(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Maximum")}),
				dlq.MetricApproximateNumberOfMessagesVisible(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Maximum")}),
			},
			Width: jsii.Number(12),
		}),
		awscloudwatch.NewGraphWidget(&awscloudwatch.GraphWidgetProps{
			Title: jsii.String("Oldest payment message (seconds)"),
			Left: &[]awscloudwatch.IMetric{
				queue.MetricApproximateAgeOfOldestMessage(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Maximum")}),
			},
			Width: jsii.Number(12),
		}),
		awscloudwatch.NewGraphWidget(&awscloudwatch.GraphWidgetProps{
			Title: jsii.String("Worker errors / invocations"),
			Left: &[]awscloudwatch.IMetric{
				worker.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
				worker.MetricInvocations(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
			},
			Width: jsii.Number(12),
		}),
	)

	awscdk.NewCfnOutput(stack, jsii.String("PaymentQueueUrl"), &awscdk.CfnOutputProps{
		Value:       queue.QueueUrl(),
		Description: jsii.String("Checkout payment confirmation queue URL"),
	})
	awscdk.NewCfnOutput(stack, jsii.String("PaymentDLQUrl"), &awscdk.CfnOutputProps{
		Value:       dlq.QueueUrl(),
		Description: jsii.String("Checkout payment confirmation DLQ URL"),
	})

	return &CheckoutStack{Stack: stack, PaymentQueue: queue, AlertsTopic: alerts}
}
