package acl

import (
	"context"
	"fmt"
	"github.com/openfga/go-sdk/client"
	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
	"time"
)

func tableAclPermission() *plugin.Table {
	return &plugin.Table{
		Name:        "sys_acl_permission",
		Description: "Real-time permission check via OpenFGA Check API",
		List: &plugin.ListConfig{
			Hydrate: checkPermission,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "user_id", Require: plugin.Required},
				{Name: "relation", Require: plugin.Required},
				{Name: "object_type", Require: plugin.Required},
				{Name: "object_id", Require: plugin.Required},
			},
		},
		Columns: []*plugin.Column{
			{
				Name:        "user_id",
				Type:        proto.ColumnType_STRING,
				Description: "User identifier",
			},
			{
				Name:        "relation",
				Type:        proto.ColumnType_STRING,
				Description: "Relation to check",
			},
			{
				Name:        "object_type",
				Type:        proto.ColumnType_STRING,
				Description: "Object type",
			},
			{
				Name:        "object_id",
				Type:        proto.ColumnType_STRING,
				Description: "Object identifier",
			},
			{
				Name:        "allowed",
				Type:        proto.ColumnType_BOOL,
				Description: "Whether the permission is granted",
			},
			{
				Name:        "checked_at",
				Type:        proto.ColumnType_TIMESTAMP,
				Description: "Timestamp of the check",
				Transform:   transform.FromField("CheckedAt"),
			},
		},
	}
}

type CheckPermissionRow struct {
	UserId     string
	Relation   string
	ObjectType string
	ObjectId   string
	Allowed    bool
	CheckedAt  time.Time
}

func checkPermission(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	fgaClient, err := Connect(ctx, d)
	if err != nil {
		return nil, err
	}

	userId := d.EqualsQuals["user_id"].GetStringValue()
	relation := d.EqualsQuals["relation"].GetStringValue()
	objectType := d.EqualsQuals["object_type"].GetStringValue()
	objectId := d.EqualsQuals["object_id"].GetStringValue()

	object := fmt.Sprintf("%s:%s", objectType, objectId)

	// OpenFGA Check API 호출
	checkRequest := client.ClientCheckRequest{
		User:     userId,
		Relation: relation,
		Object:   object,
	}

	response, err := fgaClient.Check(ctx).Body(checkRequest).Execute()
	if err != nil {
		return nil, err
	}

	result := &CheckPermissionRow{
		UserId:     userId,
		Relation:   relation,
		ObjectType: objectType,
		ObjectId:   objectId,
		Allowed:    response.GetAllowed(),
		CheckedAt:  time.Now(),
	}

	d.StreamListItem(ctx, result)
	return nil, nil
}
