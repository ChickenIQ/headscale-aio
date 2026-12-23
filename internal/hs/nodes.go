package hs

import (
	"cmp"
	"context"
	"fmt"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

func (h *Headscale) FetchNodes(ctx context.Context) ([]api.Node, error) {
	return h.Client.ListNodesAll(ctx, nil)
}

func (h *Headscale) FetchTags(ctx context.Context) ([]api.Tag, error) {
	return h.Client.ListTagsAll(ctx, nil)
}

func (h *Headscale) FetchNode(ctx context.Context, id string) (*api.Node, error) {
	return value(h.Client.GetNodeWithResponse(ctx, id))
}

func (h *Headscale) FetchAuthRequest(ctx context.Context, id string) (*api.AuthRequest, error) {
	return value(h.Client.GetAuthRequestWithResponse(ctx, id))
}

func (h *Headscale) RegisterNode(ctx context.Context, authID, userID string) (*api.Node, error) {
	return value(h.Client.RegisterAuthRequestWithResponse(ctx, authID, api.RegisterAuthRequestBody{UserId: userID}))
}

func (h *Headscale) SetNodeApproval(ctx context.Context, id string, approved bool) error {
	return check(h.Client.SetNodeApprovalWithResponse(ctx, id, nil, api.SetNodeApprovalBody{Approved: approved}))
}

func (h *Headscale) ApproveSSHCheck(ctx context.Context, authID string) error {
	return empty(h.Client.ApproveAuthRequestWithResponse(ctx, authID))
}

func (h *Headscale) RejectRequest(ctx context.Context, authID string) error {
	return empty(h.Client.RejectAuthRequestWithResponse(ctx, authID))
}

func (h *Headscale) RenameNode(ctx context.Context, id, name string) error {
	return h.updateNode(ctx, id, api.UpdateNodeBody{Name: &name})
}

func (h *Headscale) UpdateNodeClient(ctx context.Context, id string) error {
	return check(h.Client.UpdateNodeClientWithResponse(ctx, id))
}

func (h *Headscale) ExpireNode(ctx context.Context, id string) error {
	return check(h.Client.ExpireNodeWithResponse(ctx, id, nil))
}

func (h *Headscale) SetNodeExpiry(ctx context.Context, id string, expires bool) error {
	if !expires {
		return h.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullNullable[string]()})
	}

	expiry := time.Now().Add(cmp.Or(h.Config.Node.Expiry, defaultNodeExpiry)).Format(time.RFC3339)
	return h.updateNode(ctx, id, api.UpdateNodeBody{Expiry: nullable.NewNullableWithValue(expiry)})
}

func (h *Headscale) SetNodeTags(ctx context.Context, id, revision string, tags []string) error {
	tags = append([]string{}, tags...)

	return check(h.Client.SetNodeTagsWithResponse(ctx, id, &api.SetNodeTagsParams{IfMatch: ifMatch(revision)}, api.SetNodeTagsBody{Tags: tags}))
}

func (h *Headscale) SetNodeRoutes(ctx context.Context, id, revision string, routes []string) error {
	routes = append([]string{}, routes...)

	return check(h.Client.SetNodeRoutesWithResponse(ctx, id, &api.SetNodeRoutesParams{IfMatch: ifMatch(revision)}, api.SetNodeRoutesBody{Routes: routes}))
}

func (h *Headscale) DeleteNode(ctx context.Context, id string) error {
	return empty(h.Client.DeleteNodeWithResponse(ctx, id, nil))
}

func (h *Headscale) updateNode(ctx context.Context, id string, body api.UpdateNodeBody) error {
	return check(h.Client.UpdateNodeWithResponse(ctx, id, nil, body))
}

func (h *Headscale) FetchDevice(ctx context.Context, id string) (*apiv2.Device, error) {
	res, err := h.V2.GetDeviceWithResponse(ctx, id, &apiv2.GetDeviceParams{Fields: new("all")})
	if err != nil {
		return nil, err
	}

	if res.JSON200 == nil {
		return nil, fmt.Errorf("fetch device %s: %s", id, res.Status())
	}

	return res.JSON200, nil
}

func (h *Headscale) FetchDevices(ctx context.Context) ([]apiv2.Device, error) {
	res, err := h.V2.ListDevicesWithResponse(ctx, "-", &apiv2.ListDevicesParams{Fields: new("all")})
	if err != nil {
		return nil, err
	}

	if res.JSON200 == nil {
		return nil, fmt.Errorf("fetch devices: %s", res.Status())
	}

	return res.JSON200.Devices, nil
}
