package acl

import (
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/schema"
)

type aclConfig struct {
	ApiUrl               *string `hcl:"api_url"`
	ApiToken             *string `hcl:"api_token"`
	StoreId              *string `hcl:"store_id"`
	AuthorizationModelId *string `hcl:"authorization_model_id"`
}

var ConfigSchema = map[string]*schema.Attribute{
	"token": {
		Type: schema.TypeString,
	},
	"region": {
		Type: schema.TypeString,
	},
	"regions": {
		Type: schema.TypeList,
		Elem: &schema.Attribute{Type: schema.TypeString},
	},
}

func ConfigInstance() any {
	return &aclConfig{}
}

func getConfig(connection *plugin.Connection) aclConfig {
	if connection == nil || connection.Config == nil {
		return aclConfig{}
	}
	config, _ := connection.Config.(aclConfig)
	return config
}
