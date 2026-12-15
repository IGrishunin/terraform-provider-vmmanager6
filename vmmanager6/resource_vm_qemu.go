package vmmanager6

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	vm6api "github.com/usaafko/vmmanager6-api-go"
	// "github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// using a global variable here so that we have an internally accessible
// way to look into our own resource definition. Useful for dynamically doing typecasts
// so that we can print (debug) our ResourceData constructs
var thisResource *schema.Resource

func resourceVmQemu() *schema.Resource {
	thisResource = &schema.Resource{
		Create:        resourceVmQemuCreate,
		Read:          resourceVmQemuRead,
		UpdateContext: resourceVmQemuUpdate,
		Delete:        resourceVmQemuDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The VM name",
			},
			"desc": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return strings.TrimSpace(old) == strings.TrimSpace(new)
				},
				Default:     "",
				Description: "The VM description",
			},
			"cores": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				//Default:     1,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("preset").(int) > 0
				},
				Description: "Number of vCPU's for VM",
			},
			"memory": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				//Default:     512,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("preset").(int) > 0
				},
				Description: "RAM Size of VM in Megabytes",
			},
			"disks": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "List of disks for the VM. Overrides the deprecated 'disk' parameter.",
				Computed:    true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("preset").(int) > 0
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"size_mib": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"storage": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"boot_order": {
							Type:        schema.TypeInt,
							Optional:    true,
							Computed:    true,
							Description: "Boot order. Auto-assigned by position if not set",
						},
						"tags": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeInt},
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Optional:    true,
							Description: "Disk name. Auto-generated if not set.",
						},
						"expand_part": {
							Type:     schema.TypeString,
							Optional: true,
							//Computed:    true,
							Description: "Partition to expand when resizing",
						},
						"bus": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "Disk bus: virtio, scsi, ide, sata",
						},
						"disk_id": {
							Type:        schema.TypeInt,
							Optional:    true,
							Computed:    true,
							Description: "Disk ID. If set, attaches existing disk instead of creating new",
						},
						"is_main": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "Set as main (boot) disk",
						},
					},
				},
			},
			"preset": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Computed:    true,
				Description: "id of VM preset. Preset will overwrite your cpu/mem/disk settings",
			},
			"disk_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Internal variable. Main disk ID of VM",
			},
			"cluster": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     1,
				ForceNew:    true,
				Description: "VMmanager 6 cluster id",
			},
			"node": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "VMmanager 6 node id",
			},
			"account": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     100000,
				Description: "VMmanager user id",
			},
			"domain": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Domain for VM's ip addresses and hostname",
			},
			"password": {
				Type:      schema.TypeString,
				Required:  true,
				Sensitive: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return new == "**********"
				},
				Description: "Password for VM",
			},
			"os": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "VMmanager 6 template id",
			},
			"cpu_mode": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Cpu mode. Can be default, host-model, host-passthrough. Managed by preset when preset is set",
				ValidateFunc: validation.StringInSlice([]string{
					"default",
					"host-model",
					"host-passthrough",
				}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("preset").(int) > 0
				},
			},
			"anti_spoofing": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Anti spoofing",
			},
			"ipv4_number": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Number of ipv4 addresses",
			},
			"ipv4_pools": {
				Type:        schema.TypeList,
				Optional:    true,
				ForceNew:    true,
				Description: "VMmanager ip pools, to use for ip assignment",
				Elem: &schema.Schema{
					Type: schema.TypeInt,
				},
			},
			"custom_interfaces": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Additional network interfaces. When not set, the platform-created interface is kept as-is",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bridge":   {Type: schema.TypeString, Optional: true, Default: "vmbr0"},
						"ippool":   {Type: schema.TypeInt, Optional: true},
						"ip_count": {Type: schema.TypeInt, Optional: true, Default: 1},
						"iface_id": {Type: schema.TypeInt, Computed: true, Description: "Internal. VMmanager iface id"},
						"ips": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							Description: "Manual IP addresses (ip_name) issued to this interface. Any number of addresses is allowed",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ip_name": {Type: schema.TypeString, Required: true, Description: "IP address to assign to the interface"},
								},
							},
						},
					},
				},
			},
			"vxlan": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Use vxlan to create VM in local network without public ips, or mix it with custom_interfaces",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "id of VxLAN",
						},
						"ipnet": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "id of network inside VxLAN",
						},
						"ipv4_number": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "How many ips from VxLAN needed",
							Default:     1,
						},
					},
				},
			},
			"ip_addresses": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Internal. List of vms ip addresses",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"domain": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"family": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"netid": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"gateway": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"addr": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"mask": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"recipes": {
				Type:        schema.TypeList,
				Optional:    true,
				ForceNew:    true,
				Description: "Array of recipes and params",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"recipe": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "id of recipe",
							ForceNew:    true,
						},
						"recipe_params": {
							Type:        schema.TypeList,
							Optional:    true,
							Description: "Array of recipe params",
							ForceNew:    true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "param name",
										ForceNew:    true,
									},
									"value": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "param value",
										ForceNew:    true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
	return thisResource
}

func resourceVmQemuCreate(d *schema.ResourceData, meta interface{}) error {
	// create a logger for this function
	logger, _ := CreateSubLogger("resource_vm_create")

	// DEBUG print out the create request
	flatValue, _ := resourceDataToFlatValues(d, thisResource)
	jsonString, _ := json.Marshal(flatValue)

	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()
	client := pconf.Client

	// Collect pools from config
	ipv4_pools := d.Get("ipv4_pools").([]interface{})
	var ipv4_pools_int []int
	for _, ippool := range ipv4_pools {
		ipv4_pools_int = append(ipv4_pools_int, ippool.(int))
	}

	var apiDisks []vm6api.DiskConfig
	var attachDisks []map[string]interface{}

	preset := d.Get("preset").(int)
	if preset == 0 {
		for i, raw := range d.Get("disks").([]interface{}) {
			diskMap := raw.(map[string]interface{})

			if diskMap["disk_id"].(int) != 0 {
				attachDisks = append(attachDisks, diskMap)
				continue
			}

			var tags []int
			if rawTags, ok := diskMap["tags"].([]interface{}); ok {
				for _, t := range rawTags {
					tags = append(tags, t.(int))
				}
			}
			bootOrder := diskMap["boot_order"].(int)
			if bootOrder == 0 {
				bootOrder = i + 1
			}
			bus := diskMap["bus"].(string)
			if bus == "virtio" {
				bus = ""
			}
			apiDisks = append(apiDisks, vm6api.DiskConfig{
				SizeMib:    diskMap["size_mib"].(int),
				Storage:    diskMap["storage"].(int),
				BootOrder:  bootOrder,
				Tags:       tags,
				Name:       diskMap["name"].(string),
				ExpandPart: diskMap["expand_part"].(string),
				Bus:        bus,
			})
		}
	}

	if len(apiDisks) == 0 && d.Get("preset").(int) == 0 {
		return fmt.Errorf("at least one new disk (or preset) is required to create a VM")
	}

	// Collect recipes from config
	recipes_config := d.Get("recipes").([]interface{})
	var recipes_api []vm6api.RecipeConfig

	j, err := json.Marshal(recipes_config)
	err = json.Unmarshal(j, &recipes_api)
	if err != nil {
		return err
	}

	cores := d.Get("cores").(int)
	memory := d.Get("memory").(int)
	cpuMode := d.Get("cpu_mode").(string)
	if preset == 0 {
		if cores == 0 {
			cores = 1
		}
		if memory == 0 {
			memory = 512
		}
		if cpuMode == "" {
			cpuMode = "default"
		}
	}

	// Дополнительные интерфейсы. Нативно при создании ВМ задаём:
	// bridge и либо пул (ippool/ip_count), либо первый ручной адрес (ip_name), либо no_ip.
	// Остальные ручные адреса выдаём после создания через /host/{id}/ip,
	// т.к. несколько ip_name на один интерфейс при создании платформа не принимает.
	ciList := d.Get("custom_interfaces").([]interface{})
	apiCi := make([]interface{}, 0, len(ciList))
	type ciPostAdd struct {
		m     map[string]interface{}
		addrs []string
	}
	var ciPosts []ciPostAdd
	for _, raw := range ciList {
		m := raw.(map[string]interface{})
		entry := map[string]interface{}{"bridge": m["bridge"].(string)}
		addrs := extractIpNames(m["ips"].([]interface{}))
		pool := m["ippool"].(int)
		switch {
		case pool > 0:
			cnt := m["ip_count"].(int)
			if cnt <= 0 {
				cnt = 1
			}
			entry["ippool"] = pool
			entry["ip_count"] = cnt
			if len(addrs) > 0 {
				ciPosts = append(ciPosts, ciPostAdd{m: m, addrs: addrs})
			}
		case len(addrs) > 0:
			entry["ip_name"] = addrs[0]
			if len(addrs) > 1 {
				ciPosts = append(ciPosts, ciPostAdd{m: m, addrs: addrs[1:]})
			}
		default:
			entry["no_ip"] = true
		}
		apiCi = append(apiCi, entry)
	}

	config := vm6api.ConfigNewQemu{
		Name:          d.Get("name").(string),
		Description:   d.Get("desc").(string),
		Memory:        memory,
		QemuCores:     cores,
		Disks:         apiDisks,
		Cluster:       d.Get("cluster").(int),
		Node:          d.Get("node").(int),
		Account:       d.Get("account").(int),
		Domain:        d.Get("domain").(string),
		Password:      d.Get("password").(string),
		IPv4:          d.Get("ipv4_number").(int),
		Os:            d.Get("os").(int),
		Anti_spoofing: d.Get("anti_spoofing").(bool),
		//CpuMode:          d.Get("cpu_mode").(string),
		CpuMode:   cpuMode,
		Preset:    d.Get("preset").(int),
		IPv4Pools: ipv4_pools_int,
		Recipes:   recipes_api,
		// Интерфейсы создаются платформой из этого payload;
		// дополнительные IP выдаются после создания ВМ (см. ниже)
		CustomInterfaces: apiCi,
		Vxlans:           d.Get("vxlan").([]interface{}),
	}
	vmid, err := config.CreateVm(client)
	if err != nil {
		return err
	}
	d.SetId(fmt.Sprint(vmid))
	if len(attachDisks) > 0 {
		vmr := vm6api.NewVmRef(vmid)
		for _, dm := range attachDisks {
			id := dm["disk_id"].(int)
			bus := dm["bus"].(string)
			if bus == "" {
				bus = "virtio"
			}
			if err := client.LinkVmDisk(vmr, id, bus, dm["is_main"].(bool)); err != nil {
				return fmt.Errorf("error attaching disk %d to VM %d: %v", id, vmid, err)
			}
		}
	}

	disksCfg := d.Get("disks").([]interface{})
	mainIdx, mainCount := -1, 0
	for i, raw := range disksCfg {
		if raw.(map[string]interface{})["is_main"].(bool) {
			mainCount++
			if mainIdx == -1 {
				mainIdx = i
			}
		}
	}
	if mainCount > 1 {
		return fmt.Errorf("only one disk can have is_main = true")
	}
	if mainIdx >= 0 {
		vmr := vm6api.NewVmRef(vmid)
		realDisks, err := client.GetVmDisks(vmr)
		if err != nil {
			return err
		}
		dm := disksCfg[mainIdx].(map[string]interface{})
		wantName := dm["name"].(string)
		wantBoot := dm["boot_order"].(int)
		if wantBoot == 0 {
			wantBoot = mainIdx + 1
		}

		target := 0
		if wantName != "" {
			for _, rd := range realDisks {
				if rd.Name == wantName {
					target = rd.Id
					break
				}
			}
		}
		if target == 0 {
			for _, rd := range realDisks {
				if rd.BootOrder == wantBoot {
					target = rd.Id
					break
				}
			}
		}
		if target == 0 {
			return fmt.Errorf("can't resolve disk for is_main on VM %d (name=%q, boot_order=%d)", vmid, wantName, wantBoot)
		}
		if err := client.SetMainDisk(vmr, target); err != nil {
			return err
		}
	}

	// Донастройка интерфейсов после создания ВМ: выдаём остальные ручные IP
	vmIfaceRef := vm6api.NewVmRef(vmid)
	if len(ciPosts) > 0 {
		realIfaces, err := client.GetVmIfaces(vmIfaceRef)
		if err != nil {
			return err
		}
		records, err := getVmIpRecords(client, vmIfaceRef)
		if err != nil {
			return err
		}
		poolByIface := map[int]int{}
		for _, rec := range records {
			if id := ipRecordIfaceId(rec); id != 0 {
				if pool := ipRecordPoolId(rec); pool > 0 {
					if _, ok := poolByIface[id]; !ok {
						poolByIface[id] = pool
					}
				}
			}
		}
		used := map[int]bool{}
		for _, post := range ciPosts {
			addrs := extractIpNames(post.m["ips"].([]interface{}))
			pool := post.m["ippool"].(int)
			var target *vm6api.HostIface
			if pool == 0 && len(addrs) > 0 {
				// ручной режим: первый адрес уже выдан платформой — находим интерфейс по нему
				for i := range realIfaces {
					ri := realIfaces[i]
					if ri.NetworkType == "vxlan" || used[ri.Id] {
						continue
					}
					if contains(ri.Ip, addrs[0]) {
						target = &realIfaces[i]
						break
					}
				}
			} else {
				// пул: находим первый ещё не занятый интерфейс с адресами из этого пула
				for i := range realIfaces {
					ri := realIfaces[i]
					if ri.NetworkType == "vxlan" || used[ri.Id] {
						continue
					}
					if poolByIface[ri.Id] == pool {
						target = &realIfaces[i]
						break
					}
				}
			}
			if target == nil {
				return fmt.Errorf("can't find created interface for custom_interfaces entry (bridge %q)", post.m["bridge"].(string))
			}
			used[target.Id] = true
			for _, addr := range post.addrs {
				if err := addIfaceManualIp(client, vmIfaceRef, target.Id, target.IsMainNetwork, addr); err != nil {
					return err
				}
			}
		}
	}
	if len(ciList) > 0 {
		// PTR-записи для всех адресов ВМ, включая добавленные вручную
		domain := d.Get("domain").(string)
		ipconfig, err := vm6api.NewConfigQemuIpsFromApi(vmIfaceRef, client)
		if err != nil {
			return err
		}
		for _, ip := range ipconfig {
			if err := client.UpdatePtr(ip.Id, domain); err != nil {
				return err
			}
		}
	}

	logger.Debug().Int("vmid", vmid).Msgf("Finished VM read resulting in data: '%+v'", string(jsonString))
	err = _resourceVmQemuRead(d, meta)
	if err != nil {
		return err
	}

	log.Print("[DEBUG][QemuVmCreate] vm creation done!")
	return nil
}

func resourceVmQemuUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()
	logger, _ := CreateSubLogger("resource_vm_update")

	client := pconf.Client
	vmID, err := strconv.Atoi(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	vmr := vm6api.NewVmRef(vmID)
	logger.Info().Int("vmid", vmID).Msg("Starting update of the VM resource")

	_, err = client.GetVmInfo(vmr)
	if err != nil {
		return diag.FromErr(err)
	}

	if d.HasChange("disks") {
		_, newRaw := d.GetChange("disks")
		newList := newRaw.([]interface{})

		realDisks, err := client.GetVmDisks(vmr)
		if err != nil {
			return diag.FromErr(err)
		}
		byId := map[int]vm6api.DiskInfo{}
		for _, rd := range realDisks {
			byId[rd.Id] = rd
		}

		// заранее собираем желаемые id
		desired := map[int]bool{}
		for _, raw := range newList {
			m := raw.(map[string]interface{})
			if id := m["disk_id"].(int); id != 0 {
				desired[id] = true
			}
		}

		for id, rd := range byId {
			if !desired[id] && rd.IsMain {
				return diag.Errorf("can't remove disk %d from VM %d: it is the main (boot) disk, detaching it is not allowed", id, vmID)
			}
		}

		diskRecreated := false
		for _, raw := range newList {
			newM := raw.(map[string]interface{})
			diskId := newM["disk_id"].(int)

			// новый диск
			if diskId == 0 {
				size := newM["size_mib"].(int)
				if size <= 0 {
					return diag.Errorf("size_mib must be > 0 for a new disk; to attach an existing one, set disk_id")
				}
				params := map[string]interface{}{"size_mib": size}
				if n := newM["name"].(string); n != "" {
					params["name"] = n
				}
				if s := newM["storage"].(int); s > 0 {
					params["storage"] = s
				}
				if p := newM["expand_part"].(string); p != "" {
					params["expand_part"] = p
				}
				if b := newM["bus"].(string); b != "" {
					params["bus"] = b
				}
				newId, err := client.CreateVmDisk(vmr, d.Get("node").(int), d.Get("account").(int), params)
				if err != nil {
					return diag.FromErr(err)
				}
				newM["disk_id"] = newId
				diskRecreated = true
				continue
			}

			// диск с заданным id, но ещё не подключён
			if _, ok := byId[diskId]; !ok {
				bus := newM["bus"].(string)
				if bus == "" {
					bus = "virtio"
				}
				if err := client.LinkVmDisk(vmr, diskId, bus, newM["is_main"].(bool)); err != nil {
					return diag.FromErr(err)
				}
				desired[diskId] = true
				diskRecreated = true
				continue
			}

			// уже подключён — обычное редактирование
			desired[diskId] = true
			rd := byId[diskId]

			editParams := map[string]interface{}{}

			// resize (только увеличение, live)
			newSize := newM["size_mib"].(int)
			if newSize < rd.SizeMib {
				if rd.IsMain {
					return diag.Errorf("can't shrink main (boot) disk %d: recreating it would destroy the VM OS", diskId)
				}
				if err := client.DeleteVmDisk(vmr, diskId); err != nil {
					return diag.FromErr(err)
				}
				params := map[string]interface{}{"size_mib": newSize}
				if n := newM["name"].(string); n != "" {
					params["name"] = n
				}
				if s := newM["storage"].(int); s > 0 {
					params["storage"] = s
				}
				if p := newM["expand_part"].(string); p != "" {
					params["expand_part"] = p
				}
				if b := newM["bus"].(string); b != "" {
					params["bus"] = b
				}
				newId, err := client.CreateVmDisk(vmr, d.Get("node").(int), d.Get("account").(int), params)
				if err != nil {
					return diag.FromErr(err)
				}
				newM["disk_id"] = newId
				diskRecreated = true
				continue
			}
			if newSize != rd.SizeMib {
				editParams["size_mib"] = newSize
				editParams["live_resize"] = true
			}

			// expand_part (в т.ч. очистка — поле nullable)
			if p := newM["expand_part"].(string); p != rd.ExpandPart {
				if p == "" {
					editParams["expand_part"] = nil
				} else {
					editParams["expand_part"] = p
				}
			}

			// bus — через подключение
			newBus := newM["bus"].(string)
			if newBus != "" && newBus != rd.Bus {
				if err := client.LinkVmDisk(vmr, diskId, newBus, rd.IsMain); err != nil {
					return diag.FromErr(err)
				}
			}

			// rename
			newName := newM["name"].(string)
			if newName != "" && newName != rd.Name {
				editParams["name"] = newName
			}

			if newM["is_main"].(bool) && !rd.IsMain {
				if err := client.SetMainDisk(vmr, diskId); err != nil {
					return diag.FromErr(err)
				}
			}

			if len(editParams) > 0 {
				if err := client.EditVmDisk(diskId, editParams); err != nil {
					return diag.FromErr(err)
				}
			}
		}

		for id := range byId {
			if !desired[id] {
				if err := client.DeleteVmDisk(vmr, id); err != nil { // было client.DeleteVmDisk(id)
					return diag.FromErr(err)
				}
			}
		}

		var order []map[string]interface{}
		orderChanged := false

		for i, raw := range newList {
			m := raw.(map[string]interface{})
			id := m["disk_id"].(int)
			if id == 0 {
				continue
			}
			want := m["boot_order"].(int)
			if want == 0 {
				want = i + 1
			}
			if rd, ok := byId[id]; ok && rd.BootOrder != want {
				orderChanged = true
			}
			order = append(order, map[string]interface{}{"id": id, "boot_order": want})
		}

		seenOrder := map[int]int{}
		for _, o := range order {
			pos := o["boot_order"].(int)
			id := o["id"].(int)
			if prevId, dup := seenOrder[pos]; dup {
				return diag.Errorf("duplicate boot_order %d: disks %d and %d", pos, prevId, id)
			}
			seenOrder[pos] = id
		}

		if diskRecreated {
			orderChanged = true
		}

		if orderChanged {
			if err := client.SetVmDiskOrder(vmr, order); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	// Основной диск
	if d.HasChange("disk_id") {
		newMainId := d.Get("disk_id").(int)
		if newMainId == 0 {
			return diag.Errorf("disk_id can't be 0: specify id of a disk attached to VM %d", vmID)
		}
		realDisks, err := client.GetVmDisks(vmr)
		if err != nil {
			return diag.FromErr(err)
		}
		var target *vm6api.DiskInfo
		for i := range realDisks {
			if realDisks[i].Id == newMainId {
				target = &realDisks[i]
				break
			}
		}
		if target == nil {
			return diag.Errorf("disk %d is not attached to VM %d", newMainId, vmID)
		}
		if !target.IsMain {
			logger.Debug().Int("vmid", vmID).Int("disk_id", newMainId).Msg("setting main disk")
			if err := client.SetMainDisk(vmr, newMainId); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("custom_interfaces") {
		oldRaw, newRaw := d.GetChange("custom_interfaces")
		oldList, newList := oldRaw.([]interface{}), newRaw.([]interface{})

		realIfaces, err := client.GetVmIfaces(vmr)
		if err != nil {
			return diag.FromErr(err)
		}
		byId := map[int]vm6api.HostIface{}
		for _, ri := range realIfaces {
			if ri.NetworkType != "vxlan" {
				byId[ri.Id] = ri
			}
		}

		// Мапа старых интерфейсов по iface_id
		oldById := map[int]map[string]interface{}{}
		for _, raw := range oldList {
			m := raw.(map[string]interface{})
			if id := m["iface_id"].(int); id != 0 {
				oldById[id] = m
			}
		}

		desired := map[int]bool{}
		ipChangedAny := false

		for _, raw := range newList {
			newM := raw.(map[string]interface{})
			ifaceId := newM["iface_id"].(int)

			// Новый интерфейс
			if ifaceId == 0 {
				newId, err := createCustomIfaceWithIps(client, vmr, newM)
				if err != nil {
					return diag.FromErr(err)
				}
				newM["iface_id"] = newId

				ipChangedAny = true
				continue
			}

			// Существующий интерфейс
			desired[ifaceId] = true
			ri, ok := byId[ifaceId]
			if !ok {
				return diag.Errorf("iface %d not found on VM %d", ifaceId, vmID)
			}

			oldM := oldById[ifaceId]
			if oldM == nil {
				continue
			}

			// Изменение бриджа
			if newM["bridge"].(string) != oldM["bridge"].(string) {
				bridgeId, err := client.BridgeIdByName(vmr, newM["bridge"].(string))
				if err != nil {
					return diag.FromErr(err)
				}
				if err := client.UpdateVmIfaceBridge(vmr, ifaceId, bridgeId); err != nil {
					return diag.FromErr(err)
				}
			}

			// Изменение пула
			if newM["ippool"].(int) != oldM["ippool"].(int) ||
				newM["ip_count"].(int) != oldM["ip_count"].(int) {
				records, err := getVmIpRecords(client, vmr)
				if err != nil {
					return diag.FromErr(err)
				}
				// Ручные адреса из конфига в API тоже помечены ippool'ом —
				// исключаем их из удаления.
				manualNew := extractIpNames(newM["ips"].([]interface{}))
				for _, rec := range records {
					if ipRecordIfaceId(rec) == ifaceId &&
						ipRecordPoolId(rec) > 0 &&
						!contains(manualNew, ipRecordAddr(rec)) {
						if err := client.DeleteIp(ipRecordId(rec)); err != nil {
							return diag.FromErr(err)
						}
					}
				}

				if pool := newM["ippool"].(int); pool > 0 {
					if err := addIfacePoolIps(client, vmr, ifaceId, ri.IsMainNetwork, pool, newM["ip_count"].(int)); err != nil {
						return diag.FromErr(err)
					}
				}
				ipChangedAny = true
			}

			// Изменение ручных IP (список ips)
			oldIps := extractIpNames(oldM["ips"].([]interface{}))
			newIps := extractIpNames(newM["ips"].([]interface{}))

			// Добавить новые
			for _, ip := range newIps {
				if !contains(oldIps, ip) {
					if err := addIfaceManualIp(client, vmr, ifaceId, ri.IsMainNetwork, ip); err != nil {
						return diag.FromErr(err)
					}
					ipChangedAny = true
				}
			}

			// Удалить снятые с конфигурации адреса
			for _, ip := range oldIps {
				if contains(newIps, ip) {
					continue
				}
				// Найти id этой IP-записи
				records, err := getVmIpRecords(client, vmr)
				if err != nil {
					return diag.FromErr(err)
				}
				for _, rec := range records {
					if ipRecordIfaceId(rec) == ifaceId && ipRecordAddr(rec) == ip {
						if err := client.DeleteIp(ipRecordId(rec)); err != nil {
							return diag.FromErr(err)
						}
						ipChangedAny = true
						break
					}
				}
			}
		}

		// Удалить интерфейсы, которых нет в новом конфиге
		for id := range byId {
			if !desired[id] {
				// интерфейс по умолчанию, созданный платформой и не описанный
				// в custom_interfaces, не управляется terraform — не трогаем
				if ri, ok := byId[id]; ok && ri.IsMainNetwork {
					if _, managed := oldById[id]; !managed {
						continue
					}
				}
				if err := client.DeleteVmIface(vmr, id); err != nil {
					return diag.FromErr(err)
				}
				ipChangedAny = true
			}
		}

		// Сохранить iface_id созданных интерфейсов в state
		if err := d.Set("custom_interfaces", newList); err != nil {
			return diag.FromErr(err)
		}

		// Обновить PTR и ip_addresses
		if ipChangedAny {
			ipconfig, err := vm6api.NewConfigQemuIpsFromApi(vmr, client)
			if err != nil {
				return diag.FromErr(err)
			}
			domain := d.Get("domain").(string)
			flat := make([]map[string]interface{}, 0, len(ipconfig))
			for _, ip := range ipconfig {
				if err := client.UpdatePtr(ip.Id, domain); err != nil {
					return diag.FromErr(err)
				}
				flat = append(flat, map[string]interface{}{
					"domain": domain, "family": ip.Family, "id": ip.Id, "netid": ip.NetId,
					"gateway": ip.Gateway, "addr": ip.Addr, "mask": ip.Mask,
				})
			}
			if err := d.Set("ip_addresses", flat); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("vxlan") {
		_, newRaw := d.GetChange("vxlan")
		newList := newRaw.([]interface{})

		netsCache := map[int]map[int]string{}
		for _, raw := range newList {
			m := raw.(map[string]interface{})
			vxID := m["id"].(int)
			ipnet := m["ipnet"].(int)
			nets, ok := netsCache[vxID]
			if !ok {
				var err error
				nets, err = client.GetVxlanIpnets(vxID)
				if err != nil {
					return diag.FromErr(err)
				}
				netsCache[vxID] = nets
			}
			if _, ok := nets[ipnet]; !ok {
				return diag.Errorf("ipnet %d does not belong to vxlan %d", ipnet, vxID)
			}
		}

		ifaces, err := client.GetVmIfaces(vmr)
		if err != nil {
			return diag.FromErr(err)
		}
		ipsInfo, err := client.GetVmIpsInfo(vmr)
		if err != nil {
			return diag.FromErr(err)
		}

		// один интерфейс на VXLAN
		ifaceByVxlan := map[int]vm6api.HostIface{}
		for _, ri := range ifaces {
			if ri.NetworkType == "vxlan" {
				ifaceByVxlan[ri.Vxlan] = ri
			}
		}

		// ipnet -> vxlan (по данным самих VXLAN)
		vxlanByIpnet := map[int]int{}
		for vxID := range ifaceByVxlan {
			nets, err := client.GetVxlanIpnets(vxID)
			if err != nil {
				return diag.FromErr(err)
			}
			for ipnet := range nets {
				vxlanByIpnet[ipnet] = vxID
			}
		}

		// id записей IP по подсетям — без сравнения адресов
		idsByIpnet := map[int][]int{}
		for _, raw := range ipsInfo {
			mm, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			nid, _ := mm["network"].(float64)
			id, _ := mm["id"].(float64)
			idsByIpnet[int(nid)] = append(idsByIpnet[int(nid)], int(id))
		}

		haveByKey := map[vxlanKey]int{}
		for ipnet, ids := range idsByIpnet {
			if vxID, ok := vxlanByIpnet[ipnet]; ok {
				haveByKey[vxlanKey{vxID, ipnet}] = len(ids)
			}
		}

		desiredKeys := map[vxlanKey]bool{}
		desiredVxlan := map[int]bool{}

		for _, raw := range newList {
			m := raw.(map[string]interface{})
			vxID := m["id"].(int)
			ipnet := m["ipnet"].(int)
			want := m["ipv4_number"].(int)
			key := vxlanKey{vxID, ipnet}
			desiredKeys[key] = true
			desiredVxlan[vxID] = true

			have := haveByKey[key]
			if want == have {
				continue
			}

			if _, exists := ifaceByVxlan[vxID]; !exists {
				newId, err := client.CreateVmIface(vmr, map[string]interface{}{
					"vxlan": map[string]interface{}{
						"id": vxID, "ipnet": ipnet, "ipv4_number": want,
					},
				})
				if err != nil {
					return diag.FromErr(err)
				}
				ifaceByVxlan[vxID] = vm6api.HostIface{Id: newId, Vxlan: vxID}
				vxlanByIpnet[ipnet] = vxID
				haveByKey[key] = want
				continue
			}

			if want > have {
				if err := client.AddVmIp(vmr, map[string]interface{}{
					"vxlan": []map[string]interface{}{
						{"id": vxID, "ipnet": ipnet, "ipv4_number": want - have},
					},
				}); err != nil {
					return diag.FromErr(err)
				}
			} else {
				ids := idsByIpnet[ipnet]
				if want < len(ids) {
					for _, id := range ids[want:] {
						if err := client.DeleteIp(id); err != nil {
							return diag.FromErr(err)
						}
					}
				}
			}
		}

		// подсети, убранные из конфига — снять адреса, интерфейс оставить
		for key, cnt := range haveByKey {
			if desiredKeys[key] || cnt == 0 || !desiredVxlan[key.Vxlan] {
				continue
			}
			for _, id := range idsByIpnet[key.IpNet] {
				if err := client.DeleteIp(id); err != nil {
					return diag.FromErr(err)
				}
			}
		}

		// VXLAN, убранные целиком — отключить интерфейс
		for vxID, ri := range ifaceByVxlan {
			if !desiredVxlan[vxID] {
				if err := client.DeleteVmIface(vmr, ri.Id); err != nil {
					return diag.FromErr(err)
				}
			}
		}

		ipconfig, err := vm6api.NewConfigQemuIpsFromApi(vmr, client)
		if err != nil {
			return diag.FromErr(err)
		}
		flat := make([]map[string]interface{}, 0, len(ipconfig))
		for _, ip := range ipconfig {
			flat = append(flat, map[string]interface{}{
				"domain": ip.Domain, "family": ip.Family, "id": ip.Id, "netid": ip.NetId,
				"gateway": ip.Gateway, "addr": ip.Addr, "mask": ip.Mask,
			})
		}
		if err := d.Set("ip_addresses", flat); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChanges("cores", "memory", "cpu_mode", "anti_spoofing") {
		config := vm6api.ResourcesQemu{
			Cores:        d.Get("cores").(int),
			Memory:       d.Get("memory").(int),
			CpuMode:      d.Get("cpu_mode").(string),
			AntiSpoofing: d.Get("anti_spoofing").(bool),
		}
		logger.Debug().Int("vmid", vmID).Msgf("Updating VM resources: %+v", config)
		if err := config.UpdateResources(vmr, client); err != nil {
			return diag.FromErr(err)
		}
	}
	// 2. VM settings
	if d.HasChange("name") {
		newName := d.Get("name").(string)
		logger.Debug().Int("vmid", vmID).Msgf("Renaming VM to %s", newName)
		if err := client.RenameVm(vmr, newName); err != nil {
			return diag.FromErr(err)
		}
	}
	// Описание — отдельная операция comment
	if d.HasChange("desc") {
		if err := client.SetVmComment(vmr, d.Get("desc").(string)); err != nil {
			return diag.FromErr(err)
		}
	}
	// 3. Change OS
	if d.HasChange("os") {
		config := vm6api.ReinstallOS{
			Id:        d.Get("os").(int),
			Password:  d.Get("password").(string),
			EmailMode: "saas_only",
		}
		logger.Debug().Int("vmid", vmID).Msgf("Updating VM with the following configuration: %+v", config)
		err = config.ReinstallOS(vmr, client)
		if err != nil {
			return diag.FromErr(err)
		}
	}
	// 4. Change password
	if d.HasChange("password") {
		newPass := d.Get("password").(string)
		logger.Debug().Int("vmid", vmID).Msg("Updating VM password")
		if err := client.ChangePassword(vmr, newPass); err != nil {
			// пароль не применился — возвращаем в state прежнее значение
			oldPass, _ := d.GetChange("password")
			if setErr := d.Set("password", oldPass); setErr != nil {
				return diag.FromErr(setErr)
			}
			return diag.Errorf("can't change password on VM %d: %v (requires qemu-guest-agent running inside the VM)", vmID, err)
		}
	}
	// 5. Owner
	if d.HasChange("account") {
		logger.Debug().Int("vmid", vmID).Msgf("Updating VM owner %v", d.Get("account").(int))
		err = client.ChangeOwner(vmr, d.Get("account").(int))
		if err != nil {
			return diag.FromErr(err)
		}
	}
	// 7. Domain
	if d.HasChange("domain") {
		vmIps := d.Get("ip_addresses").([]interface{})
		flatIpConfig := make([]map[string]interface{}, 0, 1)
		newdomain := d.Get("domain").(string)
		for _, vmIp := range vmIps {
			thisIp := vmIp.(map[string]interface{})
			vmIpId := thisIp["id"].(int)
			// change ptr for that ip
			err = client.UpdatePtr(vmIpId, newdomain)
			if err != nil {
				return diag.FromErr(err)
			}
			thisIp["domain"] = newdomain
			flatIpConfig = append(flatIpConfig, thisIp)
		}
		d.Set("ip_addresses", flatIpConfig)
	}
	var diags diag.Diagnostics
	return diags
}

func resourceVmQemuRead(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()

	return _resourceVmQemuRead(d, meta)
}

func resourceVmQemuDelete(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()

	client := pconf.Client
	vmID, err := strconv.Atoi(d.Id())
	if err != nil {
		return err
	}
	vmr := vm6api.NewVmRef(vmID)
	err = client.DeleteQemuVm(vmr)
	return err

}

type vxlanKey struct {
	Vxlan int
	IpNet int
}

func _resourceVmQemuRead(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	client := pconf.Client
	// create a logger for this function
	logger, _ := CreateSubLogger("resource_vm_read")

	vmID, err := strconv.Atoi(d.Id())
	if err != nil {
		return err
	}
	vmr := vm6api.NewVmRef(vmID)

	// Try to get information on the vm. If this call err's out
	// that indicates the VM does not exist. We indicate that to terraform
	// by calling a SetId("")
	_, err = client.GetVmInfo(vmr)
	if err != nil {
		d.SetId("")
		return nil
	}
	config, err := vm6api.NewConfigQemuFromApi(vmr, client)
	if err != nil {
		return err
	}

	vmState, err := client.GetVmState(vmr)
	log.Printf("[DEBUG] VM status: %s", vmState)

	if err == nil && vmState == "active" {
		log.Printf("[DEBUG] VM is running, cheking the IP")
	}

	if err != nil {
		return err
	}

	logger.Debug().Int("vmid", vmID).Msgf("[READ] Received Config from VMmanager6 API: %+v", config)

	d.Set("name", config.Name)
	d.Set("desc", config.Description)
	d.Set("memory", config.Memory)
	d.Set("cores", config.QemuCores)
	d.Set("cluster", config.Cluster.Id)
	d.Set("node", config.Node.Id)
	d.Set("account", config.Account.Id)
	d.Set("domain", config.Domain)
	d.Set("os", config.Os.Id)
	d.Set("disk_id", config.QemuDisks.Id)
	d.Set("anti_spoofing", config.AntiSpoofing)
	d.Set("cpu_mode", config.CpuMode)

	ipconfig, err := vm6api.NewConfigQemuIpsFromApi(vmr, client)
	if err != nil {
		return err
	}

	flatIpConfig := make([]map[string]interface{}, 0, 1)
	for _, thisip := range ipconfig {
		thisFlattenedIp := make(map[string]interface{})
		thisFlattenedIp["domain"] = thisip.Domain
		thisFlattenedIp["family"] = thisip.Family
		thisFlattenedIp["id"] = thisip.Id
		thisFlattenedIp["netid"] = thisip.NetId
		thisFlattenedIp["gateway"] = thisip.Gateway
		thisFlattenedIp["addr"] = thisip.Addr
		thisFlattenedIp["mask"] = thisip.Mask
		flatIpConfig = append(flatIpConfig, thisFlattenedIp)
	}
	if d.Set("ip_addresses", flatIpConfig); err != nil {
		return err
	}
	ifaces, err := client.GetVmIfaces(vmr)
	if err != nil {
		return err
	}
	var real []vm6api.HostIface
	for _, i := range ifaces {
		if i.NetworkType != "vxlan" {
			real = append(real, i)
		}
	}
	realById := map[int]vm6api.HostIface{}
	for _, ri := range real {
		realById[ri.Id] = ri
	}
	// Классификация IP-записей по интерфейсам: ручные адреса и адреса из пулов
	ipRecords, err := getVmIpRecords(client, vmr)
	if err != nil {
		return err
	}
	manualByIface := map[int][]string{}
	poolIdByIface := map[int]int{}
	poolCntByIface := map[int]int{}
	for _, rec := range ipRecords {
		recIfaceId := ipRecordIfaceId(rec)
		if recIfaceId == 0 {
			continue
		}
		if pool := ipRecordPoolId(rec); pool > 0 {
			poolCntByIface[recIfaceId]++
			if _, ok := poolIdByIface[recIfaceId]; !ok {
				poolIdByIface[recIfaceId] = pool
			}
		} else if addr := ipRecordAddr(rec); addr != "" {
			manualByIface[recIfaceId] = append(manualByIface[recIfaceId], addr)
		}
	}

	matched := map[int]bool{}

	ci := d.Get("custom_interfaces").([]interface{})
	hadEntries := len(ci) > 0
	for _, raw := range ci {
		m := raw.(map[string]interface{})

		var ri vm6api.HostIface
		found := false
		if id := m["iface_id"].(int); id != 0 {
			ri, found = realById[id] // матч по сохранённому id
		}
		if !found {
			// матч по совпадению списка ручных адресов
			wantAddrs := extractIpNames(m["ips"].([]interface{}))
			if len(wantAddrs) > 0 {
				for _, cand := range real {
					if matched[cand.Id] {
						continue
					}
					if equalStrings(manualByIface[cand.Id], wantAddrs) {
						ri, found = cand, true
						break
					}
				}
			}
		}
		if !found {
			// матч по пулу
			if pool := m["ippool"].(int); pool > 0 {
				for _, cand := range real {
					if matched[cand.Id] {
						continue
					}
					if poolIdByIface[cand.Id] == pool {
						ri, found = cand, true
						break
					}
				}
			}
		}
		if !found {
			// матч по имени бриджа
			for _, cand := range real {
				if !matched[cand.Id] && cand.Bridge == m["bridge"].(string) {
					ri, found = cand, true
					break
				}
			}
		}
		if !found {
			// fallback для импорта / первого read: первый свободный интерфейс
			for _, cand := range real {
				if !matched[cand.Id] {
					ri, found = cand, true
					break
				}
			}
		}
		if !found {
			// интерфейс удалён через UI
			m["iface_id"] = 0
			m["ippool"] = 0
			m["ip_count"] = 0
			m["ips"] = []interface{}{}
			continue
		}
		matched[ri.Id] = true
		m["iface_id"] = ri.Id
		m["bridge"] = ri.Bridge

		// VMmanager помечает ippool'ом ЛЮБОЙ адрес из диапазона пула,
		// в т.ч. выданный вручную через ip_name. Поэтому "ручность" адреса
		// определяем по конфигу (список ips), а не по полю ippool из API.
		wantManual := extractIpNames(m["ips"].([]interface{}))
		var manualAddrs []string
		poolCnt, poolId := 0, 0
		for _, rec := range ipRecords {
			if ipRecordIfaceId(rec) != ri.Id {
				continue
			}
			addr := ipRecordAddr(rec)
			p := ipRecordPoolId(rec)
			if p > 0 && poolId == 0 {
				poolId = p
			}
			switch {
			case contains(wantManual, addr):
				manualAddrs = append(manualAddrs, addr) // закреплён вручную
			case p > 0:
				poolCnt++ // выдан из пула автоматически
			case addr != "":
				manualAddrs = append(manualAddrs, addr) // вне пула (drift/UI)
			}
		}

		if poolCnt > 0 || m["ippool"].(int) > 0 {
			if poolId > 0 {
				m["ippool"] = poolId
			}
			m["ip_count"] = poolCnt
		}
		ips := make([]interface{}, 0, len(manualAddrs))
		for _, addr := range manualAddrs {
			ips = append(ips, map[string]interface{}{"ip_name": addr})
		}
		m["ips"] = ips
	}

	// интерфейсы, добавленные через UI: есть в API, но нет в конфиге
	for _, ri := range real {
		if matched[ri.Id] {
			continue
		}
		if ri.IsMainNetwork && hadEntries {
			// интерфейс по умолчанию, созданный платформой, не описан в конфиге
			// и не управляется terraform (защита от случайного удаления)
			continue
		}
		extra := map[string]interface{}{
			"iface_id": ri.Id,
			"bridge":   ri.Bridge,
			"ippool":   0,
			"ip_count": 0,
			"ips":      []interface{}{},
		}
		if poolId := poolIdByIface[ri.Id]; poolId > 0 {
			extra["ippool"] = poolId
			extra["ip_count"] = poolCntByIface[ri.Id]
		}
		for _, addr := range manualByIface[ri.Id] {
			extra["ips"] = append(extra["ips"].([]interface{}), map[string]interface{}{"ip_name": addr})
		}
		ci = append(ci, extra)
	}
	if err := d.Set("custom_interfaces", ci); err != nil {
		return err
	}
	ifaceByVxlan := map[int]vm6api.HostIface{}
	for _, ri := range ifaces {
		if ri.NetworkType == "vxlan" {
			ifaceByVxlan[ri.Vxlan] = ri
		}
	}

	vxlanByIpnet := map[int]int{}
	for vxID := range ifaceByVxlan {
		nets, err := client.GetVxlanIpnets(vxID)
		if err != nil {
			return err
		}
		for ipnet := range nets {
			vxlanByIpnet[ipnet] = vxID
		}
	}

	haveByKey := map[vxlanKey]int{}
	for _, ip := range ipconfig {
		if vxID, ok := vxlanByIpnet[ip.NetId]; ok {
			haveByKey[vxlanKey{vxID, ip.NetId}]++
		}
	}

	vs := d.Get("vxlan").([]interface{})
	seen := map[vxlanKey]bool{}
	cfgVxlan := map[int]bool{}
	for _, raw := range vs {
		m := raw.(map[string]interface{})
		key := vxlanKey{m["id"].(int), m["ipnet"].(int)}
		seen[key] = true
		cfgVxlan[m["id"].(int)] = true
		m["ipv4_number"] = haveByKey[key]
	}
	for key, cnt := range haveByKey {
		if seen[key] || cfgVxlan[key.Vxlan] {
			continue // эта VXLAN уже описана в конфиге — дубль не создаём
		}
		vs = append(vs, map[string]interface{}{
			"id": key.Vxlan, "ipnet": key.IpNet, "ipv4_number": cnt,
		})
	}
	if err := d.Set("vxlan", vs); err != nil {
		return err
	}
	realDisks, err := client.GetVmDisks(vmr)
	if err != nil {
		return err
	}
	diskById := map[int]vm6api.DiskInfo{}
	diskByBoot := map[int]vm6api.DiskInfo{}
	for _, rd := range realDisks {
		diskById[rd.Id] = rd
		diskByBoot[rd.BootOrder] = rd
	}
	matchedDisks := map[int]bool{}

	ds := d.Get("disks").([]interface{})
	for idx, raw := range ds {
		m := raw.(map[string]interface{})
		id := m["disk_id"].(int)

		var rd vm6api.DiskInfo
		found := false
		if id != 0 {
			rd, found = diskById[id]
		} else {
			want := m["boot_order"].(int)
			if want == 0 {
				want = idx + 1
			}
			rd, found = diskByBoot[want]
			if !found && idx < len(realDisks) {
				rd = realDisks[idx]
				found = true
			}
		}
		if !found {
			// диск удалён через UI — помечаем как новый
			m["disk_id"] = 0
			m["name"] = ""
			continue
		}
		matchedDisks[rd.Id] = true
		m["disk_id"] = rd.Id
		m["name"] = rd.Name
		m["size_mib"] = rd.SizeMib
		m["boot_order"] = rd.BootOrder
		m["bus"] = rd.Bus
		m["expand_part"] = rd.ExpandPart
		m["is_main"] = rd.IsMain
	}

	// диски, добавленные через UI: есть в API, но нет в конфиге
	for _, rd := range realDisks {
		if !matchedDisks[rd.Id] {
			var tags []interface{}
			for _, t := range rd.Tags {
				tags = append(tags, t)
			}
			ds = append(ds, map[string]interface{}{
				"disk_id":     rd.Id,
				"name":        rd.Name,
				"size_mib":    rd.SizeMib,
				"boot_order":  rd.BootOrder,
				"bus":         rd.Bus,
				"expand_part": rd.ExpandPart,
				"storage":     rd.Storage.Id,
				"tags":        tags,
				"is_main":     rd.IsMain,
			})
		}
	}
	if err := d.Set("disks", ds); err != nil {
		return err
	}

	// DEBUG print out the read result
	flatValue, _ := resourceDataToFlatValues(d, thisResource)
	jsonString, _ := json.Marshal(flatValue)
	logger.Debug().Int("vmid", vmID).Msgf("Finished VM read resulting in data: '%+v'", string(jsonString))

	return nil
}

// getVmIpRecords возвращает IP-записи ВМ в виде словарей.
// Отсутствие адресов у ВМ ошибкой не считается.
func getVmIpRecords(client *vm6api.Client, vmr *vm6api.VmRef) ([]map[string]interface{}, error) {
	raw, err := client.GetVmIpsInfo(vmr)
	if err != nil {
		if strings.Contains(err.Error(), "can't find ips") {
			return nil, nil
		}
		return nil, err
	}
	records := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		if m, ok := item.(map[string]interface{}); ok {
			records = append(records, m)
		}
	}
	return records, nil
}

// id интерфейса, к которому привязана IP-запись (в API это host.interface)
func ipRecordIfaceId(m map[string]interface{}) int {
	if host, ok := m["host"].(map[string]interface{}); ok {
		if id, ok := host["interface"].(float64); ok {
			return int(id)
		}
	}
	// запасной вариант для других версий API
	if id, ok := m["interface_id"].(float64); ok {
		return int(id)
	}
	return 0
}

// id пула, из которого выдан адрес (0 — ручной адрес)
func ipRecordPoolId(m map[string]interface{}) int {
	if id, ok := m["ippool"].(float64); ok {
		return int(id)
	}
	return 0
}

func ipRecordAddr(m map[string]interface{}) string {
	addr, _ := m["ip_addr"].(string)
	return addr
}

func ipRecordId(m map[string]interface{}) int {
	if id, ok := m["id"].(float64); ok {
		return int(id)
	}
	return 0
}

// cluster_interface для запросов AddVmIp: 0 — основная сеть кластера, 1 — вторая
func clusterIfFor(isMainNetwork bool) int {
	if isMainNetwork {
		return 0
	}
	return 1
}

// addIfaceManualIp добавляет один ручной IP (ip_name) на интерфейс
func addIfaceManualIp(client *vm6api.Client, vmr *vm6api.VmRef, ifaceId int, isMainNetwork bool, addr string) error {
	return client.AddVmIp(vmr, map[string]interface{}{
		"interfaces": []map[string]interface{}{
			{
				"cluster_interface": clusterIfFor(isMainNetwork),
				"host_interface":    ifaceId,
				"ip_name":           addr,
			},
		},
	})
}

// addIfacePoolIps выдаёт cnt адресов из пула на интерфейс
func addIfacePoolIps(client *vm6api.Client, vmr *vm6api.VmRef, ifaceId int, isMainNetwork bool, pool, cnt int) error {
	if cnt <= 0 {
		cnt = 1
	}
	return client.AddVmIp(vmr, map[string]interface{}{
		"interfaces": []map[string]interface{}{
			{
				"cluster_interface": clusterIfFor(isMainNetwork),
				"host_interface":    ifaceId,
				"ipv4_number":       cnt,
				"ipv4_pool":         []int{pool},
			},
		},
	})
}

// createCustomIfaceWithIps создаёт интерфейс без IP и выдаёт на него адреса:
// сначала из пула (ippool/ip_count), затем все ручные из списка ips
func createCustomIfaceWithIps(client *vm6api.Client, vmr *vm6api.VmRef, m map[string]interface{}) (int, error) {
	br, err := client.GetNodeBridge(vmr, m["bridge"].(string))
	if err != nil {
		return 0, err
	}
	ifaceId, err := client.CreateVmIface(vmr, map[string]interface{}{
		"bridge_id":       br.Id,
		"is_main_network": br.IsMainNetwork,
		"no_ip":           true,
	})
	if err != nil {
		return 0, err
	}
	for _, ipRaw := range m["ips"].([]interface{}) {
		ip := ipRaw.(map[string]interface{})
		addr := ip["ip_name"].(string)
		if addr == "" {
			continue
		}
		if err := addIfaceManualIp(client, vmr, ifaceId, br.IsMainNetwork, addr); err != nil {
			return ifaceId, err
		}
	}
	if pool := m["ippool"].(int); pool > 0 {
		cnt := m["ip_count"].(int)
		if err := addIfacePoolIps(client, vmr, ifaceId, br.IsMainNetwork, pool, cnt); err != nil {
			return ifaceId, err
		}
	}
	return ifaceId, nil
}

func extractIpNames(ips []interface{}) []string {
	var names []string
	for _, raw := range ips {
		if m, ok := raw.(map[string]interface{}); ok {
			if name := m["ip_name"].(string); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// equalStrings сравнивает списки адресов как множества (порядок не важен)
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, s := range a {
		if !contains(b, s) {
			return false
		}
	}
	return true
}
