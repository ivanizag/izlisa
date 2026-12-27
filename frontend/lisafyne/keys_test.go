package main

import (
	"testing"

	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
)

func TestKeys(t *testing.T) {
	reached := map[string]bool{}
	for _, key := range hostKeys {
		if _, known := lisalayout.Codes[key.name]; !known {
			t.Errorf("there is no key %v on the Lisa", key.name)
		}
		reached[key.name] = true
	}
	for _, system := range []string{"linux", "windows", "darwin"} {
		names := map[int]string{}
		for _, key := range hostKeys {
			code := key.code(system)
			if other, taken := names[code]; taken {
				t.Errorf("%v: %v and %v have the code %v", system, other, key.name, code)
			}
			names[code] = key.name
		}
	}
	// A keyboard of today has none of these: they are on the one to click
	missing := map[string]bool{"OptionRight": true, "Enter": true, "Pad,": true}
	for _, key := range lisalayout.Lisa() {
		if !reached[key.Name] && !missing[key.Name] {
			t.Errorf("no key of the computer is the %v", key.Name)
		}
	}
}
