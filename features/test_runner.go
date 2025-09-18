package main

import (
	"fmt"
	"os"

	"deblock-backend-interview/features/step_definitions"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"
)

var opts = godog.Options{
	Output: colors.Colored(os.Stdout),
	Format: "pretty", // can be "pretty", "progress", "junit"
	Paths:  []string{"."},
	Strict: true,
}

func main() {
	// Use current directory for features
	opts.Paths = []string{"."}

	status := godog.TestSuite{
		Name:                 "Ethereum Monitoring Service BDD Tests",
		TestSuiteInitializer: step_definitions.InitializeTestSuite,
		ScenarioInitializer:  step_definitions.InitializeScenario,
		Options:              &opts,
	}.Run()

	if status != 0 {
		fmt.Printf("Test suite failed with status %d\n", status)
		os.Exit(status)
	}

	fmt.Println("All BDD tests passed successfully!")
}
