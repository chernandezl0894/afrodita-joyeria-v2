package stacks

import (
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

const cdkBootstrapQualifier = "hnb659fds"

// CicdStackProps configures the GitHub Actions OIDC integration.
type CicdStackProps struct {
	awscdk.StackProps
	GitHubRepo string
}

// NewCicdStack creates the GitHub OIDC provider, the scoped deploy role and a break-glass admin role.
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

	principal := awsiam.NewWebIdentityPrincipal(provider.OpenIdConnectProviderArn(), &map[string]interface{}{
		"StringEquals": map[string]interface{}{
			"token.actions.githubusercontent.com:aud": "sts.amazonaws.com",
		},
		"StringLike": map[string]interface{}{
			"token.actions.githubusercontent.com:sub": subjects,
		},
	})

	// Break-glass role. Kept for emergencies and for the initial bootstrap.
	role := awsiam.NewRole(stack, jsii.String("GitHubDeployRole"), &awsiam.RoleProps{
		RoleName:  jsii.String("afrodita-github-deploy"),
		AssumedBy: principal,
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("AdministratorAccess")),
		},
	})

	scopedRole := awsiam.NewRole(stack, jsii.String("GitHubScopedDeployRole"), &awsiam.RoleProps{
		RoleName:  jsii.String("afrodita-github-deploy-scoped"),
		AssumedBy: principal,
	})

	account := *awscdk.Aws_ACCOUNT_ID()
	region := *awscdk.Aws_REGION()
	cfnRole := "arn:aws:iam::" + account + ":role/cdk-" + cdkBootstrapQualifier + "-cfn-exec-role-" + account + "-" + region
	bootstrapRoles := []string{
		"arn:aws:iam::" + account + ":role/cdk-" + cdkBootstrapQualifier + "-file-publishing-role-" + account + "-" + region,
		"arn:aws:iam::" + account + ":role/cdk-" + cdkBootstrapQualifier + "-image-publishing-role-" + account + "-" + region,
		"arn:aws:iam::" + account + ":role/cdk-" + cdkBootstrapQualifier + "-lookup-role-" + account + "-" + region,
		"arn:aws:iam::" + account + ":role/cdk-" + cdkBootstrapQualifier + "-deploy-role-" + account + "-" + region,
		cfnRole,
	}

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:     jsii.String("CloudFormationRead"),
		Effect:  awsiam.Effect_ALLOW,
		Actions: jsii.Strings("cloudformation:DescribeStacks", "cloudformation:DescribeStackEvents", "cloudformation:DescribeStackResources", "cloudformation:DescribeStackResource", "cloudformation:ListStackResources", "cloudformation:GetTemplate", "cloudformation:GetTemplateSummary", "cloudformation:ListStacks", "cloudformation:ValidateTemplate", "cloudformation:ListChangeSets", "cloudformation:DescribeChangeSet", "cloudformation:ListTagsForResource"),
		Resources: jsii.Strings(
			"arn:aws:cloudformation:" + region + ":" + account + ":stack/*/*",
		),
	}))

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:     jsii.String("CloudFormationDeploy"),
		Effect:  awsiam.Effect_ALLOW,
		Actions: jsii.Strings("cloudformation:CreateStack", "cloudformation:UpdateStack", "cloudformation:DeleteStack", "cloudformation:CreateChangeSet", "cloudformation:DeleteChangeSet", "cloudformation:ExecuteChangeSet", "cloudformation:TagResource", "cloudformation:UntagResource", "cloudformation:CancelUpdateStack", "cloudformation:ContinueUpdateRollback"),
		Resources: jsii.Strings(
			"arn:aws:cloudformation:" + region + ":" + account + ":stack/Afrodita*/*",
		),
	}))

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:       jsii.String("AssumeBootstrapRoles"),
		Effect:    awsiam.Effect_ALLOW,
		Actions:   jsii.Strings("sts:AssumeRole"),
		Resources: jsii.Strings(bootstrapRoles...),
	}))

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:       jsii.String("PassCloudFormationExecutionRole"),
		Effect:    awsiam.Effect_ALLOW,
		Actions:   jsii.Strings("iam:PassRole", "iam:GetRole"),
		Resources: jsii.Strings(cfnRole),
	}))

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:       jsii.String("ReadBootstrapVersion"),
		Effect:    awsiam.Effect_ALLOW,
		Actions:   jsii.Strings("ssm:GetParameter", "ssm:GetParameters"),
		Resources: jsii.Strings("arn:aws:ssm:" + region + ":" + account + ":parameter/cdk-bootstrap/" + cdkBootstrapQualifier + "/version"),
	}))

	assetBucket := "cdk-" + cdkBootstrapQualifier + "-assets-" + account + "-" + region
	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:    jsii.String("AssetBucket"),
		Effect: awsiam.Effect_ALLOW,
		Actions: jsii.Strings(
			"s3:GetObject",
			"s3:PutObject",
			"s3:DeleteObject",
			"s3:ListBucket",
			"s3:GetBucketLocation",
			"s3:AbortMultipartUpload",
			"s3:ListMultipartUploadParts",
			"s3:ListBucketMultipartUploads",
		),
		Resources: jsii.Strings(
			"arn:aws:s3:::"+assetBucket,
			"arn:aws:s3:::"+assetBucket+"/*",
		),
	}))

	containerRepo := "arn:aws:ecr:" + region + ":" + account + ":repository/cdk-" + cdkBootstrapQualifier + "-container-assets-" + account + "-" + region
	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:       jsii.String("ContainerAssetAuth"),
		Effect:    awsiam.Effect_ALLOW,
		Actions:   jsii.Strings("ecr:GetAuthorizationToken"),
		Resources: jsii.Strings("*"),
	}))

	scopedRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Sid:    jsii.String("ContainerRepository"),
		Effect: awsiam.Effect_ALLOW,
		Actions: jsii.Strings(
			"ecr:BatchCheckLayerAvailability",
			"ecr:BatchGetImage",
			"ecr:CompleteLayerUpload",
			"ecr:InitiateLayerUpload",
			"ecr:PutImage",
			"ecr:UploadLayerPart",
			"ecr:DescribeImages",
			"ecr:DescribeRepositories",
			"ecr:GetRepositoryPolicy",
			"ecr:SetRepositoryPolicy",
			"ecr:GetLifecyclePolicy",
			"ecr:PutLifecyclePolicy",
		),
		Resources: jsii.Strings(containerRepo),
	}))

	awscdk.NewCfnOutput(stack, jsii.String("DeployRoleArn"), &awscdk.CfnOutputProps{
		Value:       role.RoleArn(),
		Description: jsii.String("Break-glass role assumed by GitHub Actions via OIDC"),
	})
	awscdk.NewCfnOutput(stack, jsii.String("ScopedDeployRoleArn"), &awscdk.CfnOutputProps{
		Value:       scopedRole.RoleArn(),
		Description: jsii.String("Scoped deploy role for GitHub Actions"),
	})

	return stack
}
