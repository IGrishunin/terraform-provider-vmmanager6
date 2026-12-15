## 2026-12-15

* Add `efi_boot` attribute to `vmmanager6_vm_qemu`: select UEFI or Legacy BIOS boot mode; the mode can also be changed on an existing VM (via host resource edit)
* Add `gpu_passthrough_count` attribute to `vmmanager6_vm_qemu`: pass GPUs through to a VM at creation (changing it forces a new VM)

## 2026-12-14

* Add support for multiple manual IPs per interface: new `ips` block inside `custom_interfaces`
* Custom interfaces are now created and populated with IPs after the VM is created (a single manual IP per interface is a platform limitation at VM creation)
* Fixed pool IP change detection in custom interfaces (API fields `ippool` and `host.interface`)

## 2022-07-26

* Add preset selection

## 2022-05-06

* Add cpu mode selection

## 2022-05-04

* Add support for custom interfaces 
* Add VxLAN resource
* Add support for vxlan only VMs

## 2022-04-29

* Network change
* Qemu domain change
* Account resource
* Add recipes with params
* Add SSH public keys to account resource

## 2022-04-28
* Add pools edit

## 2022-04-27

* Add delete for Qemu VM
* Add update for Qemu VM
* Add network & pool resource creation & delete

## 2022-04-19 

* Trying to adapt Proxmox "github.com/Telmate/terraform-provider-proxmox" provider
