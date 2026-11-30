package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// CicdStackProps configures the GitHub Actions OIDC integration.
type CicdStackProps struct {
	awscdk.StackProps
	GitHubRepo string
}

// NewCicdStack creates the GitHub OIDC provider and the deploy role assumed by Actions.
func NewCicdStack(scope constructs.Construct, id string, props *CicdStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	provider := awsiam.NewOpenIdConnectProvider(stack, jsii.String("GitHubOidc"), &awsiam.OpenIdConnectProviderProps{
		Url:       jsii.String("https://token.actions.githubusercontent.com"),
		ClientIds: &[]*string{jsii.String("sts.amazonaws.com")},
	})

	subject := "repo:" + props.GitHubRepo + ":ref:refs/heads/main"
	role := awsiam.NewRole(stack, jsii.String("GitHubDeployRole"), &awsiam.RoleProps{
		RoleName: jsii.String("afrodita-github-deploy"),
		AssumedBy: awsiam.NewWebIdentityPrincipal(provider.OpenIdConnectProviderArn(), &map[string]interface{}{
			"StringEquals": map[string]interface{}{
				"token.actions.githubusercontent.com:aud": "sts.amazonaws.com",
				"token.actions.githubusercontent.com:sub": subject,
			},
		}),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("AdministratorAccess")),
		},
	})

	awscdk.NewCfnOutput(stack, jsii.String("DeployRoleArn"), &awscdk.CfnOutputProps{
		Value:       role.RoleArn(),
		Description: jsii.String("Role assumed by GitHub Actions via OIDC"),
	})

	return stack
}
