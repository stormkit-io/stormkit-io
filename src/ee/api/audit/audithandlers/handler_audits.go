package audithandlers

import (
	"net/http"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	"github.com/stormkit-io/stormkit-io/src/ee/api/audit"
	"github.com/stormkit-io/stormkit-io/src/ee/api/team"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

var DefaultLimit = 100

func handlerAudits(req *user.RequestContext) *shttp.Response {
	query := req.Query()
	envID := utils.StringToID(query.Get("envId"))
	appID := utils.StringToID(query.Get("appId"))
	teamID := utils.StringToID(query.Get("teamId"))
	beforeID := utils.StringToID(query.Get("beforeId"))

	if envID == 0 && appID == 0 && teamID == 0 {
		return &shttp.Response{
			Status: http.StatusBadRequest,
			Data: map[string]string{
				"error": "At least one of the following properties are required: envId, appId, teamId.",
			},
		}
	}

	if !req.User.IsAdmin {
		ok, err := isMemberOfFilters(req, envID, appID, teamID)

		if err != nil {
			return shttp.Error(err)
		}

		if !ok {
			return shttp.NotFound()
		}
	}

	audits, err := audit.NewStore().SelectAudits(req.Context(), audit.AuditFilters{
		EnvID:    envID,
		AppID:    appID,
		TeamID:   teamID,
		BeforeID: beforeID,
		Limit:    DefaultLimit,
	})

	if err != nil {
		return shttp.Error(err)
	}

	response := []map[string]any{}
	auditsLen := len(audits)
	pagination := map[string]any{
		"hasNextPage": false,
	}

	if auditsLen > DefaultLimit {
		pagination["hasNextPage"] = true
		pagination["beforeId"] = audits[auditsLen-2].ID.String()
		audits = audits[:auditsLen-1]
	}

	for _, audit := range audits {
		response = append(response, audit.ToMap())
	}

	return &shttp.Response{
		Status: http.StatusOK,
		Data: map[string]any{
			"audits":     response,
			"pagination": pagination,
		},
	}
}

// isMemberOfFilters reports whether the user is a member of the team behind
// every filter given: the team itself, the app's team and the environment's
// app's team. A filter that points to nothing fails the check.
func isMemberOfFilters(req *user.RequestContext, envID, appID, teamID types.ID) (bool, error) {
	ctx := req.Context()
	store := app.NewStore()
	teamIDs := []types.ID{}

	if teamID != 0 {
		teamIDs = append(teamIDs, teamID)
	}

	if appID != 0 {
		a, err := store.AppByID(ctx, appID)

		if err != nil || a == nil {
			return false, err
		}

		teamIDs = append(teamIDs, a.TeamID)
	}

	if envID != 0 {
		a, err := store.AppByEnvID(ctx, envID)

		if err != nil || a == nil {
			return false, err
		}

		teamIDs = append(teamIDs, a.TeamID)
	}

	for _, id := range teamIDs {
		if !team.NewStore().IsMember(ctx, req.User.ID, id) {
			return false, nil
		}
	}

	return true, nil
}
