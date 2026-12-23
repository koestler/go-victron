package veblerecord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"math"
)

// JSONOptions to be passed to json.Marshal when encoding records.
// Values not available are encoded as NaN in the float.
// This options encodes NaN and ±Inf as null in JSON.
var JSONOptions = json.WithMarshalers(
	json.MarshalToFunc(func(enc *jsontext.Encoder, f float64) error {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return enc.WriteToken(jsontext.Null)
		}
		return errors.ErrUnsupported
	}),
)
