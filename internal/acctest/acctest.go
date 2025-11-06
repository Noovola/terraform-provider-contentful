package acctest

import (
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/noovola/terraform-provider-contentful/internal/provider"
	"github.com/noovola/terraform-provider-contentful/internal/utils"
)

func TestProvider() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"contentful": providerserver.NewProtocol6WithError(provider.New("test", true)()),
	}
}

func TestAccPreCheck(t *testing.T) {
	requiredEnvs := []string{
		"CONTENTFUL_MANAGEMENT_TOKEN",
		"CONTENTFUL_ORGANIZATION_ID",
		"CONTENTFUL_SPACE_ID",
	}
	for _, val := range requiredEnvs {
		if os.Getenv(val) == "" {
			t.Fatalf("%v must be set for acceptance tests", val)
		}
	}
}

func TestHasNoContentTypes(t *testing.T) {
	client := GetClient()
	ctx := t.Context()

	spaceID := GetSpaceID()
	environment := GetEnvironment()

	resp, err := client.GetAllContentTypesWithResponse(ctx, spaceID, environment, nil)
	if err := utils.CheckClientResponse(resp, err, http.StatusOK); err != nil {
		t.Fatalf("error checking content types: %v", err)
	}

	if resp.JSON200.Total != 0 {
		t.Fatalf("expected no content types, but found %d", resp.JSON200.Total)
	}
}

func GetEnvironment() string {
	environment := os.Getenv("CONTENTFUL_ENVIRONMENT")
	if environment == "" {
		environment = "master"
	}

	return environment
}

func GetSpaceID() string {
	return os.Getenv("CONTENTFUL_SPACE_ID")
}
