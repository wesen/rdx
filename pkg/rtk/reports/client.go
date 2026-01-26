package reports

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/pkg/errors"
)

const graphqlPath = "/graphql"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	client := httpClient
	if client == nil {
		client = http.DefaultClient
	}
	return &Client{
		baseURL:    strings.TrimSpace(baseURL),
		httpClient: client,
	}
}

func (c *Client) GraphQLURL() string {
	base := strings.TrimRight(c.baseURL, "/")
	if base == "" {
		return graphqlPath
	}
	if strings.HasSuffix(base, graphqlPath) {
		return base
	}
	return base + graphqlPath
}

func (c *Client) GraphiQLURL() string {
	base := strings.TrimRight(c.baseURL, "/")
	if base == "" {
		return "/graphiql"
	}
	if strings.HasSuffix(base, "/graphiql") {
		return base
	}
	return base + "/graphiql"
}

func (c *Client) ListReports(ctx context.Context) ([]Report, error) {
	query := `query { reports { ` + reportFields + ` } }`
	var data struct {
		Reports []Report `json:"reports"`
	}
	if err := c.doGraphQL(ctx, query, nil, &data); err != nil {
		return nil, err
	}
	return data.Reports, nil
}

func (c *Client) GetReport(ctx context.Context, id string) (*Report, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("report id is required")
	}
	query := `query($id: ID!) { report(id: $id) { ` + reportFields + ` } }`
	variables := map[string]interface{}{"id": id}
	var data struct {
		Report *Report `json:"report"`
	}
	if err := c.doGraphQL(ctx, query, variables, &data); err != nil {
		return nil, err
	}
	if data.Report == nil {
		return nil, errors.New("report not found")
	}
	return data.Report, nil
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

func (c *Client) doGraphQL(ctx context.Context, query string, variables map[string]interface{}, out interface{}) error {
	if query == "" {
		return errors.New("graphql query is required")
	}
	payload := graphQLRequest{Query: query, Variables: variables}
	body, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, "marshal graphql request")
	}
	endpoint := c.GraphQLURL()
	if endpoint == "" {
		return errors.New("graphql endpoint is empty")
	}
	if _, err := url.Parse(endpoint); err != nil {
		return errors.Wrap(err, "parse graphql url")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.Wrap(err, "create graphql request")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.Wrap(err, "send graphql request")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Wrap(err, "read graphql response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("graphql request failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var response graphQLResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return errors.Wrap(err, "decode graphql response")
	}
	if len(response.Errors) > 0 {
		return errors.New(formatGraphQLErrors(response.Errors))
	}
	if out == nil {
		return nil
	}
	if len(response.Data) == 0 {
		return errors.New("graphql response missing data")
	}
	if err := json.Unmarshal(response.Data, out); err != nil {
		return errors.Wrap(err, "decode graphql data")
	}
	return nil
}

func formatGraphQLErrors(errs []graphQLError) string {
	parts := make([]string, 0, len(errs))
	for _, err := range errs {
		msg := strings.TrimSpace(err.Message)
		if msg == "" {
			msg = "unknown graphql error"
		}
		parts = append(parts, msg)
	}
	return "graphql errors: " + strings.Join(parts, "; ")
}
