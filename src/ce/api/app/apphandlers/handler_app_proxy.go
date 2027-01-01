package apphandlers

import (
	"net/http"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

const (
	envStatusNone   = "none"
	envStatusStatic = "static"
	envStatusServer = "server"
)

type envStatus struct {
	Kind    string `json:"kind"`
	Healthy bool   `json:"healthy"`
	Status  int    `json:"status,omitempty"`
}

// handlerAppProxy reports whether the environment's published deployment is
// serving. A static deployment is healthy when its build succeeded. A
// deployment with a server command is healthy when the server answers its
// preview URL with a status below 500, so a backend that returns 404 on / or
// redirects still counts as up. The URL is built on the server from the
// environment, so callers cannot point the check at another host.
func handlerAppProxy(req *app.RequestContext) *shttp.Response {
	env, err := buildconf.NewStore().EnvironmentByID(req.Context(), req.EnvID)

	if err != nil {
		return shttp.Error(err)
	}

	if env == nil || env.AppID != req.App.ID {
		return shttp.NotFound()
	}

	deployments, err := deploy.NewStore().MyDeployments(req.Context(), &deploy.DeploymentsQueryFilters{
		EnvID:     env.ID,
		Published: utils.Ptr(true),
		Limit:     1,
	})

	if err != nil {
		return shttp.Error(err)
	}

	if len(deployments) == 0 {
		return &shttp.Response{Data: envStatus{Kind: envStatusNone}}
	}

	d := deployments[0]
	built := d.ExitCode.Valid && d.ExitCode.ValueOrZero() == 0

	if !hasServerCmd(d) {
		return &shttp.Response{Data: envStatus{Kind: envStatusStatic, Healthy: built}}
	}

	previewURL := admin.MustConfig().PreviewURL(req.App.DisplayName, env.Name)

	if previewURL == "" {
		return shttp.NotFound()
	}

	// The preview runs the user's own code, which could redirect the check to
	// an internal address. A redirect already means the server is up, so it
	// is never followed.
	res, err := shttp.Head(previewURL).
		SetCheckRedirect(func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}).
		Do()

	status := envStatus{Kind: envStatusServer}

	if err == nil && res != nil {
		status.Status = res.StatusCode
		status.Healthy = res.StatusCode < http.StatusInternalServerError
	}

	return &shttp.Response{Data: status}
}

// hasServerCmd reports whether the deployment was built with a server command,
// read from its config snapshot so later changes to the environment don't
// affect it.
func hasServerCmd(d *deploy.Deployment) bool {
	build, ok := d.Snapshot()["build"].(map[string]any)

	if !ok {
		return false
	}

	cmd, _ := build["serverCmd"].(string)

	return cmd != ""
}
