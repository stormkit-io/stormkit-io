package apphandlers

import (
	"net/http"
	"strings"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
)

// handlerAppProxy checks whether the environment's preview URL responds and
// returns the status code. The URL is built on the server from the
// environment, so callers cannot point the check at another host.
func handlerAppProxy(req *app.RequestContext) *shttp.Response {
	env, err := buildconf.NewStore().EnvironmentByID(req.Context(), req.EnvID)

	if err != nil {
		return shttp.Error(err)
	}

	if env == nil || env.AppID != req.App.ID {
		return shttp.NotFound()
	}

	previewURL := admin.MustConfig().PreviewURL(req.App.DisplayName, env.Name)

	if previewURL == "" {
		return shttp.NotFound()
	}

	// The preview runs the user's own code, which could redirect the check to
	// an internal address. Report the redirect status instead of following it.
	res, err := shttp.Head(previewURL).
		SetCheckRedirect(func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}).
		Do()

	var statusCode int

	if err != nil {
		errString := err.Error()

		if strings.Contains(errString, "no such host") {
			statusCode = http.StatusNotFound
		} else if strings.Contains(errString, ".stormkit.dev") && strings.Contains(errString, "stream error") {
			statusCode = http.StatusNotFound
		} else {
			statusCode = http.StatusInternalServerError
		}
	}

	if res != nil {
		statusCode = res.StatusCode
	}

	return &shttp.Response{
		Data: map[string]int{
			"status": statusCode,
		},
	}
}
