resource "vmmanager6_vxlan" "example-min" {
  account = 100000
  clusters = [1]
  name = "VXLAN"
}

resource "vmmanager6_vxlan" "example-max" {
  account = 100000
  clusters = [1]
  name = "VXLAN"
  comment = "Terraform based VXLAN"
  ipnets {
    gateway = "10.10.12.1"
    name = "10.10.12.0/24"
  }
  ipnets {
    gateway = "10.10.11.1"
    name = "10.10.11.0/24"
  }
  ipnets {
    gateway = "10.10.13.1"
    name = "10.10.13.0/24"
  }
}