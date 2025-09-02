package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/CodeGeetha/graphql-gin-app/graph"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

//1Create and Initialize project
//mkdir graphql-gin-app
//cd graphql-gin-app
//
//# Initialize Go module
//go mod init github.com/CodeGeetha/graphql-gin-app
//2. Install gqlgen
//go get github.com/99designs/gqlgen@latest
//3. Initialize gqlgen
//go run github.com/99designs/gqlgen init
//This will create:
//graph/
//├── generated.go
//├── model/models_gen.go
//├── resolver.go
//├── schema.graphqls
//└── schema.resolvers.go
//gqlgen.yml
//server.go

//After changing schema.resolvers.go  and resolver.go to our custom changes
//We need to run following command for auto changing in generated.go ====>   go run github.com/99designs/gqlgen generate
//If some error comes like sum dependencies missing then add missing dependencing
//go get github.com/99designs/gqlgen@v0.17.78
//go get github.com/99designs/gqlgen/codegen/config@v0.17.78
//go get github.com/99designs/gqlgen/internal/imports@v0.17.78
//go get github.com/99designs/gqlgen/api@v0.17.78
//go get github.com/99designs/gqlgen/codegen@v0.17.78
//after installing dependencies go run github.com/99designs/gqlgen generate

//Quick checklist:
//
//Make sure schema.graphqls has your Mutation type defined.
//
//Run:
//
//go run github.com/99designs/gqlgen generate
//
//
//Implement all missing resolvers (CreateUser, etc.).
//
//Start your server again.
