package logging

import (
	"reflect"
	"testing"
)

// SEC-007: there is no configuration or per-line switch that turns masking off.
func TestMaskingHasNoOffSwitch(t *testing.T) {
	for _, c := range []struct {
		typ   reflect.Type
		field string
	}{{reflect.TypeOf(Config{}), "AESDisabled"}, {reflect.TypeOf(AttrOption{}), "EncryptStatus"}} {
		if _, ok := c.typ.FieldByName(c.field); ok {
			t.Errorf("%s.%s can disable masking", c.typ.Name(), c.field)
		}
	}
}
