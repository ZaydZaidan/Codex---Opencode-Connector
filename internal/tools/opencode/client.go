package opencode

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ogen-go/ogen/validate"

	"github.com/go-faster/jx"

	api "github.com/ZaydZaidan/Codex---Opencode-Connector/internal/tools/opencode/opencodeapi"
)

const defaultBaseURL = "http://localhost:4096"

// Client calls opencode HTTP API endpoints via the generated client.
type Client struct {
	apiClient        *api.Client
	syncAPIClient    *api.Client
	httpClient       *http.Client
	longHTTPClient   *http.Client
	syncTimeout      time.Duration
	baseURL          string
	defaultDirectory string
}

// NewClient creates an opencode API client.
func NewClient(cfg Config, timeout time.Duration) (*Client, error) {
	baseURL := cmp.Or(strings.TrimSpace(cfg.BaseURL), defaultBaseURL)
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	newHTTPClient := func(t time.Duration) *http.Client {
		c := &http.Client{Timeout: t}
		var base http.RoundTripper
		base = http.DefaultTransport.(*http.Transport).Clone()
		if cfg.Username != "" || cfg.Password != "" {
			base = &basicAuthTransport{
				username: cfg.Username,
				password: cfg.Password,
				base:     base,
			}
		}
		if cfg.APILogger != nil {
			base = &loggingTransport{base: base, logger: cfg.APILogger}
		}
		c.Transport = base
		return c
	}

	syncTimeout := cmp.Or(cfg.SyncTimeout, timeout)
	httpClient := newHTTPClient(timeout)
	apiClient, err := api.NewClient(baseURL, api.WithClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("create API client: %w", err)
	}
	syncHTTPClient := newHTTPClient(0)
	syncAPIClient, err := api.NewClient(baseURL, api.WithClient(syncHTTPClient))
	if err != nil {
		return nil, fmt.Errorf("create sync API client: %w", err)
	}

	return &Client{
		apiClient:        apiClient,
		syncAPIClient:    syncAPIClient,
		httpClient:       httpClient,
		longHTTPClient:   syncHTTPClient,
		syncTimeout:      syncTimeout,
		baseURL:          strings.TrimRight(baseURL, "/"),
		defaultDirectory: cfg.DefaultDirectory,
	}, nil
}

func (c *Client) dir(loc Location) string {
	return cmp.Or(loc.Directory, c.defaultDirectory)
}

func (c *Client) BaseURL() string {
	return c.baseURL
}

func (c *Client) SyncTimeout() time.Duration {
	return c.syncTimeout
}

func (c *Client) Health(ctx context.Context) (json.RawMessage, error) {
	// OpenCode v2 serves the web UI from /global/health (HTML 200), so a
	// successful HTTP status is not enough. /api/info is the JSON endpoint
	// that exists in v2; the older routes remain as fallbacks.
	var lastErr error
	for _, route := range []string{"/global/health", "/api/health", "/api/info"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+route, nil)
		if err != nil {
			return nil, fmt.Errorf("create health request: %w", err)
		}
		res, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("GET %s: %w", route, err)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		_ = res.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("read health response: %w", readErr)
			continue
		}
		if res.StatusCode == http.StatusNotFound {
			lastErr = fmt.Errorf("GET %s: %s", route, res.Status)
			continue
		}
		if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("GET %s: status %s: %s", route, res.Status, strings.TrimSpace(string(body)))
		}
		if !json.Valid(body) {
			lastErr = fmt.Errorf("GET %s returned invalid JSON", route)
			continue
		}
		return json.RawMessage(body), nil
	}
	if lastErr != nil {
		return nil, fmt.Errorf("opencode health endpoint was not usable: %w", lastErr)
	}
	return nil, errors.New("opencode health endpoint was not found")
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values) ([]byte, error) {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Accept", "application/json")
	res, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("GET %s: status %s: %s", path, res.Status, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

func (c *Client) Agents(ctx context.Context, loc Location) ([]Agent, error) {
	q := url.Values{}
	if dir := c.dir(loc); dir != "" {
		q.Set("location[directory]", dir)
	}
	raw, err := c.getJSON(ctx, "/api/agent", q)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			Mode        string `json:"mode"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode agent list: %w", err)
	}
	agents := make([]Agent, 0, len(out.Data))
	for _, a := range out.Data {
		name := a.ID
		if name == "" {
			name = a.Name
		}
		agents = append(agents, Agent{
			Name:        name,
			Description: a.Description,
			Mode:        a.Mode,
		})
	}
	slices.SortFunc(agents, func(a, b Agent) int { return cmp.Compare(a.Name, b.Name) })
	return agents, nil
}

func (c *Client) ProvidersAndModels(ctx context.Context, loc Location) (ModelsResult, error) {
	if res, ok, err := c.currentProvidersAndModels(ctx, loc); err == nil && ok {
		return res, nil
	}

	q := url.Values{}
	if dir := c.dir(loc); dir != "" {
		q.Set("location[directory]", dir)
	}

	providerNames := map[string]string{}
	if raw, err := c.getJSON(ctx, "/api/provider", q); err == nil {
		var out struct {
			Data []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &out) == nil {
			for _, p := range out.Data {
				providerNames[p.ID] = p.Name
			}
		}
	}

	var out struct {
		Data []struct {
			ID         string `json:"id"`
			ModelID    string `json:"modelID"`
			ProviderID string `json:"providerID"`
			Name       string `json:"name"`
		} `json:"data"`
	}
	// OpenCode populates its model catalogue in stages a few seconds after
	// startup ("the snapshot may precede initial plugin settlement"). Wait for
	// the count to stay stable across three samples so we do not return a
	// half-populated list (for example only the built-in provider).
	lastCount := -1
	stable := 0
	for attempt := 0; ; attempt++ {
		rawModels, err := c.getJSON(ctx, "/api/model", q)
		if err != nil {
			return ModelsResult{}, err
		}
		if err := json.Unmarshal(rawModels, &out); err != nil {
			return ModelsResult{}, fmt.Errorf("decode model list: %w", err)
		}
		count := len(out.Data)
		if count > 0 && count == lastCount {
			stable++
		} else {
			stable = 0
		}
		lastCount = count
		if stable >= 1 || attempt >= 15 {
			break
		}
		select {
		case <-ctx.Done():
			return ModelsResult{}, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}

	providerCounts := make(map[string]int, len(out.Data))
	models := make([]ModelSummary, 0, len(out.Data))
	for _, m := range out.Data {
		modelID := m.ModelID
		if modelID == "" {
			modelID = m.ID
		}
		if modelID == "" {
			continue
		}
		providerCounts[m.ProviderID]++
		models = append(models, newModelSummary(m.ProviderID, modelID, m.Name))
	}
	providers := make([]ProviderSummary, 0, len(providerCounts))
	for id, count := range providerCounts {
		providers = append(providers, ProviderSummary{ID: id, Name: providerNames[id], Models: count})
	}
	return sortModelsResult(ModelsResult{Providers: providers, Models: models}), nil
}

type currentProviderList struct {
	All []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Models map[string]struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"models"`
	} `json:"all"`
}

func (c *Client) currentProvidersAndModels(ctx context.Context, loc Location) (ModelsResult, bool, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return ModelsResult{}, false, fmt.Errorf("parse opencode base URL: %w", err)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/provider"
	query := u.Query()
	if dir := c.dir(loc); dir != "" {
		query.Set("directory", dir)
	}
	if loc.Workspace != "" {
		query.Set("workspace", loc.Workspace)
	}
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ModelsResult{}, false, fmt.Errorf("create provider request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(req)
	if err != nil {
		return ModelsResult{}, false, fmt.Errorf("GET /provider: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return ModelsResult{}, false, fmt.Errorf("read provider response: %w", err)
	}
	if response.StatusCode == http.StatusNotFound {
		return ModelsResult{}, false, nil
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ModelsResult{}, false, fmt.Errorf("GET /provider: status %s: %s", response.Status, strings.TrimSpace(string(body)))
	}

	var providerList currentProviderList
	if err := json.Unmarshal(body, &providerList); err != nil {
		// OpenCode v2 serves HTML from /provider. Treat any non-JSON body as
		// "legacy endpoint unavailable" so the v2 API path is used instead.
		return ModelsResult{}, false, nil
	}

	result := ModelsResult{
		Providers: make([]ProviderSummary, 0, len(providerList.All)),
	}
	for _, provider := range providerList.All {
		providerName := cmp.Or(provider.Name, provider.ID)
		result.Providers = append(result.Providers, ProviderSummary{
			ID:     provider.ID,
			Name:   providerName,
			Models: len(provider.Models),
		})
		for modelKey, model := range provider.Models {
			modelID := cmp.Or(model.ID, modelKey)
			result.Models = append(result.Models, newModelSummary(
				provider.ID,
				modelID,
				cmp.Or(model.Name, modelID),
			))
		}
	}

	return sortModelsResult(result), true, nil
}

func (c *Client) apiProvidersAndModels(ctx context.Context, loc Location) (ModelsResult, bool, error) {
	var (
		providerParams api.V2ProviderListParams
		providerLoc    api.V2ProviderListLocation
	)
	if dir := c.dir(loc); dir != "" {
		providerLoc.Directory = api.NewOptString(dir)
	}
	if loc.Workspace != "" {
		providerLoc.Workspace = api.NewOptString(loc.Workspace)
	}
	if providerLoc.Directory.Set || providerLoc.Workspace.Set {
		providerParams.Location = api.NewOptV2ProviderListLocation(providerLoc)
	}

	providerRes, err := c.apiClient.V2ProviderList(ctx, providerParams)
	if err != nil {
		var statusErr *validate.UnexpectedStatusCodeError
		if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusNotFound {
			return ModelsResult{}, false, nil
		}
		return ModelsResult{}, false, err
	}

	var providerList *api.V2ProviderListOK
	switch r := providerRes.(type) {
	case *api.V2ProviderListOK:
		providerList = r
	case *api.InvalidRequestError:
		return ModelsResult{}, false, fmt.Errorf("invalid provider list request: %s", r.Message)
	case *api.UnauthorizedError:
		return ModelsResult{}, false, fmt.Errorf("unauthorized: %s", r.Message)
	case *api.ServiceUnavailableError:
		return ModelsResult{}, false, fmt.Errorf("service unavailable: %s", r.Message)
	default:
		return ModelsResult{}, false, fmt.Errorf("unexpected provider list response: %T", providerRes)
	}

	var modelParams api.V2ModelListParams
	var modelLoc api.V2ModelListLocation
	if dir := c.dir(loc); dir != "" {
		modelLoc.Directory = api.NewOptString(dir)
	}
	if loc.Workspace != "" {
		modelLoc.Workspace = api.NewOptString(loc.Workspace)
	}
	if modelLoc.Directory.Set || modelLoc.Workspace.Set {
		modelParams.Location = api.NewOptV2ModelListLocation(modelLoc)
	}

	modelRes, err := c.apiClient.V2ModelList(ctx, modelParams)
	if err != nil {
		return ModelsResult{}, false, err
	}

	var modelList *api.V2ModelListOK
	switch r := modelRes.(type) {
	case *api.V2ModelListOK:
		modelList = r
	case *api.InvalidRequestError:
		return ModelsResult{}, false, fmt.Errorf("invalid model list request: %s", r.Message)
	case *api.UnauthorizedError:
		return ModelsResult{}, false, fmt.Errorf("unauthorized: %s", r.Message)
	case *api.ServiceUnavailableError:
		return ModelsResult{}, false, fmt.Errorf("service unavailable: %s", r.Message)
	default:
		return ModelsResult{}, false, fmt.Errorf("unexpected model list response: %T", modelRes)
	}

	var providers []ProviderSummary
	providerNames := make(map[string]string, len(providerList.Data))
	for _, p := range providerList.Data {
		providerNames[p.ID] = p.Name
	}
	providerCounts := make(map[string]int, len(modelList.Data))
	for _, m := range modelList.Data {
		providerCounts[m.ProviderID]++
	}
	if len(providerList.Data) > 0 {
		for _, p := range providerList.Data {
			providers = append(providers, ProviderSummary{
				ID:     p.ID,
				Name:   p.Name,
				Models: providerCounts[p.ID],
			})
		}
	} else {
		// OpenCode v2.4.x often returns an empty /api/provider list while
		// /api/model still has the full catalogue. Derive providers from the
		// model list so `handoff_models` is not empty.
		for id, count := range providerCounts {
			providers = append(providers, ProviderSummary{
				ID:     id,
				Name:   providerNames[id],
				Models: count,
			})
		}
	}

	var models []ModelSummary
	for _, m := range modelList.Data {
		models = append(models, newModelSummary(m.ProviderID, m.ID, m.Name))
	}

	return sortModelsResult(ModelsResult{Providers: providers, Models: models}), true, nil
}

func sortModelsResult(res ModelsResult) ModelsResult {
	slices.SortFunc(res.Providers, func(a, b ProviderSummary) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(res.Models, func(a, b ModelSummary) int {
		if n := cmp.Compare(a.ProviderID, b.ProviderID); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return res
}

func (c *Client) Sessions(ctx context.Context, req SessionsRequest) (SessionsResult, error) {
	q := url.Values{}
	q.Set("limit", "100")
	q.Set("order", "desc")
	if dir := cmp.Or(req.Directory, c.defaultDirectory); dir != "" {
		q.Set("directory", dir)
	}
	raw, err := c.getJSON(ctx, "/api/session", q)
	if err != nil {
		return SessionsResult{}, err
	}
	var out struct {
		Data []struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			ParentID string `json:"parentID"`
			Time     struct {
				Created float64 `json:"created"`
				Updated float64 `json:"updated"`
			} `json:"time"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return SessionsResult{}, fmt.Errorf("decode session list: %w", err)
	}
	sessions := make([]Session, 0, len(out.Data))
	for _, s := range out.Data {
		sessions = append(sessions, Session{
			ID:        s.ID,
			Title:     s.Title,
			ParentID:  s.ParentID,
			CreatedAt: int64(s.Time.Created),
			UpdatedAt: int64(s.Time.Updated),
		})
	}
	return SessionsResult{Sessions: sessions}, nil
}

type v2ModelRef struct {
	ID         string `json:"id"`
	ProviderID string `json:"providerID"`
}

type v2LocationRef struct {
	Directory string `json:"directory"`
}

type v2PermissionRule struct {
	Action   string `json:"action"`
	Resource string `json:"resource"`
	Effect   string `json:"effect"`
}

type v2SessionCreateRequest struct {
	Title       string             `json:"title,omitempty"`
	ParentID    string             `json:"parentID,omitempty"`
	Agent       string             `json:"agent,omitempty"`
	Model       *v2ModelRef        `json:"model,omitempty"`
	Location    *v2LocationRef     `json:"location,omitempty"`
	Permissions []v2PermissionRule `json:"permissions,omitempty"`
}

func (c *Client) CreateSession(ctx context.Context, loc Location, req CreateSessionRequest) (Session, error) {
	session, v1Err := c.createSessionV1(ctx, loc, req)
	if v1Err == nil {
		return session, nil
	}
	session, v2Err := c.createSessionV2(ctx, loc, req)
	if v2Err == nil {
		return session, nil
	}
	return Session{}, fmt.Errorf("create session (v1: %v; v2: %v)", v1Err, v2Err)
}

func (c *Client) createSessionV2(ctx context.Context, loc Location, req CreateSessionRequest) (Session, error) {
	body := v2SessionCreateRequest{
		Title:    req.Title,
		ParentID: req.ParentID,
		Agent:    req.Agent,
	}
	if req.ProviderID != "" || req.ModelID != "" {
		body.Model = &v2ModelRef{ID: req.ModelID, ProviderID: req.ProviderID}
	}
	if dir := c.dir(loc); dir != "" {
		body.Location = &v2LocationRef{Directory: dir}
	}
	if action, ok := req.Permission.action(); ok {
		body.Permissions = []v2PermissionRule{{
			Action:   "*",
			Resource: "*",
			Effect:   action,
		}}
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return Session{}, fmt.Errorf("encode create session request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/session", bytes.NewReader(payload))
	if err != nil {
		return Session{}, fmt.Errorf("create create-session request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(httpReq)
	if err != nil {
		return Session{}, fmt.Errorf("POST /api/session: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return Session{}, fmt.Errorf("read create session response: %w", err)
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return Session{}, fmt.Errorf("POST /api/session: status %s: %s", res.Status, strings.TrimSpace(string(raw)))
	}

	var out struct {
		Data struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			ParentID string `json:"parentID"`
			Time     struct {
				Created float64 `json:"created"`
				Updated float64 `json:"updated"`
			} `json:"time"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Session{}, fmt.Errorf("decode create session response: %w", err)
	}
	if out.Data.ID == "" {
		return Session{}, fmt.Errorf("create session response did not contain a session id: %s", strings.TrimSpace(string(raw)))
	}
	return Session{
		ID:        out.Data.ID,
		Title:     out.Data.Title,
		ParentID:  out.Data.ParentID,
		CreatedAt: int64(out.Data.Time.Created),
		UpdatedAt: int64(out.Data.Time.Updated),
		Raw:       json.RawMessage(raw),
	}, nil
}

func (c *Client) createSessionV1(ctx context.Context, loc Location, req CreateSessionRequest) (Session, error) {
	var body api.SessionCreateReq
	if req.Title != "" {
		body.Title.SetTo(req.Title)
	}
	if req.ParentID != "" {
		body.ParentID.SetTo(req.ParentID)
	}
	if req.Agent != "" {
		body.Agent.SetTo(req.Agent)
	}
	if action, ok := req.Permission.action(); ok {
		body.Permission = api.PermissionRuleset{{
			Permission: "*",
			Pattern:    "*",
			Action:     api.PermissionAction(action),
		}}
	}
	if req.ProviderID != "" || req.ModelID != "" {
		body.Model.SetTo(api.SessionCreateReqModel{
			ProviderID: req.ProviderID,
			ID:         req.ModelID,
		})
	}

	var params api.SessionCreateParams
	if dir := c.dir(loc); dir != "" {
		params.Directory = api.NewOptString(dir)
	}
	res, err := c.apiClient.SessionCreate(ctx, api.NewOptSessionCreateReq(body), params)
	if err != nil {
		return Session{}, err
	}
	switch r := res.(type) {
	case *api.Session:
		return sessionFromSessionV1(*r), nil
	case *api.SessionCreateBadRequestApplicationJSON:
		return Session{}, fmt.Errorf("bad request: %s", string(*r))
	default:
		return Session{}, fmt.Errorf("unexpected SessionCreate response: %T", res)
	}
}

func (c *Client) Prompt(ctx context.Context, loc Location, sessionID string, req PromptRequest) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	raw, v1Err := c.promptV1(ctx, loc, sessionID, req)
	if v1Err == nil {
		return raw, nil
	}
	raw, v2Err := c.promptV2(ctx, sessionID, req)
	if v2Err == nil {
		return raw, nil
	}
	return nil, fmt.Errorf("send prompt (v1: %v; v2: %v)", v1Err, v2Err)
}

func (c *Client) promptV2(ctx context.Context, sessionID string, req PromptRequest) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.syncTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.syncTimeout)
		defer cancel()
	}

	payload, err := json.Marshal(struct {
		Text string `json:"text"`
	}{Text: req.Prompt.Text})
	if err != nil {
		return nil, fmt.Errorf("encode prompt request: %w", err)
	}
	endpoint := c.baseURL + "/api/session/" + url.PathEscape(sessionID) + "/prompt"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create prompt request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("POST /api/session/%s/prompt: %w", sessionID, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read prompt response: %w", err)
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("POST /api/session/%s/prompt: status %s: %s", sessionID, res.Status, strings.TrimSpace(string(raw)))
	}
	if !json.Valid(raw) {
		return json.RawMessage("{}"), nil
	}
	return json.RawMessage(raw), nil
}

func (c *Client) promptV1(ctx context.Context, loc Location, sessionID string, req PromptRequest) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.syncTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.syncTimeout)
		defer cancel()
	}

	textPart := api.SessionMessageReqPartsItem{}
	textPart.SetType("text")
	textPart.SetText(api.NewOptString(req.Prompt.Text))
	body := api.SessionMessageReq{Parts: []api.SessionMessageReqPartsItem{textPart}}

	var params api.SessionMessageParams
	params.SessionID = sessionID
	if dir := c.dir(loc); dir != "" {
		params.Directory = api.NewOptString(dir)
	}
	res, err := c.syncAPIClient.SessionMessage(ctx, &body, params)
	if err != nil {
		return nil, err
	}
	switch r := res.(type) {
	case *api.SessionMessageOK:
		raw, err := json.Marshal(r)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	case *api.SessionMessageBadRequestApplicationJSON:
		return nil, fmt.Errorf("bad request: %s", string(*r))
	case *api.SessionMessageNotFoundApplicationJSON:
		return nil, fmt.Errorf("session not found: %s", string(*r))
	default:
		return nil, fmt.Errorf("unexpected session message response: %T", res)
	}
}

// Abort stops active execution for an opencode session.
func (c *Client) Abort(ctx context.Context, loc Location, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session_id is required")
	}
	aborted, v1Err := c.abortV1(ctx, loc, sessionID)
	if v1Err == nil {
		return aborted, nil
	}
	aborted, v2Err := c.abortV2(ctx, sessionID)
	if v2Err == nil {
		return aborted, nil
	}
	return false, fmt.Errorf("abort session (v1: %v; v2: %v)", v1Err, v2Err)
}

func (c *Client) abortV2(ctx context.Context, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session_id is required")
	}

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return false, fmt.Errorf("parse opencode base URL: %w", err)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/session/" + url.PathEscape(sessionID) + "/interrupt"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return false, fmt.Errorf("create interrupt request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("POST /api/session/%s/interrupt: %w", sessionID, err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, fmt.Errorf("read interrupt response: %w", err)
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return false, fmt.Errorf("POST /api/session/%s/interrupt: status %s: %s", sessionID, res.Status, strings.TrimSpace(string(body)))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return true, nil
	}

	var out struct {
		Interrupted bool `json:"interrupted"`
		Data        struct {
			Interrupted bool `json:"interrupted"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return false, fmt.Errorf("decode interrupt response: %w", err)
	}
	return out.Interrupted || out.Data.Interrupted, nil
}

// Messages returns the raw message array for a session using the v1
// GET /session/{id}/message endpoint. The v2 /api/session/{id}/message
// endpoint returns only event stream items (e.g. agent-switched) and does
// not include user/assistant message text.
func (c *Client) abortV1(ctx context.Context, loc Location, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session_id is required")
	}
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return false, fmt.Errorf("parse opencode base URL: %w", err)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/session/" + url.PathEscape(sessionID) + "/abort"
	q := u.Query()
	if dir := c.dir(loc); dir != "" {
		q.Set("directory", dir)
	}
	if loc.Workspace != "" {
		q.Set("workspace", loc.Workspace)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return false, fmt.Errorf("create abort request: %w", err)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, err
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return false, fmt.Errorf("status %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return true, nil
	}
	var aborted bool
	if err := json.Unmarshal(body, &aborted); err != nil {
		return false, err
	}
	return aborted, nil
}

func (c *Client) Messages(ctx context.Context, _ Location, sessionID string) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	raw, v1Err := c.messagesV1(ctx, sessionID)
	if v1Err == nil {
		return raw, nil
	}
	raw, v2Err := c.messagesV2(ctx, sessionID)
	if v2Err == nil {
		return raw, nil
	}
	return nil, fmt.Errorf("read session messages (v1: %v; v2: %v)", v1Err, v2Err)
}

func (c *Client) messagesV2(ctx context.Context, sessionID string) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	// OpenCode v2 returns a paginated {data, cursor} object. The executor's
	// formatter wants a flat array in chronological order, so page through all
	// messages and concatenate them.
	var all []json.RawMessage
	cursor := ""
	for page := 0; page < 100; page++ {
		u, err := url.Parse(c.baseURL)
		if err != nil {
			return nil, fmt.Errorf("parse opencode base URL: %w", err)
		}
		u.Path = strings.TrimRight(u.Path, "/") + "/api/session/" + url.PathEscape(sessionID) + "/message"
		q := u.Query()
		q.Set("limit", "200")
		if cursor == "" {
			q.Set("order", "asc")
		} else {
			q.Set("cursor", cursor)
		}
		u.RawQuery = q.Encode()

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("create messages request: %w", err)
		}
		httpReq.Header.Set("Accept", "application/json")
		res, err := c.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("GET /api/session/%s/message: %w", sessionID, err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(res.Body, 32<<20))
		_ = res.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read messages response: %w", readErr)
		}
		if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("GET /api/session/%s/message: status %s: %s", sessionID, res.Status, strings.TrimSpace(string(raw)))
		}

		var out struct {
			Data   []json.RawMessage `json:"data"`
			Cursor struct {
				Next string `json:"next"`
			} `json:"cursor"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("decode messages response: %w", err)
		}
		all = append(all, out.Data...)
		next := out.Cursor.Next
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}
	encoded, err := json.Marshal(all)
	if err != nil {
		return nil, fmt.Errorf("encode messages: %w", err)
	}
	return json.RawMessage(encoded), nil
}

func (c *Client) messagesV1(ctx context.Context, sessionID string) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	var params api.SessionMessagesParams
	params.SessionID = sessionID
	res, err := c.apiClient.SessionMessages(ctx, params)
	if err != nil {
		return nil, err
	}
	switch r := res.(type) {
	case *api.SessionMessagesOKApplicationJSON:
		raw, err := json.Marshal(r)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	case *api.SessionMessagesBadRequestApplicationJSON:
		return nil, fmt.Errorf("bad request: %s", string(*r))
	case *api.SessionMessagesNotFoundApplicationJSON:
		return nil, fmt.Errorf("session not found: %s", string(*r))
	default:
		return nil, fmt.Errorf("unexpected session messages response: %T", res)
	}
}

func (c *Client) Context(ctx context.Context, _ Location, sessionID string) (json.RawMessage, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	var params api.V2SessionContextParams
	params.SessionID = sessionID

	res, err := c.apiClient.V2SessionContext(ctx, params)
	if err != nil {
		return nil, err
	}
	switch r := res.(type) {
	case *api.V2SessionContextOK:
		raw, err := json.Marshal(r.Data)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	case *api.InvalidRequestError:
		return nil, fmt.Errorf("invalid request: %s", r.Message)
	case *api.UnauthorizedError:
		return nil, fmt.Errorf("unauthorized: %s", r.Message)
	case *api.UnknownError1:
		return nil, fmt.Errorf("unknown error: %s", r.Message)
	case *api.V2SessionContextNotFoundApplicationJSON:
		return nil, fmt.Errorf("session context not found: %s", string(*r))
	default:
		return nil, fmt.Errorf("unexpected session context response: %T", res)
	}
}

func (c *Client) Permissions(ctx context.Context, loc Location, _ string) (json.RawMessage, error) {
	q := url.Values{}
	if dir := c.dir(loc); dir != "" {
		q.Set("location[directory]", dir)
	}
	raw, err := c.getJSON(ctx, "/api/permission/request", q)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode permission requests: %w", err)
	}
	encoded, err := json.Marshal(out.Data)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(encoded), nil
}

func (c *Client) PermissionReply(ctx context.Context, _ Location, sessionID, requestID, reply, message string) (json.RawMessage, error) {
	if requestID == "" {
		return nil, fmt.Errorf("request_id is required")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	raw, legacyErr := c.permissionReplyLegacy(ctx, sessionID, requestID, reply, message)
	if legacyErr == nil {
		return raw, nil
	}
	raw, v2Err := c.permissionReplyDecision(ctx, sessionID, requestID, reply, message)
	if v2Err == nil {
		return raw, nil
	}
	return nil, fmt.Errorf("permission reply (legacy: %v; decision: %v)", legacyErr, v2Err)
}

func (c *Client) permissionReplyDecision(ctx context.Context, sessionID, requestID, reply, message string) (json.RawMessage, error) {
	if requestID == "" {
		return nil, fmt.Errorf("request_id is required")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	decision := strings.ToLower(strings.TrimSpace(reply))
	switch decision {
	case "allow", "approve", "yes":
		decision = "once"
	case "deny", "no":
		decision = "reject"
	}
	if decision != "once" && decision != "always" && decision != "reject" {
		return nil, fmt.Errorf("reply must be once, always, reject, or deny")
	}
	payload, err := json.Marshal(struct {
		Decision string `json:"decision"`
		Message  string `json:"message,omitempty"`
	}{Decision: decision, Message: message})
	if err != nil {
		return nil, fmt.Errorf("encode permission reply: %w", err)
	}

	endpoint := c.baseURL + "/api/session/" + url.PathEscape(sessionID) + "/permission/" + url.PathEscape(requestID) + "/reply"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create permission reply request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	res, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("POST permission reply: %w", err)
	}
	defer res.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if readErr != nil {
		return nil, fmt.Errorf("read permission reply response: %w", readErr)
	}
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("POST permission reply: status %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return json.RawMessage("{}"), nil
	}
	if !json.Valid(body) {
		return json.RawMessage("{}"), nil
	}
	return json.RawMessage(body), nil
}

func (c *Client) permissionReplyLegacy(ctx context.Context, sessionID, requestID, reply, message string) (json.RawMessage, error) {
	if requestID == "" {
		return nil, fmt.Errorf("request_id is required")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}
	var body api.V2SessionPermissionReplyReq
	body.Reply = api.PermissionV2Reply(reply)
	if message != "" {
		body.Message = api.NewOptString(message)
	}
	var params api.V2SessionPermissionReplyParams
	params.SessionID = sessionID
	params.RequestID = requestID
	res, err := c.apiClient.V2SessionPermissionReply(ctx, &body, params)
	if err != nil {
		return nil, err
	}
	switch r := res.(type) {
	case *api.V2SessionPermissionReplyNoContent:
		return json.RawMessage("{}"), nil
	case *api.InvalidRequestError:
		return nil, fmt.Errorf("invalid request: %s", r.Message)
	case *api.V2SessionPermissionReplyNotFoundApplicationJSON:
		return nil, fmt.Errorf("permission request not found: %s", string(*r))
	default:
		return nil, fmt.Errorf("unexpected permission reply response: %T", res)
	}
}

func (c *Client) Questions(ctx context.Context, loc Location, _ string) (json.RawMessage, error) {
	var params api.V2QuestionRequestListParams
	var listLoc api.V2QuestionRequestListLocation
	if dir := c.dir(loc); dir != "" {
		listLoc.Directory = api.NewOptString(dir)
	}
	if loc.Workspace != "" {
		listLoc.Workspace = api.NewOptString(loc.Workspace)
	}
	if listLoc.Directory.Set || listLoc.Workspace.Set {
		params.Location = api.NewOptV2QuestionRequestListLocation(listLoc)
	}

	res, err := c.apiClient.V2QuestionRequestList(ctx, params)
	if err != nil {
		var statusErr *validate.UnexpectedStatusCodeError
		if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusNotFound {
			// OpenCode v2.4.x does not expose a question endpoint. Treat it as
			// "no pending questions" instead of failing every handoff_check.
			return json.RawMessage("[]"), nil
		}
		return nil, err
	}
	switch r := res.(type) {
	case *api.V2QuestionRequestListOK:
		raw, err := json.Marshal(r.Data)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	case *api.InvalidRequestError:
		return nil, fmt.Errorf("invalid request: %s", r.Message)
	case *api.UnauthorizedError:
		return nil, fmt.Errorf("unauthorized: %s", r.Message)
	default:
		return nil, fmt.Errorf("unexpected question requests response: %T", res)
	}
}

func (c *Client) QuestionReply(ctx context.Context, _ Location, sessionID, requestID string, reject bool, answers [][]string) (json.RawMessage, error) {
	if requestID == "" {
		return nil, fmt.Errorf("request_id is required")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	if reject {
		var params api.V2SessionQuestionRejectParams
		params.SessionID = sessionID
		params.RequestID = requestID

		res, err := c.apiClient.V2SessionQuestionReject(ctx, params)
		if err != nil {
			return nil, err
		}
		switch r := res.(type) {
		case *api.V2SessionQuestionRejectNoContent:
			return json.RawMessage("{}"), nil
		case *api.InvalidRequestError:
			return nil, fmt.Errorf("invalid request: %s", r.Message)
		case *api.UnauthorizedError:
			return nil, fmt.Errorf("unauthorized: %s", r.Message)
		case *api.V2SessionQuestionRejectNotFoundApplicationJSON:
			return nil, fmt.Errorf("question request not found: %s", string(*r))
		default:
			return nil, fmt.Errorf("unexpected question reject response: %T", res)
		}
	}

	var answersList []api.QuestionV2Answer
	for _, ans := range answers {
		answersList = append(answersList, api.QuestionV2Answer(ans))
	}
	reqBody := api.QuestionV2Reply{Answers: answersList}

	var params api.V2SessionQuestionReplyParams
	params.SessionID = sessionID
	params.RequestID = requestID

	res, err := c.apiClient.V2SessionQuestionReply(ctx, &reqBody, params)
	if err != nil {
		return nil, err
	}
	switch r := res.(type) {
	case *api.V2SessionQuestionReplyNoContent:
		return json.RawMessage("{}"), nil
	case *api.InvalidRequestError:
		return nil, fmt.Errorf("invalid request: %s", r.Message)
	case *api.UnauthorizedError:
		return nil, fmt.Errorf("unauthorized: %s", r.Message)
	case *api.V2SessionQuestionReplyNotFoundApplicationJSON:
		return nil, fmt.Errorf("question request not found: %s", string(*r))
	default:
		return nil, fmt.Errorf("unexpected question reply response: %T", res)
	}
}

func (c *Client) SessionPermissionRequests(ctx context.Context, _ Location, sessionID string) ([]map[string]any, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("sessionID is required")
	}
	raw, err := c.getJSON(ctx, "/api/session/"+url.PathEscape(sessionID)+"/permission", nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode session permissions: %w", err)
	}
	return out.Data, nil
}

func (c *Client) SessionQuestionRequests(ctx context.Context, loc Location, sessionID string) ([]map[string]any, error) {
	var params api.V2QuestionRequestListParams
	var listLoc api.V2QuestionRequestListLocation
	if dir := c.dir(loc); dir != "" {
		listLoc.Directory = api.NewOptString(dir)
	}
	if loc.Workspace != "" {
		listLoc.Workspace = api.NewOptString(loc.Workspace)
	}
	if listLoc.Directory.Set || listLoc.Workspace.Set {
		params.Location = api.NewOptV2QuestionRequestListLocation(listLoc)
	}

	res, err := c.apiClient.V2QuestionRequestList(ctx, params)
	if err != nil {
		var statusErr *validate.UnexpectedStatusCodeError
		if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusNotFound {
			// OpenCode v2.4.x does not expose a question endpoint. Treat it as
			// "no pending questions" instead of failing every handoff_check.
			return []map[string]any{}, nil
		}
		return nil, err
	}
	switch r := res.(type) {
	case *api.V2QuestionRequestListOK:
		raw, err := json.Marshal(r.Data)
		if err != nil {
			return nil, err
		}
		var list []map[string]any
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, err
		}
		var filtered []map[string]any
		for _, q := range list {
			if q["sessionID"] == sessionID || q["session_id"] == sessionID {
				filtered = append(filtered, q)
			}
		}
		return filtered, nil
	case *api.InvalidRequestError:
		return nil, fmt.Errorf("invalid request: %s", r.Message)
	case *api.UnauthorizedError:
		return nil, fmt.Errorf("unauthorized: %s", r.Message)
	default:
		return nil, fmt.Errorf("unexpected question request list response: %T", res)
	}
}

func (c *Client) Wait(ctx context.Context, _ Location, sessionID string) error {
	if sessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	v1Err := c.waitV1(ctx, sessionID)
	if v1Err == nil {
		return nil
	}
	v2Err := c.waitV2(ctx, sessionID)
	if v2Err == nil {
		return nil
	}
	return fmt.Errorf("wait for session (v1: %v; v2: %v)", v1Err, v2Err)
}

// WaitForIdle blocks until the OpenCode session is idle. It is an optional
// capability used by the job manager to avoid polling message endpoints.
func (c *Client) WaitForIdle(ctx context.Context, loc Location, sessionID string) error {
	return c.Wait(ctx, loc, sessionID)
}

func (c *Client) waitV2(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return fmt.Errorf("session_id is required")
	}

	// OpenCode v2 exposes wait under /api/experimental; the generated client
	// targets the older /api/session/{id}/wait path.
	endpoint := c.baseURL + "/api/experimental/session/" + url.PathEscape(sessionID) + "/wait"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create wait request: %w", err)
	}
	httpReq.Header.Set("Accept", "application/json")
	res, err := c.longHTTPClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("POST /api/experimental/session/%s/wait: %w", sessionID, err)
	}
	defer res.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if readErr != nil {
		return fmt.Errorf("read wait response: %w", readErr)
	}
	if res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	return fmt.Errorf("POST /api/experimental/session/%s/wait: status %s: %s", sessionID, res.Status, strings.TrimSpace(string(body)))
}

func (c *Client) waitV1(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	var params api.V2SessionWaitParams
	params.SessionID = sessionID
	res, err := c.syncAPIClient.V2SessionWait(ctx, params)
	if err != nil {
		return err
	}
	switch r := res.(type) {
	case *api.V2SessionWaitNoContent:
		return nil
	case *api.InvalidRequestError:
		return fmt.Errorf("invalid request: %s", r.Message)
	case *api.ServiceUnavailableError:
		return fmt.Errorf("service unavailable: %s", r.Message)
	default:
		return fmt.Errorf("unexpected session wait response: %T", res)
	}
}

func sessionFromSessionV2(s api.SessionV2Info) Session {
	var e jx.Encoder
	s.Encode(&e)
	return Session{
		ID:        s.ID,
		Title:     s.Title,
		ParentID:  s.ParentID.Value,
		CreatedAt: int64(s.Time.Created.Or(-1)),
		UpdatedAt: int64(s.Time.Updated.Or(-1)),
		Raw:       e.Bytes(),
	}
}

func sessionFromSessionV1(s api.Session) Session {
	var e jx.Encoder
	s.Encode(&e)
	return Session{
		ID:        s.ID,
		Title:     s.Title,
		ParentID:  s.ParentID.Value,
		CreatedAt: int64(s.Time.Created),
		UpdatedAt: int64(s.Time.Updated),
		Raw:       e.Bytes(),
	}
}

type basicAuthTransport struct {
	username, password string
	base               http.RoundTripper
}

func (t *basicAuthTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.SetBasicAuth(t.username, t.password)
	return t.base.RoundTrip(r)
}

// loggingTransport logs every outgoing HTTP request and its response body at
// debug level. It is intended for debugging opencode API interactions.
type loggingTransport struct {
	base   http.RoundTripper
	logger *slog.Logger
}

func (t *loggingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var reqSnippet string
	if r.Body != nil {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
		_ = r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(data))

		snippetLen := min(len(data), 512)
		snippet := slices.Clip(data[:snippetLen])
		if len(data) > snippetLen {
			snippet = append(snippet, "..."...)
		}
		reqSnippet = string(snippet)
	}
	t.logger.DebugContext(r.Context(), "opencode API request",
		"method", r.Method,
		"url", r.URL.String(),
		"body", reqSnippet,
	)

	resp, err := t.base.RoundTrip(r)
	if err != nil {
		t.logger.DebugContext(r.Context(), "opencode API error",
			"method", r.Method, "url", r.URL.String(), "err", err)
		return nil, err
	}
	oldBody := resp.Body
	defer func() {
		_ = oldBody.Close()
	}()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))

	snippetLen := min(len(data), 1024)
	snippet := slices.Clip(data[:snippetLen])
	if len(data) > snippetLen {
		snippet = append(snippet, "..."...)
	}

	t.logger.DebugContext(r.Context(), "opencode API response",
		"method", r.Method,
		"url", r.URL.String(),
		"status", resp.StatusCode,
		"body", string(snippet),
	)
	return resp, nil
}
