package back_list

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Servers struct {
	Servers []Parameters `json:"servers"`
}
type Parameters struct {
	Name string `json: "name"`
	Host string `json: "host"`
	Port int64  `json: "port"`
}

func _open_catalog() (*os.File, error) {

	jFile, err := os.Open("catalog.json")
	if err != nil {
		return nil, fmt.Errorf("Error open file catalog: %w", err)
	}

	return jFile, nil
}

func _read_catalog() ([]byte, error) {

	jFile, err := _open_catalog()
	if err != nil {
		return nil, err
	}
	defer jFile.Close()

	jsonB, err := io.ReadAll(jFile)
	if err != nil {
		return nil, fmt.Errorf("Error read file catalog: %w", err)
	}

	return jsonB, nil
}

func (s *Servers) GetServer() ([]Parameters, error) {

	jsonB, err := _read_catalog()
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(jsonB, s)
	if err != nil {
		return nil, fmt.Errorf("Error retrieving server from catalog: %w", err)
	}

	return s.Servers, nil
}
