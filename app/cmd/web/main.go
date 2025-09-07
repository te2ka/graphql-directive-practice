package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/te2ka/graphql-directive-practice/auth"
	"github.com/te2ka/graphql-directive-practice/graph"
	"github.com/te2ka/graphql-directive-practice/utils/log"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultPort = "8080"

func main() {
	ctx := log.WithLogID(context.Background(), "bootstrap")

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{},
		Directives: graph.DirectiveRoot{
			IsAuthenticated: isAuthenticated,
		},
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(&customPOST{transport.POST{}})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	slog.InfoContext(ctx, fmt.Sprintf("connect to http://localhost:%s/ for GraphQL playground", port))
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		slog.ErrorContext(ctx, err.Error())
	}
}

func isAuthenticated(ctx context.Context, _ any, next graphql.Resolver) (res any, err error) {
	oc := graphql.GetOperationContext(ctx)

	tokenPrefix := "Bearer "
	tokenStirng := oc.Headers.Get("Authorization")
	if !strings.HasPrefix(tokenStirng, tokenPrefix) {
		return nil, errors.New("invalid token")
	}

	claims, err := auth.ExtractClaims(ctx, strings.TrimPrefix(tokenStirng, tokenPrefix))
	if err != nil {
		return nil, errors.New("unauthorization")
	}

	slog.DebugContext(ctx, "isAuthenticated", slog.Any("claims", claims))

	return next(ctx)
}

type customPOST struct {
	transport.POST
}

var _ graphql.Transport = &customPOST{}

func (t *customPOST) Do(w http.ResponseWriter, r *http.Request, exec graphql.GraphExecutor) {
	ctx := log.WithLogID(r.Context(), strconv.FormatInt(time.Now().UnixNano(), 10))
	t.POST.Do(w, r.WithContext(ctx), exec)
}
