package stacks

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscognito"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// AuthStackProps configures the Cognito admin user pool.
type AuthStackProps struct {
	awscdk.StackProps
	EnvName      string
	AdminEmail   string
	DomainPrefix string
	Region       string
	CallbackURLs []string
	LogoutURLs   []string
}

// AuthStack exposes the Cognito resources needed by the API and web stacks.
type AuthStack struct {
	awscdk.Stack
	UserPool       awscognito.UserPool
	UserPoolClient awscognito.UserPoolClient
	CognitoDomain  string
}

// NewAuthStack creates the admin user pool, hosted UI domain and admin user.
func NewAuthStack(scope constructs.Construct, id string, props *AuthStackProps) *AuthStack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	userPool := awscognito.NewUserPool(stack, jsii.String("AdminUserPool"), &awscognito.UserPoolProps{
		UserPoolName:      jsii.String("afrodita-" + props.EnvName + "-admins"),
		SelfSignUpEnabled: jsii.Bool(false),
		SignInAliases:     &awscognito.SignInAliases{Email: jsii.Bool(true)},
		AutoVerify:        &awscognito.AutoVerifiedAttrs{Email: jsii.Bool(true)},
		StandardAttributes: &awscognito.StandardAttributes{
			Email: &awscognito.StandardAttribute{
				Required: jsii.Bool(true),
				Mutable:  jsii.Bool(true),
			},
		},
		PasswordPolicy: &awscognito.PasswordPolicy{
			MinLength:        jsii.Number(10),
			RequireLowercase: jsii.Bool(true),
			RequireUppercase: jsii.Bool(true),
			RequireDigits:    jsii.Bool(true),
			RequireSymbols:   jsii.Bool(true),
		},
		RemovalPolicy: awscdk.RemovalPolicy_DESTROY,
	})

	awscognito.NewCfnUserPoolGroup(stack, jsii.String("AdminGroup"), &awscognito.CfnUserPoolGroupProps{
		UserPoolId:  userPool.UserPoolId(),
		GroupName:   jsii.String("admin"),
		Description: jsii.String("Administradores de Afrodita"),
		Precedence:  jsii.Number(1),
	})

	callbackURLs := make([]*string, 0, len(props.CallbackURLs))
	for _, value := range props.CallbackURLs {
		callbackURLs = append(callbackURLs, jsii.String(value))
	}
	logoutURLs := make([]*string, 0, len(props.LogoutURLs))
	for _, value := range props.LogoutURLs {
		logoutURLs = append(logoutURLs, jsii.String(value))
	}

	client := userPool.AddClient(jsii.String("AdminClient"), &awscognito.UserPoolClientOptions{
		UserPoolClientName: jsii.String("afrodita-" + props.EnvName + "-admin"),
		GenerateSecret:     jsii.Bool(false),
		AuthFlows:          &awscognito.AuthFlow{UserSrp: jsii.Bool(true)},
		OAuth: &awscognito.OAuthSettings{
			Flows:        &awscognito.OAuthFlows{AuthorizationCodeGrant: jsii.Bool(true)},
			Scopes:       &[]awscognito.OAuthScope{awscognito.OAuthScope_OPENID(), awscognito.OAuthScope_EMAIL(), awscognito.OAuthScope_PROFILE()},
			CallbackUrls: &callbackURLs,
			LogoutUrls:   &logoutURLs,
		},
		SupportedIdentityProviders: &[]awscognito.UserPoolClientIdentityProvider{
			awscognito.UserPoolClientIdentityProvider_COGNITO(),
		},
	})

	domain := userPool.AddDomain(jsii.String("AdminDomain"), &awscognito.UserPoolDomainOptions{
		CognitoDomain: &awscognito.CognitoDomainOptions{
			DomainPrefix: jsii.String(props.DomainPrefix),
		},
	})
	hostedDomain := props.DomainPrefix + ".auth." + props.Region + ".amazoncognito.com"

	adminUser := awscognito.NewCfnUserPoolUser(stack, jsii.String("AdminUser"), &awscognito.CfnUserPoolUserProps{
		UserPoolId: userPool.UserPoolId(),
		Username:   jsii.String(props.AdminEmail),
		UserAttributes: &[]*awscognito.CfnUserPoolUser_AttributeTypeProperty{
			{Name: jsii.String("email"), Value: jsii.String(props.AdminEmail)},
			{Name: jsii.String("email_verified"), Value: jsii.String("true")},
		},
		DesiredDeliveryMediums: &[]*string{jsii.String("EMAIL")},
	})

	awscognito.NewCfnUserPoolUserToGroupAttachment(stack, jsii.String("AdminUserGroup"), &awscognito.CfnUserPoolUserToGroupAttachmentProps{
		UserPoolId: userPool.UserPoolId(),
		GroupName:  jsii.String("admin"),
		Username:   adminUser.Ref(),
	})

	awscdk.NewCfnOutput(stack, jsii.String("UserPoolId"), &awscdk.CfnOutputProps{
		Value: userPool.UserPoolId(),
	})
	awscdk.NewCfnOutput(stack, jsii.String("UserPoolClientId"), &awscdk.CfnOutputProps{
		Value: client.UserPoolClientId(),
	})
	awscdk.NewCfnOutput(stack, jsii.String("CognitoDomain"), &awscdk.CfnOutputProps{
		Value: domain.DomainName(),
	})
	awscdk.NewCfnOutput(stack, jsii.String("CognitoHostedDomain"), &awscdk.CfnOutputProps{
		Value: jsii.String(hostedDomain),
	})
	awscdk.NewCfnOutput(stack, jsii.String("AdminEmail"), &awscdk.CfnOutputProps{
		Value: jsii.String(props.AdminEmail),
	})

	return &AuthStack{
		Stack:          stack,
		UserPool:       userPool,
		UserPoolClient: client,
		CognitoDomain:  hostedDomain,
	}
}
