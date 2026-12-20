package apk

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type Reader struct {
	path string
}

func NewReader(path string) *Reader {
	return &Reader{path: path}
}

func (r *Reader) Read() (domain.AppVersion, error) {
	body, err := os.ReadFile(r.path)
	if err != nil {
		return domain.AppVersion{}, err
	}

	var metadata outputMetadata
	if err := json.Unmarshal(body, &metadata); err != nil {
		return domain.AppVersion{}, err
	}

	element := metadata.universalElement()
	if element == nil {
		return domain.AppVersion{}, errors.New("apk metadata does not contain elements")
	}

	return domain.AppVersion{
		VersionCode: element.VersionCode,
		VersionName: element.VersionName,
	}, nil
}

type outputMetadata struct {
	Elements []outputElement `json:"elements"`
}

type outputElement struct {
	Type        string `json:"type"`
	VersionCode int    `json:"versionCode"`
	VersionName string `json:"versionName"`
}

func (metadata *outputMetadata) universalElement() *outputElement {
	for i := range metadata.Elements {
		if metadata.Elements[i].Type == "UNIVERSAL" {
			return &metadata.Elements[i]
		}
	}
	if len(metadata.Elements) == 0 {
		return nil
	}
	return &metadata.Elements[0]
}
