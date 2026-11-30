package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// DataStackProps configures the DynamoDB tables.
type DataStackProps struct {
	awscdk.StackProps
	EnvName string
}

// NewDataStack creates the catalog, orders and sync tables (on-demand).
func NewDataStack(scope constructs.Construct, id string, props *DataStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	for _, name := range []string{"catalog", "orders", "sync"} {
		awsdynamodb.NewTable(stack, jsii.String("Table-"+name), &awsdynamodb.TableProps{
			TableName: jsii.String("afrodita-" + props.EnvName + "-" + name),
			PartitionKey: &awsdynamodb.Attribute{
				Name: jsii.String("pk"),
				Type: awsdynamodb.AttributeType_STRING,
			},
			SortKey: &awsdynamodb.Attribute{
				Name: jsii.String("sk"),
				Type: awsdynamodb.AttributeType_STRING,
			},
			BillingMode:   awsdynamodb.BillingMode_PAY_PER_REQUEST,
			RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
		})
	}

	return stack
}
