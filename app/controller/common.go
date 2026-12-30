package controller

import (
	"net/http"

	"projectforge.dev/projectforge/app"
	"projectforge.dev/projectforge/app/controller/cutil"
	"projectforge.dev/projectforge/app/util"
	"projectforge.dev/projectforge/views/verror"
)

func Options(w http.ResponseWriter, _ *http.Request) {
	cutil.WriteCORS(w)
	w.WriteHeader(http.StatusOK)
}

func Head(w http.ResponseWriter, _ *http.Request) {
	cutil.WriteCORS(w)
	w.WriteHeader(http.StatusOK)
}

func errorData(status string, code int, message string) util.ValueMap {
	return util.ValueMap{"status": status, "statusCode": code, "message": message}
}

func NotFoundAction(w http.ResponseWriter, r *http.Request) {
	Act("notfound", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		return NotFoundResponse(ps.W, r)(as, ps)
	})
}

func NotFoundResponse(w http.ResponseWriter, r *http.Request) func(as *app.State, ps *cutil.PageState) (string, error) {
	return func(as *app.State, ps *cutil.PageState) (string, error) {
		cutil.WriteCORS(w)
		w.WriteHeader(http.StatusNotFound)
		ps.Logger.Warnf("%s %s returned [%d]", r.Method, ps.URI.Path, http.StatusNotFound)
		if ps.Title == "" {
			ps.Title = "Page not found"
		}
		ps.Data = errorData("notfound", http.StatusNotFound, ps.Title)
		bc := util.StringSplitAndTrim(ps.URI.Path, "/")
		bc = append(bc, "Not Found")
		return Render(r, as, &verror.NotFound{Path: ps.URI.Path}, ps, bc...)
	}
}

func Unauthorized(w http.ResponseWriter, r *http.Request, reason string) func(as *app.State, ps *cutil.PageState) (string, error) {
	return func(as *app.State, ps *cutil.PageState) (string, error) {
		cutil.WriteCORS(w)
		w.WriteHeader(http.StatusUnauthorized)
		ps.Logger.Warnf("%s %s returned [%d]", r.Method, ps.URI.Path, http.StatusUnauthorized)
		bc := util.StringSplitAndTrim(ps.URI.Path, "/")
		bc = append(bc, "Unauthorized")
		if ps.Title == "" {
			ps.Title = "Unauthorized"
		}
		if reason == "" {
			reason = "no access"
		}
		ps.Data = errorData("unauthorized", http.StatusUnauthorized, reason)
		return Render(r, as, &verror.Unauthorized{Path: ps.URI.Path, Message: reason}, ps, bc...)
	}
}
