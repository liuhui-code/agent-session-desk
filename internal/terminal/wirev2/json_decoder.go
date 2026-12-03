package wirev2

import "io"

// JSONDecoder rejects malformed/over-budget JSON before an endpoint creates
// typed objects. Success is not a schema, identity, or input authorization.
type JSONDecoder struct{ wire Decoder }

func (d *JSONDecoder) Next(r io.Reader) (Message, JSONUsage, error) {
	message, err := d.wire.Next(r)
	if err != nil {
		return Message{}, JSONUsage{}, err
	}
	usage, err := InspectJSON(message.Kind, message.Data)
	if err != nil {
		d.wire.fail(err) // Clear both assembly slots; failure cannot be reused.
		return Message{}, JSONUsage{}, err
	}
	return message, usage, nil
}
