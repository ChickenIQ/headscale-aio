package backend

import (
	"context"
	"slices"
	"strconv"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (b *Backend) FetchTags(ctx context.Context) ([]v0.Tag, error) {
	actor := auth.CurrentAccount(ctx)
	if !actor.AtLeast(auth.Viewer) {
		return nil, auth.ErrDenied
	}

	tags, err := b.v0.ListTagsAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	if actor.AtLeast(auth.Admin) {
		return tags, nil
	}

	id, err := strconv.ParseUint(actor.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	node := types.Node{User: &types.User{Model: gorm.Model{ID: uint(id)}}}
	return slices.DeleteFunc(tags, func(t v0.Tag) bool { return !b.hs.GetState().NodeCanHaveTag(node.View(), t.Tag) }), nil
}

func (b *Backend) SetNodeTags(ctx context.Context, id string, tags []string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return check(b.v0.SetNodeTagsWithResponse(ctx, id, nil, v0.SetNodeTagsBody{Tags: append([]string{}, tags...)}))
}
