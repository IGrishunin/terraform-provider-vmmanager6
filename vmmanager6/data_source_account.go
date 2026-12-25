package vmmanager6

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceAccount() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceAccountRead,
		Description: "Пользователь VMmanager по email. Возвращает id для использования в account других ресурсов.",

		Schema: map[string]*schema.Schema{
			"email": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Email пользователя (точное совпадение)",
			},
			"id": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "ID пользователя (число, удобно подставлять в account)",
			},
			"state": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Состояние учётной записи",
			},
			"roles": {
				Type:        schema.TypeList,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Роли пользователя",
			},
			"role": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Первая роль (совместимость с ресурсом vmmanager6_account)",
			},
		},
	}
}

func dataSourceAccountRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	pconf := meta.(*providerConfiguration)
	lock := pmParallelBegin(pconf)
	defer lock.unlock()

	email := d.Get("email").(string)
	acc, err := pconf.Client.GetAccountByEmail(email)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(strconv.Itoa(acc.Id))

	var diags diag.Diagnostics
	for k, v := range map[string]interface{}{
		"id": acc.Id,
		"email":      acc.Email,
		"state":      acc.State,
		"roles":      acc.Roles,
	} {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(err)
		}
	}
	if len(acc.Roles) > 0 {
		if err := d.Set("role", acc.Roles[0]); err != nil {
			return diag.FromErr(err)
		}
	}
	if acc.State != "active" {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  "Учётная запись не активна",
			Detail:   "Пользователь " + acc.Email + " в состоянии " + acc.State,
		})
	}
	return diags
}