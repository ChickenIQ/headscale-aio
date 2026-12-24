package backend

import (
	"cmp"
	"context"
	"fmt"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

func (b *Backend) FetchNodes(ctx context.Context) ([]api.Node, error) {
	return b.Client.ListNodesAll(ctx, nil)
}

func (b *Backend) FetchTags(ctx context.Context) ([]api.Tag, error) {
	return b.Client.ListTagsAll(ctx, nil)
}

func (b *Backend) FetchNode(ctx context.Context, id string) (*api.Node, error) {
	return value(b.Client.GetNodeWithResponse(ctx, id))
}

func (b *Backend) FetchAuthRequest(ctx context.Context, id string) (*api.AuthRequest, error) {
	return value(b.Client.GetAuthRequestWithResponse(ctx, id))
}

func (b *Backend) RegisterNode(ctx context.Context, authID, userID string) (*api.Node, error) {
	return value(b.Client.RegisterAuthRequestWithResponse(ctx, authID, api.RegisterAuthRequestBody{UserId: userID}))
}

func (b *Backend) SetNodeApproval(ctx context.Context, id string, approved bool) error {
	return check(b.Client.SetNodeApprovalWithResponse(ctx, id, nil, api.SetNodeApprovalBody{Approved: approved}))
}

func (b *Backend) ApproveSSHCheck(ctx context.Context, authID string) error {
	return empty(b.Client.ApproveAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RejectRequest(ctx context.Context, authID string) error {
	return empty(b.Client.RejectAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RenameNode(ctx context.Context, id, name string) error {
	return b.updateNode(ctx, id, api.UpdateNodeBody{Name: &name})
}

func (b *Backend) UpdateNodeClient(ctx context.Context, id string) error {
	return check(b.Client.UpdateNodeClientWithResponse(ctx, id))
}

func (b *Backend) ExpireNode(ctx context.Context, id string) error {
	return check(b.Client.ExpireNodeWithResponse(ctx, id, nil))
}

func (b *Backend) SetNodeExpiry(ctx context.Context, id string, expires bool) error {
	if !expires {
		return b.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullNullable[string]()})
	}

	expiry := time.Now().Add(cmp.Or(b.Config.Node.Expiry, 180*24*time.Hour)).Format(time.RFC3339)
	return b.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullableWithValue(expiry)})
}

func (b *Backend) SetNodeTags(ctx context.Context, id, revision string, tags []string) error {
	tags = append([]string{}, tags...)

	return check(b.Client.SetNodeTagsWithResponse(ctx, id, &api.SetNodeTagsParams{IfMatch: ifMatch(revision)}, api.SetNodeTagsBody{Tags: tags}))
}

func (b *Backend) SetNodeRoutes(ctx context.Context, id, revision string, routes []string) error {
	routes = append([]string{}, routes...)

	return check(b.Client.SetNodeRoutesWithResponse(ctx, id, &api.SetNodeRoutesParams{IfMatch: ifMatch(revision)}, api.SetNodeRoutesBody{Routes: routes}))
}

func (b *Backend) DeleteNode(ctx context.Context, id string) error {
	return empty(b.Client.DeleteNodeWithResponse(ctx, id, nil))
}

func (b *Backend) updateNode(ctx context.Context, id string, body api.UpdateNodeBody) error {
	return check(b.Client.UpdateNodeWithResponse(ctx, id, nil, body))
}

func (b *Backend) FetchDevice(ctx context.Context, id string) (*apiv2.Device, error) {
	res, err := b.V2.GetDeviceWithResponse(ctx, id, &apiv2.GetDeviceParams{Fields: new("all")})
	if err != nil {
		return nil, err
	}

	if res.JSON200 == nil {
		return nil, fmt.Errorf("fetch device %s: %s", id, res.Status())
	}

	return res.JSON200, nil
}

func (b *Backend) FetchDevices(ctx context.Context) ([]apiv2.Device, error) {
	res, err := b.V2.ListDevicesWithResponse(ctx, "-", &apiv2.ListDevicesParams{Fields: new("all")})
	if err != nil {
		return nil, err
	}

	if res.JSON200 == nil {
		return nil, fmt.Errorf("fetch devices: %s", res.Status())
	}

	return res.JSON200.Devices, nil
}
