package fabric

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PipelineSpec describes a declarative multi-step data & routing pipeline.
type PipelineSpec struct {
	ID           string         `json:"id"`
	Version      int            `json:"version"`
	Description  string         `json:"description,omitempty"`
	Timeout      string         `json:"timeout,omitempty"`
	InputSchema  string         `json:"inputSchema,omitempty"`
	OutputSchema string         `json:"outputSchema,omitempty"`
	Steps        []PipelineStep `json:"steps"`
	Output       any            `json:"output"`
	Builtin      bool           `json:"builtin,omitempty"`
}

// PipelineStep is one node in a PipelineSpec.
type PipelineStep struct {
	ID       string         `json:"id"`
	Use      string         `json:"use"`
	When     string         `json:"when,omitempty"`
	Cache    string         `json:"cache,omitempty"`
	Timeout  string         `json:"timeout,omitempty"`
	Fallback string         `json:"fallback,omitempty"`
	Parallel bool           `json:"parallel,omitempty"`
	Optional bool           `json:"optional,omitempty"`
	Input    any            `json:"input,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
}

// PipelineSchema describes a pipeline's inputs, outputs, and step graph for
// GET /v1/pipelines/{name}/schema.
type PipelineSchema struct {
	ID           string               `json:"id"`
	Version      int                  `json:"version"`
	Description  string               `json:"description,omitempty"`
	InputSchema  string               `json:"inputSchema,omitempty"`
	OutputSchema string               `json:"outputSchema,omitempty"`
	Streaming    bool                 `json:"streaming"`
	Steps        []PipelineStepSchema `json:"steps"`
}

// PipelineStepSchema summarizes one step's contract inside PipelineSchema.
type PipelineStepSchema struct {
	ID           string `json:"id"`
	Use          string `json:"use"`
	Kind         string `json:"kind,omitempty"`
	InputSchema  string `json:"inputSchema,omitempty"`
	OutputSchema string `json:"outputSchema,omitempty"`
	Cache        string `json:"cache,omitempty"`
	When         string `json:"when,omitempty"`
	Streaming    bool   `json:"streaming,omitempty"`
	Write        bool   `json:"write,omitempty"`
}

// PipelineDir returns the folder storing user-defined pipeline YAML/JSON files.
func PipelineDir(dataDir string) string {
	if strings.TrimSpace(dataDir) == "" {
		return ""
	}
	return filepath.Join(dataDir, "pipelines")
}

// ListPipelines returns all adapter-contributed and user-defined pipelines
// sorted by ID. User pipelines on disk override adapter defaults with the same ID.
func (s *Service) ListPipelines() []PipelineSpec {
	byID := map[string]PipelineSpec{}

	s.mu.RLock()
	for _, a := range s.adapters {
		for _, doc := range a.RegisterPipelines() {
			if spec, err := ParsePipelineDoc([]byte(doc)); err == nil {
				spec.Builtin = true
				normalizeStepFlags(&spec)
				byID[spec.ID] = spec
			}
		}
	}
	s.mu.RUnlock()

	dir := PipelineDir(s.dataDir)
	if dir != "" {
		entries, err := os.ReadDir(dir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				ext := strings.ToLower(filepath.Ext(e.Name()))
				if ext != ".yaml" && ext != ".yml" && ext != ".json" {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
				if err != nil {
					continue
				}
				spec, err := ParsePipelineDoc(raw)
				if err != nil {
					continue
				}
				normalizeStepFlags(&spec)
				byID[spec.ID] = spec
			}
		}
	}

	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]PipelineSpec, 0, len(ids))
	for _, id := range ids {
		out = append(out, byID[id])
	}
	return out
}

func normalizeStepFlags(spec *PipelineSpec) {
	for i := range spec.Steps {
		if spec.Steps[i].Params != nil {
			if opt, ok := spec.Steps[i].Params["optional"]; ok {
				spec.Steps[i].Optional = asBool(opt)
				delete(spec.Steps[i].Params, "optional")
			}
		}
	}
}

// GetPipeline finds a pipeline by stable ID.
func (s *Service) GetPipeline(id string) (PipelineSpec, bool) {
	id = strings.TrimSpace(id)
	for _, p := range s.ListPipelines() {
		if p.ID == id {
			return p, true
		}
	}
	return PipelineSpec{}, false
}

// GetPipelineRaw returns the raw YAML/JSON text of a pipeline by ID.
func (s *Service) GetPipelineRaw(id string) (string, bool) {
	id = strings.TrimSpace(id)
	if dir := PipelineDir(s.dataDir); dir != "" {
		for _, ext := range []string{".yaml", ".yml", ".json"} {
			p := filepath.Join(dir, id+ext)
			if raw, err := os.ReadFile(p); err == nil {
				return string(raw), true
			}
		}
		// Fallback scan by parsed ID if filename differs.
		if entries, err := os.ReadDir(dir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
				if err != nil {
					continue
				}
				if spec, err := ParsePipelineDoc(raw); err == nil && spec.ID == id {
					return string(raw), true
				}
			}
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.adapters {
		for _, doc := range a.RegisterPipelines() {
			if spec, err := ParsePipelineDoc([]byte(doc)); err == nil && spec.ID == id {
				return doc, true
			}
		}
	}
	return "", false
}

var validPipelineIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// SavePipeline validates and writes a YAML or JSON pipeline to <dataDir>/pipelines/.
func (s *Service) SavePipeline(raw []byte) (PipelineSpec, error) {
	spec, err := ParsePipelineDoc(raw)
	if err != nil {
		return PipelineSpec{}, err
	}
	normalizeStepFlags(&spec)
	if !validPipelineIDRe.MatchString(spec.ID) {
		return PipelineSpec{}, fmt.Errorf("invalid pipeline id %q (use lowercase letters, digits, - or _)", spec.ID)
	}
	dir := PipelineDir(s.dataDir)
	if dir == "" {
		return PipelineSpec{}, errors.New("dataDir is not configured")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return PipelineSpec{}, err
	}
	ext := ".yaml"
	if strings.HasPrefix(strings.TrimSpace(string(raw)), "{") {
		ext = ".json"
	}
	// Remove other extensions for the same ID so only one file exists.
	for _, other := range []string{".yaml", ".yml", ".json"} {
		if other != ext {
			_ = os.Remove(filepath.Join(dir, spec.ID+other))
		}
	}
	path := filepath.Join(dir, spec.ID+ext)
	tmp, err := os.CreateTemp(dir, ".pipe-*")
	if err != nil {
		return PipelineSpec{}, err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return PipelineSpec{}, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return PipelineSpec{}, err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return PipelineSpec{}, err
	}
	return spec, nil
}

// DeletePipeline removes a user-defined pipeline file from <dataDir>/pipelines/.
func (s *Service) DeletePipeline(id string) error {
	id = strings.TrimSpace(id)
	if !validPipelineIDRe.MatchString(id) {
		return fmt.Errorf("invalid pipeline id %q", id)
	}
	dir := PipelineDir(s.dataDir)
	if dir == "" {
		return errors.New("dataDir is not configured")
	}
	removed := false
	for _, ext := range []string{".yaml", ".yml", ".json"} {
		if err := os.Remove(filepath.Join(dir, id+ext)); err == nil {
			removed = true
		}
	}
	if !removed {
		return fmt.Errorf("pipeline %q not found on disk", id)
	}
	return nil
}

// PipelineSchemaInfo returns the input/output and step schema for pipelineID.
func (s *Service) PipelineSchemaInfo(pipelineID string) (PipelineSchema, error) {
	spec, ok := s.GetPipeline(pipelineID)
	if !ok {
		return PipelineSchema{}, &FabricError{
			Code:    "PIPELINE_NOT_FOUND",
			Message: fmt.Sprintf("pipeline %q not found", pipelineID),
		}
	}
	comps := s.discoverComponents()
	out := PipelineSchema{
		ID:           spec.ID,
		Version:      spec.Version,
		Description:  spec.Description,
		InputSchema:  spec.InputSchema,
		OutputSchema: spec.OutputSchema,
		Steps:        make([]PipelineStepSchema, 0, len(spec.Steps)),
	}
	for _, st := range spec.Steps {
		ss := PipelineStepSchema{
			ID:    st.ID,
			Use:   st.Use,
			Cache: st.Cache,
			When:  st.When,
		}
		if compID, opRef, ok := splitUseRef(st.Use); ok {
			opName, _ := SplitOperationVersion(opRef)
			if comp, exists := comps[compID]; exists {
				if opSpec, ok := comp.decl.Operations[opName]; ok {
					ss.Kind = opSpec.Kind
					ss.InputSchema = opSpec.InputSchema
					ss.OutputSchema = opSpec.OutputSchema
					ss.Streaming = opSpec.Streaming
					ss.Write = opSpec.IsWrite()
					if opSpec.Streaming {
						out.Streaming = true
					}
				}
			}
		}
		out.Steps = append(out.Steps, ss)
	}
	if out.InputSchema == "" && len(out.Steps) > 0 {
		out.InputSchema = out.Steps[0].InputSchema
	}
	if out.OutputSchema == "" && len(out.Steps) > 0 {
		out.OutputSchema = out.Steps[len(out.Steps)-1].OutputSchema
	}
	return out, nil
}

// PipelineRunOptions configures one pipeline execution.
type PipelineRunOptions struct {
	TraceID   string
	Principal *Principal
	Stream    bool
	Emit      func(StreamEvent) error
	TraceKind string // "pipeline" | "openai"
}

// RunPipeline executes a pipeline synchronously and returns the unified Envelope.
func (s *Service) RunPipeline(ctx context.Context, pipelineID string, input any, opts PipelineRunOptions) (Envelope, error) {
	start := s.now()
	traceID := opts.TraceID
	if traceID == "" {
		traceID = NewTraceID()
	}
	traceKind := firstNonEmpty(opts.TraceKind, "pipeline")

	env := Envelope{
		Meta: EnvelopeMeta{
			Pipeline: pipelineID,
			TraceID:  traceID,
		},
	}

	spec, ok := s.GetPipeline(pipelineID)
	if !ok {
		fe := &FabricError{
			Code:    "PIPELINE_NOT_FOUND",
			Message: fmt.Sprintf("pipeline %q is not registered", pipelineID),
		}
		env.Error = fe
		s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, "", nil, fe)
		return env, fe
	}
	env.Meta.Version = fmt.Sprintf("v%d", spec.Version)
	env.Meta.Schema = spec.OutputSchema

	if opts.Principal != nil && !opts.Principal.AllowsPipeline(spec.ID) {
		fe := &FabricError{
			Code:    "FORBIDDEN",
			Message: fmt.Sprintf("caller is not authorized to run pipeline %q", spec.ID),
		}
		env.Error = fe
		s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, "", nil, fe)
		return env, fe
	}

	if spec.Timeout != "" {
		if d, err := time.ParseDuration(spec.Timeout); err == nil && d > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}

	vars := map[string]any{
		"input": input,
	}
	traces := make([]StepTrace, 0, len(spec.Steps))
	routedModel := ""

	for i, step := range spec.Steps {
		if ctx.Err() != nil {
			fe := toFabricError(ctx.Err(), "", "", step.ID)
			env.Meta.Steps = traces
			env.Meta.LatencyMs = time.Since(start).Milliseconds()
			env.Error = fe
			s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, routedModel, traces, fe)
			return env, fe
		}

		// Conditional routing: evaluate `when` expression if present.
		if strings.TrimSpace(step.When) != "" && !evalCondition(step.When, vars) {
			traces = append(traces, StepTrace{
				Step:   step.ID,
				Use:    step.Use,
				Status: "skipped",
			})
			continue
		}

		stepStart := s.now()
		stepCtx := ctx
		var stepCancel context.CancelFunc
		if step.Timeout != "" {
			if d, err := time.ParseDuration(step.Timeout); err == nil && d > 0 {
				stepCtx, stepCancel = context.WithTimeout(ctx, d)
			}
		}

		var stepInput any
		if step.Input != nil {
			stepInput = resolveExpr(step.Input, vars)
		} else if i == 0 {
			stepInput = input
		}
		var stepParams map[string]any
		if len(step.Params) > 0 {
			resolved, _ := resolveExpr(step.Params, vars).(map[string]any)
			stepParams = resolved
		}

		var cacheOverride time.Duration
		if step.Cache != "" {
			if d, err := time.ParseDuration(step.Cache); err == nil && d > 0 {
				cacheOverride = d
			}
		}

		isFinalStep := i == len(spec.Steps)-1
		stepStream := opts.Stream && isFinalStep

		compID, opRef, ok := splitUseRef(step.Use)
		if !ok {
			if stepCancel != nil {
				stepCancel()
			}
			fe := &FabricError{
				Code:    "INVALID_STEP_REF",
				Message: fmt.Sprintf("step %q has invalid use target %q (expected component.operation)", step.ID, step.Use),
				Step:    step.ID,
			}
			traces = append(traces, StepTrace{Step: step.ID, Use: step.Use, Status: "error", LatencyMs: time.Since(stepStart).Milliseconds(), ErrorCode: fe.Code, Error: fe.Message})
			env.Meta.Steps = traces
			env.Meta.LatencyMs = time.Since(start).Milliseconds()
			env.Error = fe
			s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, routedModel, traces, fe)
			return env, fe
		}

		stepEnv, err := s.Invoke(stepCtx, compID, opRef, stepInput, InvokeOptions{
			TraceID:       traceID,
			Principal:     opts.Principal,
			Params:        stepParams,
			CacheOverride: cacheOverride,
			Stream:        stepStream,
			Emit:          opts.Emit,
			SkipTrace:     true,
		})

		// Fallback step/operation on error if declared.
		status := "ok"
		if err != nil && strings.TrimSpace(step.Fallback) != "" {
			if fbComp, fbOp, fbOK := splitUseRef(step.Fallback); fbOK {
				fbEnv, fbErr := s.Invoke(stepCtx, fbComp, fbOp, stepInput, InvokeOptions{
					TraceID:   traceID,
					Principal: opts.Principal,
					Params:    stepParams,
					Stream:    stepStream,
					Emit:      opts.Emit,
					SkipTrace: true,
				})
				if fbErr == nil {
					stepEnv = fbEnv
					err = nil
					status = "fallback"
				}
			}
		}
		if stepCancel != nil {
			stepCancel()
		}

		if err != nil {
			fe := toFabricError(err, compID, opRef, step.ID)
			if step.Optional {
				vars[step.ID] = map[string]any{"error": fe.Message, "code": fe.Code}
				traces = append(traces, StepTrace{
					Step:      step.ID,
					Use:       step.Use,
					Status:    "error",
					LatencyMs: time.Since(stepStart).Milliseconds(),
					ErrorCode: fe.Code,
					Error:     fe.Message,
				})
				continue
			}
			traces = append(traces, StepTrace{
				Step:      step.ID,
				Use:       step.Use,
				Status:    "error",
				LatencyMs: time.Since(stepStart).Milliseconds(),
				ErrorCode: fe.Code,
				Error:     fe.Message,
			})
			env.Meta.Steps = traces
			env.Meta.LatencyMs = time.Since(start).Milliseconds()
			env.Error = fe
			s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, routedModel, traces, fe)
			return env, fe
		}

		if stepEnv.Meta.Cached && status == "ok" {
			status = "cached"
		}
		vars[step.ID] = stepEnv.Data
		if m, ok := stepEnv.Data.(map[string]any); ok {
			if rm := strings.TrimSpace(asString(m["_sbRoutedModel"])); rm != "" {
				routedModel = rm
			} else if step.ID == "choose" {
				if rm := strings.TrimSpace(asString(m["model"])); rm != "" {
					routedModel = rm
				}
			}
		}
		traces = append(traces, StepTrace{
			Step:      step.ID,
			Use:       step.Use,
			Status:    status,
			Cached:    stepEnv.Meta.Cached,
			LatencyMs: time.Since(stepStart).Milliseconds(),
		})
	}

	outputVal := resolveExpr(spec.Output, vars)
	// Attach routing metadata when the router step ran so callers (and /v1/chat/completions)
	// can inspect route reason and chosen model cleanly.
	if outMap, ok := outputVal.(map[string]any); ok {
		if chooseMap, ok := vars["choose"].(map[string]any); ok {
			if _, has := outMap["_sbRoutedModel"]; !has {
				if m := asString(chooseMap["model"]); m != "" {
					outMap["_sbRoutedModel"] = m
				}
			}
			if r := asString(chooseMap["reason"]); r != "" {
				outMap["_sbRouteReason"] = r
			}
		}
	}

	env.Data = outputVal
	env.Meta.Steps = traces
	env.Meta.FetchedAt = s.now().Format(time.RFC3339)
	env.Meta.LatencyMs = time.Since(start).Milliseconds()
	s.recordPipelineTrace(opts, traceKind, traceID, pipelineID, start, routedModel, traces, nil)
	return env, nil
}

// RunPipelineStream executes a pipeline with a bounded channel providing
// backpressure and unified delta / done / error StreamEvents.
func (s *Service) RunPipelineStream(ctx context.Context, pipelineID string, input any, opts PipelineRunOptions) <-chan StreamEvent {
	ch := make(chan StreamEvent, 32)
	traceID := opts.TraceID
	if traceID == "" {
		traceID = NewTraceID()
	}
	opts.TraceID = traceID
	opts.Stream = true

	go func() {
		defer close(ch)
		emit := func(ev StreamEvent) error {
			if ev.TraceID == "" {
				ev.TraceID = traceID
			}
			select {
			case ch <- ev:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		opts.Emit = emit

		env, err := s.RunPipeline(ctx, pipelineID, input, opts)
		if err != nil {
			fe := toFabricError(err, "", "", "")
			select {
			case ch <- StreamEvent{Event: StreamEventError, TraceID: traceID, Error: fe}:
			case <-ctx.Done():
			}
			return
		}
		select {
		case ch <- StreamEvent{
			Event:   StreamEventDone,
			TraceID: traceID,
			Data: map[string]any{
				"data": env.Data,
				"meta": env.Meta,
			},
		}:
		case <-ctx.Done():
		}
	}()
	return ch
}

func (s *Service) recordPipelineTrace(opts PipelineRunOptions, kind, traceID, pipelineID string, start time.Time, routedModel string, steps []StepTrace, fe *FabricError) {
	caller := ""
	if opts.Principal != nil {
		caller = opts.Principal.ID
	}
	rec := TraceRecord{
		TraceID:    traceID,
		Kind:       kind,
		Target:     pipelineID,
		Caller:     caller,
		StartedAt:  start.Format(time.RFC3339),
		LatencyMs:  time.Since(start).Milliseconds(),
		Status:     "ok",
		RouteModel: routedModel,
		Steps:      steps,
	}
	if fe != nil {
		rec.Status = "error"
		rec.ErrorCode = fe.Code
		rec.Error = fe.Message
	}
	s.traces.Record(rec)
}

func splitUseRef(ref string) (component, operation string, ok bool) {
	ref = strings.TrimSpace(ref)
	dot := strings.IndexByte(ref, '.')
	if dot <= 0 || dot >= len(ref)-1 {
		return "", "", false
	}
	return ref[:dot], ref[dot+1:], true
}

var exprTokenRe = regexp.MustCompile(`\$\{([^}]+)\}`)

// resolveExpr recursively substitutes ${step.path} references while preserving
// exact Go/JSON types when a string consists solely of a single ${...} expression.
func resolveExpr(val any, vars map[string]any) any {
	switch t := val.(type) {
	case string:
		trimmed := strings.TrimSpace(t)
		if strings.HasPrefix(trimmed, "${") && strings.HasSuffix(trimmed, "}") && strings.Count(trimmed, "${") == 1 {
			path := strings.TrimSpace(trimmed[2 : len(trimmed)-1])
			v, _ := lookupPath(vars, path)
			return deepCloneJSON(v)
		}
		if !strings.Contains(t, "${") {
			return t
		}
		return exprTokenRe.ReplaceAllStringFunc(t, func(match string) string {
			path := strings.TrimSpace(match[2 : len(match)-1])
			v, ok := lookupPath(vars, path)
			if !ok || v == nil {
				return ""
			}
			return asString(v)
		})
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, v := range t {
			out[k] = resolveExpr(v, vars)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, v := range t {
			out[i] = resolveExpr(v, vars)
		}
		return out
	default:
		return val
	}
}

func lookupPath(vars map[string]any, path string) (any, bool) {
	parts := strings.Split(strings.TrimSpace(path), ".")
	if len(parts) == 0 {
		return nil, false
	}
	cur, ok := vars[parts[0]]
	if !ok {
		return nil, false
	}
	for _, seg := range parts[1:] {
		if cur == nil {
			return nil, false
		}
		switch node := cur.(type) {
		case map[string]any:
			val, exists := node[seg]
			if !exists {
				return nil, false
			}
			cur = val
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			cur = node[idx]
		default:
			return nil, false
		}
	}
	return cur, true
}

// evalCondition safely evaluates pipeline step `when` expressions such as:
//   - "${quota.remaining} > 100 && ${request.hasImages} == true"
//   - "${choose.provider} != 'backup'"
//   - "!${request.stream}"
func evalCondition(expr string, vars map[string]any) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true
	}
	// Lowest precedence: ||
	if parts := splitLogical(expr, "||"); len(parts) > 1 {
		for _, p := range parts {
			if evalCondition(p, vars) {
				return true
			}
		}
		return false
	}
	// Next precedence: &&
	if parts := splitLogical(expr, "&&"); len(parts) > 1 {
		for _, p := range parts {
			if !evalCondition(p, vars) {
				return false
			}
		}
		return true
	}
	// Unary negation
	if strings.HasPrefix(expr, "!") {
		return !evalCondition(strings.TrimSpace(expr[1:]), vars)
	}
	// Binary comparison operators
	for _, op := range []string{"==", "!=", ">=", "<=", ">", "<"} {
		if idx := findOperatorOutsideQuotes(expr, op); idx >= 0 {
			left := evalAtom(strings.TrimSpace(expr[:idx]), vars)
			right := evalAtom(strings.TrimSpace(expr[idx+len(op):]), vars)
			return compareValues(left, right, op)
		}
	}
	return isTruthy(evalAtom(expr, vars))
}

func splitLogical(expr, sep string) []string {
	var parts []string
	var inSingle, inDouble bool
	start := 0
	for i := 0; i <= len(expr)-len(sep); i++ {
		ch := expr[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble && expr[i:i+len(sep)] == sep {
			parts = append(parts, strings.TrimSpace(expr[start:i]))
			i += len(sep) - 1
			start = i + 1
		}
	}
	if len(parts) == 0 {
		return []string{expr}
	}
	parts = append(parts, strings.TrimSpace(expr[start:]))
	return parts
}

func findOperatorOutsideQuotes(expr, op string) int {
	var inSingle, inDouble bool
	for i := 0; i <= len(expr)-len(op); i++ {
		ch := expr[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble && expr[i:i+len(op)] == op {
			// Avoid matching single > or < inside >= or <=.
			if (op == ">" || op == "<") && i+1 < len(expr) && expr[i+1] == '=' {
				continue
			}
			return i
		}
	}
	return -1
}

func evalAtom(token string, vars map[string]any) any {
	token = strings.TrimSpace(token)
	if strings.HasPrefix(token, "${") && strings.HasSuffix(token, "}") {
		v, _ := lookupPath(vars, strings.TrimSpace(token[2:len(token)-1]))
		return v
	}
	if (strings.HasPrefix(token, `"`) && strings.HasSuffix(token, `"`)) ||
		(strings.HasPrefix(token, `'`) && strings.HasSuffix(token, `'`)) {
		return unquoteYAML(token)
	}
	switch token {
	case "true":
		return true
	case "false":
		return false
	case "null", "nil":
		return nil
	}
	if f, err := strconv.ParseFloat(token, 64); err == nil {
		return f
	}
	if v, ok := lookupPath(vars, token); ok {
		return v
	}
	return token
}

func compareValues(a, b any, op string) bool {
	af, aNum := toNumber(a)
	bf, bNum := toNumber(b)
	if aNum && bNum {
		switch op {
		case "==":
			return af == bf
		case "!=":
			return af != bf
		case ">":
			return af > bf
		case ">=":
			return af >= bf
		case "<":
			return af < bf
		case "<=":
			return af <= bf
		}
	}
	as, bs := asString(a), asString(b)
	switch op {
	case "==":
		return as == bs
	case "!=":
		return as != bs
	case ">":
		return as > bs
	case ">=":
		return as >= bs
	case "<":
		return as < bs
	case "<=":
		return as <= bs
	}
	return false
}

func toNumber(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return f, err == nil
	}
	return 0, false
}

func isTruthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case int:
		return t != 0
	case int64:
		return t != 0
	case string:
		s := strings.TrimSpace(t)
		return s != "" && s != "false" && s != "0"
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	default:
		return true
	}
}
