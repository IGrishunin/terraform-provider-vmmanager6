resource "vmmanager6_vm_qemu" "example" {
  name          = "web-01"
  domain        = "web-01.example.com"
  desc          = "Web server"
  os            = 1                    
  account       = 100000                   
  cluster       = 1
  cores         = 2
  memory        = 4096                      
  cpu_mode      = "default"
  anti_spoofing = false
  efi_boot      = false
  password      = "ChangeMe123!"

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
    ippool   = 6
    ip_count = 2
  }

  vxlan = [
    {
      id          = 1
      ipnet       = 6
      ipv4_number = 1
    },
    {
      id          = 1
      ipnet       = 7
      ipv4_number =1
    },
    {
      id          = 2
      ipnet       = 74
      ipv4_number = 1
    },
  ]

  recipes = [
    {
      recipe = 3
      recipe_params = [
        { name = "USERNAME", value = "admin" },
        { name = "SSH_PUBLIC_KEY", value = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA..." },
      ]
    }
  ]
}

resource "vmmanager6_vm_qemu" "with_preset" {
  name     = "db-01"
  domain   = "db-01.example.com"
  os       = 1
  password = "ChangeMe123!"
  preset   = 6
}