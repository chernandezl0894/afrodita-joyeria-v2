package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbudgets"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// BudgetStackProps configures the monthly AWS budget.
type BudgetStackProps struct {
	awscdk.StackProps
	EnvName string
}

// NewBudgetStack creates a $5/month cost budget (alerts are added once an email is configured).
func NewBudgetStack(scope constructs.Construct, id string, props *BudgetStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	awsbudgets.NewCfnBudget(stack, jsii.String("MonthlyBudget"), &awsbudgets.CfnBudgetProps{
		Budget: &awsbudgets.CfnBudget_BudgetDataProperty{
			BudgetName: jsii.String("afrodita-" + props.EnvName + "-monthly"),
			BudgetType: jsii.String("COST"),
			TimeUnit:   jsii.String("MONTHLY"),
			BudgetLimit: &awsbudgets.CfnBudget_SpendProperty{
				Amount: jsii.Number(5),
				Unit:   jsii.String("USD"),
			},
		},
	})

	return stack
}
