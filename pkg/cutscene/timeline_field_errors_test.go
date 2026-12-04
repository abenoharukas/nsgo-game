package cutscene_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/game/pkg/cutscene"
)

func TestNewTimelinePlayerRefusalFieldPaths(t *testing.T) {
	base := func(tracks []cutscene.Track) cutscene.Cutscene {
		return cutscene.Cutscene{Version: 2, Kind: cutscene.KindTimeline, Length: cutscene.Duration(time.Second), Tracks: tracks}
	}
	control := func(clip cutscene.Clip) cutscene.Track {
		return cutscene.Track{Kind: cutscene.TrackControl, Clips: []cutscene.Clip{clip}}
	}
	for _, tc := range []struct {
		name   string
		c      cutscene.Cutscene
		target cutscene.TimelineTarget
		want   string
		text   string
	}{
		{
			name:   "nested path traversal",
			c:      base([]cutscene.Track{control(cutscene.Clip{Start: 0, Duration: cutscene.Duration(time.Second), Cutscene: "../child.cutscene.yaml"})}),
			target: cutscene.TimelineTarget{FS: fstest.MapFS{}},
			want:   "tracks[0].clips[0].cutscene",
			text:   "invalid asset path",
		},
		{
			name:   "nested loader unavailable",
			c:      base([]cutscene.Track{control(cutscene.Clip{Start: 0, Duration: cutscene.Duration(time.Second), Cutscene: "child.cutscene.yaml"})}),
			target: cutscene.TimelineTarget{},
			want:   "tracks[0].clips[0].cutscene",
			text:   "configure TimelineTarget.LoadCutscene or FS",
		},
		{
			name: "nested non-timeline",
			c:    base([]cutscene.Track{control(cutscene.Clip{Start: 0, Duration: cutscene.Duration(time.Second), Cutscene: "child.cutscene.yaml"})}),
			target: cutscene.TimelineTarget{LoadCutscene: func(string) (cutscene.Cutscene, error) {
				return cutscene.Cutscene{Version: 1, Kind: cutscene.KindVideo, Source: "asset:intro.mp4"}, nil
			}},
			want: "tracks[0].clips[0].cutscene",
			text: "must be a timeline cutscene",
		},
		{
			name: "nested cycle",
			c:    base([]cutscene.Track{control(cutscene.Clip{Start: 0, Duration: cutscene.Duration(time.Second), Cutscene: "child.cutscene.yaml"})}),
			target: cutscene.TimelineTarget{CutscenePath: "child.cutscene.yaml", LoadCutscene: func(string) (cutscene.Cutscene, error) {
				return base(nil), nil
			}},
			want: "tracks[0].clips[0].cutscene",
			text: "cycle detected",
		},
		{
			name:   "particles loader unavailable",
			c:      base([]cutscene.Track{control(cutscene.Clip{Start: 0, Duration: cutscene.Duration(time.Second), Particles: "fx.particles.yaml"})}),
			target: cutscene.TimelineTarget{},
			want:   "tracks[0].clips[0].particles",
			text:   "configure TimelineTarget.LoadParticles or FS",
		},
		{
			name:   "custom factory error",
			c:      base([]cutscene.Track{{Kind: "issue3175.error", Clips: []cutscene.Clip{{Start: 0, Duration: cutscene.Duration(time.Second)}}}}),
			target: cutscene.TimelineTarget{},
			want:   "tracks[0].kind",
			text:   "factory refused",
		},
		{
			name:   "custom factory nil",
			c:      base([]cutscene.Track{{Kind: "issue3175.nil", Clips: []cutscene.Clip{{Start: 0, Duration: cutscene.Duration(time.Second)}}}}),
			target: cutscene.TimelineTarget{},
			want:   "tracks[0].kind",
			text:   "factory returned nil evaluator",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "custom factory error" {
				registerFieldErrorKind(t, "issue3175.error", func(ctx cutscene.TrackClipContext) (cutscene.TrackEvaluator, error) {
					if ctx.Target != nil {
						return nil, errors.New("factory refused")
					}
					return cutscene.TrackEvaluatorFunc(func(time.Duration, float64) {}), nil
				})
			}
			if tc.name == "custom factory nil" {
				registerFieldErrorKind(t, "issue3175.nil", func(ctx cutscene.TrackClipContext) (cutscene.TrackEvaluator, error) {
					if ctx.Target != nil {
						return nil, nil
					}
					return cutscene.TrackEvaluatorFunc(func(time.Duration, float64) {}), nil
				})
			}
			_, err := cutscene.NewTimelinePlayer(tc.c, tc.target)
			if err == nil || !strings.Contains(err.Error(), tc.text) {
				t.Fatalf("NewTimelinePlayer error = %v, want %q", err, tc.text)
			}
			assertTimelineField(t, err, tc.want)
		})
	}
}

func registerFieldErrorKind(t *testing.T, kind cutscene.TrackKind, factory func(cutscene.TrackClipContext) (cutscene.TrackEvaluator, error)) {
	t.Helper()
	if err := cutscene.RegisterTrackKind(cutscene.TrackKindSpec{Kind: kind, New: factory}); err != nil {
		t.Fatalf("RegisterTrackKind(%q): %v", kind, err)
	}
}

func TestNewTimelinePlayerNestedCutsceneDepthAndTotalCapsCarryFieldPath(t *testing.T) {
	makeDoc := func(name string) []byte {
		return []byte(fmt.Sprintf("version: 2\nkind: timeline\nlength: 1s\ntracks:\n  - kind: control\n    clips:\n      - start: 0s\n        duration: 1s\n        cutscene: %s\n", name))
	}
	depthFS := fstest.MapFS{}
	for i := 0; i <= cutscene.MaxNestingDepth+1; i++ {
		depthFS[fmt.Sprintf("d%d.cutscene.yaml", i)] = &fstest.MapFile{Data: makeDoc(fmt.Sprintf("d%d.cutscene.yaml", i+1))}
	}
	root, err := cutscene.Parse(depthFS["d0.cutscene.yaml"].Data)
	if err != nil {
		t.Fatal(err)
	}
	_, err = cutscene.NewTimelinePlayer(root, cutscene.TimelineTarget{FS: depthFS, CutscenePath: "d0.cutscene.yaml"})
	if err == nil || !strings.Contains(err.Error(), "maximum depth") {
		t.Fatalf("depth error = %v", err)
	}
	assertTimelineField(t, err, "tracks[0].clips[0].cutscene")
}
