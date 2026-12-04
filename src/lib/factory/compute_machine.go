package factory

import (
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

// MockComputeMachine is a machine a user bought to run apps on.
type MockComputeMachine struct {
	ID      types.ID
	UserID  types.ID
	Address string
	Secret  string
}

// MockComputeMachine inserts a machine owned by usr, at 10.0.0.5:8080, and
// places the given apps on it. The compute tables exist on Stormkit Cloud
// only, which the test database includes.
func (f *Factory) MockComputeMachine(usr *MockUser, apps ...*MockApp) *MockComputeMachine {
	machine := &MockComputeMachine{
		UserID:  usr.ID,
		Address: "10.0.0.5:8080",
		Secret:  "my-secret",
	}

	err := f.conn.PrepareOrPanic(`
		INSERT INTO skitapi.compute_machines (user_id, machine_address, machine_secret)
		VALUES ($1, $2, $3)
		RETURNING machine_id
	`).QueryRow(machine.UserID, machine.Address, utils.EncryptToString(machine.Secret)).Scan(&machine.ID)

	if err != nil {
		panic(err)
	}

	for _, app := range apps {
		_, err := f.conn.PrepareOrPanic(`
			INSERT INTO skitapi.app_compute (app_id, machine_id) VALUES ($1, $2)
		`).Exec(app.ID, machine.ID)

		if err != nil {
			panic(err)
		}
	}

	return machine
}
