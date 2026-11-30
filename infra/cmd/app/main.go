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
	stacks.NewDataStack(app, "Afrodita"+suffix+"Data", &stacks.DataStackProps{
		StackProps: stackProps,
		EnvName:    envName,
	})
	stacks.NewApiStack(app, "Afrodita"+suffix+"Api", &stacks.ApiStackProps{
		StackProps: stackProps,
		EnvName:    envName,
	})
	stacks.NewWebStack(app, "Afrodita"+suffix+"Web", &stacks.WebStackProps{
		StackProps: stackProps,
		EnvName:    envName,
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
