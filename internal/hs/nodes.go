package hs

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

func (h *Headscale) FetchNodes(ctx context.Context) ([]v0.Node, error) {
	return h.v0.ListNodesAll(ctx, nil)
}

func (h *Headscale) FetchTags(ctx context.Context) ([]v0.Tag, error) {
	return h.v0.ListTagsAll(ctx, nil)
}

func (h *Headscale) FetchNode(ctx context.Context, id string) (*v0.Node, error) {
	return value(h.v0.GetNodeWithResponse(ctx, id))
}

func (h *Headscale) SetNodeApproval(ctx context.Context, id string, approved bool) error {
	return check(h.v0.SetNodeApprovalWithResponse(ctx, id, nil, v0.SetNodeApprovalBody{Approved: approved}))
}

func (h *Headscale) ApproveSSHCheck(ctx context.Context, authID string) error {
	return empty(h.v0.ApproveAuthRequestWithResponse(ctx, authID))
}

func (h *Headscale) RejectRequest(ctx context.Context, authID string) error {
	return empty(h.v0.RejectAuthRequestWithResponse(ctx, authID))
}

func (h *Headscale) RenameNode(ctx context.Context, id, name string) error {
	return h.updateNode(ctx, id, v0.UpdateNodeBody{Name: &name})
}

func (h *Headscale) UpdateNodeClient(ctx context.Context, id string) error {
	return check(h.v0.UpdateNodeClientWithResponse(ctx, id))
}

func (h *Headscale) ExpireNode(ctx context.Context, id string) error {
	return check(h.v0.ExpireNodeWithResponse(ctx, id, nil))
}

func (h *Headscale) SetNodeExpiry(ctx context.Context, id string, expires bool) error {
	if !expires {
		return h.updateNode(ctx, id, v0.UpdateNodeBody{Expiry: nullable.NewNullNullable[string]()})
	}

	expiry := time.Now().Add(cmp.Or(h.config.Node.Expiry, 180*24*time.Hour)).Format(time.RFC3339)
	return h.updateNode(ctx, id, v0.UpdateNodeBody{Expiry: nullable.NewNullableWithValue(expiry)})
}

func (h *Headscale) SetNodeTags(ctx context.Context, id string, tags []string) error {
	return check(h.v0.SetNodeTagsWithResponse(ctx, id, nil, v0.SetNodeTagsBody{Tags: append([]string{}, tags...)}))
}

func (h *Headscale) SetNodeRoutes(ctx context.Context, id string, routes []string) error {
	return check(h.v0.SetNodeRoutesWithResponse(ctx, id, nil, v0.SetNodeRoutesBody{Routes: append([]string{}, routes...)}))
}

func (h *Headscale) DeleteNode(ctx context.Context, id string) error {
	return empty(h.v0.DeleteNodeWithResponse(ctx, id, nil))
}

func (h *Headscale) updateNode(ctx context.Context, id string, body v0.UpdateNodeBody) error {
	return check(h.v0.UpdateNodeWithResponse(ctx, id, nil, body))
}

func (h *Headscale) FetchDevice(ctx context.Context, id string) (*v2.Device, error) {
	return json200(h.v2.GetDeviceWithResponse(ctx, id, &v2.GetDeviceParams{Fields: new("all")}))
}

func (h *Headscale) FetchDevices(ctx context.Context) ([]v2.Device, error) {
	res, err := json200(h.v2.ListDevicesWithResponse(ctx, "-", &v2.ListDevicesParams{Fields: new("all")}))
	if err != nil {
		return nil, err
	}

	return res.Devices, nil
}

func (h *Headscale) FetchAuthRequest(ctx context.Context, id string, kind v0.AuthRequestKind) (*v0.AuthRequest, error) {
	req, err := value(h.v0.GetAuthRequestWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if req.Kind != kind {
		return nil, ErrNotFound
	}

	return req, nil
}

func (h *Headscale) RegisterNode(ctx context.Context, authID, userID string) (*v0.Node, error) {
	nodes, err := h.FetchNodes(ctx)
	if err != nil {
		return nil, err
	}

	n, err := value(h.v0.RegisterAuthRequestWithResponse(ctx, authID, v0.RegisterAuthRequestBody{UserId: userID}))
	if err != nil {
		return nil, err
	}

	known := slices.ContainsFunc(nodes, func(m v0.Node) bool {
		owner, _ := m.Owner.GetOrEmpty().User.Get()
		return m.MachineKey == n.MachineKey && m.Approved && owner.Id == userID
	})

	// Until hs adds a better way
	// https://github.com/juanfont/headscale/issues/3953
	if !h.Config().Node.DeviceApproval || known {
		return n, nil
	}

	if err := h.SetNodeApproval(ctx, n.Id, false); err != nil {
		return nil, errors.Join(err, h.DeleteNode(ctx, n.Id))
	}

	return n, nil
}
