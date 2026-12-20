data "infomaniak_public_clouds" "all" {
  account_id = 1234
}

output "cloud_ids" {
  value = [for c in data.infomaniak_public_clouds.all.public_clouds : c.id]
}
