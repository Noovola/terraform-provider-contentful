package tag_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"

	"github.com/noovola/terraform-provider-contentful/internal/acctest"
	"github.com/noovola/terraform-provider-contentful/internal/sdk"
)

func TestTagResource_Basic(t *testing.T) {
	spaceID := acctest.GetSpaceID()
	environmentID := acctest.GetEnvironment()
	resourceName := "contentful_tag.example_tag"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		CheckDestroy:             testAccCheckContentfulTagDestroy,
		ProtoV6ProviderFactories: acctest.TestProvider(),
		Steps: []resource.TestStep{
			{
				Config: testEntryConfig(spaceID, environmentID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckContentfulTagExists(t, resourceName, func(t *testing.T, tag *sdk.Tag) {
						assert.Equal(t, "[automated] Custom Tag", tag.Name)
						assert.Equal(t, spaceID, tag.Sys.Space.Sys.Id)
					}),
				),
			},
			{
				Config: testEntryUpdateConfig(spaceID, environmentID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckContentfulTagExists(t, resourceName, func(t *testing.T, tag *sdk.Tag) {
						assert.Equal(t, "custom-tag-name", tag.Name)
						assert.Equal(t, spaceID, tag.Sys.Space.Sys.Id)
					}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("not found: %s", resourceName)
					}
					return fmt.Sprintf("%s:%s:%s",
						rs.Primary.Attributes["id"],
						rs.Primary.Attributes["space_id"],
						rs.Primary.Attributes["environment"],
					), nil
				},
			},
		},
	})
}

func TestTagResource_VisibilityCannotBeChange(t *testing.T) {
	spaceID := acctest.GetSpaceID()
	environmentID := acctest.GetEnvironment()
	resourceName := "contentful_tag.example_tag"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		CheckDestroy:             testAccCheckContentfulTagDestroy,
		ProtoV6ProviderFactories: acctest.TestProvider(),
		Steps: []resource.TestStep{
			{
				Config: testEntryConfig(spaceID, environmentID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckContentfulTagExists(t, resourceName, func(t *testing.T, tag *sdk.Tag) {
						assert.Equal(t, "[automated] Custom Tag", tag.Name)
						assert.Equal(t, spaceID, tag.Sys.Space.Sys.Id)
					}),
				),
			},
			{
				Config:      testEntryConfigUpdateVisibility(spaceID, environmentID),
				ExpectError: regexp.MustCompile("The tag visibility cannot be changed"),
			},
		},
	})
}

func TestTagResource_WithDefaultEnvironment(t *testing.T) {
	spaceID := acctest.GetSpaceID()
	resourceName := "contentful_tag.example_tag"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		CheckDestroy:             testAccCheckContentfulTagDestroy,
		ProtoV6ProviderFactories: acctest.TestProvider(),
		Steps: []resource.TestStep{
			{
				Config: testEntryConfigWithDefaultEnvironment(spaceID, "Custom Tag"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckContentfulTagExists(t, resourceName, func(t *testing.T, tag *sdk.Tag) {
						assert.Equal(t, "Custom Tag", tag.Name)
						assert.Equal(t, spaceID, tag.Sys.Space.Sys.Id)
					}),
				),
			},
			{
				Config: testEntryConfigWithDefaultEnvironment(spaceID, "New name"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckContentfulTagExists(t, resourceName, func(t *testing.T, tag *sdk.Tag) {
						assert.Equal(t, "New name", tag.Name)
						assert.Equal(t, spaceID, tag.Sys.Space.Sys.Id)
					}),
				),
			},
		},
	})
}

type assertFunc func(*testing.T, *sdk.Tag)

func testAccCheckContentfulTagExists(t *testing.T, resourceName string, assertFunc assertFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		tag, err := getTagFromState(s, resourceName)
		if err != nil {
			return err
		}

		assertFunc(t, tag)
		return nil
	}
}

func getTagFromState(s *terraform.State, resourceName string) (*sdk.Tag, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, fmt.Errorf("entry not found in state: %s", resourceName)
	}

	if rs.Primary.ID == "" {
		return nil, fmt.Errorf("no tag ID found")
	}

	spaceID := rs.Primary.Attributes["space_id"]
	if spaceID == "" {
		return nil, fmt.Errorf("no space_id is set")
	}

	environmentID := rs.Primary.Attributes["environment"]
	if environmentID == "" {
		return nil, fmt.Errorf("no environment is set")
	}

	fmt.Println(rs.Primary.ID)

	client := acctest.GetClient()
	resp, err := client.GetTagWithResponse(context.Background(), spaceID, environmentID, rs.Primary.ID)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("entry not found: %s", rs.Primary.ID)
	}

	return resp.JSON200, nil
}

func testAccCheckContentfulTagDestroy(s *terraform.State) error {
	client := acctest.GetClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "contentful_tag" {
			continue
		}

		spaceID := rs.Primary.Attributes["space_id"]
		if spaceID == "" {
			return fmt.Errorf("no space_id is set")
		}

		environmentID := rs.Primary.Attributes["environment"]
		if environmentID == "" {
			return fmt.Errorf("no environment is set")
		}

		resp, err := client.GetTagWithResponse(context.Background(), spaceID, environmentID, rs.Primary.ID)
		if err != nil {
			return err
		}

		if resp.StatusCode() == 404 {
			return nil
		}

		return fmt.Errorf("entry still exists with id: %s", rs.Primary.ID)
	}

	return nil
}

func testEntryConfig(spaceID, environmentID string) string {
	return fmt.Sprintf(`
resource "contentful_tag" "example_tag" {
  space_id    = "%s"
  environment = "%s"
  name        = "[automated] Custom Tag"
  visibility  = "public"
}
`, spaceID, environmentID)
}

func testEntryUpdateConfig(spaceID, environmentID string) string {
	return fmt.Sprintf(`
resource "contentful_tag" "example_tag" {
  space_id    = "%s"
  environment = "%s"
  name        = "custom-tag-name"
  visibility  = "public"
}
`, spaceID, environmentID)
}

func testEntryConfigUpdateVisibility(spaceID, environmentID string) string {
	return fmt.Sprintf(`
resource "contentful_tag" "example_tag" {
  space_id    = "%s"
  environment = "%s"
  name        = "[automated] Custom Tag"
  visibility  = "private"
}
`, spaceID, environmentID)
}

func testEntryConfigWithDefaultEnvironment(spaceID, name string) string {
	return fmt.Sprintf(`
resource "contentful_tag" "example_tag" {
  space_id    = "%s"
  name        = "%s"
  visibility  = "public"
}
`, spaceID, name)
}
