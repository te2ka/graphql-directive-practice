package auth

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/coreos/go-oidc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/te2ka/graphql-directive-practice/utils/log"
	"golang.org/x/oauth2"
)

var (
	awsRegion           = "ap-northeast-1"
	cognitoUserPoolID   string
	cognitoClientID     string
	cognitoClientSecret string
	cognitoRedirectURL  string
	cognitoIssuerURL    string
	provider            *oidc.Provider
	oauth2Config        oauth2.Config
)

func init() {
	ctx := log.WithLogID(context.Background(), "auth - init")

	cognitoUserPoolID = os.Getenv("COGNITO_USER_POOL_ID")
	cognitoClientID = os.Getenv("COGNITO_CLIENT_ID")
	cognitoClientSecret = os.Getenv("COGNITO_CLIENT_SECRET")
	cognitoRedirectURL = os.Getenv("COGNITO_REDIRECT_URL")
	cognitoIssuerURL = fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", awsRegion, cognitoUserPoolID)

	var err error
	provider, err = oidc.NewProvider(ctx, cognitoIssuerURL)
	if err != nil {
		slog.ErrorContext(ctx, err.Error())
	}

	oauth2Config = oauth2.Config{
		ClientID:     cognitoClientID,
		ClientSecret: cognitoClientSecret,
		RedirectURL:  cognitoRedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "email", "openid", "phone"},
	}
}

func ExchangeCodeToAccessToken(ctx context.Context, code string) (string, error) {
	token, err := oauth2Config.Exchange(ctx, code)
	if err != nil {
		return "", err
	}

	return token.AccessToken, nil
}

func ExtractClaims(ctx context.Context, tokenString string) (jwt.MapClaims, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, err
	}

	claims, _ := token.Claims.(jwt.MapClaims)

	return claims, nil
}
