package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbudgets"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssns"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// BudgetStackProps configures the monthly AWS budget.
type BudgetStackProps struct {
	awscdk.StackProps
	EnvName string
	Email   string
}

// NewBudgetStack creates a $5/month cost budget with SNS email alerts.
func NewBudgetStack(scope constructs.Construct, id string, props *BudgetStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	topic := awssns.NewTopic(stack, jsii.String("BudgetAlerts"), &awssns.TopicProps{
		DisplayName: jsii.String("Afrodita " + props.EnvName + " budget alerts"),
	})

	if props.Email != "" {
		awssns.NewSubscription(stack, jsii.String("BudgetAlertEmail"), &awssns.SubscriptionProps{
			Topic:    topic,
			Protocol: awssns.SubscriptionProtocol_EMAIL,
			Endpoint: jsii.String(props.Email),
		})
	}

	notifications := make([]*awsbudgets.CfnBudget_NotificationWithSubscribersProperty, 0, 3)
	for _, threshold := range []float64{50, 80, 100} {
		notifications = append(notifications, &awsbudgets.CfnBudget_NotificationWithSubscribersProperty{
			Notification: &awsbudgets.CfnBudget_NotificationProperty{
				ComparisonOperator: jsii.String("GREATER_THAN"),
				NotificationType:   jsii.String("ACTUAL"),
				Threshold:          jsii.Number(threshold),
				ThresholdType:      jsii.String("PERCENTAGE"),
			},
			Subscribers: &[]*awsbudgets.CfnBudget_SubscriberProperty{
				{
					Address:          topic.TopicArn(),
					SubscriptionType: jsii.String("SNS"),
				},
			},
		})
	}

	awsbudgets.NewCfnBudget(stack, jsii.String("MonthlyBudget"), &awsbudgets.CfnBudgetProps{
		Budget: &awsbudgets.CfnBudget_BudgetDataProperty{
			BudgetName: jsii.String("afrodita-" + props.EnvName + "-monthly-alerts"),
			BudgetType: jsii.String("COST"),
			TimeUnit:   jsii.String("MONTHLY"),
			BudgetLimit: &awsbudgets.CfnBudget_SpendProperty{
				Amount: jsii.Number(5),
				Unit:   jsii.String("USD"),
			},
		},
		NotificationsWithSubscribers: &notifications,
	})

	return stack
}
