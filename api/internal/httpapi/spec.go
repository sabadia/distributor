package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/danielgtaylor/huma/v2"
)

// Spec renders the OpenAPI document as stable, indented JSON.
//
// The 3.0 downgrade is emitted because the Dart client generator handles it better than 3.1.
func Spec(api huma.API) ([]byte, error) {
	raw, err := api.OpenAPI().Downgrade()
	if err != nil {
		return nil, fmt.Errorf("downgrade openapi: %w", err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return nil, fmt.Errorf("indent openapi: %w", err)
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}
