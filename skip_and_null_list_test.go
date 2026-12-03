package graphql_test

import (
	"reflect"
	"testing"

	"github.com/graphql-go/graphql"
)

func executeForTest(t *testing.T, executorName string, schema graphql.Schema, request string, variables map[string]interface{}) *graphql.Result {
	t.Helper()
	params := graphql.Params{Schema: schema, RequestString: request, VariableValues: variables}
	var result *graphql.Result
	if executorName == "planned" {
		result = graphql.DoPlannedWithPool(params, &schema, graphql.NewPlanCache(graphql.PlanCacheOptions{}), &graphql.SimpleResultPool{})
	} else {
		result = graphql.Do(params)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	return result
}

// An object whose every selected field is skipped is an empty object, not null, at the root and below.
func TestSkippingEverySelectedFieldKeepsAnEmptyObject(t *testing.T) {
	itemType := graphql.NewObject(graphql.ObjectConfig{
		Name:   "Item",
		Fields: graphql.Fields{"name": &graphql.Field{Type: graphql.String}},
	})
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"item": &graphql.Field{
					Type: itemType,
					Resolve: func(params graphql.ResolveParams) (interface{}, error) {
						return map[string]interface{}{"name": "item0"}, nil
					},
				},
			},
		}),
	})
	if err != nil {
		t.Fatalf("failed to build the schema: %s", err)
	}
	cases := map[string]struct {
		request      string
		expectedData interface{}
	}{
		"root":   {request: `{ item @skip(if: true) { name } }`, expectedData: map[string]interface{}{}},
		"nested": {request: `{ item { name @skip(if: true) } }`, expectedData: map[string]interface{}{"item": map[string]interface{}{}}},
	}
	for _, executorName := range []string{"planned", "unplanned"} {
		for caseName, testCase := range cases {
			t.Run(executorName+"/"+caseName, func(t *testing.T) {
				result := executeForTest(t, executorName, schema, testCase.request, nil)
				if !reflect.DeepEqual(result.Data, testCase.expectedData) {
					t.Fatalf("data = %#v, want %#v", result.Data, testCase.expectedData)
				}
			})
		}
	}
}

// A null variable used as a list element reaches the resolver as nil. A null literal element is
// refused by validation instead.
func TestNullListElementReachesTheResolverAsNil(t *testing.T) {
	var receivedNames interface{}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"echo": &graphql.Field{
					Type: graphql.String,
					Args: graphql.FieldConfigArgument{"names": &graphql.ArgumentConfig{Type: graphql.NewList(graphql.String)}},
					Resolve: func(params graphql.ResolveParams) (interface{}, error) {
						receivedNames = params.Args["names"]
						return "ok", nil
					},
				},
			},
		}),
	})
	if err != nil {
		t.Fatalf("failed to build the schema: %s", err)
	}
	request := `query ($value: String) { echo(names: ["first", $value]) }`
	for _, executorName := range []string{"planned", "unplanned"} {
		t.Run(executorName, func(t *testing.T) {
			receivedNames = nil
			executeForTest(t, executorName, schema, request, map[string]interface{}{"value": nil})
			expectedNames := []interface{}{"first", nil}
			if !reflect.DeepEqual(receivedNames, expectedNames) {
				t.Fatalf("names = %#v, want %#v", receivedNames, expectedNames)
			}
		})
	}
}
