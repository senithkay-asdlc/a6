package main

import "encoding/json"

// unmarshalJSON is a small helper to decode JSONB bytes into a value.
func unmarshalJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
