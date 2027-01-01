package backend

import (
	"cmp"
	"context"
	"strconv"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/juanfont/headscale/hscontrol/util"
	"github.com/oapi-codegen/nullable"
)

func (b *Backend) FetchNodes(ctx context.Context) ([]Node, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Viewer) {
		return nil, auth.ErrDenied
	}

	hsNodes, err := b.v0.ListNodesAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	res, err := json200(b.v2.ListDevicesWithResponse(ctx, "-", &v2.ListDevicesParams{Fields: new("all")}))
	if err != nil {
		return nil, err
	}

	byID := map[string]v2.Device{}
	for _, d := range res.Devices {
		byID[d.NodeId] = d
	}

	var nodes []Node
	for _, n := range hsNodes {
		nodes = append(nodes, newNode(n, byID[n.Id]))
	}

	return nodes, nil
}

func (b *Backend) FetchNode(ctx context.Context, id string) (Node, error) {
	n, err := b.fetchNode(ctx, id)
	if err != nil {
		return Node{}, err
	}

	d, err := json200(b.v2.GetDeviceWithResponse(ctx, id, &v2.GetDeviceParams{Fields: new("all")}))
	if err != nil {
		return Node{}, err
	}

	return newNode(*n, *d), nil
}

func (b *Backend) SetNodeApproval(ctx context.Context, id string, approved bool) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return check(b.v0.SetNodeApprovalWithResponse(ctx, id, nil, v0.SetNodeApprovalBody{Approved: approved}))
}

func (b *Backend) ApproveSSHCheck(ctx context.Context, authID, token string) error {
	a, err := b.auth.AccountFromToken(token)
	if err != nil {
		return err
	}

	if a.Id != auth.CurrentAccount(ctx).Id {
		return auth.ErrToken
	}

	if _, err := b.FetchAuthRequest(ctx, authID, v0.AuthRequestKindSshCheck); err != nil {
		return err
	}

	return empty(b.v0.ApproveAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RejectRequest(ctx context.Context, authID string) error {
	req, err := value(b.v0.GetAuthRequestWithResponse(ctx, authID))
	if err != nil {
		return err
	}

	if err := b.canHandleRequest(ctx, req); err != nil {
		return err
	}

	return empty(b.v0.RejectAuthRequestWithResponse(ctx, authID))
}

func (b *Backend) RenameNode(ctx context.Context, id, name string) error {
	if err := b.canUpdateNode(ctx, id); err != nil {
		return err
	}

	return b.updateNode(ctx, id, v0.UpdateNodeBody{Name: &name})
}

func (b *Backend) UpdateNodeClient(ctx context.Context, id string) error {
	if err := b.canUpdateNode(ctx, id); err != nil {
		return err
	}

	return check(b.v0.UpdateNodeClientWithResponse(ctx, id))
}

func (b *Backend) ExpireNode(ctx context.Context, id string) error {
	if err := b.canUpdateNode(ctx, id); err != nil {
		return err
	}

	return check(b.v0.ExpireNodeWithResponse(ctx, id, nil))
}

func (b *Backend) SetNodeExpiry(ctx context.Context, id string, expires bool) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	if !expires {
		return b.updateNode(ctx, id, v0.UpdateNodeBody{Expiry: nullable.NewNullNullable[string]()})
	}

	expiry := time.Now().Add(cmp.Or(b.config.Node.Expiry, 180*24*time.Hour)).Format(time.RFC3339)
	return b.updateNode(ctx, id, v0.UpdateNodeBody{Expiry: nullable.NewNullableWithValue(expiry)})
}

func (b *Backend) SetNodeRoutes(ctx context.Context, id string, routes []string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return check(b.v0.SetNodeRoutesWithResponse(ctx, id, nil, v0.SetNodeRoutesBody{Routes: append([]string{}, routes...)}))
}

func (b *Backend) BackfillIPs(ctx context.Context) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	_, cs, err := b.hs.GetState().BackfillNodeIPs()
	b.hs.Change(cs...)
	return err
}

func (b *Backend) DeleteNode(ctx context.Context, id string) error {
	if err := b.canUpdateNode(ctx, id); err != nil {
		return err
	}

	return b.deleteNode(ctx, id)
}

func (b *Backend) FetchAuthRequest(ctx context.Context, id string, kind v0.AuthRequestKind) (*v0.AuthRequest, error) {
	req, err := value(b.v0.GetAuthRequestWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if req.Kind != kind {
		return nil, auth.ErrNotFound
	}

	if err := b.canHandleRequest(ctx, req); err != nil {
		return nil, err
	}

	return req, nil
}

func (b *Backend) RegisterNode(ctx context.Context, authID, userID string) (string, error) {
	if _, err := b.FetchAuthRequest(ctx, authID, v0.AuthRequestKindRegistration); err != nil {
		return "", err
	}

	if !auth.CurrentAccount(ctx).CanAccess(userID) {
		return "", auth.ErrDenied
	}

	if _, err := b.auth.FindAccount(userID); err != nil {
		return "", err
	}

	uid, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return "", err
	}

	// Hack, see https://github.com/juanfont/headscale/issues/3953
	n, c, err := b.hs.GetState().HandleNodeFromAuthPath(types.AuthID(authID), types.UserID(uid), nil, util.RegisterMethodOIDC)
	b.hs.Change(c)
	if err != nil {
		return "", err
	}

	return n.ID().String(), nil
}

func (b *Backend) updateNode(ctx context.Context, id string, body v0.UpdateNodeBody) error {
	return check(b.v0.UpdateNodeWithResponse(ctx, id, nil, body))
}

func (b *Backend) fetchNode(ctx context.Context, id string) (*v0.Node, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Viewer) {
		return nil, auth.ErrDenied
	}

	return value(b.v0.GetNodeWithResponse(ctx, id))
}

func (b *Backend) deleteNode(ctx context.Context, id string) error {
	return empty(b.v0.DeleteNodeWithResponse(ctx, id, nil))
}
