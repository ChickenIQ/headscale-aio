package web

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func statusCode(err error) int {
	if re, ok := errors.AsType[*v0.ResponseError](err); ok && re.Response != nil {
		return re.Response.StatusCode
	}

	switch {
	case errors.Is(err, errDenied):
		return http.StatusForbidden
	case errors.Is(err, errNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func message(err error) string {
	re, ok := errors.AsType[*v0.ResponseError](err)
	if !ok || re.Problem == nil {
		return err.Error()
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

func errMessage(err error) ui.Message {
	return ui.Message{Text: message(err), Type: ui.MessageError}
}
