resource "vmmanager6_vm_qemu" "example" {
  name                  = "vm-01"
  domain                = "vm-01.example.com"
  desc                  = "Terraform based VM"
  os                    = 1                    
  account               = 100000                   
  cluster               = 1
  node                  = 0
  cores                 = 2
  memory                = 4096                      
  cpu_mode              = "default"
  anti_spoofing         = false
  efi_boot              = false
  password              = "ChangeMe123!"
  live_resize           = true
  gpu_passthrough_count = 0
  hot_plug              = true
  is_protected          = true
  extended_protection   = true

  disks {
    size_mib    = 20480
    boot_order  = 1
    expand_part = "/dev/vda2"
    is_main    = true
  }
  disks {
    size_mib   = 2048
    boot_order = 3
  }
  disks {
    name       = "data"
    size_mib   = 51200
    boot_order = 2
    bus        = "scsi"
  }
  disks {
    disk_id = 33
  }

  custom_interfaces {
    bridge  = "vmbr0"
    ips {
      ip_name = "192.168.0.1"
    }
    ips {
      ip_name = "192.168.0.2"
    }
  }
  custom_interfaces {
    bridge   = "vmbr1"
    ips {
      ippool = 6
      ip_count = 1
    }
  }

  vxlan {
      id          = 1
      ipnet       = 6
      ipv4_number = 1
  }
  vxlan {
      id          = 1
      ipnet       = 7
      ipv4_number = 1
  }
  vxlan {
      id          = 2
      ipnet       = 74
      ipv4_number = 1
  }

  firewall_rules {
    direction = "in" 
    ports = "80"
  }
  firewall_rules {
    direction = "out" 
    ports = "443"
  }
  firewall_rules {
    direction = "in" 
    ports = "444-450"
  }

  recipes {
    recipe = 3
    recipe_params { 
      name = "USERNAME"
      value = "admin"
    }
    recipe_params { 
      name = "SSH_PUBLIC_KEY"
      value = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA..." 
    }
  }
}

resource "vmmanager6_vm_qemu" "with_preset" {
  name     = "vm-02"
  domain   = "vm-02.example.com"
  os       = 1
  password = "ChangeMe123!"
  preset   = 6
}