package scenemodel

import (
	"errors"
	"fmt"
	"image"

	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// RenderImageOptions configures RenderImage and NewImageRenderer.
type RenderImageOptions struct {
	Width, Height int
	CameraID      string
	Shading       Shading
	MSAA          int
	// HDR renders the scene into a linear HDR target and resolves it with a PostTarget, which applies the environment's color adjustments and LUT. RenderImage and NewImageRenderer take this path by themselves when the scene sets environment.adjustments; without adjustments it stays within 2/255 per channel of the default in-shader tone map. It needs ShadingLit.
	HDR bool
}

func (opts *RenderImageOptions) applyDefaults() {
	if opts.Width <= 0 {
		opts.Width = 1280
	}
	if opts.Height <= 0 {
		opts.Height = 720
	}
	if opts.MSAA <= 0 {
		opts.MSAA = 1
	}
}

// ImageRenderer renders one already-built scene repeatedly into software images. It owns the software device, the scene Renderer and, on the HDR path, the PostTarget, so a caller rendering a frame sequence builds the scene and its GPU resources once and changes node poses or the camera between frames.
type ImageRenderer struct {
	sr    *gpu.SoftwareRenderer
	post  *PostTarget
	r     *Renderer
	built *Built
	opts  RenderImageOptions
}

// NewImageRenderer creates a reusable software renderer for built. It takes the HDR path when opts.HDR is set or when the scene's environment sets adjustments and opts.Shading is ShadingLit, as RenderImage does. The caller must Close it.
func NewImageRenderer(built *Built, opts RenderImageOptions) (*ImageRenderer, error) {
	if built == nil {
		return nil, errors.New("scenemodel: nil built scene")
	}
	opts.applyDefaults()
	ir := &ImageRenderer{built: built, opts: opts}
	var err error
	if opts.HDR || (built.Environment.Present && built.Environment.Doc.Adjustments != nil && opts.Shading == ShadingLit) {
		err = ir.initHDR()
	} else {
		err = ir.initDirect()
	}
	if err != nil {
		ir.Close()
		return nil, err
	}
	ir.r.SetViewport(float32(opts.Width), float32(opts.Height))
	return ir, nil
}

func (ir *ImageRenderer) initDirect() error {
	opts := ir.opts
	ir.sr = gpu.NewSoftwareRendererWithConfig(opts.Width, opts.Height, gpu.FormatRGBA8Unorm, gpu.FormatDepth24Plus, opts.MSAA)
	r, err := NewRenderer(nil, ir.sr.Device(), ir.built, RendererOptions{ColorFormat: gpu.FormatRGBA8Unorm, DepthFormat: gpu.FormatDepth24Plus, SampleCount: opts.MSAA})
	if err != nil {
		return err
	}
	ir.r = r
	// A pipeline whose sample count differs from the pass's draws nothing, so refuse rather than write an empty frame.
	if got := r.SampleCount(); got != opts.MSAA {
		return fmt.Errorf("scenemodel: renderer uses %d samples per pixel, want %d", got, opts.MSAA)
	}
	return r.SetShading(opts.Shading)
}

// initHDR sets up the PostTarget path: the scene is recorded into a linear HDR target, then tone-mapped and graded into the RGBA8 software swapchain.
func (ir *ImageRenderer) initHDR() error {
	opts := ir.opts
	// Unlit shading writes display colors, which a second tone map would distort.
	if opts.Shading != ShadingLit {
		return fmt.Errorf("scenemodel: HDR rendering needs lit shading, not %s", opts.Shading)
	}
	ir.sr = gpu.NewSoftwareRendererWithConfig(opts.Width, opts.Height, gpu.FormatRGBA8Unorm, gpu.FormatDepth24Plus, 1)
	dev := ir.sr.Device()
	post, err := NewPostTarget(nil, dev, ir.built, PostTargetOptions{Width: opts.Width, Height: opts.Height, SampleCount: opts.MSAA, TargetFormat: gpu.FormatRGBA8Unorm})
	if err != nil {
		return err
	}
	ir.post = post
	if got := post.SampleCount(); got != opts.MSAA {
		return fmt.Errorf("scenemodel: HDR target uses %d samples per pixel, want %d", got, opts.MSAA)
	}
	r, err := NewRenderer(nil, dev, ir.built, RendererOptions{ColorFormat: post.ColorFormat(), DepthFormat: post.DepthFormat(), SampleCount: opts.MSAA, LinearOutput: true})
	if err != nil {
		return err
	}
	ir.r = r
	if got := r.SampleCount(); got != opts.MSAA {
		return fmt.Errorf("scenemodel: renderer uses %d samples per pixel, want %d", got, opts.MSAA)
	}
	return nil
}

// Close releases the renderer, the post target and the software device.
func (ir *ImageRenderer) Close() {
	if ir == nil {
		return
	}
	if ir.r != nil {
		ir.r.Close()
		ir.r = nil
	}
	if ir.post != nil {
		ir.post.Close()
		ir.post = nil
	}
	if ir.sr != nil {
		ir.sr.Close()
		ir.sr = nil
	}
}

// Camera returns the camera the options select at the image's aspect ratio, read from the built scene's nodes now: the camera object named by CameraID, or the scene's active camera.
func (ir *ImageRenderer) Camera() (*scene3d.Camera, error) {
	return imageCamera(ir.built, ir.opts)
}

func imageCamera(built *Built, opts RenderImageOptions) (*scene3d.Camera, error) {
	aspect := float32(opts.Width) / float32(opts.Height)
	if opts.CameraID != "" {
		for _, c := range built.Cameras {
			if c != nil && c.Object == opts.CameraID {
				return c.SceneCamera(aspect), nil
			}
		}
		return nil, errors.New("scenemodel: camera not found: " + opts.CameraID)
	}
	cam, ok := built.ActiveCamera(aspect)
	if !ok {
		return nil, errors.New("scenemodel: scene has no active camera")
	}
	return cam, nil
}

// Render draws the built scene's current pose from cam and returns a copy of the frame.
func (ir *ImageRenderer) Render(cam *scene3d.Camera) (*image.RGBA, error) {
	if ir == nil || ir.r == nil {
		return nil, errors.New("scenemodel: image renderer is closed")
	}
	if cam == nil {
		return nil, errors.New("scenemodel: nil camera")
	}
	if _, err := ir.r.PrepareScene(cam); err != nil {
		return nil, err
	}
	dev := ir.sr.Device()
	enc := dev.BeginEncoder()
	if ir.post != nil {
		ir.r.RecordScene(enc, ir.post.RenderPassDesc(ir.r.ClearColor(core.RGB(0x000000))))
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}}})
		if pass == nil {
			return nil, errors.New("scenemodel: failed to begin render pass")
		}
		if err := ir.post.Resolve(pass); err != nil {
			pass.End()
			return nil, err
		}
		pass.End()
	} else {
		// Same order as the editor viewport: the shadow maps are recorded before the main pass samples them, and a `sky: color` scene clears to its sky color.
		ir.r.RecordShadows(enc)
		pass := enc.BeginRenderPass(gpu.RenderPassDesc{
			ColorAttachments: []gpu.ColorAttachment{{LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore, ClearColor: ir.r.ClearColor(core.RGB(0x000000))}},
			DepthStencil:     &gpu.DepthStencilAttachment{DepthLoadOp: gpu.LoadClear, DepthStoreOp: gpu.StoreDiscard, ClearDepth: 1},
		})
		if pass == nil {
			return nil, errors.New("scenemodel: failed to begin render pass")
		}
		ir.r.DrawSky(pass)
		ir.r.Draw(pass)
		pass.End()
	}
	dev.Submit(enc.Finish())
	ir.sr.WaitIdle()
	if err := ir.sr.LastError(); err != nil {
		return nil, err
	}
	src := ir.sr.Image()
	out := image.NewRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	return out, nil
}

// RenderImage builds a scene and renders one deterministic frame with the software GPU.
// The scene must contain a visible 3D camera unless CameraID names one explicitly.
func RenderImage(doc *sceneformat.SceneDoc, assets ModelResolver, opts RenderImageOptions) (*image.RGBA, error) {
	if doc == nil {
		return nil, errors.New("scenemodel: nil scene")
	}
	opts.applyDefaults()
	scene := scene3d.NewScene()
	built, err := Build(doc, scene.Root(), assets)
	if err != nil {
		return nil, err
	}
	cam, err := imageCamera(built, opts)
	if err != nil {
		return nil, err
	}
	ir, err := NewImageRenderer(built, opts)
	if err != nil {
		return nil, err
	}
	defer ir.Close()
	return ir.Render(cam)
}
