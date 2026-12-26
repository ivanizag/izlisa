package bridge

import _ "embed"

//go:embed licences.json
var licences string

// Licences are those of what there is in the application, as a list in JSON of
// Name, Source, where its source is, and Text. See the folder licences.
func Licences() string {
	return licences
}
