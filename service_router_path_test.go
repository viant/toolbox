package toolbox

import (
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestServiceRoutingEscapedPathParameters(t *testing.T) {
	route := ServiceRouting{
		URI:        "/items/{id}",
		Handler:    func(id string) {},
		Parameters: []string{"id"},
	}
	for _, tc := range []struct {
		path string
		want interface{}
	}{
		{"/items/a%23b?x=1", "a#b"},
		{"/items/a%2Fb%3Fc+d", "a/b?c+d"},
		{"/items/a%2523b", "a%23b"},
		{"/items/a%2Cb", "a,b"},
		{"/items/a%23b,c%2Cd", []string{"a#b", "c,d"}},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		got, err := route.extractParameters(req, httptest.NewRecorder())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got["id"], tc.want) {
			t.Errorf("%s: got %#v, want %#v", tc.path, got["id"], tc.want)
		}
	}
}
