package stacks

import (
	"strings"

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

	// GitHub may include immutable owner/repo IDs in the token subject
	// (e.g. repo:owner@123/repo@456:environment:dev), so allow both forms.
	subjects := []string{
		"repo:" + props.GitHubRepo + ":ref:refs/heads/main",
		"repo:" + props.GitHubRepo + ":environment:dev",
	}
	if parts := strings.SplitN(props.GitHubRepo, "/", 2); len(parts) == 2 {
		subjects = append(subjects,
			"repo:"+parts[0]+"@*/"+parts[1]+"@*:ref:refs/heads/main",
			"repo:"+parts[0]+"@*/"+parts[1]+"@*:environment:dev",
		)
	}

	role := awsiam.NewRole(stack, jsii.String("GitHubDeployRole"), &awsiam.RoleProps{
		RoleName: jsii.String("afrodita-github-deploy"),
		AssumedBy: awsiam.NewWebIdentityPrincipal(provider.OpenIdConnectProviderArn(), &map[string]interface{}{
			"StringEquals": map[string]interface{}{
				"token.actions.githubusercontent.com:aud": "sts.amazonaws.com",
			},
			"StringLike": map[string]interface{}{
				"token.actions.githubusercontent.com:sub": subjects,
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
