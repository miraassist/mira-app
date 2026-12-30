package jsonschema

import (
	"encoding/json"
	"testing"
)

func TestOrderedKeepsTheOrderOfEveryObject(t *testing.T) {
	in := `{"z":1,"a":{"y":[{"d":null,"c":1.50}],"b":true},"m":[],"e":{}}`
	v, err := Ordered([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := json.Marshal(v); err != nil || string(out) != in {
		t.Errorf("written again: %s, %v", out, err)
	}
	for _, bad := range []string{``, `{"a":1`, `{"a":1} 2`, `[1,`, `{1:2}`} {
		if v, err := Ordered([]byte(bad)); err == nil {
			t.Errorf("%q was read as %v", bad, v)
		}
	}
}

func TestPropsSetAndDeleteKeepTheRestInPlace(t *testing.T) {
	p := Props{{"title", 1}, {"summary", 2}, {"automation", 3}}
	p.Set("title", 4)
	p.Set("exclude", 5)
	p.Delete("summary")
	p.Delete("nothing")
	if out, _ := json.Marshal(p); string(out) != `{"title":4,"automation":3,"exclude":5}` {
		t.Errorf("written: %s", out)
	}
	if v, ok := p.Get("automation"); !ok || v != 3 {
		t.Errorf("automation: %v, %v", v, ok)
	}
	if _, ok := p.Get("summary"); ok {
		t.Error("summary is still there")
	}
}
