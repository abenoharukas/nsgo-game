package editormcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/nsgo-dev/game/pkg/editor"
)

const (
	ToolAssetGenerate   = "asset_generate"
	ToolAssetCandidates = "asset_candidates"
	ToolAssetVary       = "asset_vary"
)

var assetGenerateSchema = []byte(`{"type":"object","additionalProperties":false,"required":["target","prompt"],"properties":{"target":{"type":"string","minLength":1},"prompt":{"type":"string","minLength":1},"generator":{"type":"string"},"kind":{"type":"string","enum":["images","sound","textures","models","animation","tiles"]},"count":{"type":"integer","minimum":1,"maximum":16},"references":{"type":"array","items":{"type":"string"}}}}`)
var assetCandidatesSchema = []byte(`{"type":"object","additionalProperties":false,"properties":{"requestId":{"type":"string"}}}`)
var assetVarySchema = []byte(`{"type":"object","additionalProperties":false,"required":["requestId","candidateId"],"properties":{"requestId":{"type":"string","minLength":1},"candidateId":{"type":"string","minLength":1}}}`)

type assetGenerateResult struct {
	RequestID string   `json:"requestId"`
	Kind      string   `json:"kind"`
	Target    string   `json:"target"`
	Candidate []string `json:"candidates"`
	Note      string   `json:"note"`
}

func assetGenerationTools() []Tool {
	return []Tool{
		{Name: ToolAssetGenerate, Title: "Generate asset candidates", Description: "Ask a configured image or sound generator for candidates. The agent may inspect and recommend candidates, but only the person can pick one into the project.", InputSchema: assetGenerateSchema, Action: ActionRun, Handler: assetGenerate},
		{Name: ToolAssetCandidates, Title: "List generated candidates", Description: "List generated asset requests and candidate IDs. Picking remains person-only.", InputSchema: assetCandidatesSchema, Action: ActionRead, Handler: assetCandidates},
		{Name: ToolAssetVary, Title: "Vary an asset candidate", Description: "Ask the configured generator for variations of a candidate. The agent may recommend a result, but cannot pick it.", InputSchema: assetVarySchema, Action: ActionRun, Handler: assetVary},
	}
}

func assetGenerate(ctx context.Context, c *Call) (*Result, error) {
	var a struct {
		Target     string                    `json:"target"`
		Prompt     string                    `json:"prompt"`
		Generator  string                    `json:"generator"`
		Kind       editor.AssetGeneratorKind `json:"kind"`
		Count      int                       `json:"count"`
		References []string                  `json:"references"`
	}
	if err := c.Decode(&a); err != nil {
		return nil, err
	}
	if a.Target == "" || a.Prompt == "" {
		return nil, errors.New("asset_generate: target and prompt are required")
	}
	var req *editor.AssetGenerationRequest
	if err := c.Editor(ctx, func(ed *editor.Editor) error {
		var err error
		req, err = ed.GenerateAsset(ctx, editor.GenerateAssetParams{TargetPath: a.Target, Prompt: a.Prompt, Generator: a.Generator, Kind: a.Kind, Count: a.Count, References: a.References})
		return err
	}); err != nil {
		return nil, err
	}
	ids := make([]string, len(req.Candidates))
	for i := range req.Candidates {
		ids[i] = req.Candidates[i].ID
	}
	return &Result{Text: fmt.Sprintf("Generated %d candidates for %s. The person must pick a candidate before it enters the project.", len(ids), req.TargetPath), Structured: assetGenerateResult{RequestID: req.ID, Kind: string(req.Kind), Target: req.TargetPath, Candidate: ids, Note: "recommendation only; picking is person-only"}}, nil
}

func assetCandidates(ctx context.Context, c *Call) (*Result, error) {
	var a struct {
		RequestID string `json:"requestId"`
	}
	if err := c.Decode(&a); err != nil {
		return nil, err
	}
	var requests []editor.AssetGenerationRequest
	if err := c.Editor(ctx, func(ed *editor.Editor) error { requests = ed.GeneratedAssetRequests(); return nil }); err != nil {
		return nil, err
	}
	type item struct {
		ID, Target, Kind string
		Candidates       []string `json:"candidates"`
	}
	out := make([]item, 0, len(requests))
	for _, req := range requests {
		if a.RequestID != "" && req.ID != a.RequestID {
			continue
		}
		ids := make([]string, len(req.Candidates))
		for i := range req.Candidates {
			ids[i] = req.Candidates[i].ID
		}
		out = append(out, item{req.ID, req.TargetPath, string(req.Kind), ids})
	}
	return &Result{Text: fmt.Sprintf("Found %d generated request(s). Picking remains person-only.", len(out)), Structured: out}, nil
}

func assetVary(ctx context.Context, c *Call) (*Result, error) {
	var a struct {
		RequestID   string `json:"requestId"`
		CandidateID string `json:"candidateId"`
	}
	if err := c.Decode(&a); err != nil {
		return nil, err
	}
	var req *editor.AssetGenerationRequest
	if err := c.Editor(ctx, func(ed *editor.Editor) error {
		var err error
		req, err = ed.VaryGeneratedCandidate(ctx, a.RequestID, a.CandidateID)
		return err
	}); err != nil {
		return nil, err
	}
	ids := make([]string, len(req.Candidates))
	for i := range req.Candidates {
		ids[i] = req.Candidates[i].ID
	}
	return &Result{Text: fmt.Sprintf("Generated %d variations. The person must pick a candidate before it enters the project.", len(ids)), Structured: assetGenerateResult{RequestID: req.ID, Kind: string(req.Kind), Target: req.TargetPath, Candidate: ids, Note: "recommendation only; picking is person-only"}}, nil
}
