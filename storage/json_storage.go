package storage

import (
	"company-agency-cli/entities"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

const dataFile = "agencies.json"

func WriteAgenciesToFile(agencies []entities.Agency) error {
	data := entities.AgenciesData{
		Agencies: agencies,
	}

	jsonData, err := json.MarshalIndent(data, "", "    ")

	if err != nil {
		return fmt.Errorf("error converting to JSON: %v", err)
	}

	err = ioutil.WriteFile(dataFile, jsonData, 0644)

	if err != nil {
		return fmt.Errorf("error writing file: %v", err)
	}

	return nil
}

func ReadAgenciesFromFile() ([]entities.Agency, error) {
	var data entities.AgenciesData

	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return []entities.Agency{}, nil
	}

	fileData, err := ioutil.ReadFile(dataFile)

	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	err = json.Unmarshal(fileData, &data)

	if err != nil {
		return nil, fmt.Errorf("error parsing JSON: %v", err)
	}

	return data.Agencies, nil
}
