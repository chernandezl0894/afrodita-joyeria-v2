package main

import (
	"os"
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/jsii-runtime-go"

	"github.com/chernandezl0894/afrodita-joyeria-v2/infra/internal/stacks"
)

func main() {
	defer jsii.Close()

	app := awscdk.NewApp(nil)

	envName := getenv("APP_ENV", "dev")
	githubRepo := getenv("GITHUB_REPO", "chernandezl0894/afrodita-joyeria-v2")
	budgetEmail := getenv("BUDGET_EMAIL", "")
	mainStoreBaseURL := getenv("MAINSTORE_BASE_URL", "https://ec-shop.store")
	tokenParam := getenv("MAINSTORE_TOKEN_PARAM", "/afrodita/"+envName+"/mainstore/token")
	brandIDParam := getenv("MAINSTORE_BRAND_ID_PARAM", "/afrodita/"+envName+"/mainstore/brand-id")
	ecshopWebhookSecretParam := getenv("ECSHOP_WEBHOOK_SECRET_PARAM", "/afrodita/"+envName+"/ecshop/webhook-secret")
	ecshopComplaintsURL := getenv("ECSHOP_COMPLAINTS_URL", "https://ec-shop.store/api/v1/complaints")
	ecshopComplaintsTokenParam := getenv("ECSHOP_COMPLAINTS_TOKEN_PARAM", "/afrodita/"+envName+"/ecshop/complaints-token")
	domainName := getenv("DOMAIN_NAME", "afrodita-joyeria.com")
	siteURL := getenv("SITE_URL", "https://"+domainName)
	wwwURL := "https://www." + domainName
	account := strings.TrimSpace(os.Getenv("CDK_DEFAULT_ACCOUNT"))
	region := strings.TrimSpace(os.Getenv("CDK_DEFAULT_REGION"))
	awsRegion := region
	if awsRegion == "" {
		awsRegion = "us-east-1"
	}
	adminEmail := getenv("ADMIN_EMAIL", "")
	cognitoDomainPrefix := getenv("COGNITO_DOMAIN_PREFIX", "")
	devWebURL := getenv("DEV_WEB_URL", "https://de8870zdv2cu4.cloudfront.net")
	sessionSecret := getenv("SESSION_SECRET", "")
	adminBaseURL := getenv("ADMIN_BASE_URL", siteURL)
	certificateARN := strings.TrimSpace(os.Getenv("CERTIFICATE_ARN"))
	culqiBaseURL := getenv("CULQI_BASE_URL", "https://api.culqi.com")
	culqiSecretParam := getenv("CULQI_SECRET_KEY_PARAM", "/afrodita/"+envName+"/culqi/secret-key")
	culqiPublicKey := getenv("CULQI_PUBLIC_KEY", "")
	fathomSiteID := getenv("FATHOM_SITE_ID", "")
	culqiFake := boolEnv("CULQI_FAKE", true)
	checkoutDryRun := boolEnv("CHECKOUT_DRY_RUN", culqiFake)
	wafEnabled := boolEnv("WAF_ENABLED", false)

	// Deployment identity and signing secrets must come from CI, never from source.
	if account != "" {
		if budgetEmail == "" || adminEmail == "" || cognitoDomainPrefix == "" || sessionSecret == "" {
			panic("deployment configuration missing: set BUDGET_EMAIL, ADMIN_EMAIL, COGNITO_DOMAIN_PREFIX and SESSION_SECRET")
		}
		if certificateARN == "" {
			panic("deployment configuration missing: set CERTIFICATE_ARN")
		}
	}

	callbackURLs := []string{
		siteURL + "/admin/callback",
		wwwURL + "/admin/callback",
		"http://localhost:5173/admin/callback",
		devWebURL + "/admin/callback",
	}
	logoutURLs := []string{
		siteURL + "/admin/login",
		wwwURL + "/admin/login",
		"http://localhost:5173/admin/login",
		devWebURL + "/admin/login",
	}

	allowedOrigins := []string{
		siteURL,
		wwwURL,
		devWebURL,
		"http://localhost:5173",
	}

	var env *awscdk.Environment
	if account != "" && region != "" {
		env = &awscdk.Environment{
			Account: jsii.String(account),
			Region:  jsii.String(region),
		}
	}

	stackProps := awscdk.StackProps{
		Env:         env,
		Description: jsii.String("Afrodita Joyería v2 - " + envName),
	}
	suffix := title(envName)

	stacks.NewCicdStack(app, "Afrodita"+suffix+"Cicd", &stacks.CicdStackProps{
		StackProps: stackProps,
		GitHubRepo: githubRepo,
	})
	stacks.NewBudgetStack(app, "Afrodita"+suffix+"Budget", &stacks.BudgetStackProps{
		StackProps: stackProps,
		EnvName:    envName,
		Email:      budgetEmail,
	})
	data := stacks.NewDataStack(app, "Afrodita"+suffix+"Data", &stacks.DataStackProps{
		StackProps: stackProps,
		EnvName:    envName,
	})
	auth := stacks.NewAuthStack(app, "Afrodita"+suffix+"Auth", &stacks.AuthStackProps{
		StackProps:   stackProps,
		EnvName:      envName,
		AdminEmail:   adminEmail,
		DomainPrefix: cognitoDomainPrefix,
		Region:       awsRegion,
		CallbackURLs: callbackURLs,
		LogoutURLs:   logoutURLs,
	})
	checkout := stacks.NewCheckoutStack(app, "Afrodita"+suffix+"Checkout", &stacks.CheckoutStackProps{
		StackProps:          stackProps,
		EnvName:             envName,
		OrdersTable:         data.OrdersTable,
		MainStoreBaseURL:    mainStoreBaseURL,
		MainStoreTokenParam: tokenParam,
		AlertEmail:          budgetEmail,
		MaxReceiveCount:     5,
	})
	api := stacks.NewApiStack(app, "Afrodita"+suffix+"Api", &stacks.ApiStackProps{
		StackProps:                 stackProps,
		EnvName:                    envName,
		Region:                     awsRegion,
		CatalogTable:               data.CatalogTable,
		OrdersTable:                data.OrdersTable,
		SyncTable:                  data.SyncTable,
		UserPoolID:                 auth.UserPool.UserPoolId(),
		UserPoolClientID:           auth.UserPoolClient.UserPoolClientId(),
		MainStoreBaseURL:           mainStoreBaseURL,
		MainStoreTokenParam:        tokenParam,
		EcshopWebhookSecretParam:   ecshopWebhookSecretParam,
		EcshopComplaintsURL:        ecshopComplaintsURL,
		EcshopComplaintsTokenParam: ecshopComplaintsTokenParam,
		CulqiBaseURL:               culqiBaseURL,
		CulqiSecretKeyParam:        culqiSecretParam,
		CulqiFake:                  culqiFake,
		CheckoutDryRun:             checkoutDryRun,
		PaymentQueue:               checkout.PaymentQueue,
		AlertsTopic:                checkout.AlertsTopic,
		AllowedOrigins:             allowedOrigins,
		WAFEnabled:                 wafEnabled,
	})
	stacks.NewSyncStack(app, "Afrodita"+suffix+"Sync", &stacks.SyncStackProps{
		StackProps:       stackProps,
		EnvName:          envName,
		CatalogTable:     data.CatalogTable,
		SyncTable:        data.SyncTable,
		MainStoreBaseURL: mainStoreBaseURL,
		TokenParam:       tokenParam,
		BrandIDParam:     brandIDParam,
		AlertsTopic:      checkout.AlertsTopic,
	})
	stacks.NewCleanupStack(app, "Afrodita"+suffix+"Cleanup", &stacks.CleanupStackProps{
		StackProps:          stackProps,
		EnvName:             envName,
		OrdersTable:         data.OrdersTable,
		MainStoreBaseURL:    mainStoreBaseURL,
		MainStoreTokenParam: tokenParam,
		AlertsTopic:         checkout.AlertsTopic,
		PendingAfterHours:   getenv("CLEANUP_PENDING_AFTER_HOURS", "24"),
		ReservedAfterHours:  getenv("CLEANUP_RESERVED_AFTER_HOURS", "2"),
	})
	stacks.NewWebStack(app, "Afrodita"+suffix+"Web", &stacks.WebStackProps{
		StackProps:      stackProps,
		EnvName:         envName,
		ApiURL:          api.ApiURL,
		SiteURL:         siteURL,
		DomainName:      domainName,
		CertificateARN:  certificateARN,
		CognitoDomain:   auth.CognitoDomain,
		CognitoClientID: auth.UserPoolClient.UserPoolClientId(),
		AdminBaseURL:    adminBaseURL,
		SessionSecret:   sessionSecret,
		CulqiPublicKey:  culqiPublicKey,
		FathomSiteID:    fathomSiteID,
		CheckoutDryRun:  checkoutDryRun,
		AlertsTopic:     checkout.AlertsTopic,
	})

	app.Synth(nil)
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if raw == "" {
		return fallback
	}
	return raw == "1" || raw == "true" || raw == "yes" || raw == "on"
}

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
