package main

import (
	"encoding/json"
	"io/ioutil"
)

func LoadUnits(filename string) (map[string]uint32, error) {
	unitData, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	units := make(map[string]uint32)
	err = json.Unmarshal(unitData, &units)
	if err != nil {
		return nil, err
	}
	return units, nil
}
