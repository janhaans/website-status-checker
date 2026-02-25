package bdd

import (
	"flag"
	"testing"

	"github.com/cucumber/godog"
	"github.com/yourorg/website-status-checker/test/bdd/steps"
)

var godogOptions = godog.Options{
	Format: "pretty",
	Paths:  []string{"../../features"},
}

var godogTags string

func init() {
	flag.StringVar(&godogTags, "godog.tags", "", "Run Godog scenarios matching this tag expression")
}

func TestBDD(t *testing.T) {
	godogOptions.Tags = godogTags

	suite := godog.TestSuite{
		Name:                "website-status-checker-bdd",
		ScenarioInitializer: steps.InitializeScenario,
		Options:             &godogOptions,
	}

	if status := suite.Run(); status != 0 {
		t.Fatalf("godog suite failed with status %d", status)
	}
}
