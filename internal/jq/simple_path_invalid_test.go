package jq

import "testing"

func TestKeysAtSimplePathRejectsInvalidJq(t *testing.T) {
	svc, err := NewService([]byte(`{"a":{"b":{"x":1}},"1":{"y":2}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".a.", "..a", ".a..b"} {
		if keys, err := svc.KeysAt(p); err == nil {
			t.Errorf("KeysAt(%q) = %v, nil; want parse error like jq", p, keys)
		}
	}
	if keys, err := svc.KeysAt(".1"); err != nil || keys != nil {
		t.Errorf("KeysAt(\".1\") = %v, %v; want nil, nil (jq evaluates .1 as the number 0.1)", keys, err)
	}
}
