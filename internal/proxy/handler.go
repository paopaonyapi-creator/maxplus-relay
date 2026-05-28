package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
	"github.com/maxplus/relay/internal/logging"
	"github.com/maxplus/relay/internal/router"
)

const (
	maxRequestBody = 10 << 20
	maxErrorRead   = 2048
	maxDrainRead   = 1024
)

type handlerState struct {
	router      *router.Router
	pool        *endpoint.Pool
	failoverCfg config.FailoverConfig
	securityCfg config.SecurityConfig
}

type Handler struct {
	state      atomic.Pointer[handlerState]
	httpClient *http.Client
	logger     *logging.Logger
	bus        *events.Bus
}

func NewHandler(r *router.Router, p *endpoint.Pool, cfg *config.Config, l *logging.Logger, bus *events.Bus) *Handler {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 20,
		MaxConnsPerHost:     50,
		IdleConnTimeout:     120 * time.Second,
		DisableCompression:  true,
		ForceAttemptHTTP2:   true,
	}
	h := &Handler{
		httpClient: &http.Client{Transport: transport},
		logger:     l,
		bus:        bus,
	}
	h.state.Store(&handlerState{
		router:      r,
		pool:        p,
		failoverCfg: cfg.Failover,
		securityCfg: cfg.Security,
	})
	return h
}

func (h *Handler) Reload(r *router.Router, p *endpoint.Pool, cfg *config.Config) {
	h.state.Store(&handlerState{
		router:      r,
		pool:        p,
		failoverCfg: cfg.Failover,
		securityCfg: cfg.Security,
	})
}

func (h *Handler) Pool() *endpoint.Pool {
	return h.state.Load().pool
}

// --- routing ---

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if r.Method == http.MethodGet && strings.HasSuffix(path, "/models") {
		h.handleModels(w, r)
		return
	}

	isOpenAI := r.Method == http.MethodPost &&
		(strings.HasSuffix(path, "/chat/completions") || strings.HasSuffix(path, "/responses"))
	isAnthropic := r.Method == http.MethodPost && strings.HasSuffix(path, "/messages")

	if !isAnthropic && !isOpenAI {
		h.proxyPassthrough(w, r)
		return
	}

	h.handleAPIRequest(w, r, isOpenAI)
}

func (h *Handler) handleAPIRequest(w http.ResponseWriter, r *http.Request, isOpenAI bool) {
	reqID := r.Header.Get("X-Request-ID")
	s := h.state.Load()

	body, err := readBody(r)
	if err != nil {
		h.errorJSON(w, http.StatusBadRequest, "failed to read body", isOpenAI)
		return
	}

	// 1. Local API Key Manager Auth
	if len(s.securityCfg.LocalKeys) > 0 {
		providedKey := r.Header.Get("x-api-key")
		if providedKey == "" {
			auth := r.Header.Get("Authorization")
			providedKey = strings.TrimPrefix(auth, "Bearer ")
		}
		
		isValid := false
		for _, validKey := range s.securityCfg.LocalKeys {
			if providedKey == validKey {
				isValid = true
				break
			}
		}
		if !isValid {
			h.errorJSON(w, http.StatusUnauthorized, "invalid local API key", isOpenAI)
			return
		}
	}

	// 2. Data Privacy Masking (Cyber-Censor)
	if s.securityCfg.PrivacyMasking {
		emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
		body = emailRegex.ReplaceAll(body, []byte("[REDACTED_EMAIL]"))
		
		phoneRegex := regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`)
		body = phoneRegex.ReplaceAll(body, []byte("[REDACTED_PHONE]"))
	}

	// 3. AI Traffic Inspector (Emit Request Payload)
	h.bus.Emit(events.Event{
		Type:      events.EventTraffic,
		RequestID: reqID,
		Payload:   string(body),
		Message:   "Incoming Request Payload",
	})

	model, streaming := parseRequest(body)
	if model == "" {
		h.errorJSON(w, http.StatusBadRequest, "missing or empty model", isOpenAI)
		return
	}

	h.logger.Request(reqID, r.Method, r.URL.Path, model, streaming)
	h.bus.Emit(events.Event{Type: events.EventRequest, RequestID: reqID, Model: model, Streaming: streaming})

	var candidates []endpoint.Candidate
	var groupName string
	var fallbackUsed bool

	forceEpName := r.Header.Get("X-Force-Endpoint")
	customBaseURL := r.Header.Get("X-Custom-Base-URL")

	// 4. Built-in Mock AI (Offline Sandbox)
	if forceEpName == "internal-mock" {
		h.bus.Emit(events.Event{Type: events.EventTraffic, RequestID: reqID, Message: "Routing to Built-in Mock AI"})
		h.serveMockAI(w, r, reqID, model, isOpenAI, streaming)
		return
	}

	if customBaseURL != "" {
		customKey := r.Header.Get("X-Custom-API-Key")
		customFmt := r.Header.Get("X-Custom-Format")
		if customFmt == "" {
			customFmt = "openai"
		}
		// Create temporary custom endpoint
		ep := endpoint.New(
			"custom-sandbox",
			customBaseURL,
			100, // weight
			"",  // prefix
			customKey,
			customFmt,
			3, // cbFailure
			1, // cbSuccess
			10*time.Second, // cbTimeout
		)
		candidates = []endpoint.Candidate{
			{
				Endpoint:  ep,
				ModelName: model,
			},
		}
		groupName = "Sandbox Custom Direct URL"
	} else if forceEpName != "" {
		ep := s.pool.Get(forceEpName)
		if ep == nil {
			h.errorJSON(w, http.StatusBadGateway, fmt.Sprintf("forced endpoint %q not found in pool", forceEpName), isOpenAI)
			return
		}
		candidates = []endpoint.Candidate{
			{
				Endpoint:  ep,
				ModelName: model,
			},
		}
		groupName = "Forced Direct: " + ep.ID
	} else {
		result, err := s.router.Resolve(model)
		if err != nil {
			h.logger.Failure(reqID, "", 0, err, 0)
			h.errorJSON(w, http.StatusBadGateway, err.Error(), isOpenAI)
			return
		}
		candidates = result.Candidates
		groupName = result.GroupName
		fallbackUsed = result.FallbackUsed
	}

	if fallbackUsed {
		h.logger.Fallback(reqID, model, groupName)
		h.bus.Emit(events.Event{Type: events.EventFallback, RequestID: reqID, Model: model, Message: groupName})
	}

	h.failoverLoop(w, r, reqID, body, model, candidates, isOpenAI, streaming, s.failoverCfg)
}

func (h *Handler) failoverLoop(w http.ResponseWriter, r *http.Request, reqID string, body []byte, model string, candidates []endpoint.Candidate, isOpenAI, streaming bool, fc config.FailoverConfig) {
	simulatedOutages := r.Header.Get("X-Simulate-Outage")
	attempt := 0
	for _, c := range candidates {
		if attempt >= fc.MaxRetries {
			break
		}
		if !c.Endpoint.Breaker().Allow() {
			h.logger.Skip(reqID, c.Endpoint.ID, "circuit open")
			continue
		}
		if simulatedOutages != "" && strings.Contains(simulatedOutages, c.Endpoint.ID) {
			h.logger.Skip(reqID, c.Endpoint.ID, "simulated outage (sandbox)")
			h.bus.Emit(events.Event{Type: events.EventSkip, RequestID: reqID, Endpoint: c.Endpoint.ID, Message: "simulated outage (sandbox)"})
			continue
		}
		attempt++
		h.logger.Try(reqID, c.Endpoint.ID, attempt, fc.MaxRetries)

		reqBody := replaceModel(body, model, c.ModelName)
		if h.tryEndpoint(w, r, reqID, reqBody, c, isOpenAI, streaming) {
			return
		}
		if attempt < fc.MaxRetries {
			time.Sleep(fc.RetryDelay)
		}
	}
	h.errorJSON(w, http.StatusBadGateway, fmt.Sprintf("all endpoints exhausted for %q (%d attempts)", model, attempt), isOpenAI)
}

// --- endpoint attempt ---

func (h *Handler) tryEndpoint(w http.ResponseWriter, r *http.Request, reqID string, body []byte, c endpoint.Candidate, isOpenAI, streaming bool) bool {
	start := time.Now()
	resp, err := h.forward(r, body, c, isOpenAI)
	lat := time.Since(start)

	if err != nil {
		c.Endpoint.Breaker().RecordFailure()
		h.emitFailure(reqID, c.Endpoint.ID, 0, err, lat)
		return false
	}

	switch classifyResponse(resp) {
	case actionSuccess:
		c.Endpoint.Breaker().RecordSuccess()
		c.Endpoint.RecordLatency(lat)
		h.pipe(w, resp, streaming)
		h.logger.Success(reqID, c.Endpoint.ID, resp.StatusCode, lat, streaming)
		h.bus.Emit(events.Event{Type: events.EventSuccess, RequestID: reqID, Endpoint: c.Endpoint.ID,
			Status: resp.StatusCode, Latency: lat.Milliseconds(), Streaming: streaming})
		return true

	case actionRetryNextEndpoint:
		c.Endpoint.Breaker().RecordFailure()
		msg := drainError(resp)
		h.emitFailure(reqID, c.Endpoint.ID, resp.StatusCode, fmt.Errorf("%s", msg), lat)
		return false

	case actionRetrySameWithDelay:
		c.Endpoint.Breaker().RecordFailure()
		msg := drainError(resp)
		h.emitFailure(reqID, c.Endpoint.ID, resp.StatusCode, fmt.Errorf("concurrent: %s", msg), lat)
		time.Sleep(1 * time.Second)
		return h.retryOnce(w, r, reqID, body, c, isOpenAI, streaming)

	case actionStopNoRetry:
		h.pipe(w, resp, false)
		h.emitFailure(reqID, c.Endpoint.ID, resp.StatusCode, fmt.Errorf("non-retryable: %d", resp.StatusCode), lat)
		return true
	}
	return false
}

func (h *Handler) retryOnce(w http.ResponseWriter, r *http.Request, reqID string, body []byte, c endpoint.Candidate, isOpenAI, streaming bool) bool {
	start := time.Now()
	resp, err := h.forward(r, body, c, isOpenAI)
	lat := time.Since(start)
	if err != nil {
		c.Endpoint.Breaker().RecordFailure()
		h.emitFailure(reqID, c.Endpoint.ID, 0, err, lat)
		return false
	}
	if resp.StatusCode >= 400 {
		c.Endpoint.Breaker().RecordFailure()
		msg := drainError(resp)
		h.emitFailure(reqID, c.Endpoint.ID, resp.StatusCode, fmt.Errorf("retry failed: %s", msg), lat)
		return false
	}
	c.Endpoint.Breaker().RecordSuccess()
	c.Endpoint.RecordLatency(lat)
	h.pipe(w, resp, streaming)
	h.logger.Success(reqID, c.Endpoint.ID, resp.StatusCode, lat, streaming)
	h.bus.Emit(events.Event{Type: events.EventSuccess, RequestID: reqID, Endpoint: c.Endpoint.ID,
		Status: resp.StatusCode, Latency: lat.Milliseconds(), Streaming: streaming})
	return true
}

func (h *Handler) emitFailure(reqID, epID string, status int, err error, lat time.Duration) {
	h.logger.Failure(reqID, epID, status, err, lat)
	h.bus.Emit(events.Event{Type: events.EventFailure, RequestID: reqID, Endpoint: epID,
		Status: status, Latency: lat.Milliseconds(), Message: err.Error()})
}

// --- transport ---

func (h *Handler) forward(origReq *http.Request, body []byte, c endpoint.Candidate, isOpenAI bool) (*http.Response, error) {
	epFmt := c.Endpoint.Format
	useOpenAI := isOpenAI && epFmt != "anthropic" || epFmt == "openai"

	var url string
	if useOpenAI {
		url = c.Endpoint.BaseURL + origReq.URL.Path
	} else {
		url = c.Endpoint.BaseURL + "/v1/messages"
	}

	req, err := http.NewRequestWithContext(origReq.Context(), "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	setHeaders(req, origReq, c.Endpoint, useOpenAI)
	return h.httpClient.Do(req)
}

func setHeaders(dst, src *http.Request, ep *endpoint.Endpoint, openai bool) {
	dst.Header.Set("Content-Type", "application/json")

	if openai {
		key := ep.APIKey
		if key != "" {
			dst.Header.Set("Authorization", "Bearer "+key)
		} else if v := src.Header.Get("Authorization"); v != "" {
			dst.Header.Set("Authorization", v)
		}
		if xk := src.Header.Get("x-api-key"); xk != "" {
			dst.Header.Set("x-api-key", xk)
		} else if auth := src.Header.Get("Authorization"); auth != "" {
			token := strings.TrimPrefix(auth, "Bearer ")
			dst.Header.Set("x-api-key", token)
		}
	} else {
		key := ep.APIKey
		if key == "" {
			key = src.Header.Get("x-api-key")
		}
		if key != "" {
			dst.Header.Set("x-api-key", key)
		}
		if v := src.Header.Get("anthropic-version"); v != "" {
			dst.Header.Set("anthropic-version", v)
		} else {
			dst.Header.Set("anthropic-version", "2023-06-01")
		}
		for _, name := range []string{"anthropic-beta", "anthropic-dangerous-direct-browser-access"} {
			if v := src.Header.Get(name); v != "" {
				dst.Header.Set(name, v)
			}
		}
	}

	if v := src.Header.Get("Accept"); v != "" {
		dst.Header.Set("Accept", v)
	}
	if v := src.Header.Get("User-Agent"); v != "" {
		dst.Header.Set("User-Agent", v)
	}
}

func (h *Handler) pipe(w http.ResponseWriter, resp *http.Response, streaming bool) {
	defer resp.Body.Close()
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if streaming {
		streamFlush(resp.Body, w)
	} else {
		io.Copy(w, resp.Body)
	}
}

func (h *Handler) proxyViaEndpoint(w http.ResponseWriter, r *http.Request, ep *endpoint.Endpoint) bool {
	url := ep.BaseURL + r.URL.Path
	if r.URL.RawQuery != "" {
		url += "?" + r.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, url, r.Body)
	if err != nil {
		h.logger.Failure("", ep.ID, 0, err, 0)
		return false
	}
	for k, vv := range r.Header {
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.logger.Failure("", ep.ID, 0, err, 0)
		return false
	}
	h.pipe(w, resp, false)
	return true
}

func (h *Handler) proxyModelsViaEndpoint(w http.ResponseWriter, r *http.Request, ep *endpoint.Endpoint) bool {
	url := ep.BaseURL + r.URL.Path
	if r.URL.RawQuery != "" {
		url += "?" + r.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", url, nil)
	if err != nil {
		return false
	}
	for k, vv := range r.Header {
		if strings.EqualFold(k, "Authorization") {
			continue
		}
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}

	key := ep.APIKey
	if key != "" {
		if ep.Format == "openai" {
			req.Header.Set("Authorization", "Bearer "+key)
		} else {
			req.Header.Set("x-api-key", key)
		}
	} else {
		if xk := r.Header.Get("x-api-key"); xk != "" {
			req.Header.Set("x-api-key", xk)
		}
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return false
	}
	h.pipe(w, resp, false)
	return true
}

// --- passthrough + models ---

func (h *Handler) proxyPassthrough(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && (r.URL.Path == "/" || r.URL.Path == "") {
		http.Redirect(w, r, "/ui", http.StatusTemporaryRedirect)
		return
	}

	eps := h.Pool().All()
	if len(eps) == 0 {
		h.errorJSON(w, http.StatusBadGateway, "no endpoints", false)
		return
	}

	sorted := append([]*endpoint.Endpoint(nil), eps...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Weight > sorted[j].Weight })
	for _, ep := range sorted {
		if ep == nil || !ep.IsAvailable() {
			continue
		}
		if h.proxyViaEndpoint(w, r, ep) {
			return
		}
	}

	h.errorJSON(w, http.StatusBadGateway, "no available passthrough endpoints", false)
}

func (h *Handler) handleModels(w http.ResponseWriter, r *http.Request) {
	eps := h.Pool().All()
	if len(eps) == 0 {
		h.localModels(w)
		return
	}

	for _, ep := range eps {
		if ep == nil || !ep.IsAvailable() {
			continue
		}
		if h.proxyModelsViaEndpoint(w, r, ep) {
			return
		}
	}

	h.localModels(w)
}

func (h *Handler) localModels(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	models := h.state.Load().router.ListModels()
	sort.SliceStable(models, func(i, j int) bool {
		return models[i]["id"].(string) < models[j]["id"].(string)
	})
	json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": models})
}

// --- helpers ---

func readBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
	r.Body.Close()
	return body, err
}

func (h *Handler) errorJSON(w http.ResponseWriter, status int, msg string, openai bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if openai {
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"message": msg, "type": "relay_error", "code": status},
		})
	} else {
		json.NewEncoder(w).Encode(map[string]any{
			"type":  "error",
			"error": map[string]string{"type": "relay_error", "message": msg},
		})
	}
}

func parseRequest(body []byte) (string, bool) {
	var req struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	json.Unmarshal(body, &req)
	return req.Model, req.Stream
}

func replaceModel(body []byte, old, new string) []byte {
	if old == new {
		return body
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return body
	}
	b, _ := json.Marshal(new)
	m["model"] = b
	out, err := json.Marshal(m)
	if err != nil {
		return body
	}
	return out
}

type responseAction int

const (
	actionSuccess responseAction = iota
	actionRetryNextEndpoint
	actionRetrySameWithDelay
	actionStopNoRetry
)

func classifyResponse(resp *http.Response) responseAction {
	if resp.StatusCode < 400 {
		return actionSuccess
	}
	switch resp.StatusCode {
	case 401, 402, 403, 404, 413:
		return actionStopNoRetry
	case 429:
		return classify429(resp)
	case 503, 504:
		return actionRetryNextEndpoint
	default:
		if resp.StatusCode >= 500 {
			return actionRetryNextEndpoint
		}
		return actionStopNoRetry
	}
}

func classify429(resp *http.Response) responseAction {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorRead))
	if err != nil {
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(nil))
		return actionRetryNextEndpoint
	}
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	msg := strings.ToLower(string(body))
	if strings.Contains(msg, "spend") || strings.Contains(msg, "limit_usd") || strings.Contains(msg, "cap") {
		return actionStopNoRetry
	}
	if strings.Contains(msg, "concurrent") {
		return actionRetrySameWithDelay
	}
	return actionRetryNextEndpoint
}

func drainError(resp *http.Response) string {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxDrainRead))
	resp.Body.Close()
	var e struct {
		Error struct{ Message string } `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	if len(body) > 200 {
		return string(body[:200])
	}
	return string(body)
}

func (h *Handler) serveMockAI(w http.ResponseWriter, r *http.Request, reqID, model string, isOpenAI, streaming bool) {
	w.Header().Set("Content-Type", "application/json")
	if !streaming {
		w.WriteHeader(http.StatusOK)
		msg := "Neural link established. Cyber-Sandbox is online. [MOCK AI RESPONSE]"
		if isOpenAI {
			json.NewEncoder(w).Encode(map[string]any{
				"id":      "chatcmpl-mock",
				"object":  "chat.completion",
				"created": time.Now().Unix(),
				"model":   model,
				"choices": []map[string]any{
					{"index": 0, "message": map[string]string{"role": "assistant", "content": msg}, "finish_reason": "stop"},
				},
			})
		} else {
			json.NewEncoder(w).Encode(map[string]any{
				"id":           "msg_mock",
				"type":         "message",
				"role":         "assistant",
				"model":        model,
				"content":      []map[string]string{{"type": "text", "text": msg}},
				"stop_reason":  "end_turn",
				"stop_sequence": nil,
				"usage":        map[string]int{"input_tokens": 10, "output_tokens": 20},
			})
		}
		h.logger.Success(reqID, "internal-mock", http.StatusOK, time.Millisecond*5, false)
		h.bus.Emit(events.Event{Type: events.EventSuccess, RequestID: reqID, Endpoint: "internal-mock", Status: http.StatusOK, Latency: 5, Streaming: false})
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if !isOpenAI {
		w.Header().Set("Content-Type", "text/event-stream")
	}
	w.WriteHeader(http.StatusOK)

	flusher, ok := w.(http.Flusher)
	if !ok {
		return
	}

	chunks := []string{"Neural ", "link ", "established... ", "I ", "am ", "the ", "machine. ", "[MOCK ", "STREAM]"}
	
	if !isOpenAI {
		fmt.Fprintf(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_mock\",\"type\":\"message\",\"role\":\"assistant\",\"model\":\"%s\",\"content\":[],\"stop_reason\":null,\"stop_sequence\":null,\"usage\":{\"input_tokens\":10,\"output_tokens\":1}}}\n\n", model)
		flusher.Flush()
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintf(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
		flusher.Flush()
	}

	for _, chunk := range chunks {
		if isOpenAI {
			b, _ := json.Marshal(map[string]any{
				"id":      "chatcmpl-mock",
				"object":  "chat.completion.chunk",
				"created": time.Now().Unix(),
				"model":   model,
				"choices": []map[string]any{
					{"index": 0, "delta": map[string]string{"content": chunk}},
				},
			})
			fmt.Fprintf(w, "data: %s\n\n", b)
		} else {
			b, _ := json.Marshal(map[string]any{
				"type": "content_block_delta",
				"index": 0,
				"delta": map[string]string{"type": "text_delta", "text": chunk},
			})
			fmt.Fprintf(w, "event: content_block_delta\ndata: %s\n\n", b)
		}
		flusher.Flush()
		time.Sleep(50 * time.Millisecond)
	}

	if isOpenAI {
		fmt.Fprintf(w, "data: [DONE]\n\n")
	} else {
		fmt.Fprintf(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		fmt.Fprintf(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\",\"stop_sequence\":null},\"usage\":{\"output_tokens\":20}}\n\n")
		fmt.Fprintf(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}
	flusher.Flush()
	
	h.logger.Success(reqID, "internal-mock", http.StatusOK, time.Millisecond*500, true)
	h.bus.Emit(events.Event{Type: events.EventSuccess, RequestID: reqID, Endpoint: "internal-mock", Status: http.StatusOK, Latency: 500, Streaming: true})
}
