package plugininstall

import "github.com/prunesh/prunesh/internal/pluginregistry"

// List reads active assignments without collecting artifacts.
func List() ([]pluginregistry.Record,error) {
	db,err := pluginregistry.Open()
	if err != nil { return nil,err }
	defer db.Close()
	return db.List()
}
