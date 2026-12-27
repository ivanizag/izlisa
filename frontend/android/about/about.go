// Package about has what the application tells of itself
package about

import _ "embed"

//go:generate go run github.com/ivanizag/izlisa/frontend/shared/licences -o licences.json -on android/arm64,android/amd64 -kotlin ../../shared/bridge golang.org/x/mobile/bind/seq

//go:embed licences.json
var licences string

// Licences are those of what there is in the application, as a list in JSON of
// Name, Source, where its source is, and Text. See the package licences.
func Licences() string {
	return licences
}
