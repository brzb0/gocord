package rest

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/brzb0/gocord/discord"
)

// SKUService covers application SKUs.
type SKUService struct{ c *Client }

func (c *Client) SKUs() *SKUService { return &SKUService{c} }

func (s *SKUService) List(ctx context.Context, appID discord.ID) ([]discord.SKU, error) {
	return GetSlice[discord.SKU](ctx, s.c, "/applications/"+seg(string(appID))+"/skus")
}

// EntitlementService covers monetization entitlements.
type EntitlementService struct{ c *Client }

func (c *Client) Entitlements() *EntitlementService { return &EntitlementService{c} }

// EntitlementQuery filters List. Limit is clamped to 1..100.
type EntitlementQuery struct {
	UserID         discord.ID
	SKUIDs         []discord.ID
	Before         discord.ID
	After          discord.ID
	Limit          int
	GuildID        discord.ID
	ExcludeEnded   *bool
	ExcludeDeleted *bool
}

func (s *EntitlementService) List(ctx context.Context, appID discord.ID, q EntitlementQuery) ([]discord.Entitlement, error) {
	v := url.Values{}
	if q.UserID != "" {
		v.Set("user_id", string(q.UserID))
	}
	skus := q.SKUIDs
	if len(skus) > 100 {
		skus = skus[:100]
	}
	if len(skus) > 0 {
		ids := make([]string, 0, len(skus))
		for _, id := range skus {
			ids = append(ids, string(id))
		}
		v.Set("sku_ids", strings.Join(ids, ","))
	}
	if q.Before != "" {
		v.Set("before", string(q.Before))
	}
	if q.After != "" {
		v.Set("after", string(q.After))
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 100 {
		limit = 100
	}
	v.Set("limit", strconv.Itoa(limit))
	if q.GuildID != "" {
		v.Set("guild_id", string(q.GuildID))
	}
	if q.ExcludeEnded != nil {
		v.Set("exclude_ended", strconv.FormatBool(*q.ExcludeEnded))
	}
	if q.ExcludeDeleted != nil {
		v.Set("exclude_deleted", strconv.FormatBool(*q.ExcludeDeleted))
	}
	path := "/applications/" + seg(string(appID)) + "/entitlements"
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return GetSlice[discord.Entitlement](ctx, s.c, path)
}

// CreateTest grants a test entitlement to a SKU owner.
// OwnerType is 1 for guilds, 2 for users.
func (s *EntitlementService) CreateTest(ctx context.Context, appID, skuID, ownerID discord.ID, ownerType int) (*discord.Entitlement, error) {
	return Post[discord.Entitlement](ctx, s.c, "/applications/"+seg(string(appID))+"/entitlements", map[string]interface{}{
		"sku_id":     string(skuID),
		"owner_id":   string(ownerID),
		"owner_type": ownerType,
	})
}

// Consume marks a one-time consumable entitlement as consumed.
func (s *EntitlementService) Consume(ctx context.Context, appID, entitlementID discord.ID) error {
	return s.c.Do(ctx, http.MethodPost, "/applications/"+seg(string(appID))+"/entitlements/"+seg(string(entitlementID))+"/consume", nil, nil)
}

// DeleteTest deletes a test entitlement.
func (s *EntitlementService) DeleteTest(ctx context.Context, appID, entitlementID discord.ID) error {
	return s.c.Do(ctx, http.MethodDelete, "/applications/"+seg(string(appID))+"/entitlements/"+seg(string(entitlementID)), nil, nil)
}
