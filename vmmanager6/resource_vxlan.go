package vmmanager6

import (
	"context"
	"sort"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	vm6api "github.com/usaafko/vmmanager6-api-go"
)

// using a global variable here so that we have an internally accessible
// way to look into our own resource definition. Useful for dynamically doing typecasts
// so that we can print (debug) our ResourceData constructs
var vxlanResource *schema.Resource

func resourceVxlan() *schema.Resource {
	vxlanResource = &schema.Resource{
		Create:        resourceVxlanCreate,
		Read:          resourceVxlanRead,
		UpdateContext: resourceVxlanUpdate,
		Delete:        resourceVxlanDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Name of VxLAN",
			},
			"account": {
				Type:        schema.TypeInt,
				Required:    true,
				ForceNew:    true,
				Description: "Account for VxLAN",
			},
			"clusters": {
				Type:        schema.TypeList,
				Required:    true,
				Description: "Array of clusters id, where this VxLAN will work",
				Elem: &schema.Schema{
					Type: schema.TypeInt,
				},
			},
			"comment": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "VxLAN Description",
				Default:     "",
			},
			"ipnets": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "List of networks, that need to be added to VxLAN",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeInt,
							Description: "Id of network inside VxLAN",
							Computed:    true,
						},
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "IPv4 range in CIDR format",
						},
						"gateway": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Gateway for this network",
						},
					},
				},
			},
			"ippool": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "id of Ip pool, can be used for vm creation",
			},
		},
	}
	return vxlanResource
}

func resourceVxlanCreate(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()
	client := pconf.Client

	account := d.Get("account").(int)
	name := d.Get("name").(string)

	// идемпотентность: уже существует — берём под управление
	if id, err := client.VxLANFindByName(account, name); err == nil && id != 0 {
		d.SetId(strconv.Itoa(id))
		return _resourceVxlanRead(d, meta)
	}

	var clusters []int
	for _, c := range d.Get("clusters").([]interface{}) {
		clusters = append(clusters, c.(int))
	}
	ipnets := make([]vm6api.VxLANipnet, 0)
	for _, raw := range d.Get("ipnets").([]interface{}) {
		m := raw.(map[string]interface{})
		ipnets = append(ipnets, vm6api.VxLANipnet{
			Name:    m["name"].(string),
			Gateway: m["gateway"].(string),
		})
	}

	id, err := client.VxLANCreate(vm6api.VxLANCreatePayload{
		Name:     name,
		Comment:  d.Get("comment").(string),
		Account:  account,
		Clusters: clusters,
		Ipnets:   ipnets,
	})
	if err != nil {
		return err
	}
	d.SetId(strconv.Itoa(id))
	return _resourceVxlanRead(d, meta)
}

func resourceVxlanUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()
	client := pconf.Client

	id, err := strconv.Atoi(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	// мета: только изменившиеся поля
	params := map[string]interface{}{}
	if d.HasChange("name") {
		params["name"] = d.Get("name").(string)
	}
	if d.HasChange("comment") {
		params["comment"] = d.Get("comment").(string)
	}
	if d.HasChange("account") {
		params["account"] = d.Get("account").(int)
	}
	if d.HasChange("clusters") {
		var clusters []int
		for _, c := range d.Get("clusters").([]interface{}) {
			clusters = append(clusters, c.(int))
		}
		params["clusters"] = clusters
	}
	if err := client.VxLANUpdateMeta(id, params); err != nil {
		return diag.FromErr(err)
	}

	// подсети — отдельные ручки
	if d.HasChange("ipnets") {
		desired := make([]vm6api.VxLANipnet, 0)
		for _, raw := range d.Get("ipnets").([]interface{}) {
			m := raw.(map[string]interface{})
			desired = append(desired, vm6api.VxLANipnet{
				Name:    m["name"].(string),
				Gateway: m["gateway"].(string),
			})
		}
		if err := client.VxLANSyncIpnets(id, desired); err != nil {
			return diag.FromErr(err)
		}
	}

	// обязательно: заполнить Computed id новых подсетей
	if err := _resourceVxlanRead(d, meta); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceVxlanRead(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()

	return _resourceVxlanRead(d, meta)
}

func resourceVxlanDelete(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()
	id, err := strconv.Atoi(d.Id())
	if err != nil {
		return err
	}
	return pconf.Client.VxLANDestroy(id)
}

func _resourceVxlanRead(d *schema.ResourceData, meta interface{}) error {
	pconf := meta.(*providerConfiguration)
	client := pconf.Client

	id, err := strconv.Atoi(d.Id())
	if err != nil {
		return err
	}
	v, err := client.VxLANGet(id)
	if err != nil {
		d.SetId("")
		return nil
	}

	d.Set("name", v.Name)
	d.Set("comment", v.Comment)
	d.Set("account", v.Account.Id)
	d.Set("ippool", v.Ippool)

	// clusters: сохраняем порядок конфига
	apiClusters := make([]int, 0, len(v.Clusters))
	for _, c := range v.Clusters {
		apiClusters = append(apiClusters, c.Id)
	}
	sort.Ints(apiClusters)
	flatClusters := make([]interface{}, 0, len(apiClusters))
	seenC := map[int]bool{}
	for _, raw := range d.Get("clusters").([]interface{}) {
		cid, _ := raw.(int)
		if seenC[cid] {
			continue
		}
		for _, a := range apiClusters {
			if a == cid {
				flatClusters = append(flatClusters, cid)
				seenC[cid] = true
				break
			}
		}
	}
	for _, a := range apiClusters {
		if !seenC[a] {
			flatClusters = append(flatClusters, a)
		}
	}
	if err := d.Set("clusters", flatClusters); err != nil {
		return err
	}

	// ipnets: сопоставление по name, порядок конфига сохраняем
	byName := map[string]vm6api.VxLANipnet{}
	for _, n := range v.Ipnets {
		byName[n.Name] = n
	}
	flat := make([]interface{}, 0, len(byName))
	seen := map[string]bool{}
	for _, raw := range d.Get("ipnets").([]interface{}) {
		m, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if n, ok := byName[name]; ok && !seen[name] {
			seen[name] = true
			flat = append(flat, map[string]interface{}{
				"id": n.Id, "name": n.Name, "gateway": n.Gateway,
			})
		}
	}
	var extra []string
	for name := range byName {
		if !seen[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	for _, name := range extra {
		n := byName[name]
		flat = append(flat, map[string]interface{}{
			"id": n.Id, "name": n.Name, "gateway": n.Gateway,
		})
	}
	return d.Set("ipnets", flat)
}
