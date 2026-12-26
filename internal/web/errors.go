package web

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func renderError(w http.ResponseWriter, r *http.Request, err error) {
	msg, status := errorMessage(err), templ.WithStatus(errorStatus(err))
	if wantsStream(r) {
		render(w, r, page.ErrorToast(msg), status)
		return
	}

	render(w, r, page.Error(msg), status)
}

func errorStatus(err error) int {
	if re, ok := errors.AsType[*api.ResponseError](err); ok && re.Response != nil {
		return re.Response.StatusCode
	}

	switch {
	case errors.Is(err, errToken):
		return http.StatusUnauthorized
	case errors.Is(err, errDenied):
		return http.StatusForbidden
	case errors.Is(err, errInvalid):
		return http.StatusBadRequest
	case errors.Is(err, errLimited):
		return http.StatusTooManyRequests
	case errors.Is(err, backend.ErrNotFound), errors.Is(err, auth.ErrNoUser):
		return http.StatusNotFound
	case errors.Is(err, backend.ErrNameTaken), errors.Is(err, auth.ErrLastAdmin), errors.Is(err, auth.ErrFixedRole):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func errorMessage(err error) string {
	re, ok := errors.AsType[*api.ResponseError](err)
	if !ok || re.Problem == nil {
		return err.Error()
	}

	if re.Problem.Code == api.ProblemCodeUpdateRefused {
		reason, _ := re.Problem.Details["reason"].(string)
		return cmp.Or(updateRefusedReasons[reason], re.Problem.Title)
	}

	var lines []string
	if re.Problem.Code != api.ProblemCodeInvalidField || len(re.Problem.Errors) == 0 {
		lines = append(lines, cmp.Or(re.Problem.Detail, re.Problem.Title, err.Error()))
	}

	for _, e := range re.Problem.Errors {
		if e.Location != "" {
			e.Message = e.Location[strings.LastIndex(e.Location, ".")+1:] + " " + e.Message
		}

		lines = append(lines, e.Message)
	}

	var p struct{ Details api.PolicyInvalidDetails }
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
