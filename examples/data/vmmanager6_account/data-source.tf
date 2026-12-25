data "vmmanager6_account" "owner" {
  email = "admin@example.com"
}

output "owner_id" {
  value = data.vmmanager6_account.owner.account_id
}