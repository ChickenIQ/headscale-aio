package backend

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/chickeniq/headscale-aio/internal/common"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

func (b *Backend) FetchNodes(ctx context.Context) ([]api.Node, error) {
	return b.v0.ListNodesAll(ctx, nil)
}

func (b *Backend) FetchTags(ctx context.Context) ([]api.Tag, error) {
	return b.v0.ListTagsAll(ctx, nil)
}

func (b *Backend) FetchNode(ctx context.Context, id string) (*api.Node, error) {
	return value(b.v0.GetNodeWithResponse(ctx, id))
}

func (b *Backend) SetNodeApproval(ctx context.Context, id string, approved bool) error {
	return check(b.v0.SetNodeApprovalWithResponse(ctx, id, nil, api.SetNodeApprovalBody{Approved: approved}))
}

func (b *Backend) ApproveSSHCheck(ctx context.Context, authID string) error {
	return empty(b.v0.ApproveAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RejectRequest(ctx context.Context, authID string) error {
	return empty(b.v0.RejectAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RenameNode(ctx context.Context, id, name string) error {
	return b.updateNode(ctx, id, api.UpdateNodeBody{Name: &name})
}

func (b *Backend) UpdateNodeClient(ctx context.Context, id string) error {
	return check(b.v0.UpdateNodeClientWithResponse(ctx, id))
}

func (b *Backend) ExpireNode(ctx context.Context, id string) error {
	return check(b.v0.ExpireNodeWithResponse(ctx, id, nil))
}

func (b *Backend) SetNodeExpiry(ctx context.Context, id string, expires bool) error {
	if !expires {
		return b.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullNullable[string]()})
	}

	expiry := time.Now().Add(cmp.Or(b.config.Node.Expiry, 180*24*time.Hour)).Format(time.RFC3339)
	return b.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullableWithValue(expiry)})
}

func (b *Backend) SetNodeTags(ctx context.Context, id string, tags []string) error {
	return check(b.v0.SetNodeTagsWithResponse(ctx, id, nil, api.SetNodeTagsBody{Tags: append([]string{}, tags...)}))
}

func (b *Backend) SetNodeRoutes(ctx context.Context, id string, routes []string) error {
	return check(b.v0.SetNodeRoutesWithResponse(ctx, id, nil, api.SetNodeRoutesBody{Routes: append([]string{}, routes...)}))
}

func (b *Backend) DeleteNode(ctx context.Context, id string) error {
	return empty(b.v0.DeleteNodeWithResponse(ctx, id, nil))
}

func (b *Backend) updateNode(ctx context.Context, id string, body api.UpdateNodeBody) error {
	return check(b.v0.UpdateNodeWithResponse(ctx, id, nil, body))
}

func (b *Backend) FetchDevice(ctx context.Context, id string) (*apiv2.Device, error) {
	return json200(b.v2.GetDeviceWithResponse(ctx, id, &apiv2.GetDeviceParams{Fields: new("all")}))
}

func (b *Backend) FetchDevices(ctx context.Context) ([]apiv2.Device, error) {
	res, err := json200(b.v2.ListDevicesWithResponse(ctx, "-", &apiv2.ListDevicesParams{Fields: new("all")}))
	if err != nil {
		return nil, err
	}

	return res.Devices, nil
}

func (b *Backend) FetchAuthRequest(ctx context.Context, id string, kind api.AuthRequestKind) (*api.AuthRequest, error) {
	req, err := value(b.v0.GetAuthRequestWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if req.Kind != kind {
		return nil, ErrNotFound
	}

	return req, nil
}

func (b *Backend) RegisterNode(ctx context.Context, authID, userID string) (*api.Node, error) {
	nodes, err := b.FetchNodes(ctx)
	if err != nil {
		return nil, err
	}

	n, err := value(b.v0.RegisterAuthRequestWithResponse(ctx, authID, api.RegisterAuthRequestBody{UserId: userID}))
	if err != nil {
		return nil, err
	}

	known := slices.ContainsFunc(nodes, func(m api.Node) bool {
		return m.MachineKey == n.MachineKey && m.Approved && common.OwnerID(m.Owner) == userID
	})

	// Until hs adds a better way
	// https://github.com/juanfont/headscale/issues/3953
	if !b.Config().Node.DeviceApproval || known {
		return n, nil
	}

	if err := b.SetNodeApproval(ctx, n.Id, false); err != nil {
		return nil, errors.Join(err, b.DeleteNode(ctx, n.Id))
	}

	return n, nil
}
