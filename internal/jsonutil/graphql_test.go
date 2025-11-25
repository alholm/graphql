package jsonutil_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/shurcooL/graphql"
	"github.com/shurcooL/graphql/internal/jsonutil"
)

func TestUnmarshalGraphQL(t *testing.T) {
	/*
		query {
			me {
				name
				height
			}
		}
	*/
	type query struct {
		Me struct {
			Name   graphql.String
			Height graphql.Float
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"me": {
			"name": "Luke Skywalker",
			"height": 1.72
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.Me.Name = "Luke Skywalker"
	want.Me.Height = 1.72
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_graphqlTag(t *testing.T) {
	type query struct {
		Foo graphql.String `graphql:"baz"`
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"baz": "bar"
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: "bar",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_jsonTag(t *testing.T) {
	type query struct {
		Foo graphql.String `json:"baz"`
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"foo": "bar"
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: "bar",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_array(t *testing.T) {
	type query struct {
		Foo []graphql.String
		Bar []graphql.String
		Baz []graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"foo": [
			"bar",
			"baz"
		],
		"bar": [],
		"baz": null
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: []graphql.String{"bar", "baz"},
		Bar: []graphql.String{},
		Baz: []graphql.String(nil),
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

// When unmarshaling into an array, its initial value should be overwritten
// (rather than appended to).
func TestUnmarshalGraphQL_arrayReset(t *testing.T) {
	var got = []string{"initial"}
	err := jsonutil.UnmarshalGraphQL([]byte(`["bar", "baz"]`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"bar", "baz"}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_objectArray(t *testing.T) {
	type query struct {
		Foo []struct {
			Name graphql.String
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"foo": [
			{"name": "bar"},
			{"name": "baz"}
		]
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: []struct{ Name graphql.String }{
			{"bar"},
			{"baz"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_pointer(t *testing.T) {
	type query struct {
		Foo *graphql.String
		Bar *graphql.String
	}
	var got query
	got.Bar = new(graphql.String) // Test that got.Bar gets set to nil.
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"foo": "foo",
		"bar": null
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: graphql.NewString("foo"),
		Bar: nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_objectPointerArray(t *testing.T) {
	type query struct {
		Foo []*struct {
			Name graphql.String
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"foo": [
			{"name": "bar"},
			null,
			{"name": "baz"}
		]
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Foo: []*struct{ Name graphql.String }{
			{"bar"},
			nil,
			{"baz"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_pointerWithInlineFragment(t *testing.T) {
	type actor struct {
		User struct {
			DatabaseID uint64
		} `graphql:"... on User"`
		Login string
	}
	type query struct {
		Author actor
		Editor *actor
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"author": {
			"databaseId": 1,
			"login": "test1"
		},
		"editor": {
			"databaseId": 2,
			"login": "test2"
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.Author = actor{
		User:  struct{ DatabaseID uint64 }{1},
		Login: "test1",
	}
	want.Editor = &actor{
		User:  struct{ DatabaseID uint64 }{2},
		Login: "test2",
	}

	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknown(t *testing.T) {
	type query struct {
		KnownField1 struct {
			KnownValue1 graphql.String
		}
		KnownField2 struct {
			KnownValue2 graphql.String
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"knownField1": {
			"knownValue1": "test1"
		},
		"unknownField": {
			"unknownValue": "testUnknown"
		},
		"knownField2": {
			"knownValue2": "test2"
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.KnownField1.KnownValue1 = "test1"
	want.KnownField2.KnownValue2 = "test2"
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownPrimitive(t *testing.T) {
	type query struct {
		Known1 graphql.String
		Known2 graphql.Int
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known1": "value1",
		"unknownString": "ignored",
		"unknownNumber": 42,
		"unknownBool": true,
		"unknownNull": null,
		"known2": 100
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known1: "value1",
		Known2: 100,
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownArray(t *testing.T) {
	type query struct {
		KnownField graphql.String
		KnownArray []graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"knownField": "test",
		"unknownArray": ["item1", "item2", "item3"],
		"knownArray": ["a", "b"]
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		KnownField: "test",
		KnownArray: []graphql.String{"a", "b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownNestedArrays(t *testing.T) {
	type query struct {
		Known graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known": "value",
		"unknownNestedArray": [
			["a", "b"],
			["c", "d"],
			[1, 2, 3]
		]
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known: "value",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownDeeplyNested(t *testing.T) {
	type query struct {
		Known graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known": "value",
		"unknownDeep": {
			"level1": {
				"level2": {
					"level3": {
						"level4": "deep"
					}
				}
			}
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known: "value",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownMixedNesting(t *testing.T) {
	type query struct {
		Field1 graphql.String
		Field2 graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"field1": "first",
		"unknownComplex": {
			"objects": [
				{"name": "obj1", "values": [1, 2, 3]},
				{"name": "obj2", "nested": {"deep": true}}
			],
			"primitive": "text",
			"number": 42
		},
		"field2": "second"
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Field1: "first",
		Field2: "second",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownInNestedStruct(t *testing.T) {
	type query struct {
		Known struct {
			KnownNested  graphql.String
			AnotherKnown graphql.Int
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known": {
			"knownNested": "value",
			"unknownNested": "ignored",
			"unknownObject": {
				"field": "value"
			},
			"anotherKnown": 42
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.Known.KnownNested = "value"
	want.Known.AnotherKnown = 42
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownEmptyObject(t *testing.T) {
	type query struct {
		Known graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known": "value",
		"unknownEmpty": {}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known: "value",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownEmptyArray(t *testing.T) {
	type query struct {
		Known graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"known": "value",
		"unknownEmptyArray": []
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known: "value",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipMultipleUnknownFields(t *testing.T) {
	type query struct {
		Known1 graphql.String
		Known2 graphql.String
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"unknown1": "ignore1",
		"known1": "value1",
		"unknown2": {"nested": "object"},
		"unknown3": [1, 2, 3],
		"known2": "value2",
		"unknown4": true
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Known1: "value1",
		Known2: "value2",
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_skipUnknownWithArrayOfObjects(t *testing.T) {
	type query struct {
		Items []struct {
			Name  graphql.String
			Value graphql.Int
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"items": [
			{
				"name": "item1",
				"value": 10,
				"unknownField": "ignored"
			},
			{
				"name": "item2",
				"unknownNested": {
					"deep": "value"
				},
				"value": 20
			}
		]
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := query{
		Items: []struct {
			Name  graphql.String
			Value graphql.Int
		}{
			{Name: "item1", Value: 10},
			{Name: "item2", Value: 20},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_multipleValues(t *testing.T) {
	type query struct {
		Foo graphql.String
	}
	err := jsonutil.UnmarshalGraphQL([]byte(`{"foo": "bar"}{"foo": "baz"}`), new(query))
	if err == nil {
		t.Fatal("got error: nil, want: non-nil")
	}
	if got, want := err.Error(), "invalid token '{' after top-level value"; got != want {
		t.Errorf("got error: %v, want: %v", got, want)
	}
}

func TestUnmarshalGraphQL_directives(t *testing.T) {
	/*
		query {
			me {
				name @include(if: true)
				height @skip(if: false)
			}
		}
	*/
	type query struct {
		Me struct {
			Name   graphql.String `graphql:"name @include(if: true)"`
			Height graphql.Float  `graphql:"height @skip(if: false)"`
		}
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"me": {
			"name": "Luke Skywalker",
			"height": 1.72
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.Me.Name = "Luke Skywalker"
	want.Me.Height = 1.72
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

func TestUnmarshalGraphQL_union(t *testing.T) {
	/*
		{
			__typename
			... on ClosedEvent {
				createdAt
				actor {login}
			}
			... on ReopenedEvent {
				createdAt
				actor {login}
			}
		}
	*/
	type actor struct{ Login graphql.String }
	type closedEvent struct {
		Actor     actor
		CreatedAt time.Time
	}
	type reopenedEvent struct {
		Actor     actor
		CreatedAt time.Time
	}
	type issueTimelineItem struct {
		Typename      string        `graphql:"__typename"`
		ClosedEvent   closedEvent   `graphql:"... on ClosedEvent"`
		ReopenedEvent reopenedEvent `graphql:"... on ReopenedEvent"`
	}
	var got issueTimelineItem
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"__typename": "ClosedEvent",
		"createdAt": "2017-06-29T04:12:01Z",
		"actor": {
			"login": "shurcooL-test"
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := issueTimelineItem{
		Typename: "ClosedEvent",
		ClosedEvent: closedEvent{
			Actor: actor{
				Login: "shurcooL-test",
			},
			CreatedAt: time.Unix(1498709521, 0).UTC(),
		},
		ReopenedEvent: reopenedEvent{
			Actor: actor{
				Login: "shurcooL-test",
			},
			CreatedAt: time.Unix(1498709521, 0).UTC(),
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}

// Issue https://github.com/shurcooL/githubv4/issues/18.
func TestUnmarshalGraphQL_arrayInsideInlineFragment(t *testing.T) {
	/*
		query {
			search(type: ISSUE, first: 1, query: "type:pr repo:owner/name") {
				nodes {
					... on PullRequest {
						commits(last: 1) {
							nodes {
								url
							}
						}
					}
				}
			}
		}
	*/
	type query struct {
		Search struct {
			Nodes []struct {
				PullRequest struct {
					Commits struct {
						Nodes []struct {
							URL string `graphql:"url"`
						}
					} `graphql:"commits(last: 1)"`
				} `graphql:"... on PullRequest"`
			}
		} `graphql:"search(type: ISSUE, first: 1, query: \"type:pr repo:owner/name\")"`
	}
	var got query
	err := jsonutil.UnmarshalGraphQL([]byte(`{
		"search": {
			"nodes": [
				{
					"commits": {
						"nodes": [
							{
								"url": "https://example.org/commit/49e1"
							}
						]
					}
				}
			]
		}
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}
	var want query
	want.Search.Nodes = make([]struct {
		PullRequest struct {
			Commits struct {
				Nodes []struct {
					URL string `graphql:"url"`
				}
			} `graphql:"commits(last: 1)"`
		} `graphql:"... on PullRequest"`
	}, 1)
	want.Search.Nodes[0].PullRequest.Commits.Nodes = make([]struct {
		URL string `graphql:"url"`
	}, 1)
	want.Search.Nodes[0].PullRequest.Commits.Nodes[0].URL = "https://example.org/commit/49e1"
	if !reflect.DeepEqual(got, want) {
		t.Error("not equal")
	}
}
