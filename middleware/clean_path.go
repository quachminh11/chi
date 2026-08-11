package middleware

import (
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"
)

// CleanPath is a middleware that cleans path double slashes and relative path directory aliases.
func CleanPath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())

		r.URL.Path = cleanPath(r.URL.Path)
		if rctx != nil {
			rctx.RoutePath = cleanPath(rctx.RoutePath)

			// Clean already-extracted route parameters to match the normalized path.
			for i, val := range rctx.RouteParams.Values {
				// Only clean parameters that actually contain relative segments or double slashes
				// to avoid corrupting parent parameters that don't need cleaning.
				if strings.Contains(val, "//") || strings.Contains(val, "/..") || strings.Contains(val, "../") || val == "." || val == ".." {
					rctx.RouteParams.Values[i] = cleanRouteParam(val)
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

func cleanRouteParam(val string) string {
	if val == "" {
		return ""
	}
	cleaned := path.Clean(val)
	if strings.HasSuffix(val, "/") && cleaned != "/" && !strings.HasSuffix(cleaned, "/") {
		cleaned += "/"
	}
	return cleaned
}

func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	if p[0] != '/' {
		p = "/" + p
	}
	np := path.Clean(p)
	// path.Clean removes trailing slash except for root;
	// put the trailing slash back if necessary.
	if p[len(p)-1] == '/' && np != "/" {
		np += "/"
	}
	return np
}
