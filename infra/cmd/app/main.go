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
	budgetEmail := getenv("BUDGET_EMAIL", "cristhianjhl.web@gmail.com")
	mainStoreBaseURL := getenv("MAINSTORE_BASE_URL", "https://ec-shop.store")
	tokenParam := getenv("MAINSTORE_TOKEN_PARAM", "/afrodita/"+envName+"/mainstore/token")
	brandIDParam := getenv("MAINSTORE_BRAND_ID_PARAM", "/afrodita/"+envName+"/mainstore/brand-id")
	siteURL := getenv("SITE_URL", "https://afrodita-joyeria.com")
	account := strings.TrimSpace(os.Getenv("CDK_DEFAULT_ACCOUNT"))
	region := strings.TrimSpace(os.Getenv("CDK_DEFAULT_REGION"))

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
	api := stacks.NewApiStack(app, "Afrodita"+suffix+"Api", &stacks.ApiStackProps{
		StackProps:   stackProps,
		EnvName:      envName,
		CatalogTable: data.CatalogTable,
	})
	stacks.NewSyncStack(app, "Afrodita"+suffix+"Sync", &stacks.SyncStackProps{
		StackProps:       stackProps,
		EnvName:          envName,
		CatalogTable:     data.CatalogTable,
		SyncTable:        data.SyncTable,
		MainStoreBaseURL: mainStoreBaseURL,
		TokenParam:       tokenParam,
		BrandIDParam:     brandIDParam,
	})
	stacks.NewWebStack(app, "Afrodita"+suffix+"Web", &stacks.WebStackProps{
		StackProps: stackProps,
		EnvName:    envName,
		ApiURL:     api.ApiURL,
		SiteURL:    siteURL,
	})

	app.Synth(nil)
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
