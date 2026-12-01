package lambdahttp

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// Proxy adapts an http.Handler to an AWS Lambda handler for API Gateway HTTP API (payload v2).
func Proxy(handler http.Handler) func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		body, err := decodeBody(event)
		if err != nil {
			return events.APIGatewayV2HTTPResponse{
				StatusCode: http.StatusBadRequest,
				Headers:    map[string]string{"content-type": "application/json"},
				Body:       `{"error":"invalid request body"}`,
			}, nil
		}

		target := event.RawPath
		if target == "" {
			target = "/"
		}
		if event.RawQueryString != "" {
			target += "?" + event.RawQueryString
		}

		req := httptest.NewRequestWithContext(
			ctx,
			event.RequestContext.HTTP.Method,
			target,
			bytes.NewReader(body),
		)
		for key, value := range event.Headers {
			req.Header.Set(key, value)
		}

		if authorizer := event.RequestContext.Authorizer; authorizer != nil && authorizer.JWT != nil {
			claims := authorizer.JWT.Claims
			if groups, ok := claims["cognito:groups"]; ok {
				req.Header.Set("X-Cognito-Groups", groups)
			}
			if email, ok := claims["email"]; ok {
				req.Header.Set("X-Cognito-Email", email)
			}
			if sub, ok := claims["sub"]; ok {
				req.Header.Set("X-Cognito-Sub", sub)
			}
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		resp := rec.Result()
		defer func() { _ = resp.Body.Close() }()
		respBody, _ := io.ReadAll(resp.Body)

		headers := make(map[string]string, len(resp.Header))
		for key, values := range resp.Header {
			headers[strings.ToLower(key)] = strings.Join(values, ",")
		}

		return events.APIGatewayV2HTTPResponse{
			StatusCode: resp.StatusCode,
			Headers:    headers,
			Body:       string(respBody),
		}, nil
	}
}

func decodeBody(event events.APIGatewayV2HTTPRequest) ([]byte, error) {
	if event.Body == "" {
		return nil, nil
	}
	if event.IsBase64Encoded {
		return base64.StdEncoding.DecodeString(event.Body)
	}
	return []byte(event.Body), nil
}
