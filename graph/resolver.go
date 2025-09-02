// package graph
//
// // This file will not be regenerated automatically.
// //
// // It serves as dependency injection for your app, add any dependencies you require here.
//
// type Resolver struct{}

package graph

import "github.com/CodeGeetha/graphql-gin-app/graph/model"

type Resolver struct {
	Users []*model.User
}
