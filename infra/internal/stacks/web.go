package stacks

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscertificatemanager"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudfront"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudfrontorigins"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatchactions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	"github.com/aws/aws-cdk-go/awscdk/v2/awss3"
	"github.com/aws/aws-cdk-go/awscdk/v2/awss3deployment"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssns"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

// WebStackProps configures the SSR web app.
type WebStackProps struct {
	awscdk.StackProps
	EnvName         string
	ApiURL          *string
	SiteURL         string
	DomainName      string
	CertificateARN  string
	CognitoDomain   string
	CognitoClientID *string
	AdminBaseURL    string
	SessionSecret   string
	CulqiPublicKey  string
	FathomSiteID    string
	CheckoutDryRun  bool
	AlertsTopic     awssns.ITopic
}

// NewWebStack deploys the SvelteKit SSR app as a container Lambda behind CloudFront.
func NewWebStack(scope constructs.Construct, id string, props *WebStackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, &id, &props.StackProps)

	fn := awslambda.NewDockerImageFunction(stack, jsii.String("WebFunction"), &awslambda.DockerImageFunctionProps{
		FunctionName: jsii.String("afrodita-" + props.EnvName + "-web"),
		Architecture: awslambda.Architecture_X86_64(),
		MemorySize:   jsii.Number(512),
		Timeout:      awscdk.Duration_Seconds(jsii.Number(30)),
		LogRetention: awslogs.RetentionDays_TWO_WEEKS,
		Code: awslambda.DockerImageCode_FromImageAsset(jsii.String("../frontend"), &awslambda.AssetImageCodeProps{
			File: jsii.String("Dockerfile"),
			BuildArgs: &map[string]*string{
				"PUBLIC_SITE_URL": jsii.String(props.SiteURL),
			},
		}),
		Environment: &map[string]*string{
			"API_BASE_URL":            props.ApiURL,
			"PUBLIC_API_BASE_URL":     props.ApiURL,
			"PUBLIC_SITE_URL":         jsii.String(props.SiteURL),
			"ORIGIN":                  jsii.String(props.SiteURL),
			"COGNITO_DOMAIN":          jsii.String(props.CognitoDomain),
			"COGNITO_CLIENT_ID":       props.CognitoClientID,
			"ADMIN_BASE_URL":          jsii.String(props.AdminBaseURL),
			"SESSION_SECRET":          jsii.String(props.SessionSecret),
			"PUBLIC_CULQI_PUBLIC_KEY": jsii.String(props.CulqiPublicKey),
			"PUBLIC_FATHOM_SITE_ID":   jsii.String(props.FathomSiteID),
			"PUBLIC_CHECKOUT_DRY_RUN": jsii.String(boolString(props.CheckoutDryRun)),
			"NODE_ENV":                jsii.String("production"),
		},
	})

	fnURL := fn.AddFunctionUrl(&awslambda.FunctionUrlOptions{
		AuthType: awslambda.FunctionUrlAuthType_NONE,
	})

	origin := awscloudfrontorigins.NewFunctionUrlOrigin(fnURL, nil)

	cachePolicy := awscloudfront.NewCachePolicy(stack, jsii.String("WebCachePolicy"), &awscloudfront.CachePolicyProps{
		CachePolicyName:            jsii.String("afrodita-" + props.EnvName + "-web"),
		Comment:                    jsii.String("Afrodita web SSR cache"),
		DefaultTtl:                 awscdk.Duration_Seconds(jsii.Number(60)),
		MaxTtl:                     awscdk.Duration_Seconds(jsii.Number(300)),
		MinTtl:                     awscdk.Duration_Seconds(jsii.Number(0)),
		CookieBehavior:             awscloudfront.CacheCookieBehavior_None(),
		HeaderBehavior:             awscloudfront.CacheHeaderBehavior_None(),
		QueryStringBehavior:        awscloudfront.CacheQueryStringBehavior_All(),
		EnableAcceptEncodingGzip:   jsii.Bool(true),
		EnableAcceptEncodingBrotli: jsii.Bool(true),
	})

	staticCachePolicy := awscloudfront.NewCachePolicy(stack, jsii.String("WebStaticCachePolicy"), &awscloudfront.CachePolicyProps{
		CachePolicyName:            jsii.String("afrodita-" + props.EnvName + "-web-static"),
		Comment:                    jsii.String("Immutable SvelteKit assets"),
		DefaultTtl:                 awscdk.Duration_Days(jsii.Number(365)),
		MaxTtl:                     awscdk.Duration_Days(jsii.Number(365)),
		MinTtl:                     awscdk.Duration_Seconds(jsii.Number(0)),
		CookieBehavior:             awscloudfront.CacheCookieBehavior_None(),
		HeaderBehavior:             awscloudfront.CacheHeaderBehavior_None(),
		QueryStringBehavior:        awscloudfront.CacheQueryStringBehavior_None(),
		EnableAcceptEncodingGzip:   jsii.Bool(true),
		EnableAcceptEncodingBrotli: jsii.Bool(true),
	})

	securityHeaders := awscloudfront.NewResponseHeadersPolicy(stack, jsii.String("WebSecurityHeaders"), &awscloudfront.ResponseHeadersPolicyProps{
		ResponseHeadersPolicyName: jsii.String("afrodita-" + props.EnvName + "-security-headers"),
		Comment:                   jsii.String("Security headers for the storefront"),
		SecurityHeadersBehavior: &awscloudfront.ResponseSecurityHeadersBehavior{
			StrictTransportSecurity: &awscloudfront.ResponseHeadersStrictTransportSecurity{
				AccessControlMaxAge: awscdk.Duration_Days(jsii.Number(365)),
				Override:            jsii.Bool(true),
				IncludeSubdomains:   jsii.Bool(true),
				Preload:             jsii.Bool(false),
			},
			ContentTypeOptions: &awscloudfront.ResponseHeadersContentTypeOptions{
				Override: jsii.Bool(true),
			},
			FrameOptions: &awscloudfront.ResponseHeadersFrameOptions{
				FrameOption: awscloudfront.HeadersFrameOption_DENY,
				Override:    jsii.Bool(true),
			},
			ReferrerPolicy: &awscloudfront.ResponseHeadersReferrerPolicy{
				ReferrerPolicy: awscloudfront.HeadersReferrerPolicy_STRICT_ORIGIN_WHEN_CROSS_ORIGIN,
				Override:       jsii.Bool(true),
			},
		},
	})

	assetsBucket := awss3.NewBucket(stack, jsii.String("WebAssets"), &awss3.BucketProps{
		BlockPublicAccess: awss3.BlockPublicAccess_BLOCK_ALL(),
		Encryption:        awss3.BucketEncryption_S3_MANAGED,
		EnforceSSL:        jsii.Bool(true),
		AutoDeleteObjects: jsii.Bool(true),
		RemovalPolicy:     awscdk.RemovalPolicy_DESTROY,
	})

	assetsOrigin := awscloudfrontorigins.S3BucketOrigin_WithOriginAccessControl(assetsBucket, nil)

	staticBehavior := func() *awscloudfront.BehaviorOptions {
		return &awscloudfront.BehaviorOptions{
			Origin:                assetsOrigin,
			ViewerProtocolPolicy:  awscloudfront.ViewerProtocolPolicy_REDIRECT_TO_HTTPS,
			CachePolicy:           staticCachePolicy,
			ResponseHeadersPolicy: securityHeaders,
			Compress:              jsii.Bool(true),
		}
	}

	adminBehavior := &awscloudfront.BehaviorOptions{
		Origin:                origin,
		ViewerProtocolPolicy:  awscloudfront.ViewerProtocolPolicy_REDIRECT_TO_HTTPS,
		CachePolicy:           awscloudfront.CachePolicy_CACHING_DISABLED(),
		OriginRequestPolicy:   awscloudfront.OriginRequestPolicy_ALL_VIEWER_EXCEPT_HOST_HEADER(),
		AllowedMethods:        awscloudfront.AllowedMethods_ALLOW_ALL(),
		ResponseHeadersPolicy: securityHeaders,
		Compress:              jsii.Bool(true),
	}

	defaultBehavior := &awscloudfront.BehaviorOptions{
		Origin:                origin,
		ViewerProtocolPolicy:  awscloudfront.ViewerProtocolPolicy_REDIRECT_TO_HTTPS,
		CachePolicy:           cachePolicy,
		AllowedMethods:        awscloudfront.AllowedMethods_ALLOW_ALL(),
		ResponseHeadersPolicy: securityHeaders,
		Compress:              jsii.Bool(true),
	}

	distributionProps := &awscloudfront.DistributionProps{
		Comment:         jsii.String("Afrodita " + props.EnvName + " web"),
		DefaultBehavior: defaultBehavior,
		AdditionalBehaviors: &map[string]*awscloudfront.BehaviorOptions{
			"/admin":             adminBehavior,
			"/admin/*":           adminBehavior,
			"/_app/*":            staticBehavior(),
			"/afrodita-logo.png": staticBehavior(),
			"/favicon.svg":       staticBehavior(),
			"/favicon.ico":       staticBehavior(),
			"/favicon-96x96.png": staticBehavior(),
			"/logo-512.png":      staticBehavior(),
			"/og-default.jpg":    staticBehavior(),
		},
	}

	if props.DomainName != "" && props.CertificateARN != "" {
		distributionProps.DomainNames = &[]*string{
			jsii.String(props.DomainName),
			jsii.String("www." + props.DomainName),
		}
		distributionProps.Certificate = awscertificatemanager.Certificate_FromCertificateArn(
			stack,
			jsii.String("WebCertificate"),
			jsii.String(props.CertificateARN),
		)

		redirect := awscloudfront.NewFunction(stack, jsii.String("WwwRedirectFunction"), &awscloudfront.FunctionProps{
			FunctionName: jsii.String("afrodita-" + props.EnvName + "-www-redirect"),
			Comment:      jsii.String("Redirect www to the canonical apex domain"),
			Runtime:      awscloudfront.FunctionRuntime_JS_2_0(),
			Code: awscloudfront.FunctionCode_FromInline(jsii.String(fmt.Sprintf(
				`function handler(event) {
  var request = event.request;
  var host = request.headers.host.value;
  if (host === 'www.%s') {
    var query = '';
    for (var key in request.querystring) {
      if (query.length > 0) query += '&';
      query += key + '=' + request.querystring[key].value;
    }
    var location = 'https://%s' + request.uri + (query ? '?' + query : '');
    return {
      statusCode: 301,
      statusDescription: 'Moved Permanently',
      headers: { location: { value: location } }
    };
  }
  return request;
}`,
				props.DomainName,
				props.DomainName,
			))),
		})

		defaultBehavior.FunctionAssociations = &[]*awscloudfront.FunctionAssociation{
			{
				Function:  redirect,
				EventType: awscloudfront.FunctionEventType_VIEWER_REQUEST,
			},
		}
	}

	distribution := awscloudfront.NewDistribution(stack, jsii.String("WebDistribution"), distributionProps)

	awss3deployment.NewBucketDeployment(stack, jsii.String("WebAssetsDeployment"), &awss3deployment.BucketDeploymentProps{
		DestinationBucket: assetsBucket,
		Sources: &[]awss3deployment.ISource{
			awss3deployment.Source_Asset(jsii.String("../frontend/build/client"), nil),
		},
		Distribution: distribution,
		DistributionPaths: &[]*string{
			jsii.String("/_app/*"),
			jsii.String("/afrodita-logo.png"),
			jsii.String("/favicon*"),
			jsii.String("/logo-512.png"),
			jsii.String("/og-default.jpg"),
		},
		Prune: jsii.Bool(true),
	})

	if props.AlertsTopic != nil {
		awscloudwatch.NewAlarm(stack, jsii.String("SsrErrorsAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-web-errors"),
			AlarmDescription:   jsii.String("SvelteKit SSR Lambda is failing"),
			Metric:             fn.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(1),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))

		awscloudwatch.NewAlarm(stack, jsii.String("CloudFront5xxAlarm"), &awscloudwatch.AlarmProps{
			AlarmName:          jsii.String("afrodita-" + props.EnvName + "-web-5xx"),
			AlarmDescription:   jsii.String("CloudFront 5xx error rate is above 1% in 2 of the last 3 windows"),
			Metric:             distribution.Metric5xxErrorRate(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Average")}),
			Threshold:          jsii.Number(1),
			EvaluationPeriods:  jsii.Number(3),
			DatapointsToAlarm:  jsii.Number(2),
			ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
			TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
		}).AddAlarmAction(awscloudwatchactions.NewSnsAction(props.AlertsTopic))

		dashboard := awscloudwatch.NewDashboard(stack, jsii.String("WebDashboard"), &awscloudwatch.DashboardProps{
			DashboardName: jsii.String("afrodita-" + props.EnvName + "-web"),
		})
		dashboard.AddWidgets(
			awscloudwatch.NewGraphWidget(&awscloudwatch.GraphWidgetProps{
				Title: jsii.String("SSR Lambda errors / invocations"),
				Left: &[]awscloudwatch.IMetric{
					fn.MetricErrors(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
					fn.MetricInvocations(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Sum")}),
				},
				Width: jsii.Number(12),
			}),
			awscloudwatch.NewGraphWidget(&awscloudwatch.GraphWidgetProps{
				Title: jsii.String("CloudFront error rates (4xx / 5xx)"),
				Left: &[]awscloudwatch.IMetric{
					distribution.Metric4xxErrorRate(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Average")}),
					distribution.Metric5xxErrorRate(&awscloudwatch.MetricOptions{Period: awscdk.Duration_Minutes(jsii.Number(5)), Statistic: jsii.String("Average")}),
				},
				Width: jsii.Number(12),
			}),
		)
	}

	awscdk.NewCfnOutput(stack, jsii.String("WebUrl"), &awscdk.CfnOutputProps{
		Value:       jsii.String("https://" + *distribution.DistributionDomainName()),
		Description: jsii.String("CloudFront URL of the web app"),
	})
	awscdk.NewCfnOutput(stack, jsii.String("WebFunctionUrl"), &awscdk.CfnOutputProps{
		Value: fnURL.Url(),
	})

	return stack
}
