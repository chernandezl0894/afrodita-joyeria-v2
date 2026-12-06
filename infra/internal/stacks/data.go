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

// DataStack exposes the tables so other stacks can wire permissions.
type DataStack struct {
	awscdk.Stack
	CatalogTable awsdynamodb.Table
	OrdersTable  awsdynamodb.Table
	SyncTable    awsdynamodb.Table
}

// NewDataStack creates the catalog, orders and sync tables (on-demand).
func NewDataStack(scope constructs.Construct, id string, props *DataStackProps) *DataStack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	create := func(name string) awsdynamodb.Table {
		return awsdynamodb.NewTable(stack, jsii.String("Table-"+name), &awsdynamodb.TableProps{
			TableName: jsii.String("afrodita-" + props.EnvName + "-" + name),
			PartitionKey: &awsdynamodb.Attribute{
				Name: jsii.String("pk"),
				Type: awsdynamodb.AttributeType_STRING,
			},
			SortKey: &awsdynamodb.Attribute{
				Name: jsii.String("sk"),
				Type: awsdynamodb.AttributeType_STRING,
			},
			BillingMode:         awsdynamodb.BillingMode_PAY_PER_REQUEST,
			PointInTimeRecovery: jsii.Bool(true),
			TimeToLiveAttribute: jsii.String("ttl"),
			RemovalPolicy:       awscdk.RemovalPolicy_DESTROY,
		})
	}

	return &DataStack{
		Stack:        stack,
		CatalogTable: create("catalog"),
		OrdersTable:  create("orders"),
		SyncTable:    create("sync"),
	}
}
