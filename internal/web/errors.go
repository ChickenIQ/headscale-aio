package web

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

var updateRefused = map[string]string{
	"updatesNotAllowed": "The node doesn’t allow remote updates. Run tailscale set --auto-update on it.",
	"timeout":           "The node didn’t answer in time.",
	"clientRefused":     "The node refused the update.",
	"notConnected":      "The node is offline.",
}

func statusCode(err error) int {
	if re, ok := errors.AsType[*v0.ResponseError](err); ok && re.Response != nil {
		return re.Response.StatusCode
	}

	switch {
	case errors.Is(err, errToken):
		return http.StatusUnauthorized
	case errors.Is(err, errDenied):
		return http.StatusForbidden
	case errors.Is(err, errInvalid):
		return http.StatusBadRequest
	case errors.Is(err, errNotFound), errors.Is(err, auth.ErrNoUser):
		return http.StatusNotFound
	case errors.Is(err, backend.ErrNameTaken), errors.Is(err, auth.ErrLastAdmin), errors.Is(err, errChanged):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func message(err error) string {
	re, ok := errors.AsType[*v0.ResponseError](err)
	if !ok || re.Problem == nil {
		return err.Error()
	}

	if re.Problem.Code == v0.ProblemCodeUpdateRefused {
		reason, _ := re.Problem.Details["reason"].(string)
		return cmp.Or(updateRefused[reason], re.Problem.Title)
	}

	lines := []string{cmp.Or(re.Problem.Detail, re.Problem.Title, err.Error())}
	for _, e := range re.Problem.Errors {
		if e.Location != "" {
			e.Message = e.Location + ": " + e.Message
		}

		lines = append(lines, e.Message)
	}

	var p struct{ Details v0.PolicyInvalidDetails }
	_ = json.Unmarshal(re.Body, &p)

	for _, e := range p.Details.PolicyErrors {
		if line, err := e.Line.Get(); err == nil {
			column, _ := e.Column.Get()
			e.Message = fmt.Sprintf("line %d:%d: %s", line, column, e.Message)
		}

		lines = append(lines, e.Message)
	}

	return strings.Join(lines, "\n")
}
