module github.com/te2ka/graphql-directive-practice

go 1.25.1

replace github.com/te2ka/graphql-directive-practice/utils/log => ../utils/log

tool github.com/99designs/gqlgen

require (
	github.com/99designs/gqlgen v0.17.78
	github.com/coreos/go-oidc v2.4.0+incompatible
	github.com/golang-jwt/jwt/v5 v5.3.0
	github.com/te2ka/graphql-directive-practice/utils/log v0.0.0-00010101000000-000000000000
	github.com/vektah/gqlparser/v2 v2.5.30
	golang.org/x/oauth2 v0.30.0
)

require (
	github.com/agnivade/levenshtein v1.2.1 // indirect
	github.com/cpuguy83/go-md2man/v2 v2.0.7 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/pquerna/cachecontrol v0.2.0 // indirect
	github.com/russross/blackfriday/v2 v2.1.0 // indirect
	github.com/sosodev/duration v1.3.1 // indirect
	github.com/urfave/cli/v2 v2.27.7 // indirect
	github.com/xrash/smetrics v0.0.0-20240521201337-686a1a2994c1 // indirect
	golang.org/x/crypto v0.41.0 // indirect
	golang.org/x/mod v0.26.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
	golang.org/x/text v0.28.0 // indirect
	golang.org/x/tools v0.35.0 // indirect
	gopkg.in/go-jose/go-jose.v2 v2.6.3 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
