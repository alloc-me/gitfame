package extensions

import (
	"encoding/json"
	"strings"

	"github.com/alloc-me/gitfame/configs"
)

type languageExtensions struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

func loadExtensionsFromConfig() (map[string][]string, error) {
	data := configs.LanguageExtensions
	var list []languageExtensions
	err := json.Unmarshal(data, &list)
	if err != nil {
		return nil, err
	}

	setLanguageToExtensions := make(map[string][]string, len(list))
	for _, el := range list {
		setLanguageToExtensions[strings.ToLower(el.Name)] = el.Extensions
	}

	return setLanguageToExtensions, nil
}
