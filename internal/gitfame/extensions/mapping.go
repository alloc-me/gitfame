package extensions

import "strings"

func fromExtensions(set map[string]struct{}, ext []string) {
	for _, e := range ext {
		set[e] = struct{}{}
	}
}

func BuildFilterSet(extensions []string, languages []string) (map[string]struct{}, error) {
	set := make(map[string]struct{}, len(extensions)+len(languages))

	fromExtensions(set, extensions)

	if len(languages) == 0 {
		return set, nil
	}

	langToExt, err := loadExtensionsFromConfig()
	if err != nil {
		return nil, err
	}

	for _, language := range languages {
		if extensions, ok := langToExt[strings.ToLower(language)]; ok {
			fromExtensions(set, extensions)
		}
	}

	return set, nil
}
