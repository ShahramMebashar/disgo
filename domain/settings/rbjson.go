package settings

import "app/domain/rbjson"

type (
	rbFloat = rbjson.Float
	rawJSON = rbjson.Raw
	object  = rbjson.Object
	member  = rbjson.Member
)

func encode(v any, escapeHTML bool) ([]byte, error) { return rbjson.Encode(v, escapeHTML) }
