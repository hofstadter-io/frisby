package frisby

import (
	"io/ioutil"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mozillazg/request"
)

func TestExpectJsonTypeInt(t *testing.T) {
	saved := Global
	defer func() { Global = saved }()
	Global.Errs = make(map[string][]error)

	for _, tc := range []struct {
		value string
		match bool
	}{
		{"42", true},
		{"-1", true},
		{"3.5", false},
		{`"42"`, false},
	} {
		f := Create("integer")
		f.Resp = &request.Response{Response: &http.Response{
			Body: ioutil.NopCloser(strings.NewReader(`{"foobar":` + tc.value + `}`)),
		}}
		f.ExpectJsonType("foobar", reflect.Int)
		if (f.Error() == nil) != tc.match {
			t.Errorf("value %s: expected match=%t, got error %v", tc.value, tc.match, f.Error())
		}
	}
}
