package backend

import (
	"context"
	"slices"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) FetchKeys(ctx context.Context) ([]v0.AuthKey, []v0.APIKey, error) {
	actor := auth.CurrentAccount(ctx)
	if !actor.AtLeast(auth.Viewer) {
		return nil, nil, auth.ErrDenied
	}

	keys, err := b.v0.ListAuthKeysAll(ctx, nil)
	if err != nil {
		return nil, nil, err
	}

	keys = slices.DeleteFunc(keys, func(k v0.AuthKey) bool { return k.Description == internalDescription })
	if !actor.AtLeast(auth.Admin) {
		return keys, nil, nil
	}

	apiKeys, err := b.v0.ListAPIKeysAll(ctx, nil)
	return keys, apiKeys, err
}

func (b *Backend) FetchKey(ctx context.Context, id string) (*v0.AuthKey, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Viewer) {
		return nil, auth.ErrDenied
	}

	k, err := value(b.v0.GetAuthKeyWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if k.Description == internalDescription {
		return nil, auth.ErrNotFound
	}

	return k, nil
}

func (b *Backend) CreateKey(ctx context.Context, body v0.CreateAuthKeyBody) (string, error) {
	actor := auth.CurrentAccount(ctx)
	if body.Description != nil && *body.Description == internalDescription {
		return "", auth.ErrDenied
	}

	var tags []string
	if body.Tags != nil {
		tags = *body.Tags
	}

	if len(tags) > 0 && !actor.AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	if body.UserId == nil {
		return "", auth.ErrNotFound
	}

	if !actor.AtLeast(auth.Member) || !actor.CanAccess(*body.UserId) {
		return "", auth.ErrDenied
	}

	if _, err := b.auth.FindAccount(*body.UserId); err != nil {
		return "", err
	}

	body.Tags = nil
	if len(tags) > 0 {
		body.UserId, body.Tags = nil, &tags
	}

	body.Preapproved = new(body.Preapproved != nil && *body.Preapproved && actor.AtLeast(auth.Admin))
	return b.createKey(ctx, body)
}

func (b *Backend) RevokeKey(ctx context.Context, id string) error {
	actor := auth.CurrentAccount(ctx)
	if !actor.AtLeast(auth.Member) {
		return auth.ErrDenied
	}

	k, err := b.FetchKey(ctx, id)
	if err != nil {
		return err
	}

	if !actor.CanAccess(k.Owner.GetOrEmpty().User.GetOrEmpty().Id) {
		return auth.ErrDenied
	}

	return b.revokeKey(ctx, id)
}

func (b *Backend) CreateAPIKey(ctx context.Context, userID string, expiry *time.Time) (string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	body := v0.CreateAPIKeyBody{Expiry: expiry}
	if userID != "" {
		body.UserId = &userID
	}

	key, err := value(b.v0.CreateAPIKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) FetchAPIKey(ctx context.Context, id string) (*v0.APIKey, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return nil, auth.ErrDenied
	}

	return value(b.v0.GetAPIKeyWithResponse(ctx, id))
}

func (b *Backend) RevokeAPIKey(ctx context.Context, id string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return empty(b.v0.DeleteAPIKeyWithResponse(ctx, id))
}

func (b *Backend) CreateSSHKey(ctx context.Context) (string, error) {
	actor := auth.CurrentAccount(ctx)
	if !actor.AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	userID := actor.Id
	keys, err := b.v0.ListAuthKeysAll(ctx, &v0.ListAuthKeysParams{User: &userID})
	if err != nil {
		return "", err
	}

	sshKeys := map[string]bool{}
	for _, k := range keys {
		if k.Description != internalDescription {
			continue
		}

		sshKeys[k.Id] = true
		if k.State == v0.AuthKeyStateValid {
			continue
		}

		if err := b.revokeKey(ctx, k.Id); err != nil && !hasCode(err, v0.ProblemCodeNotFound) {
			return "", err
		}
	}

	nodes, err := b.v0.ListNodesAll(ctx, nil)
	if err != nil {
		return "", err
	}

	for _, n := range nodes {
		if !sshKeys[n.AuthKeyId.GetOrEmpty()] || n.ConnectedToControl {
			continue
		}

		if err := b.deleteNode(ctx, n.Id); err != nil && !hasCode(err, v0.ProblemCodeNotFound) {
			return "", err
		}
	}

	return b.createKey(ctx, v0.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(5 * time.Minute)),
		Description: new(internalDescription),
		UserId:      new(userID),
		Ephemeral:   new(true),
		Preapproved: new(true),
	})
}

func (b *Backend) createKey(ctx context.Context, body v0.CreateAuthKeyBody) (string, error) {
	key, err := value(b.v0.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) revokeKey(ctx context.Context, id string) error {
	return empty(b.v0.DeleteAuthKeyWithResponse(ctx, id))
}
