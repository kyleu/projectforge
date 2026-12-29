package cutil

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/pkg/errors"

	"{{{ .Package }}}/app"
	"{{{ .Package }}}/app/util"
)

const actionKey = "action"

func RequestCtxToMap(r *http.Request, {{{ if .HasModule "help" }}}as{{{ else }}}_{{{ end }}} *app.State, ps *PageState) util.ValueMap {
	req := util.ValueMap{
		"url": ps.URI.String(), "protocol": ps.URI.Scheme,
		"host": ps.URI.Host, "path": ps.URI.Path,
		"queryString": ps.URI.RawQuery, "headers": r.Header,
	}{{{ if .HasModule "help" }}}
	hasHelp := as.Services != nil && as.Services.Help != nil && as.Services.Help.Contains(ps.Action){{{ end }}}
	action := util.ValueMap{
		actionKey: ps.Action, "admin": ps.Admin, "authed": ps.Authed,
		"redirect": ps.ForceRedirect, "flashes": ps.Flashes, "breadcrumbs": ps.Breadcrumbs,
		"browser": ps.Browser, "browserVersion": ps.BrowserVersion, "os": ps.OS, "osVersion": ps.OSVersion, "platform": ps.Platform, "transport": ps.Transport,
		"description": ps.Description, "title": ps.Title, "started": ps.Started,{{{ if .HasModule "help" }}} "help": hasHelp,{{{ end }}}
	}
	ret := util.ValueMap{actionKey: action, "data": ps.Data, "request": req}
	return ret
}

func PathString(r *http.Request, key string, allowEmpty bool) (string, error) {
	v := mux.Vars(r)[key]
	if (!allowEmpty) && v == "" {
		return "", errors.Errorf("must provide [%s] in path", key)
	}
	v, err := url.QueryUnescape(v)
	if err != nil {
		return "", err
	}
	return v, nil
}

func PathRichString(r *http.Request, key string, allowEmpty bool) (util.Str, error) {
	ret, err := PathString(r, key, allowEmpty)
	return util.Str(ret), err
}

func PathBool(r *http.Request, key string) (bool, error) {
	ret, err := PathString(r, key, true)
	if err != nil {
		return false, err
	}
	return ret == util.BoolTrue, nil
}

func PathInt(r *http.Request, key string) (int, error) {
	s, err := PathString(r, key, true)
	if err != nil {
		return 0, err
	}
	ret, err := strconv.ParseInt(s, 10, 32)
	return int(ret), err
}

func PathUUID(r *http.Request, key string) (*uuid.UUID, error) {
	ret, err := PathRichString(r, key, true)
	if err != nil {
		return nil, err
	}
	return ret.ParseUUID(), nil
}

func PathArray(r *http.Request, key string) (util.Strings, error) {
	ret, err := PathRichString(r, key, true)
	if err != nil {
		return nil, err
	}
	return ret.SplitAndTrim(","), nil
}

func QueryStringString(uri *url.URL, key string) string {
	return uri.Query().Get(key)
}

func QueryStringBool(uri *url.URL, key string) bool {
	x := QueryStringString(uri, key)
	return x == util.BoolTrue || x == "t" || x == "True" || x == "TRUE"
}

func QueryStringInt(uri *url.URL, key string) int {
	x := QueryStringString(uri, key)
	ret, err := strconv.ParseInt(x, 10, 32)
	if err != nil {
		return 0
	}
	return int(ret)
}

func QueryStringUUID(uri *url.URL, key string) *uuid.UUID {
	x := QueryStringString(uri, key)
	return util.UUIDFromString(x)
}

func QueryStringAsMap(uri *url.URL) util.ValueMap {
	ret := make(util.ValueMap, len(uri.Query()))
	for k, v := range uri.Query() {
		if len(v) == 1 {
			ret[k] = v[0]
		} else {
			ret[k] = v
		}
	}
	return ret
}

func RequestHeadersMap(r *http.Request) util.ValueMap {
	ret := make(util.ValueMap, len(r.Header))
	for k, v := range r.Header {
		if len(v) == 1 {
			ret[k] = v[0]
		} else {
			ret[k] = v
		}
	}
	return ret
}

func ResponseHeadersMap(w http.ResponseWriter) util.ValueMap {
	ret := make(util.ValueMap, len(w.Header()))
	for k, v := range w.Header() {
		if len(v) == 1 {
			ret[k] = v[0]
		} else {
			ret[k] = v
		}
	}
	return ret
}
