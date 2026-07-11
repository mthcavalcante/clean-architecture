package graph

import (
	"github.com/graphql-go/graphql"

	"clean-architecture/internal/usecase"
)

func NewSchema(listOrdersUseCase *usecase.ListOrdersUseCase) (graphql.Schema, error) {
	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id":          &graphql.Field{Type: graphql.String},
			"price":       &graphql.Field{Type: graphql.Float},
			"tax":         &graphql.Field{Type: graphql.Float},
			"final_price": &graphql.Field{Type: graphql.Float},
		},
	})

	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"listOrders": &graphql.Field{
				Type: graphql.NewList(orderType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return listOrdersUseCase.Execute()
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{Query: queryType})
}
