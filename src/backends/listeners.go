package backends

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
)

type Catalog struct {
	Servers []Parameters `json:"servers"`
}
type Parameters struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int64  `json:"port"`
}

func _open_catalog() (*os.File, error) {

	catalogPath := os.Getenv("CATALOG_PATH")
	if catalogPath == "" {
		catalogPath = "/app/config/catalog.json"
	}
	jFile, err := os.Open(catalogPath)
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

func (c *Catalog) GetServersCatalog() error {

	jsonB, err := _read_catalog()
	if err != nil {
		return fmt.Errorf("Error while reading for get server catalog: %w", err)
	}

	err = json.Unmarshal(jsonB, c)
	if err != nil {
		return fmt.Errorf("Error retrieving and listing servers from catalog: %w", err)
	}

	var urls ProxiesList
	for _, s := range c.Servers {
		serveUrl := url.URL{
			Scheme: "http",
			Host:   fmt.Sprintf("%s:%d", s.Host, s.Port),
		}
		urls = append(urls, Proxies{
			Name: s.Name,
			Url:  serveUrl,
		})
	}

	if len(urls) == 0 {
		return fmt.Errorf("No servers in catalog")
	}

	ProxiesPointer.Store(&urls)

	return nil
}
