package jsonschema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/miraassist/mira-app/internal/excerpt"
)

// Prop is one key of an ordered object with its value.
type Prop struct {
	Name  string
	Value any
}

// Props is a JSON object that keeps the order its keys were written in: a
// schema's properties (docs/spec/schemas.md, decision 13). A Go map is
// written sorted by key, and a server that writes an answer in the schema's
// order then makes the model start with the wrong key.
type Props []Prop

// MarshalJSON writes the keys in their order.
func (p Props) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, e := range p {
		if i > 0 {
			b.WriteByte(',')
		}
		name, err := json.Marshal(e.Name)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(e.Value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name, err)
		}
		b.Write(name)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Get is the value of a key, and whether the object has it.
func (p Props) Get(name string) (any, bool) {
	for _, e := range p {
		if e.Name == name {
			return e.Value, true
		}
	}
	return nil, false
}

// Set gives a key its value: in its place when the object has it, else at
// the end.
func (p *Props) Set(name string, value any) {
	for i := range *p {
		if (*p)[i].Name == name {
			(*p)[i].Value = value
			return
		}
	}
	*p = append(*p, Prop{name, value})
}

// Delete leaves a key out.
func (p *Props) Delete(name string) {
	for i := range *p {
		if (*p)[i].Name == name {
			*p = append((*p)[:i], (*p)[i+1:]...)
			return
		}
	}
}

// Ordered reads a JSON value with every object in it as Props, so that it is
// written again in the order it came in; a list is []any, a number a
// json.Number.
func Ordered(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := ordered(dec)
	if err == nil {
		if _, more := dec.Token(); more != io.EOF {
			err = fmt.Errorf("something follows the value")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("unreadable JSON %q: %w", excerpt.Bytes(raw), err)
	}
	return v, nil
}

func ordered(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		p := Props{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := ordered(dec)
			if err != nil {
				return nil, err
			}
			p.Set(key.(string), v) // the decoder lets only a text be a key
		}
		_, err := dec.Token()
		return p, err
	case json.Delim('['):
		l := []any{}
		for dec.More() {
			v, err := ordered(dec)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		_, err := dec.Token()
		return l, err
	}
	return tok, nil
}
