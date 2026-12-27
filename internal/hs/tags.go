package hs

import (
	"context"
	"slices"
	"strconv"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (h *Headscale) FetchTags(ctx context.Context) ([]v0.Tag, error) {
	return h.v0.ListTagsAll(ctx, nil)
}

func (h *Headscale) FetchOwnedTags(ctx context.Context, userID string) ([]v0.Tag, error) {
	tags, err := h.FetchTags(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(tags, func(t v0.Tag) bool { return !h.OwnsTags(userID, []string{t.Tag}) }), nil
}

func (h *Headscale) OwnsTags(userID string, tags []string) bool {
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return false
	}

	node := types.Node{User: &types.User{Model: gorm.Model{ID: uint(id)}}}
	for _, tag := range tags {
		if !h.hs.GetState().NodeCanHaveTag(node.View(), tag) {
			return false
		}
	}

	return len(tags) > 0
}

func (h *Headscale) SetNodeTags(ctx context.Context, id string, tags []string) error {
	return check(h.v0.SetNodeTagsWithResponse(ctx, id, nil, v0.SetNodeTagsBody{Tags: append([]string{}, tags...)}))
}
