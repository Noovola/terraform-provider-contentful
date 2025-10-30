resource "contentful_tag" "example_tag" {
  space_id       = "space-id"
  environment_id = "master"

  name       = "custom-tag-name"
  visibility = "public"
}

