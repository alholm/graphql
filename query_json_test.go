package graphql_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/shurcooL/graphql"
)

// serveJSON returns a client whose server always responds with the given GraphQL
// envelope, so QueryJSON's decoding can be exercised in isolation.
func serveJSON(t *testing.T, payload string) *graphql.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(srv.Close)
	return graphql.NewClient(srv.URL, srv.Client())
}

// upperString is a custom scalar (implements json.Unmarshaler) used to prove QueryJSON
// invokes UnmarshalJSON.
type upperString string

func (u *upperString) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*u = upperString(strings.ToUpper(s))
	return nil
}

// TestQueryJSON_decodesValues covers the "non-standard" JSON values: escaped JSON,
// escaped control characters, unicode/surrogate-pair escapes, integer/float extremes,
// null, empty containers, raw passthrough, and a custom scalar.
func TestQueryJSON_decodesValues(t *testing.T) {
	const payload = `{"data":{
		"escapedJSON":"{\"a\":1,\"b\":[true,null]}",
		"controls":"a\nb\tc\"d\\e",
		"unicode":"café-中",
		"emoji":"😀",
		"bigInt":9223372036854775807,
		"float":1.5e3,
		"flag":true,
		"nilPtr":null,
		"setPtr":"x",
		"emptyStr":"",
		"emptyArr":[],
		"raw":{"keep":"raw"},
		"scalar":"hello"
	}}`

	var q struct {
		EscapedJSON string          `json:"escapedJSON"`
		Controls    string          `json:"controls"`
		Unicode     string          `json:"unicode"`
		Emoji       string          `json:"emoji"`
		BigInt      int64           `json:"bigInt"`
		Float       float64         `json:"float"`
		Flag        bool            `json:"flag"`
		NilPtr      *string         `json:"nilPtr"`
		SetPtr      *string         `json:"setPtr"`
		EmptyStr    string          `json:"emptyStr"`
		EmptyArr    []int           `json:"emptyArr"`
		Raw         json.RawMessage `json:"raw"`
		Scalar      upperString     `json:"scalar"`
	}
	if err := serveJSON(t, payload).QueryJSON(context.Background(), &q, nil); err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name string
		got  any
		want any
	}{
		{"escaped JSON string", q.EscapedJSON, `{"a":1,"b":[true,null]}`},
		{"escaped control chars", q.Controls, "a\nb\tc\"d\\e"},
		{"unicode escapes", q.Unicode, "café-中"},
		{"surrogate-pair emoji", q.Emoji, "😀"},
		{"max int64", q.BigInt, int64(9223372036854775807)},
		{"float with exponent", q.Float, 1500.0},
		{"bool", q.Flag, true},
		{"null into pointer", q.NilPtr, (*string)(nil)},
		{"empty string", q.EmptyStr, ""},
		{"custom json.Unmarshaler scalar", q.Scalar, upperString("HELLO")},
	}
	for _, c := range checks {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s: got %#v, want %#v", c.name, c.got, c.want)
		}
	}
	if q.SetPtr == nil || *q.SetPtr != "x" {
		t.Errorf("set pointer: got %v, want \"x\"", q.SetPtr)
	}
	if q.EmptyArr == nil || len(q.EmptyArr) != 0 {
		t.Errorf("empty array: got %#v, want non-nil empty slice", q.EmptyArr)
	}
	if string(q.Raw) != `{"keep":"raw"}` {
		t.Errorf("raw message: got %s, want %s", q.Raw, `{"keep":"raw"}`)
	}
}

func TestQueryJSON_valueSemantics(t *testing.T) {
	t.Run("duplicate keys: last value wins", func(t *testing.T) {
		var q struct {
			Flag bool `json:"flag"`
		}
		if err := serveJSON(t, `{"data":{"flag":false,"flag":true}}`).QueryJSON(context.Background(), &q, nil); err != nil {
			t.Fatal(err)
		}
		if !q.Flag {
			t.Errorf("got %v, want true (last duplicate wins)", q.Flag)
		}
	})

	t.Run("unknown fields are ignored", func(t *testing.T) {
		var q struct {
			Known string `json:"known"`
		}
		if err := serveJSON(t, `{"data":{"known":"v","extra":{"nested":1}}}`).QueryJSON(context.Background(), &q, nil); err != nil {
			t.Fatal(err)
		}
		if q.Known != "v" {
			t.Errorf("got %q, want %q", q.Known, "v")
		}
	})

	t.Run("type mismatch returns an error", func(t *testing.T) {
		var q struct {
			N int `json:"n"`
		}
		err := serveJSON(t, `{"data":{"n":"not-a-number"}}`).QueryJSON(context.Background(), &q, nil)
		if err == nil {
			t.Fatal("expected a decode error, got nil")
		}
	})
}

// TestQueryJSON_fieldMatching documents the contract: QueryJSON matches by encoding/json
// rules only — json tag, else case-insensitive field name — and ignores the graphql tag
// when decoding. Rows that MISS are silent (no error), so the field stays zero.
func TestQueryJSON_fieldMatching(t *testing.T) {
	t.Run("a: no tags, field name matches key", func(t *testing.T) {
		var q struct {
			Foo string
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Foo, "v")
	})

	t.Run("b: json tag, field name differs from key", func(t *testing.T) {
		var q struct {
			Bar string `json:"foo"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Bar, "v")
	})

	t.Run("c: graphql tag, field name matches key", func(t *testing.T) {
		var q struct {
			Foo string `graphql:"foo"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Foo, "v")
	})

	t.Run("d: graphql and json tags both match key", func(t *testing.T) {
		var q struct {
			X string `graphql:"foo" json:"foo"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.X, "v")
	})

	t.Run("e: graphql tag, field name differs, no json tag -> MISS", func(t *testing.T) {
		var q struct {
			Bar string `graphql:"foo"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Bar, "") // graphql tag is ignored for decode; "Bar" != "foo"
	})

	t.Run("f: json tag fixes the field-name mismatch", func(t *testing.T) {
		var q struct {
			Bar string `graphql:"foo" json:"foo"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Bar, "v")
	})

	t.Run("g: graphql and json tags disagree -> MISS", func(t *testing.T) {
		var q struct {
			X string `graphql:"a" json:"b"`
		}
		mustQueryJSON(t, `{"data":{"a":"v"}}`, &q) // server keys by the graphql field
		assertField(t, q.X, "")                    // json tag points at "b", absent
	})

	t.Run("h: inline fragment -> MISS", func(t *testing.T) {
		var q struct {
			Entity struct {
				Inner struct {
					Name string `json:"name"`
				} `graphql:"... on Foo"`
			} `json:"entity"`
		}
		mustQueryJSON(t, `{"data":{"entity":{"name":"v"}}}`, &q)
		assertField(t, q.Entity.Inner.Name, "") // fragment merges into parent; no "inner" key
	})

	t.Run(`i: json:"-" drops the field`, func(t *testing.T) {
		var q struct {
			Foo string `json:"-"`
		}
		mustQueryJSON(t, `{"data":{"foo":"v"}}`, &q)
		assertField(t, q.Foo, "")
	})
}

func TestQueryJSON_returnsGraphQLErrors(t *testing.T) {
	var q struct {
		Foo string `json:"foo"`
	}
	err := serveJSON(t, `{"errors":[{"message":"boom"}]}`).QueryJSON(context.Background(), &q, nil)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("got %v, want error %q", err, "boom")
	}
}

func mustQueryJSON(t *testing.T, payload string, q any) {
	t.Helper()
	if err := serveJSON(t, payload).QueryJSON(context.Background(), q, nil); err != nil {
		t.Fatal(err)
	}
}

func assertField(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
