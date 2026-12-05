// Package compute stores the machines users buy to run their apps on, and
// which app runs on which machine. The tables exist on Stormkit Cloud only.
package compute

import (
	"context"

	"github.com/lib/pq"
	"github.com/stormkit-io/stormkit-io/src/lib/database"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

// Store handles the compute tables.
type Store struct {
	*database.Store
}

// NewStore returns a store instance.
func NewStore() *Store {
	return &Store{
		Store: database.NewStore(),
	}
}

// OwnedAppsParams are the parameters of OwnedApps.
type OwnedAppsParams struct {
	UserID types.ID
	AppIDs []types.ID
}

// OwnedApps returns which of the given apps belong to a team the user owns.
// Only those apps may run on the user's machines.
func (s *Store) OwnedApps(ctx context.Context, p OwnedAppsParams) ([]types.ID, error) {
	rows, err := s.Query(ctx, stmt.ownedApps, pq.Array(p.AppIDs), p.UserID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	ids := []types.ID{}

	for rows.Next() {
		var id types.ID

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, rows.Err()
}

// RegisterMachineParams are the parameters of RegisterMachine.
type RegisterMachineParams struct {
	UserID types.ID

	// Address is where Cloud hosting reaches the machine, as host:port.
	Address string

	// Secret is the plain secret the machine verifies forwarded requests
	// with. It is stored encrypted with the app secret.
	Secret string

	// AppIDs are placed on the machine. Callers check ownership first.
	AppIDs []types.ID
}

// RegisterMachine inserts a machine owned by the user and places the apps on
// it. It returns the new machine's ID.
func (s *Store) RegisterMachine(ctx context.Context, p RegisterMachineParams) (types.ID, error) {
	var machineID types.ID

	row, err := s.QueryRow(
		ctx,
		stmt.registerMachine,
		p.UserID,
		p.Address,
		utils.EncryptToString(p.Secret),
		pq.Array(p.AppIDs),
	)

	if err != nil {
		return 0, err
	}

	err = row.Scan(&machineID)

	return machineID, err
}
