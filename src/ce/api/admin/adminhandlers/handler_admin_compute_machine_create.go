package adminhandlers

import (
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appcache"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/compute"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/slog"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
)

// minComputeSecretLength matches `openssl rand -hex 16`, which the machine's
// setup uses.
const minComputeSecretLength = 32

type computeMachineCreateRequest struct {
	UserID  types.ID   `json:"userId"`
	Address string     `json:"address"`
	Secret  string     `json:"secret"`
	AppIDs  []types.ID `json:"appIds"`
}

// handlerAdminComputeMachineCreate registers a machine a user bought and
// places apps on it. Cloud encrypts the machine secret with its own app
// secret, so whoever registers the machine never needs that key.
func handlerAdminComputeMachineCreate(req *user.RequestContext) *shttp.Response {
	data := &computeMachineCreateRequest{}

	if err := req.Post(data); err != nil {
		return shttp.Error(err)
	}

	if errs := data.validate(); len(errs) > 0 {
		return shttp.BadRequest(map[string]any{"errors": errs})
	}

	owner, err := user.NewStore().UserByID(data.UserID)

	if err != nil {
		return shttp.Error(err)
	}

	if owner == nil {
		return shttp.BadRequest(map[string]any{"error": "User not found"})
	}

	store := compute.NewStore()

	owned, err := store.OwnedApps(req.Context(), compute.OwnedAppsParams{
		UserID: data.UserID,
		AppIDs: data.AppIDs,
	})

	if err != nil {
		return shttp.Error(err)
	}

	if len(owned) != len(data.AppIDs) {
		return shttp.BadRequest(map[string]any{
			"error": "Every app must belong to a team the user owns",
		})
	}

	machineID, err := store.RegisterMachine(req.Context(), compute.RegisterMachineParams{
		UserID:  data.UserID,
		Address: data.Address,
		Secret:  data.Secret,
		AppIDs:  data.AppIDs,
	})

	if err != nil {
		return shttp.Error(err)
	}

	// Cached configs of the placed apps still point at Cloud.
	for _, appID := range data.AppIDs {
		envs, err := buildconf.NewStore().ListEnvironments(req.Context(), appID)

		if err != nil {
			slog.Errorf("cannot list environments of app %d to reset cache: %v", appID, err)
			continue
		}

		for _, env := range envs {
			if err := appcache.Service().Reset(env.ID); err != nil {
				slog.Errorf("cannot reset cache of env %d: %v", env.ID, err)
			}
		}
	}

	return &shttp.Response{
		Status: http.StatusCreated,
		Data: map[string]any{
			"machineId": machineID,
		},
	}
}

// validate returns what is wrong with the request, if anything.
func (data *computeMachineCreateRequest) validate() []string {
	errs := []string{}

	if data.UserID == 0 {
		errs = append(errs, "userId is required")
	}

	host, port, err := net.SplitHostPort(data.Address)

	if err != nil || host == "" {
		errs = append(errs, "address must be host:port")
	} else if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		errs = append(errs, "address has an invalid port")
	}

	if len(data.Secret) < minComputeSecretLength {
		errs = append(errs, fmt.Sprintf("secret must be at least %d characters", minComputeSecretLength))
	}

	seen := map[types.ID]bool{}

	for _, id := range data.AppIDs {
		if id == 0 || seen[id] {
			errs = append(errs, "appIds must be unique, non-zero IDs")
			break
		}

		seen[id] = true
	}

	return errs
}
