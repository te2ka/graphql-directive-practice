package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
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

	gqlsrv := NewGqlServer()

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", gqlsrv)

	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", port),
		BaseContext: func(l net.Listener) context.Context {
			return log.WithLogID(context.Background(), time.Now().String())
		},
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
		<-sig

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			slog.InfoContext(ctx, fmt.Sprintf("HTTP server Shutdown: %v", err))
		}
	})

	wg.Go(func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			slog.ErrorContext(ctx, err.Error())
		}
	})

	wg.Wait()

	slog.InfoContext(ctx, "shutdown")
}

func NewGqlServer() *handler.Server {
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

	return srv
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
